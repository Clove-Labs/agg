package server

import (
	"fmt"
	"net/http"

	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/clove-labs/agg/mock-maker/internal/state"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/labstack/echo/v4"
)

// MountQuotes attaches the status-lookup handler. #7 will add
// `POST /v1/quotes/request` from here. Must be called after SetEIP712Domain
// so the response carries a populated domain.
func (s *Server) MountQuotes(store *state.Store) {
	s.store = store
	s.echo.GET("/v1/rfq/quotes/:quoteId", s.handleGetQuote)
}

// handleGetQuote returns the persisted envelope + status per MAKER_SPEC.md
// § "GET /v1/quotes/:quoteId". Returns 404 NOT_FOUND if the id is unknown.
func (s *Server) handleGetQuote(c echo.Context) error {
	idStr := c.Param("quoteId")
	if len(idStr) == 0 {
		return apiError(c, http.StatusBadRequest, "BAD_REQUEST", "quoteId required")
	}
	id := common.HexToHash(idStr)
	stored, ok := s.store.Get(id)
	if !ok {
		return apiError(c, http.StatusNotFound, "NOT_FOUND", "quote not found")
	}
	return c.JSON(http.StatusOK, getQuoteResponse{
		Success: true,
		Data:    s.storedToResponse(stored),
	})
}

// getQuoteResponse mirrors MAKER_SPEC.md exactly — the redundant fields are
// preserved because spec consumers (and the CLOB) expect them.
type getQuoteResponse struct {
	Success bool         `json:"success"`
	Data    quoteWireOut `json:"data"`
}

type quoteWireOut struct {
	QuoteID       string          `json:"quoteId"`
	MarketID      string          `json:"marketId"`
	Status        state.Status    `json:"status"`
	TakerWallet   string          `json:"takerWallet"`
	Recipient     string          `json:"recipient"`
	SellToken     string          `json:"sellToken"`
	BuyToken      string          `json:"buyToken"`
	SellAmount    string          `json:"sellAmount"`
	BuyAmount     string          `json:"buyAmount"`
	FeeAmount     string          `json:"feeAmount"`
	Expiry        string          `json:"expiry"`
	SlicesHash    string          `json:"slicesHash"`
	SignedPayload signedPayloadOut `json:"signedPayload"`
	OperatorSig   string          `json:"operatorSig"`
	TxHash        *string         `json:"txHash"`
	CreatedAt     string          `json:"createdAt"`
	ConsumedAt    *string         `json:"consumedAt"`
	Slices        []sliceWireOut  `json:"slices"`
}

type signedPayloadOut struct {
	Quote     quoteFieldsOut `json:"quote"`
	Slices    []sliceWireOut `json:"slices"`
	Signature string         `json:"signature"`
	Domain    domainOut      `json:"eip712Domain"`
}

type quoteFieldsOut struct {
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

type sliceWireOut struct {
	ReservationID    string `json:"reservationId"`
	OrderID          string `json:"orderId"`
	Maker            string `json:"maker"`
	ProceedsReceiver string `json:"proceedsReceiver"`
	InputAmount      string `json:"inputAmount"`
	OutputAmount     string `json:"outputAmount"`
}

type domainOut struct {
	Name              string `json:"name"`
	Version           string `json:"version"`
	ChainID           uint64 `json:"chainId"`
	VerifyingContract string `json:"verifyingContract"`
}

func (s *Server) storedToResponse(q *state.StoredQuote) quoteWireOut {
	out := quoteWireOut{
		QuoteID:     q.QuoteID.Hex(),
		MarketID:    q.MarketID,
		Status:      q.Status,
		TakerWallet: q.Quote.Taker.Hex(),
		Recipient:   q.Quote.Recipient.Hex(),
		SellToken:   q.Quote.SellToken.Hex(),
		BuyToken:    q.Quote.BuyToken.Hex(),
		SellAmount:  bigStr(q.Quote.SellAmount),
		BuyAmount:   bigStr(q.Quote.BuyAmount),
		FeeAmount:   bigStr(q.Quote.FeeAmount),
		Expiry:      fmt.Sprintf("%d", q.Quote.Expiry),
		SlicesHash:  q.SlicesHash.Hex(),
		SignedPayload: signedPayloadOut{
			Quote:     quoteFieldsFromMemory(q.Quote),
			Slices:    slicesFromMemory(q.Slices),
			Signature: hexutil.Encode(q.Signature),
			Domain: domainOut{
				Name:              "RfqSettlement",
				Version:           "1",
				ChainID:           s.eip712Domain.chainID,
				VerifyingContract: s.eip712Domain.verifyingContract.Hex(),
			},
		},
		OperatorSig: hexutil.Encode(q.Signature),
		CreatedAt:   q.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
		Slices:      slicesFromMemory(q.Slices),
	}
	if q.TxHash != nil {
		h := q.TxHash.Hex()
		out.TxHash = &h
	}
	if q.ConsumedAt != nil {
		t := q.ConsumedAt.Format("2006-01-02T15:04:05.000Z")
		out.ConsumedAt = &t
	}
	return out
}

func quoteFieldsFromMemory(q quote.Quote) quoteFieldsOut {
	return quoteFieldsOut{
		QuoteID:    q.QuoteID.Hex(),
		Taker:      q.Taker.Hex(),
		Recipient:  q.Recipient.Hex(),
		SellToken:  q.SellToken.Hex(),
		BuyToken:   q.BuyToken.Hex(),
		SellAmount: bigStr(q.SellAmount),
		BuyAmount:  bigStr(q.BuyAmount),
		FeeAmount:  bigStr(q.FeeAmount),
		Expiry:     fmt.Sprintf("%d", q.Expiry),
	}
}

func slicesFromMemory(slices []quote.Slice) []sliceWireOut {
	out := make([]sliceWireOut, len(slices))
	for i, s := range slices {
		out[i] = sliceWireOut{
			ReservationID:    s.ReservationID.Hex(),
			OrderID:          s.OrderID.Hex(),
			Maker:            s.Maker.Hex(),
			ProceedsReceiver: s.ProceedsReceiver.Hex(),
			InputAmount:      bigStr(s.InputAmount),
			OutputAmount:     bigStr(s.OutputAmount),
		}
	}
	return out
}

func bigStr(b interface{ String() string }) string {
	if b == nil {
		return "0"
	}
	return b.String()
}

// SetEIP712Domain rebinds the domain emitted in GET /v1/quotes/:id responses.
// Called from the bootstrapper once the chain id + RfqSettlement address are
// known. Last write wins; not safe to swap after the server is serving
// traffic.
func (s *Server) SetEIP712Domain(chainID uint64, verifyingContract common.Address) {
	s.eip712Domain = domainSnap{chainID: chainID, verifyingContract: verifyingContract}
}

// apiError serializes the {success:false, error:{...}} envelope MAKER_SPEC
// callers expect.
func apiError(c echo.Context, status int, code, message string) error {
	return c.JSON(status, map[string]any{
		"success": false,
		"error":   map[string]string{"code": code, "message": message},
	})
}
