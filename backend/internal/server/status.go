package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/clove-labs/agg/backend/internal/quotecache"
	"github.com/clove-labs/agg/backend/internal/source"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// statusResponse mirrors the issue spec wire shape. Marshalled inline so the
// status enum stays a plain string and the envelope is passed through.
type statusResponse struct {
	ID       string            `json:"id"`
	Source   string            `json:"source"`
	Envelope envelopeWireOut   `json:"envelope"`
	Status   quotecache.Status `json:"status"`
	TxHash   *string           `json:"txHash"`
}

// submittedRequest is the POST /quote/:id/submitted body.
type submittedRequest struct {
	TxHash string `json:"txHash"`
}

// statusRefreshTimeout is the per-call budget for the source.GetQuote
// refresh — tight so a slow source doesn't tip the frontend's poll loop.
const statusRefreshTimeout = 1 * time.Second

func (s *Server) handleGetStatus(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return aggError(c, http.StatusBadRequest, "BAD_REQUEST", "id is not a uuid", nil)
	}
	entry, ok := s.cache.Get(id)
	if !ok {
		s.observeStatusPoll("unknown")
		return aggError(c, http.StatusNotFound, "UNKNOWN_QUOTE", "no such cached quote", nil)
	}

	// Refresh source-side status only when we know the user has broadcast.
	// Avoids hammering the source for entries the user hasn't acted on yet.
	if entry.Status == quotecache.StatusSubmitted {
		src, hasClient := s.registry.Client(entry.Source)
		if hasClient {
			ctx, cancel := context.WithTimeout(c.Request().Context(), statusRefreshTimeout)
			defer cancel()
			t0 := time.Now()
			status, err := src.GetQuote(ctx, entry.Envelope.Quote.QuoteID.Hex())
			s.observeStatusFetch(entry.Source, err, time.Since(t0))
			if err == nil && status != nil && status.Status == "consumed" {
				var tx *string
				if status.TxHash != nil {
					h := status.TxHash.Hex()
					tx = &h
				}
				if s.cache.SetStatus(id, quotecache.StatusConsumed, tx) {
					entry, _ = s.cache.Get(id)
				}
			}
		}
	}

	s.observeStatusPoll(string(entry.Status))
	return c.JSON(http.StatusOK, statusResponse{
		ID:       entry.ID.String(),
		Source:   entry.Source,
		Envelope: envelopeToWire(entry.Envelope),
		Status:   entry.Status,
		TxHash:   entry.TxHash,
	})
}

func (s *Server) handlePostSubmitted(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return aggError(c, http.StatusBadRequest, "BAD_REQUEST", "id is not a uuid", nil)
	}
	var body submittedRequest
	if err := c.Bind(&body); err != nil {
		return aggError(c, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
	}
	if !looksLikeTxHash(body.TxHash) {
		return aggError(c, http.StatusBadRequest, "BAD_REQUEST", "txHash must be a 0x-prefixed 32-byte hex", nil)
	}
	if !s.cache.MarkSubmitted(id, body.TxHash) {
		return aggError(c, http.StatusNotFound, "UNKNOWN_QUOTE", "no such cached quote (or expired)", nil)
	}
	return c.NoContent(http.StatusAccepted)
}

// looksLikeTxHash is a cheap shape check — the source-side verifier on a real
// chain enforces uniqueness; agg just guards against client-side typos that
// would otherwise pollute the cache.
func looksLikeTxHash(s string) bool {
	if len(s) != 66 {
		return false
	}
	if s[0] != '0' || (s[1] != 'x' && s[1] != 'X') {
		return false
	}
	for _, c := range s[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func (s *Server) observeStatusPoll(outcome string) {
	if s.statusMetrics == nil {
		return
	}
	s.statusMetrics.IncPoll(outcome)
}

func (s *Server) observeStatusFetch(srcName string, err error, latency time.Duration) {
	if s.statusMetrics == nil {
		return
	}
	outcome := "OK"
	switch {
	case err == nil:
		// keep "OK"
	case errors.Is(err, source.ErrTimeout):
		outcome = "TIMEOUT"
	case errors.Is(err, source.ErrUnauthorized):
		outcome = "UNAUTHORIZED"
	case errors.Is(err, source.ErrInternal):
		outcome = "INTERNAL"
	default:
		outcome = fmt.Sprintf("ERR_%T", err)
	}
	s.statusMetrics.ObserveFetch(srcName, outcome, latency)
}

// MountStatusEndpoints attaches GET /quote/:id and POST /quote/:id/submitted.
// Must be called after MountQuoteEndpoints (#11) — they share the cache.
func (s *Server) MountStatusEndpoints(metrics StatusMetrics) {
	s.statusMetrics = metrics
	s.echo.GET("/quote/:id", s.handleGetStatus)
	s.echo.POST("/quote/:id/submitted", s.handlePostSubmitted)
}

// StatusMetrics is the observability hook for #13.
type StatusMetrics interface {
	IncPoll(outcome string)
	ObserveFetch(srcName, outcome string, latency time.Duration)
}

// NoopStatusMetrics is a zero-cost default.
type NoopStatusMetrics struct{}

func (NoopStatusMetrics) IncPoll(string)                                 {}
func (NoopStatusMetrics) ObserveFetch(string, string, time.Duration)     {}
