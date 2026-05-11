// Package source defines the integration seam every RFQ source plugs into.
//
// The HTTP client implementation lives in sourcehttp; future SDK-backed
// implementations (e.g. the CLOB Go SDK once it ships RFQ wrappers, tracked
// as #15) implement the same interface against the same types.
package source

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// Source is the contract a quote provider implements. The aggregator calls
// RequestQuote on every source that lists the requested marketId in parallel;
// GetQuote refreshes a previously-issued quote's status.
type Source interface {
	Name() string
	SupportedMarkets() []string
	RequestQuote(ctx context.Context, req QuoteRequest) (*RfqSignedEnvelope, error)
	GetQuote(ctx context.Context, quoteID string) (*RfqQuoteStatus, error)
}

// QuoteRequest is the agg-side input to a source's RequestQuote. Wire
// translation (decimal string ↔ *big.Int) happens at the source boundary so
// the rest of the backend works in native types.
type QuoteRequest struct {
	MarketID    string
	Side        Side
	Quantity    *big.Int
	TakerWallet common.Address
	Recipient   common.Address
}

// Side mirrors the production CLOB's request enum.
type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

// Valid returns true if s is buy or sell.
func (s Side) Valid() bool { return s == SideBuy || s == SideSell }

// RfqSignedEnvelope is the agg-side parsed form of a source's quote response.
// Decimal-string amounts in the wire are converted to *big.Int / uint64 here.
type RfqSignedEnvelope struct {
	Quote     RfqQuote
	Slices    []QuoteSlice
	Signature []byte
	Domain    EIP712Domain
}

// RfqQuote mirrors RfqSettlement.RfqQuote on-chain.
type RfqQuote struct {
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

// QuoteSlice mirrors RfqSettlement.QuoteSlice on-chain.
type QuoteSlice struct {
	ReservationID    common.Hash
	OrderID          common.Hash
	Maker            common.Address
	ProceedsReceiver common.Address
	InputAmount      *big.Int
	OutputAmount     *big.Int
}

// EIP712Domain matches the EIP-712 envelope the source signed against.
type EIP712Domain struct {
	Name              string
	Version           string
	ChainID           uint64
	VerifyingContract common.Address
}

// RfqQuoteStatus is the GET /v1/rfq/quotes/:id response in parsed form.
type RfqQuoteStatus struct {
	QuoteID  common.Hash
	MarketID string
	Status   string // "pending" | "consumed" | "expired"
	TxHash   *common.Hash
	Envelope *RfqSignedEnvelope // may be nil if the source omits it
}
