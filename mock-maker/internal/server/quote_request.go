package server

import (
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/clove-labs/agg/mock-maker/internal/state"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/labstack/echo/v4"
)

// requestQuoteWire is the POST /v1/rfq/quotes/request body. All uint256-ish
// numbers come in as decimal strings — JSON can't natively encode bigints.
type requestQuoteWire struct {
	MarketID    string `json:"marketId"`
	Side        string `json:"side"`
	Quantity    string `json:"quantity"`
	TakerWallet string `json:"takerWallet"`
	Recipient   string `json:"recipient"`
}

// envelopeOut mirrors the production RfqEnvelope wire shape. Top-level
// {success, data, timestamp} wrapper matches the CLOB gateway.
type envelopeOut struct {
	Quote     quoteFieldsOut `json:"quote"`
	Slices    []sliceWireOut `json:"slices"`
	Signature string         `json:"signature"`
	Domain    domainOut      `json:"eip712Domain"`
}

func (s *Server) handleRequestQuote(c echo.Context) error {
	if s.builder == nil || s.signer == nil || s.store == nil {
		return apiError(c, http.StatusServiceUnavailable, "TEMPORARILY_UNAVAILABLE", "engine not ready")
	}

	var wire requestQuoteWire
	if err := c.Bind(&wire); err != nil {
		return apiError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid json body")
	}

	req, vErr := wireToRequest(wire)
	if vErr != nil {
		return apiError(c, http.StatusBadRequest, "BAD_REQUEST", vErr.Error())
	}

	q, slices, err := s.builder.BuildQuote(req)
	if err != nil {
		return s.mapBuildError(c, err)
	}

	sig, err := s.signer.Sign(*q, slices)
	if err != nil {
		s.logger.Error("sign failed", "error", err)
		return apiError(c, http.StatusInternalServerError, "INTERNAL", "sign failed")
	}

	if _, err := s.store.Save(req.MarketID, *q, slices, sig); err != nil {
		// ErrDuplicateQuote should be impossible with the builder's
		// Exists hook — surface anything that does land as a 500 so we
		// notice it in logs.
		s.logger.Error("store save failed", "error", err, "quoteId", q.QuoteID.Hex())
		return apiError(c, http.StatusInternalServerError, "INTERNAL", "store save failed")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"success":   true,
		"timestamp": time.Now().UnixMilli(),
		"data": envelopeOut{
			Quote:     quoteFieldsFromMemory(*q),
			Slices:    slicesFromMemory(slices),
			Signature: hexutil.Encode(sig),
			Domain: domainOut{
				Name:              "RfqSettlement",
				Version:           "1",
				ChainID:           s.eip712Domain.chainID,
				VerifyingContract: s.eip712Domain.verifyingContract.Hex(),
			},
		},
	})
}

// mapBuildError translates typed builder errors to the MAKER_SPEC error
// envelopes. Kept centralized so #10's backend sees the same codes the real
// CLOB returns.
func (s *Server) mapBuildError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, quote.ErrUnsupportedMarket):
		return apiError(c, http.StatusUnprocessableEntity, "unsupported_pair", err.Error())
	case errors.Is(err, quote.ErrInsufficientLiquidity):
		return apiError(c, http.StatusUnprocessableEntity, "RFQ_INSUFFICIENT_LIQUIDITY", err.Error())
	case errors.Is(err, quote.ErrInvalidRequest):
		return apiError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	default:
		s.logger.Error("build failed", "error", err)
		return apiError(c, http.StatusInternalServerError, "INTERNAL", "build failed")
	}
}

// wireToRequest validates and normalizes the JSON body into a quote.Request.
// Every address must be hex-formed; quantity must be a positive integer
// decimal string.
func wireToRequest(w requestQuoteWire) (quote.Request, error) {
	side := quote.Side(w.Side)
	if !side.Valid() {
		return quote.Request{}, fmt.Errorf("side must be buy or sell")
	}
	if !common.IsHexAddress(w.TakerWallet) {
		return quote.Request{}, fmt.Errorf("takerWallet not a hex address")
	}
	if !common.IsHexAddress(w.Recipient) {
		return quote.Request{}, fmt.Errorf("recipient not a hex address")
	}
	qty, ok := new(big.Int).SetString(w.Quantity, 10)
	if !ok {
		return quote.Request{}, fmt.Errorf("quantity not a decimal integer")
	}
	return quote.Request{
		MarketID:  w.MarketID,
		Side:      side,
		Quantity:  qty,
		Taker:     common.HexToAddress(w.TakerWallet),
		Recipient: common.HexToAddress(w.Recipient),
	}, nil
}

// MountAPI wires the auth-protected /v1/rfq route group. Replaces the bare
// MountQuotes from #8 once the request endpoint is in.
func (s *Server) MountAPI(
	store *state.Store,
	builder *quote.Builder,
	signer *quote.Signer,
	authMW echo.MiddlewareFunc,
) {
	s.store = store
	s.builder = builder
	s.signer = signer

	g := s.echo.Group("/v1/rfq")
	if authMW != nil {
		g.Use(authMW)
	}
	g.POST("/quotes/request", s.handleRequestQuote)
	g.GET("/quotes/:quoteId", s.handleGetQuote)
}
