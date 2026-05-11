package fanout

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/clove-labs/agg/backend/internal/source"
	"github.com/ethereum/go-ethereum/common"
)

// fakeSource is an in-process Source implementing the interface with
// configurable latency, return value, and error. Used by every fan-out test.
type fakeSource struct {
	name     string
	markets  []string
	latency  time.Duration
	envelope *source.RfqSignedEnvelope
	err      error
}

func (f *fakeSource) Name() string               { return f.name }
func (f *fakeSource) SupportedMarkets() []string { return append([]string(nil), f.markets...) }

func (f *fakeSource) RequestQuote(ctx context.Context, _ source.QuoteRequest) (*source.RfqSignedEnvelope, error) {
	select {
	case <-time.After(f.latency):
		return f.envelope, f.err
	case <-ctx.Done():
		return nil, source.ErrTimeout
	}
}
func (f *fakeSource) GetQuote(context.Context, string) (*source.RfqQuoteStatus, error) {
	return nil, errors.New("not used in fanout tests")
}

// envWithBuyAmount builds a minimal envelope sized to the buy amount for
// ranking assertions on sell-side fan-outs.
func envWithBuyAmount(buy int64) *source.RfqSignedEnvelope {
	return &source.RfqSignedEnvelope{
		Quote: source.RfqQuote{
			QuoteID:    common.HexToHash("0x1"),
			SellAmount: big.NewInt(1000),
			BuyAmount:  big.NewInt(buy),
			FeeAmount:  big.NewInt(0),
			Expiry:     uint64(time.Now().Add(time.Hour).Unix()),
		},
	}
}

func envWithSellAmount(sell int64) *source.RfqSignedEnvelope {
	return &source.RfqSignedEnvelope{
		Quote: source.RfqQuote{
			QuoteID:    common.HexToHash("0x1"),
			SellAmount: big.NewInt(sell),
			BuyAmount:  big.NewInt(1000),
			FeeAmount:  big.NewInt(0),
			Expiry:     uint64(time.Now().Add(time.Hour).Unix()),
		},
	}
}

// TestFan_FastWinsSlowDropped — the canonical integration test from the
// #11 spec. Fast source returns a worse price (buyAmount=900); slow source
// would return a better price (buyAmount=1100) but its latency exceeds the
// fan-out deadline. Fast must win, slow must show up in Late + dropped
// metric.
func TestFan_FastWinsSlowDropped(t *testing.T) {
	fast := &fakeSource{
		name:     "fast",
		markets:  []string{"WETH-USDC"},
		latency:  10 * time.Millisecond,
		envelope: envWithBuyAmount(900),
	}
	slow := &fakeSource{
		name:     "slow",
		markets:  []string{"WETH-USDC"},
		latency:  Deadline + 500*time.Millisecond,
		envelope: envWithBuyAmount(1100),
	}

	outcome, err := Fan(context.Background(),
		[]source.Source{fast, slow},
		source.QuoteRequest{
			MarketID: "WETH-USDC", Side: source.SideSell,
			Quantity: big.NewInt(1),
		}, NoopMetrics{})
	if err != nil {
		t.Fatalf("Fan: %v", err)
	}
	if outcome.Winner == nil || outcome.Winner.Source != "fast" {
		t.Fatalf("winner: got %+v want fast", outcome.Winner)
	}
	if len(outcome.Late) != 1 || outcome.Late[0] != "slow" {
		t.Fatalf("late: got %v want [slow]", outcome.Late)
	}
}

// TestFan_NoMatchingSource: market not in any source.SupportedMarkets() →
// ErrNoSourceSupportsMarket.
func TestFan_NoMatchingSource(t *testing.T) {
	s := &fakeSource{name: "x", markets: []string{"FOO-BAR"}}
	_, err := Fan(context.Background(),
		[]source.Source{s},
		source.QuoteRequest{MarketID: "WETH-USDC", Side: source.SideSell, Quantity: big.NewInt(1)},
		NoopMetrics{})
	if !errors.Is(err, ErrNoSourceSupportsMarket) {
		t.Fatalf("got %v want ErrNoSourceSupportsMarket", err)
	}
}

// TestFan_AllFailures: outcome.Winner == nil, all failures captured.
func TestFan_AllFailures(t *testing.T) {
	a := &fakeSource{
		name: "a", markets: []string{"M"},
		err: source.ErrInsufficientLiquidity,
	}
	b := &fakeSource{
		name: "b", markets: []string{"M"},
		err: source.ErrUnauthorized,
	}
	outcome, err := Fan(context.Background(),
		[]source.Source{a, b},
		source.QuoteRequest{MarketID: "M", Side: source.SideSell, Quantity: big.NewInt(1)},
		NoopMetrics{})
	if err != nil {
		t.Fatalf("Fan: %v", err)
	}
	if outcome.Winner != nil {
		t.Fatalf("winner should be nil, got %+v", outcome.Winner)
	}
	if len(outcome.Failures) != 2 {
		t.Fatalf("failures: got %d want 2", len(outcome.Failures))
	}
	codes := map[string]string{}
	for _, f := range outcome.Failures {
		codes[f.Source] = f.Code
	}
	if codes["a"] != "INSUFFICIENT_LIQUIDITY" || codes["b"] != "UNAUTHORIZED" {
		t.Errorf("codes: %v", codes)
	}
}

// TestFan_TieBreakAlphabetical: when two sources return the same buyAmount,
// alphabetical name wins.
func TestFan_TieBreakAlphabetical(t *testing.T) {
	z := &fakeSource{name: "z", markets: []string{"M"}, envelope: envWithBuyAmount(1000)}
	a := &fakeSource{name: "a", markets: []string{"M"}, envelope: envWithBuyAmount(1000)}
	outcome, _ := Fan(context.Background(),
		[]source.Source{z, a},
		source.QuoteRequest{MarketID: "M", Side: source.SideSell, Quantity: big.NewInt(1)},
		NoopMetrics{})
	if outcome.Winner.Source != "a" {
		t.Errorf("tie-break: got %q want a", outcome.Winner.Source)
	}
}

// TestFan_BuySidePicksMinSellAmount.
func TestFan_BuySidePicksMinSellAmount(t *testing.T) {
	pricey := &fakeSource{name: "p", markets: []string{"M"}, envelope: envWithSellAmount(1100)}
	cheap := &fakeSource{name: "c", markets: []string{"M"}, envelope: envWithSellAmount(900)}
	outcome, _ := Fan(context.Background(),
		[]source.Source{pricey, cheap},
		source.QuoteRequest{MarketID: "M", Side: source.SideBuy, Quantity: big.NewInt(1)},
		NoopMetrics{})
	if outcome.Winner.Source != "c" {
		t.Errorf("buy-side winner: got %q want c", outcome.Winner.Source)
	}
}
