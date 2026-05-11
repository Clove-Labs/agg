package quote

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"math/big"
	"sync/atomic"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// BuilderConfig captures the env-tunable knobs for the quote engine. Defaults
// live in DefaultBuilderConfig; the config package overlays env overrides on
// top of them.
type BuilderConfig struct {
	FeeBps         uint64 // default 5    (0.05 %)
	TTLSeconds     uint64 // default 8    (matches CLOB's quote-builder)
	MaxSlippageBps uint64 // default 1000 (10 %)
}

// DefaultBuilderConfig returns the BuilderConfig values the issue spec calls out.
func DefaultBuilderConfig() BuilderConfig {
	return BuilderConfig{FeeBps: 5, TTLSeconds: 8, MaxSlippageBps: 1000}
}

// Builder produces (Quote, []Slice) pairs from a synthetic curve. Safe for
// concurrent use — the nonce counter is atomic and curve reads are read-only.
type Builder struct {
	operator common.Address
	curves   *CurveSet
	cfg      BuilderConfig
	nonce    atomic.Uint64

	// now is injected so tests can pin timestamps. Production wires
	// time.Now.UnixNano.
	now func() int64
	// rng is the source for reservationId/orderId entropy. Production wires
	// crypto/rand; tests pass deterministic readers.
	rng func() ([32]byte, error)
	// existsCheck (optional) is the store's sanity hook from #8 — when set,
	// BuildQuote re-derives the quoteId if it collides with an already-issued
	// one. Collision is essentially impossible given the nonce + ts_nanos
	// seed, but a restart that re-zeros the in-memory nonce could in theory
	// hit a pre-existing entry.
	existsCheck func(common.Hash) bool
}

// NewBuilder constructs a builder. `operator` is the address whose private
// key signs the quote (#7) — used here for slice fields and quoteId.
func NewBuilder(operator common.Address, curves *CurveSet, cfg BuilderConfig) *Builder {
	return &Builder{
		operator: operator,
		curves:   curves,
		cfg:      cfg,
		now:      func() int64 { return time.Now().UnixNano() },
		rng: func() ([32]byte, error) {
			var b [32]byte
			_, err := rand.Read(b[:])
			return b, err
		},
	}
}

// Operator returns the address the builder bakes into slices + quoteId.
func (b *Builder) Operator() common.Address { return b.operator }

// SetExistsCheck wires the store's lookup so BuildQuote refuses to reuse a
// quoteId already in state. Pass nil to disable. Safe to call before serving
// traffic; not safe to swap concurrently.
func (b *Builder) SetExistsCheck(fn func(common.Hash) bool) { b.existsCheck = fn }

// BuildQuote computes a (Quote, []Slice) pair for `req`. Returns:
//   - ErrUnsupportedMarket if the marketId is not in the curves config,
//   - ErrInvalidRequest for bad side / non-positive quantity,
//   - ErrInsufficientLiquidity if the post-fill mid moves > MaxSlippageBps,
//   - any rng error (extremely unlikely; surfaces as a 500 upstream).
func (b *Builder) BuildQuote(req Request) (*Quote, []Slice, error) {
	if !req.Side.Valid() {
		return nil, nil, fmt.Errorf("%w: side must be buy or sell", ErrInvalidRequest)
	}
	if req.Quantity == nil || req.Quantity.Sign() <= 0 {
		return nil, nil, fmt.Errorf("%w: quantity must be positive", ErrInvalidRequest)
	}
	if (req.Taker == common.Address{}) {
		return nil, nil, fmt.Errorf("%w: taker is required", ErrInvalidRequest)
	}
	if (req.Recipient == common.Address{}) {
		return nil, nil, fmt.Errorf("%w: recipient is required", ErrInvalidRequest)
	}
	curve, ok := b.curves.Lookup(req.MarketID)
	if !ok {
		return nil, nil, fmt.Errorf("%w: %s", ErrUnsupportedMarket, req.MarketID)
	}

	sellAmount, buyAmount, sellToken, buyToken, err := priceFill(curve, req.Side, req.Quantity)
	if err != nil {
		return nil, nil, err
	}

	if err := b.checkSlippage(curve, req.Side, req.Quantity, sellAmount, buyAmount); err != nil {
		return nil, nil, err
	}

	feeAmount := new(big.Int).Mul(sellAmount, big.NewInt(int64(b.cfg.FeeBps)))
	feeAmount.Quo(feeAmount, big.NewInt(10_000))

	sliceInput := new(big.Int).Sub(sellAmount, feeAmount)
	// outputAmount mirrors buyAmount — synthetic single-slice fills have no
	// internal cross-maker rebate.
	sliceOutput := new(big.Int).Set(buyAmount)

	reservationID, err := b.rng()
	if err != nil {
		return nil, nil, fmt.Errorf("rng: %w", err)
	}
	orderID, err := b.rng()
	if err != nil {
		return nil, nil, fmt.Errorf("rng: %w", err)
	}

	nowNs := b.now()
	var quoteID common.Hash
	for attempts := 0; attempts < 5; attempts++ {
		nonce := b.nonce.Add(1)
		quoteID = deriveQuoteID(b.operator, nonce, nowNs)
		if b.existsCheck == nil || !b.existsCheck(quoteID) {
			break
		}
		// Collision on a restart-zeroed nonce. Loop with a fresh nonce; we
		// also re-read the clock so the second hash differs even if attempts
		// > 1 land in the same nanosecond.
		nowNs = b.now()
		quoteID = common.Hash{}
	}
	if (quoteID == common.Hash{}) {
		return nil, nil, fmt.Errorf("quoteId collision after 5 attempts")
	}
	expiry := uint64(nowNs/1e9) + b.cfg.TTLSeconds

	q := &Quote{
		QuoteID:    quoteID,
		Taker:      req.Taker,
		Recipient:  req.Recipient,
		SellToken:  sellToken,
		BuyToken:   buyToken,
		SellAmount: sellAmount,
		BuyAmount:  buyAmount,
		FeeAmount:  feeAmount,
		Expiry:     expiry,
	}
	slices := []Slice{{
		ReservationID:    reservationID,
		OrderID:          orderID,
		Maker:            b.operator,
		ProceedsReceiver: b.operator,
		InputAmount:      sliceInput,
		OutputAmount:     sliceOutput,
	}}
	return q, slices, nil
}

// priceFill applies constant-product math:
//
//	sell: quoteOut = quoteReserve * quantity / (baseReserve + quantity)
//	buy:  quoteIn  = quoteReserve * quantity / (baseReserve - quantity)
//
// and returns (sellAmount, buyAmount, sellToken, buyToken) sized for the
// taker-side direction.
func priceFill(c *Curve, side Side, qty *big.Int) (*big.Int, *big.Int, common.Address, common.Address, error) {
	switch side {
	case SideSell:
		denom := new(big.Int).Add(c.BaseReserve, qty)
		num := new(big.Int).Mul(c.QuoteReserve, qty)
		quoteOut := new(big.Int).Quo(num, denom)
		if quoteOut.Sign() <= 0 {
			return nil, nil, common.Address{}, common.Address{}, ErrInsufficientLiquidity
		}
		return new(big.Int).Set(qty), quoteOut, c.BaseToken, c.QuoteToken, nil

	case SideBuy:
		if qty.Cmp(c.BaseReserve) >= 0 {
			// quantity drains or exceeds the pool — infinite price.
			return nil, nil, common.Address{}, common.Address{}, ErrInsufficientLiquidity
		}
		denom := new(big.Int).Sub(c.BaseReserve, qty)
		num := new(big.Int).Mul(c.QuoteReserve, qty)
		// Ceiling division so the AMM invariant is never broken in the
		// taker's favour: an exact pay-in that's one wei short would let
		// the fill happen at the (impossible) zero-slippage price.
		quoteIn := new(big.Int).Add(num, new(big.Int).Sub(denom, big.NewInt(1)))
		quoteIn.Quo(quoteIn, denom)
		return quoteIn, new(big.Int).Set(qty), c.QuoteToken, c.BaseToken, nil
	}
	return nil, nil, common.Address{}, common.Address{}, ErrInvalidRequest
}

// checkSlippage rejects fills that move the pool's mid price by more than
// MaxSlippageBps. Working from the constant-product invariant new_b*new_q=k:
//
//	pre  mid = q / b
//	post mid = new_q / new_b
//	delta    = (new_q * b - q * new_b) / (q * new_b)
//
// Computed at bigint precision and compared against MaxSlippageBps as parts
// per ten thousand.
func (b *Builder) checkSlippage(c *Curve, side Side, qty, sellAmount, buyAmount *big.Int) error {
	if b.cfg.MaxSlippageBps == 0 {
		return nil // 0 disables the check; useful for stress fuzzing.
	}

	var newB, newQ *big.Int
	switch side {
	case SideSell:
		newB = new(big.Int).Add(c.BaseReserve, qty)
		newQ = new(big.Int).Sub(c.QuoteReserve, buyAmount)
	case SideBuy:
		newB = new(big.Int).Sub(c.BaseReserve, qty)
		newQ = new(big.Int).Add(c.QuoteReserve, sellAmount)
	default:
		return ErrInvalidRequest
	}
	if newB.Sign() <= 0 || newQ.Sign() <= 0 {
		return ErrInsufficientLiquidity
	}

	// |new_q*b - q*new_b| * 10000 / (q * new_b)
	lhs := new(big.Int).Mul(newQ, c.BaseReserve)
	rhs := new(big.Int).Mul(c.QuoteReserve, newB)
	diff := new(big.Int).Sub(lhs, rhs)
	if diff.Sign() < 0 {
		diff.Neg(diff)
	}
	denom := new(big.Int).Mul(c.QuoteReserve, newB)
	deltaBps := new(big.Int).Mul(diff, big.NewInt(10_000))
	deltaBps.Quo(deltaBps, denom)

	if deltaBps.Cmp(new(big.Int).SetUint64(b.cfg.MaxSlippageBps)) > 0 {
		return fmt.Errorf("%w: post-fill mid shifted %s bps (cap %d)", ErrInsufficientLiquidity, deltaBps, b.cfg.MaxSlippageBps)
	}
	return nil
}

// deriveQuoteID returns keccak256(operator || nonce || timestampNanos) —
// the issue's spec for a forever-unique quote id.
func deriveQuoteID(operator common.Address, nonce uint64, tsNanos int64) common.Hash {
	buf := make([]byte, 0, 20+8+8)
	buf = append(buf, operator.Bytes()...)
	var nb [8]byte
	binary.BigEndian.PutUint64(nb[:], nonce)
	buf = append(buf, nb[:]...)
	binary.BigEndian.PutUint64(nb[:], uint64(tsNanos))
	buf = append(buf, nb[:]...)
	return crypto.Keccak256Hash(buf)
}
