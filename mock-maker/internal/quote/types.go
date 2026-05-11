// Package quote owns the mock-maker's quote model. The types here mirror the
// EIP-712 schema in docs/MAKER_SPEC.md verbatim; the builder produces them
// from a synthetic curve, the signer (#7) hashes + signs them, and the store
// (#8) persists them by quoteId.
package quote

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// Quote is the maker-signed quote envelope. Field order and types match the
// on-chain RfqQuote struct from RfqSettlement.sol exactly.
type Quote struct {
	QuoteID    common.Hash
	Taker      common.Address
	Recipient  common.Address
	SellToken  common.Address
	BuyToken   common.Address
	SellAmount *big.Int
	BuyAmount  *big.Int
	FeeAmount  *big.Int
	Expiry     uint64
}

// Slice is one per-maker piece of a multi-maker fill. The mock emits exactly
// one slice per quote (synthetic depth, no real makers).
type Slice struct {
	ReservationID    common.Hash
	OrderID          common.Hash
	Maker            common.Address
	ProceedsReceiver common.Address
	InputAmount      *big.Int
	OutputAmount     *big.Int
}

// Side is the taker-perspective direction. Always interpreted against the
// market's base asset.
type Side string

const (
	SideBuy  Side = "buy"  // taker wants base out, gives quote in
	SideSell Side = "sell" // taker gives base in, gets quote out
)

// Valid returns true if s is one of SideBuy / SideSell.
func (s Side) Valid() bool { return s == SideBuy || s == SideSell }

// Request bundles the parameters the builder needs to produce a (Quote, Slice).
// Mirrors the wire-level RfqQuoteRequest from docs/MAKER_SPEC.md.
type Request struct {
	MarketID  string
	Side      Side
	Quantity  *big.Int // base-asset atomic units, always
	Taker     common.Address
	Recipient common.Address
}
