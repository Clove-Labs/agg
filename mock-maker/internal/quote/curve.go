package quote

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/common"
)

// Curve is a single synthetic constant-product pool keyed by marketId. The
// reserves are intentionally not updated by fills — the mock has infinite
// depth for testing. The shape is preserved so the builder can do realistic
// slippage math against a published mid price.
type Curve struct {
	MarketID      string         `json:"marketId"`
	BaseToken     common.Address `json:"baseToken"`
	BaseDecimals  uint8          `json:"baseDecimals"`
	QuoteToken    common.Address `json:"quoteToken"`
	QuoteDecimals uint8          `json:"quoteDecimals"`
	BaseReserve   *big.Int       `json:"-"`
	QuoteReserve  *big.Int       `json:"-"`
}

// curveWire mirrors the JSON schema in the #6 issue: reserves come in as
// decimal strings to dodge JSON number precision issues.
type curveWire struct {
	MarketID      string `json:"marketId"`
	BaseToken     string `json:"baseToken"`
	BaseDecimals  uint8  `json:"baseDecimals"`
	QuoteToken    string `json:"quoteToken"`
	QuoteDecimals uint8  `json:"quoteDecimals"`
	BaseReserve   string `json:"baseReserve"`
	QuoteReserve  string `json:"quoteReserve"`
}

// CurveSet is a marketId-indexed view over the loaded curves.
type CurveSet struct {
	byMarket map[string]*Curve
	ordered  []string // file order for deterministic enumeration
}

// LoadCurves reads and parses MOCK_MAKER_CURVES_FILE. Validation: addresses
// must be hex, reserves must be positive integers, marketIds must be unique
// and non-empty.
func LoadCurves(path string) (*CurveSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("curves: %w", err)
	}
	var wire []curveWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, fmt.Errorf("curves: %w", err)
	}

	cs := &CurveSet{byMarket: make(map[string]*Curve, len(wire))}
	for i, w := range wire {
		if w.MarketID == "" {
			return nil, fmt.Errorf("curves[%d]: marketId is required", i)
		}
		if _, dup := cs.byMarket[w.MarketID]; dup {
			return nil, fmt.Errorf("curves[%d]: duplicate marketId %q", i, w.MarketID)
		}
		if !common.IsHexAddress(w.BaseToken) {
			return nil, fmt.Errorf("curves[%s]: baseToken not a hex address", w.MarketID)
		}
		if !common.IsHexAddress(w.QuoteToken) {
			return nil, fmt.Errorf("curves[%s]: quoteToken not a hex address", w.MarketID)
		}
		baseRes, ok := new(big.Int).SetString(w.BaseReserve, 10)
		if !ok || baseRes.Sign() <= 0 {
			return nil, fmt.Errorf("curves[%s]: baseReserve must be a positive integer string", w.MarketID)
		}
		quoteRes, ok := new(big.Int).SetString(w.QuoteReserve, 10)
		if !ok || quoteRes.Sign() <= 0 {
			return nil, fmt.Errorf("curves[%s]: quoteReserve must be a positive integer string", w.MarketID)
		}
		cs.byMarket[w.MarketID] = &Curve{
			MarketID:      w.MarketID,
			BaseToken:     common.HexToAddress(w.BaseToken),
			BaseDecimals:  w.BaseDecimals,
			QuoteToken:    common.HexToAddress(w.QuoteToken),
			QuoteDecimals: w.QuoteDecimals,
			BaseReserve:   baseRes,
			QuoteReserve:  quoteRes,
		}
		cs.ordered = append(cs.ordered, w.MarketID)
	}
	return cs, nil
}

// Lookup returns the curve for marketId, or nil + false if absent.
func (cs *CurveSet) Lookup(marketID string) (*Curve, bool) {
	c, ok := cs.byMarket[marketID]
	return c, ok
}

// NewCurveSetForTest builds a CurveSet from preconstructed curves, skipping
// the file-parse path. Reserved for tests in adjacent packages; production
// callers should use LoadCurves.
func NewCurveSetForTest(curves []*Curve) *CurveSet {
	cs := &CurveSet{byMarket: make(map[string]*Curve, len(curves))}
	for _, c := range curves {
		cs.byMarket[c.MarketID] = c
		cs.ordered = append(cs.ordered, c.MarketID)
	}
	return cs
}

// MarketIDs returns every loaded marketId in file order.
func (cs *CurveSet) MarketIDs() []string {
	out := make([]string, len(cs.ordered))
	copy(out, cs.ordered)
	return out
}
