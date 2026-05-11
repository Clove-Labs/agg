package sourcehttp

import (
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/clove-labs/agg/backend/internal/source"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

// Wire shapes mirror MAKER_SPEC.md and the CLOVE RFQ market-maker guide
// (which is authoritative for production). Numbers come in as decimal strings.

type envelopeWire struct {
	Quote        quoteWire    `json:"quote"`
	Slices       []sliceWire  `json:"slices"`
	Signature    string       `json:"signature"`
	EIP712Domain domainWire   `json:"eip712Domain"`
}

type quoteWire struct {
	QuoteID    string `json:"quoteId"`
	Taker      string `json:"taker"`
	Recipient  string `json:"recipient"`
	SellToken  string `json:"sellToken"`
	BuyToken   string `json:"buyToken"`
	SellAmount string `json:"sellAmount"`
	BuyAmount  string `json:"buyAmount"`
	FeeAmount  string `json:"feeAmount"`
	Expiry     string `json:"expiry"`
}

type sliceWire struct {
	ReservationID    string `json:"reservationId"`
	OrderID          string `json:"orderId"`
	Maker            string `json:"maker"`
	ProceedsReceiver string `json:"proceedsReceiver"`
	InputAmount      string `json:"inputAmount"`
	OutputAmount     string `json:"outputAmount"`
}

type domainWire struct {
	Name              string `json:"name"`
	Version           string `json:"version"`
	ChainID           uint64 `json:"chainId"`
	VerifyingContract string `json:"verifyingContract"`
}

// requestQuoteSuccess is the {success, data, timestamp} wrapper for the POST.
type requestQuoteSuccess struct {
	Success bool          `json:"success"`
	Data    envelopeWire  `json:"data"`
	Error   *errorPayload `json:"error,omitempty"`
}

// getQuoteSuccess is the same wrapper around the status payload.
type getQuoteSuccess struct {
	Success bool             `json:"success"`
	Data    statusWire       `json:"data"`
	Error   *errorPayload    `json:"error,omitempty"`
}

type statusWire struct {
	QuoteID     string      `json:"quoteId"`
	MarketID    string      `json:"marketId"`
	Status      string      `json:"status"`
	TxHash      *string     `json:"txHash"`
	SignedPayload *envelopeWire `json:"signedPayload"`
}

type errorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// envelopeFromWire parses every uint256/uint64 from its decimal string and
// the bytes32/address fields from hex. Fail-fast: any malformed field yields
// an error.
func envelopeFromWire(w envelopeWire) (*source.RfqSignedEnvelope, error) {
	q, err := quoteFromWire(w.Quote)
	if err != nil {
		return nil, fmt.Errorf("quote: %w", err)
	}
	slices, err := slicesFromWire(w.Slices)
	if err != nil {
		return nil, fmt.Errorf("slices: %w", err)
	}
	sig, err := hexutil.Decode(w.Signature)
	if err != nil {
		return nil, fmt.Errorf("signature: %w", err)
	}
	dom := source.EIP712Domain{
		Name:              w.EIP712Domain.Name,
		Version:           w.EIP712Domain.Version,
		ChainID:           w.EIP712Domain.ChainID,
		VerifyingContract: common.HexToAddress(w.EIP712Domain.VerifyingContract),
	}
	return &source.RfqSignedEnvelope{
		Quote:     q,
		Slices:    slices,
		Signature: sig,
		Domain:    dom,
	}, nil
}

func quoteFromWire(w quoteWire) (source.RfqQuote, error) {
	sellAmt, ok := new(big.Int).SetString(w.SellAmount, 10)
	if !ok {
		return source.RfqQuote{}, fmt.Errorf("sellAmount: %q not an integer", w.SellAmount)
	}
	buyAmt, ok := new(big.Int).SetString(w.BuyAmount, 10)
	if !ok {
		return source.RfqQuote{}, fmt.Errorf("buyAmount: %q not an integer", w.BuyAmount)
	}
	feeAmt, ok := new(big.Int).SetString(w.FeeAmount, 10)
	if !ok {
		return source.RfqQuote{}, fmt.Errorf("feeAmount: %q not an integer", w.FeeAmount)
	}
	expiry, err := parseUint(w.Expiry)
	if err != nil {
		return source.RfqQuote{}, fmt.Errorf("expiry: %w", err)
	}
	return source.RfqQuote{
		QuoteID:    common.HexToHash(w.QuoteID),
		Taker:      common.HexToAddress(w.Taker),
		Recipient:  common.HexToAddress(w.Recipient),
		SellToken:  common.HexToAddress(w.SellToken),
		BuyToken:   common.HexToAddress(w.BuyToken),
		SellAmount: sellAmt,
		BuyAmount:  buyAmt,
		FeeAmount:  feeAmt,
		Expiry:     expiry,
	}, nil
}

func slicesFromWire(in []sliceWire) ([]source.QuoteSlice, error) {
	out := make([]source.QuoteSlice, len(in))
	for i, w := range in {
		inAmt, ok := new(big.Int).SetString(w.InputAmount, 10)
		if !ok {
			return nil, fmt.Errorf("slice[%d].inputAmount: %q not an integer", i, w.InputAmount)
		}
		outAmt, ok := new(big.Int).SetString(w.OutputAmount, 10)
		if !ok {
			return nil, fmt.Errorf("slice[%d].outputAmount: %q not an integer", i, w.OutputAmount)
		}
		out[i] = source.QuoteSlice{
			ReservationID:    common.HexToHash(w.ReservationID),
			OrderID:          common.HexToHash(w.OrderID),
			Maker:            common.HexToAddress(w.Maker),
			ProceedsReceiver: common.HexToAddress(w.ProceedsReceiver),
			InputAmount:      inAmt,
			OutputAmount:     outAmt,
		}
	}
	return out, nil
}

func statusFromWire(w statusWire) (*source.RfqQuoteStatus, error) {
	s := &source.RfqQuoteStatus{
		QuoteID:  common.HexToHash(w.QuoteID),
		MarketID: w.MarketID,
		Status:   w.Status,
	}
	if w.TxHash != nil && *w.TxHash != "" {
		h := common.HexToHash(*w.TxHash)
		s.TxHash = &h
	}
	if w.SignedPayload != nil {
		env, err := envelopeFromWire(*w.SignedPayload)
		if err != nil {
			return nil, err
		}
		s.Envelope = env
	}
	return s, nil
}

// requestBody encodes the agg-side QuoteRequest into the wire shape every
// source consumes (decimal string quantity, lower-camel addresses).
func requestBody(req source.QuoteRequest) ([]byte, error) {
	return json.Marshal(map[string]string{
		"marketId":    req.MarketID,
		"side":        string(req.Side),
		"quantity":    req.Quantity.String(),
		"takerWallet": req.TakerWallet.Hex(),
		"recipient":   req.Recipient.Hex(),
	})
}

func parseUint(s string) (uint64, error) {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok || v.Sign() < 0 || !v.IsUint64() {
		return 0, fmt.Errorf("not a uint64: %q", s)
	}
	return v.Uint64(), nil
}
