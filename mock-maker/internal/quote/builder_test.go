package quote

import (
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// fixedCurve returns a CurveSet with one market suitable for hand-computation:
//
//	mid price = 2_000_000 / 1_000_000 = 2 quote per base.
func fixedCurve(t *testing.T) *CurveSet {
	t.Helper()
	c := &Curve{
		MarketID:      "MOCK-USDC",
		BaseToken:     common.HexToAddress("0x1111111111111111111111111111111111111111"),
		BaseDecimals:  18,
		QuoteToken:    common.HexToAddress("0x2222222222222222222222222222222222222222"),
		QuoteDecimals: 6,
		BaseReserve:   big.NewInt(1_000_000),
		QuoteReserve:  big.NewInt(2_000_000),
	}
	return &CurveSet{
		byMarket: map[string]*Curve{c.MarketID: c},
		ordered:  []string{c.MarketID},
	}
}

func operatorAddr() common.Address {
	return common.HexToAddress("0xdEAdbEEf00000000000000000000000000000000")
}

func deterministicBuilder(t *testing.T, cfg BuilderConfig) *Builder {
	t.Helper()
	b := NewBuilder(operatorAddr(), fixedCurve(t), cfg)
	// Pin time + rng so quoteId/expiry/reservationId are reproducible
	// across test runs.
	b.now = func() int64 { return int64(1_700_000_000) * 1e9 } // 2023-11-14 22:13:20 UTC
	var counter byte
	b.rng = func() ([32]byte, error) {
		counter++
		var out [32]byte
		for i := range out {
			out[i] = counter
		}
		return out, nil
	}
	return b
}

// TestBuild_Sell hand-computes the expected output for a sell of 10000 base
// against the fixed curve. quoteOut = 2_000_000 * 10000 / 1_010_000 = 19801
// (floor). fee = 10000 * 5 / 10000 = 5. slice.input = 9995, slice.output = 19801.
func TestBuild_Sell(t *testing.T) {
	b := deterministicBuilder(t, DefaultBuilderConfig())
	taker := common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa")

	q, slices, err := b.BuildQuote(Request{
		MarketID:  "MOCK-USDC",
		Side:      SideSell,
		Quantity:  big.NewInt(10_000),
		Taker:     taker,
		Recipient: taker,
	})
	if err != nil {
		t.Fatalf("BuildQuote: %v", err)
	}

	curve, _ := fixedCurve(t).Lookup("MOCK-USDC")
	if q.SellToken != curve.BaseToken {
		t.Errorf("sellToken: got %s want %s", q.SellToken, curve.BaseToken)
	}
	if q.BuyToken != curve.QuoteToken {
		t.Errorf("buyToken: got %s want %s", q.BuyToken, curve.QuoteToken)
	}
	if q.SellAmount.Cmp(big.NewInt(10_000)) != 0 {
		t.Errorf("sellAmount: got %s want 10000", q.SellAmount)
	}
	if q.BuyAmount.Cmp(big.NewInt(19_801)) != 0 {
		t.Errorf("buyAmount: got %s want 19801", q.BuyAmount)
	}
	if q.FeeAmount.Cmp(big.NewInt(5)) != 0 {
		t.Errorf("feeAmount: got %s want 5", q.FeeAmount)
	}
	if q.Expiry != 1_700_000_000+8 {
		t.Errorf("expiry: got %d want %d", q.Expiry, 1_700_000_000+8)
	}
	if len(slices) != 1 {
		t.Fatalf("slices: got %d want 1", len(slices))
	}
	sl := slices[0]
	if sl.InputAmount.Cmp(big.NewInt(9_995)) != 0 {
		t.Errorf("slice.input: got %s want 9995", sl.InputAmount)
	}
	if sl.OutputAmount.Cmp(big.NewInt(19_801)) != 0 {
		t.Errorf("slice.output: got %s want 19801", sl.OutputAmount)
	}
	if sl.Maker != operatorAddr() || sl.ProceedsReceiver != operatorAddr() {
		t.Errorf("slice maker/proceedsReceiver should both be the operator: %+v", sl)
	}
}

// TestBuild_Buy: quantity=10000 base out → quoteIn = ceil(2_000_000 * 10000 / 990_000) = 20203.
// fee = 20203 * 5 / 10000 = 10. slice.input = 20193, slice.output = 10000.
func TestBuild_Buy(t *testing.T) {
	b := deterministicBuilder(t, DefaultBuilderConfig())
	taker := common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa")

	q, slices, err := b.BuildQuote(Request{
		MarketID:  "MOCK-USDC",
		Side:      SideBuy,
		Quantity:  big.NewInt(10_000),
		Taker:     taker,
		Recipient: taker,
	})
	if err != nil {
		t.Fatalf("BuildQuote: %v", err)
	}

	curve, _ := fixedCurve(t).Lookup("MOCK-USDC")
	if q.SellToken != curve.QuoteToken {
		t.Errorf("buy: sellToken should be quoteToken, got %s", q.SellToken)
	}
	if q.BuyToken != curve.BaseToken {
		t.Errorf("buy: buyToken should be baseToken, got %s", q.BuyToken)
	}
	if q.SellAmount.Cmp(big.NewInt(20_203)) != 0 {
		t.Errorf("sellAmount: got %s want 20203", q.SellAmount)
	}
	if q.BuyAmount.Cmp(big.NewInt(10_000)) != 0 {
		t.Errorf("buyAmount: got %s want 10000", q.BuyAmount)
	}
	if q.FeeAmount.Cmp(big.NewInt(10)) != 0 {
		t.Errorf("feeAmount: got %s want 10", q.FeeAmount)
	}
	if slices[0].InputAmount.Cmp(big.NewInt(20_193)) != 0 {
		t.Errorf("slice.input: got %s want 20193", slices[0].InputAmount)
	}
}

// TestBuild_UnsupportedMarket: missing curve → ErrUnsupportedMarket.
func TestBuild_UnsupportedMarket(t *testing.T) {
	b := deterministicBuilder(t, DefaultBuilderConfig())
	_, _, err := b.BuildQuote(Request{
		MarketID:  "NOPE",
		Side:      SideSell,
		Quantity:  big.NewInt(1),
		Taker:     operatorAddr(),
		Recipient: operatorAddr(),
	})
	if !errors.Is(err, ErrUnsupportedMarket) {
		t.Fatalf("expected ErrUnsupportedMarket, got %v", err)
	}
}

// TestBuild_BuyDrainsPool: buy quantity >= baseReserve → ErrInsufficientLiquidity.
func TestBuild_BuyDrainsPool(t *testing.T) {
	b := deterministicBuilder(t, DefaultBuilderConfig())
	_, _, err := b.BuildQuote(Request{
		MarketID:  "MOCK-USDC",
		Side:      SideBuy,
		Quantity:  big.NewInt(1_000_000), // == baseReserve
		Taker:     operatorAddr(),
		Recipient: operatorAddr(),
	})
	if !errors.Is(err, ErrInsufficientLiquidity) {
		t.Fatalf("expected ErrInsufficientLiquidity, got %v", err)
	}
}

// TestBuild_SlippageCap: a sell of 600k base shifts the post-fill mid by
// > 1000 bps (10%) on the fixed curve, so the default-config builder must
// reject it. Bumping MaxSlippageBps past the actual delta accepts it.
func TestBuild_SlippageCap(t *testing.T) {
	b := deterministicBuilder(t, DefaultBuilderConfig())
	_, _, err := b.BuildQuote(Request{
		MarketID:  "MOCK-USDC",
		Side:      SideSell,
		Quantity:  big.NewInt(600_000),
		Taker:     operatorAddr(),
		Recipient: operatorAddr(),
	})
	if !errors.Is(err, ErrInsufficientLiquidity) {
		t.Fatalf("expected ErrInsufficientLiquidity, got %v", err)
	}

	loose := deterministicBuilder(t, BuilderConfig{FeeBps: 5, TTLSeconds: 8, MaxSlippageBps: 10_000})
	if _, _, err := loose.BuildQuote(Request{
		MarketID:  "MOCK-USDC",
		Side:      SideSell,
		Quantity:  big.NewInt(600_000),
		Taker:     operatorAddr(),
		Recipient: operatorAddr(),
	}); err != nil {
		t.Fatalf("loose slippage cap should accept the fill: %v", err)
	}
}

// TestBuild_InvalidRequest covers the input-validation guards.
func TestBuild_InvalidRequest(t *testing.T) {
	b := deterministicBuilder(t, DefaultBuilderConfig())
	cases := []struct {
		name string
		req  Request
	}{
		{"empty side", Request{MarketID: "MOCK-USDC", Quantity: big.NewInt(1), Taker: operatorAddr(), Recipient: operatorAddr()}},
		{"zero quantity", Request{MarketID: "MOCK-USDC", Side: SideSell, Quantity: big.NewInt(0), Taker: operatorAddr(), Recipient: operatorAddr()}},
		{"negative quantity", Request{MarketID: "MOCK-USDC", Side: SideSell, Quantity: big.NewInt(-1), Taker: operatorAddr(), Recipient: operatorAddr()}},
		{"missing taker", Request{MarketID: "MOCK-USDC", Side: SideSell, Quantity: big.NewInt(1), Recipient: operatorAddr()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := b.BuildQuote(tc.req)
			if !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("expected ErrInvalidRequest, got %v", err)
			}
		})
	}
}

// TestBuild_QuoteIDUnique ensures consecutive BuildQuote calls never collide
// on quoteId (different nonce + timestamp_nanos both change).
func TestBuild_QuoteIDUnique(t *testing.T) {
	b := deterministicBuilder(t, DefaultBuilderConfig())
	// Mutate the clock per-call so timestamps differ too.
	var tick int64
	b.now = func() int64 { tick++; return tick * 1e9 }

	seen := make(map[common.Hash]struct{})
	for i := 0; i < 50; i++ {
		q, _, err := b.BuildQuote(Request{
			MarketID:  "MOCK-USDC",
			Side:      SideSell,
			Quantity:  big.NewInt(1),
			Taker:     operatorAddr(),
			Recipient: operatorAddr(),
		})
		if err != nil {
			t.Fatalf("BuildQuote: %v", err)
		}
		if _, dup := seen[q.QuoteID]; dup {
			t.Fatalf("duplicate quoteId after %d iterations: %s", i, q.QuoteID)
		}
		seen[q.QuoteID] = struct{}{}
	}
}

// TestLoadCurves_HappyAndErrors covers the file loader's validation surface.
func TestLoadCurves_HappyAndErrors(t *testing.T) {
	dir := t.TempDir()

	good := filepath.Join(dir, "good.json")
	os.WriteFile(good, []byte(`[
	  {"marketId":"A","baseToken":"0x1111111111111111111111111111111111111111","baseDecimals":18,"quoteToken":"0x2222222222222222222222222222222222222222","quoteDecimals":6,"baseReserve":"100","quoteReserve":"200"}
	]`), 0o644)
	cs, err := LoadCurves(good)
	if err != nil {
		t.Fatalf("good curves: %v", err)
	}
	if got := cs.MarketIDs(); len(got) != 1 || got[0] != "A" {
		t.Errorf("MarketIDs: got %v want [A]", got)
	}

	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte(`[
	  {"marketId":"X","baseToken":"not-an-address","quoteToken":"0x2","baseReserve":"1","quoteReserve":"1"}
	]`), 0o644)
	_, err = LoadCurves(bad)
	if err == nil || !strings.Contains(err.Error(), "baseToken") {
		t.Errorf("bad address should error, got %v", err)
	}

	dup := filepath.Join(dir, "dup.json")
	os.WriteFile(dup, []byte(`[
	  {"marketId":"A","baseToken":"0x1111111111111111111111111111111111111111","baseDecimals":18,"quoteToken":"0x2222222222222222222222222222222222222222","quoteDecimals":6,"baseReserve":"1","quoteReserve":"1"},
	  {"marketId":"A","baseToken":"0x1111111111111111111111111111111111111111","baseDecimals":18,"quoteToken":"0x2222222222222222222222222222222222222222","quoteDecimals":6,"baseReserve":"1","quoteReserve":"1"}
	]`), 0o644)
	_, err = LoadCurves(dup)
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("duplicate marketId should error, got %v", err)
	}
}
