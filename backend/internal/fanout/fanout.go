// Package fanout calls every matching Source in parallel and picks the best
// signed envelope. Encapsulates the deadline, ranking, and result/error
// aggregation so the HTTP handler in server/quote.go is a thin wrapper.
package fanout

import (
	"context"
	"errors"
	"time"

	"github.com/clove-labs/agg/backend/internal/source"
)

// Deadline is the per-fan-out budget. Mirrors the CLOB gateway's NATS RPC
// timeout so late responders are dropped at parity with what the source
// itself enforces internally.
const Deadline = 2 * time.Second

// Result is what wins a fan-out — the chosen source's name + parsed envelope.
type Result struct {
	Source   string
	Envelope source.RfqSignedEnvelope
}

// PerSourceError carries a single source's failure reason so #11's NO_QUOTE
// response can list every source separately.
type PerSourceError struct {
	Source string
	Code   string // typed-error category, surfaced in the NO_QUOTE details map
	Err    error
}

// Outcome aggregates the fan-out result.
type Outcome struct {
	Winner    *Result
	Failures  []PerSourceError
	Late      []string // sources still in-flight at deadline
	StartedAt time.Time
}

// ErrNoSourceSupportsMarket is returned when not a single configured source
// advertises the requested marketId. The handler maps this to MAKER_SPEC's
// NO_SOURCE error.
var ErrNoSourceSupportsMarket = errors.New("no source supports market")

// Metrics is the observability hook. The handler wires the real
// Prometheus-backed implementation; tests pass NoopMetrics.
type Metrics interface {
	ObserveFanout(market, source, outcome string, latency time.Duration)
	ObserveDuration(market string, latency time.Duration)
	IncDropped(market, source string)
}

// NoopMetrics is a zero-cost Metrics for tests and the boot path.
type NoopMetrics struct{}

func (NoopMetrics) ObserveFanout(string, string, string, time.Duration) {}
func (NoopMetrics) ObserveDuration(string, time.Duration)               {}
func (NoopMetrics) IncDropped(string, string)                           {}

// Fan executes a parallel quote request against every source that supports
// the requested marketId. Returns ErrNoSourceSupportsMarket if filtering
// leaves zero candidates.
func Fan(parent context.Context, sources []source.Source, req source.QuoteRequest, m Metrics) (*Outcome, error) {
	if m == nil {
		m = NoopMetrics{}
	}
	candidates := filterByMarket(sources, req.MarketID)
	if len(candidates) == 0 {
		return nil, ErrNoSourceSupportsMarket
	}

	ctx, cancel := context.WithTimeout(parent, Deadline)
	defer cancel()
	start := time.Now()

	out := make(chan srcResult, len(candidates))
	for _, src := range candidates {
		src := src
		go func() {
			t0 := time.Now()
			env, err := src.RequestQuote(ctx, req)
			out <- srcResult{name: src.Name(), env: env, err: err, latency: time.Since(t0)}
		}()
	}

	var (
		drained  = make(map[string]struct{}, len(candidates))
		results  = make([]srcResult, 0, len(candidates))
		failures []PerSourceError
		late     []string
	)
	for i := 0; i < len(candidates); i++ {
		select {
		case r := <-out:
			drained[r.name] = struct{}{}
			results = append(results, r)
			if r.err != nil {
				code := classifyError(r.err)
				failures = append(failures, PerSourceError{Source: r.name, Code: code, Err: r.err})
				m.ObserveFanout(req.MarketID, r.name, code, r.latency)
			} else {
				m.ObserveFanout(req.MarketID, r.name, "OK", r.latency)
			}
		case <-ctx.Done():
			for _, src := range candidates {
				if _, ok := drained[src.Name()]; !ok {
					late = append(late, src.Name())
					m.IncDropped(req.MarketID, src.Name())
				}
			}
			goto pick
		}
	}

pick:
	m.ObserveDuration(req.MarketID, time.Since(start))
	winner := pickBest(req.Side, results)

	outcome := &Outcome{
		Failures:  failures,
		Late:      late,
		StartedAt: start,
	}
	if winner != nil {
		outcome.Winner = &Result{Source: winner.name, Envelope: *winner.env}
	}
	return outcome, nil
}

// srcResult is the per-source outcome from one fan-out goroutine.
type srcResult struct {
	name    string
	env     *source.RfqSignedEnvelope
	err     error
	latency time.Duration
}

// pickBest returns the result with the best price for the taker. Tie-break
// by source name (alphabetical) for deterministic outcomes.
func pickBest(side source.Side, results []srcResult) *srcResult {
	var best *srcResult
	for i := range results {
		r := &results[i]
		if r.err != nil || r.env == nil {
			continue
		}
		if best == nil {
			best = r
			continue
		}
		switch {
		case betterPrice(side, r.env, best.env):
			best = r
		case samePrice(side, r.env, best.env) && r.name < best.name:
			best = r
		}
	}
	return best
}

func betterPrice(side source.Side, a, b *source.RfqSignedEnvelope) bool {
	switch side {
	case source.SideSell:
		return a.Quote.BuyAmount.Cmp(b.Quote.BuyAmount) > 0
	case source.SideBuy:
		return a.Quote.SellAmount.Cmp(b.Quote.SellAmount) < 0
	}
	return false
}

func samePrice(side source.Side, a, b *source.RfqSignedEnvelope) bool {
	switch side {
	case source.SideSell:
		return a.Quote.BuyAmount.Cmp(b.Quote.BuyAmount) == 0
	case source.SideBuy:
		return a.Quote.SellAmount.Cmp(b.Quote.SellAmount) == 0
	}
	return false
}

func filterByMarket(sources []source.Source, marketID string) []source.Source {
	out := make([]source.Source, 0, len(sources))
	for _, s := range sources {
		for _, m := range s.SupportedMarkets() {
			if m == marketID {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

// classifyError returns the short error code surfaced in metrics + the
// per-source NO_QUOTE details map.
func classifyError(err error) string {
	switch {
	case errors.Is(err, source.ErrInsufficientLiquidity):
		return "INSUFFICIENT_LIQUIDITY"
	case errors.Is(err, source.ErrUnsupportedMarket):
		return "UNSUPPORTED_MARKET"
	case errors.Is(err, source.ErrUnauthorized):
		return "UNAUTHORIZED"
	case errors.Is(err, source.ErrRateLimited):
		return "RATE_LIMITED"
	case errors.Is(err, source.ErrTimeout):
		return "TIMEOUT"
	default:
		return "INTERNAL"
	}
}
