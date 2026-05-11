package server

import (
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/clove-labs/agg/backend/internal/fanout"
	"github.com/clove-labs/agg/backend/internal/quotecache"
	"github.com/clove-labs/agg/backend/internal/source"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/labstack/echo/v4"
)

// quoteRequestBody is the JSON shape POST /quote accepts.
type quoteRequestBody struct {
	MarketID    string `json:"marketId"`
	Side        string `json:"side"`
	Quantity    string `json:"quantity"`
	TakerWallet string `json:"takerWallet"`
	Recipient   string `json:"recipient"`
}

// quoteResponse is the JSON shape returned on 200. The `envelope` is the
// pass-through wire form of source.RfqSignedEnvelope — agg does not rewrite
// any field the source produced.
type quoteResponse struct {
	ID       string          `json:"id"`
	Source   string          `json:"source"`
	Envelope envelopeWireOut `json:"envelope"`
}

type envelopeWireOut struct {
	Quote        quoteFieldsOut `json:"quote"`
	Slices       []sliceFieldsOut `json:"slices"`
	Signature    string         `json:"signature"`
	EIP712Domain domainFieldsOut `json:"eip712Domain"`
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

type sliceFieldsOut struct {
	ReservationID    string `json:"reservationId"`
	OrderID          string `json:"orderId"`
	Maker            string `json:"maker"`
	ProceedsReceiver string `json:"proceedsReceiver"`
	InputAmount      string `json:"inputAmount"`
	OutputAmount     string `json:"outputAmount"`
}

type domainFieldsOut struct {
	Name              string `json:"name"`
	Version           string `json:"version"`
	ChainID           uint64 `json:"chainId"`
	VerifyingContract string `json:"verifyingContract"`
}

func (s *Server) handlePostQuote(c echo.Context) error {
	if s.cache == nil {
		return aggError(c, http.StatusServiceUnavailable, "TEMPORARILY_UNAVAILABLE", "quote engine not ready", nil)
	}
	var body quoteRequestBody
	if err := c.Bind(&body); err != nil {
		return aggError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
	}
	req, err := parseQuoteRequest(body)
	if err != nil {
		return aggError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error(), nil)
	}

	outcome, fanErr := fanout.Fan(c.Request().Context(), s.registry.Clients(), req, s.fanoutMetrics)
	if fanErr != nil {
		if fanErr == fanout.ErrNoSourceSupportsMarket {
			return aggError(c, http.StatusUnprocessableEntity, "NO_SOURCE", "no source supports this market", nil)
		}
		s.logger.Error("fanout failed", "error", fanErr)
		return aggError(c, http.StatusInternalServerError, "INTERNAL", "fanout failed", nil)
	}

	if outcome.Winner == nil {
		details := perSourceDetails(outcome)
		return aggError(c, http.StatusUnprocessableEntity, "NO_QUOTE", "no source returned a valid quote", details)
	}

	id, _ := s.cache.Put(outcome.Winner.Source, outcome.Winner.Envelope)
	return c.JSON(http.StatusOK, quoteResponse{
		ID:       id.String(),
		Source:   outcome.Winner.Source,
		Envelope: envelopeToWire(outcome.Winner.Envelope),
	})
}

// parseQuoteRequest validates the inbound JSON and converts to the source
// package's native types. Every string-decimal field is parsed at the
// boundary; the rest of the request/response path works in big.Int.
func parseQuoteRequest(body quoteRequestBody) (source.QuoteRequest, error) {
	side := source.Side(body.Side)
	if !side.Valid() {
		return source.QuoteRequest{}, fmt.Errorf("side must be buy or sell")
	}
	if !common.IsHexAddress(body.TakerWallet) {
		return source.QuoteRequest{}, fmt.Errorf("takerWallet not a hex address")
	}
	if !common.IsHexAddress(body.Recipient) {
		return source.QuoteRequest{}, fmt.Errorf("recipient not a hex address")
	}
	qty, ok := new(big.Int).SetString(body.Quantity, 10)
	if !ok || qty.Sign() <= 0 {
		return source.QuoteRequest{}, fmt.Errorf("quantity must be a positive integer")
	}
	return source.QuoteRequest{
		MarketID:    body.MarketID,
		Side:        side,
		Quantity:    qty,
		TakerWallet: common.HexToAddress(body.TakerWallet),
		Recipient:   common.HexToAddress(body.Recipient),
	}, nil
}

func envelopeToWire(env source.RfqSignedEnvelope) envelopeWireOut {
	return envelopeWireOut{
		Quote: quoteFieldsOut{
			QuoteID:    env.Quote.QuoteID.Hex(),
			Taker:      env.Quote.Taker.Hex(),
			Recipient:  env.Quote.Recipient.Hex(),
			SellToken:  env.Quote.SellToken.Hex(),
			BuyToken:   env.Quote.BuyToken.Hex(),
			SellAmount: env.Quote.SellAmount.String(),
			BuyAmount:  env.Quote.BuyAmount.String(),
			FeeAmount:  env.Quote.FeeAmount.String(),
			Expiry:     fmt.Sprintf("%d", env.Quote.Expiry),
		},
		Slices:    slicesToWire(env.Slices),
		Signature: hexutil.Encode(env.Signature),
		EIP712Domain: domainFieldsOut{
			Name:              env.Domain.Name,
			Version:           env.Domain.Version,
			ChainID:           env.Domain.ChainID,
			VerifyingContract: env.Domain.VerifyingContract.Hex(),
		},
	}
}

func slicesToWire(in []source.QuoteSlice) []sliceFieldsOut {
	out := make([]sliceFieldsOut, len(in))
	for i, s := range in {
		out[i] = sliceFieldsOut{
			ReservationID:    s.ReservationID.Hex(),
			OrderID:          s.OrderID.Hex(),
			Maker:            s.Maker.Hex(),
			ProceedsReceiver: s.ProceedsReceiver.Hex(),
			InputAmount:      s.InputAmount.String(),
			OutputAmount:     s.OutputAmount.String(),
		}
	}
	return out
}

// perSourceDetails packs every failure into the NO_QUOTE details map so the
// frontend can show "which source rejected and why".
func perSourceDetails(o *fanout.Outcome) map[string]string {
	details := make(map[string]string, len(o.Failures)+len(o.Late))
	for _, f := range o.Failures {
		details[f.Source] = f.Code
	}
	for _, name := range o.Late {
		details[name] = "TIMEOUT"
	}
	return details
}

// aggError is the agg-side error envelope.
func aggError(c echo.Context, status int, code, message string, details map[string]string) error {
	err := map[string]any{
		"code":    code,
		"message": message,
	}
	if details != nil {
		err["details"] = details
	}
	return c.JSON(status, map[string]any{
		"error":     err,
		"timestamp": time.Now().UnixMilli(),
	})
}

// MountQuoteEndpoints attaches POST /quote and GET /quote/:id. The status
// endpoints (#13) layer onto this with the same cache + registry handles.
func (s *Server) MountQuoteEndpoints(cache *quotecache.Cache, fanMetrics fanout.Metrics) {
	s.cache = cache
	s.fanoutMetrics = fanMetrics
	s.echo.POST("/quote", s.handlePostQuote)
}
