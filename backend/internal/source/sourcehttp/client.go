package sourcehttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/clove-labs/agg/backend/internal/config"
	"github.com/clove-labs/agg/backend/internal/source"
)

const (
	// PathRequestQuote / PathGetQuote are appended to SourceConfig.BaseURL.
	// Production CLOB exposes these under /v1/rfq/quotes/...; the mock
	// matches.
	PathRequestQuote = "/v1/rfq/quotes/request"
	pathGetQuotePrefix = "/v1/rfq/quotes/"

	// Latency budgets per the #10 spec. Mirrored from the CLOB gateway's
	// own NATS RPC budget so late responses don't tip the agg over its
	// own /quote deadline.
	requestTimeout = 2 * time.Second
	getTimeout     = 1 * time.Second
)

// Client is the HTTP Source for one configured RFQ source. Constructed once
// at boot (per source); the *http.Client connection pool stays warm.
type Client struct {
	name             string
	baseURL          string
	supportedMarkets []string
	apiKey           string
	secretHash       []byte // sha256(plaintextSecret)
	hc               *http.Client
	metrics          Metrics
	now              func() time.Time
}

// Metrics is the per-source observability surface. The default registry-
// backed implementation lives in metrics.go; tests inject NoopMetrics.
type Metrics interface {
	ObserveRequest(operation, outcome string, latency time.Duration)
}

// NewClient builds an HTTP Source from a parsed SourceConfig. Returns an
// error if the secret hasn't been resolved yet (config.Load is responsible
// for env-var resolution).
func NewClient(cfg config.SourceConfig, metrics Metrics) (*Client, error) {
	if cfg.APIKey == "" || cfg.APISecret == "" {
		return nil, fmt.Errorf("source %q: api key/secret not resolved", cfg.Name)
	}
	if metrics == nil {
		metrics = NoopMetrics{}
	}
	return &Client{
		name:             cfg.Name,
		baseURL:          strings.TrimRight(cfg.BaseURL, "/"),
		supportedMarkets: append([]string(nil), cfg.MarketIDs...),
		apiKey:           cfg.APIKey,
		secretHash:       sha256Bytes(cfg.APISecret),
		hc: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        20,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
			// Per-request deadlines are tighter than this; the client-level
			// timeout is the safety net for connections that hang.
			Timeout: 5 * time.Second,
		},
		metrics: metrics,
		now:     time.Now,
	}, nil
}

func (c *Client) Name() string               { return c.name }
func (c *Client) SupportedMarkets() []string { return append([]string(nil), c.supportedMarkets...) }

// RequestQuote calls POST /v1/rfq/quotes/request. Returns a typed error on
// 4xx/5xx; never returns the raw transport error so callers don't leak
// implementation details into NO_QUOTE responses.
func (c *Client) RequestQuote(ctx context.Context, req source.QuoteRequest) (*source.RfqSignedEnvelope, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	body, err := requestBody(req)
	if err != nil {
		c.metrics.ObserveRequest("request", "BAD_INPUT", 0)
		return nil, fmt.Errorf("encode body: %w", err)
	}

	start := c.now()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+PathRequestQuote, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	signRequest(httpReq.Header, c.apiKey, c.secretHash, http.MethodPost, PathRequestQuote, body, c.now)

	resp, err := c.hc.Do(httpReq)
	if err != nil {
		c.metrics.ObserveRequest("request", classifyTransportErr(err), c.now().Sub(start))
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, source.ErrTimeout
		}
		return nil, fmt.Errorf("transport: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	latency := c.now().Sub(start)

	if resp.StatusCode != http.StatusOK {
		code, typed := mapStatusCode(resp.StatusCode, respBody)
		c.metrics.ObserveRequest("request", code, latency)
		return nil, typed
	}

	var success requestQuoteSuccess
	if err := json.Unmarshal(respBody, &success); err != nil {
		c.metrics.ObserveRequest("request", "BAD_RESPONSE", latency)
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if !success.Success {
		c.metrics.ObserveRequest("request", "BAD_RESPONSE", latency)
		return nil, fmt.Errorf("source reported success=false without error code")
	}
	envelope, err := envelopeFromWire(success.Data)
	if err != nil {
		c.metrics.ObserveRequest("request", "BAD_RESPONSE", latency)
		return nil, fmt.Errorf("parse envelope: %w", err)
	}
	c.metrics.ObserveRequest("request", "OK", latency)
	return envelope, nil
}

// GetQuote calls GET /v1/rfq/quotes/:quoteId. Returns ErrInsufficientLiquidity
// is never appropriate here — the typed errors that surface from a status
// lookup are Unauthorized, NotFound (→ ErrInternal at the agg level), and
// Internal.
func (c *Client) GetQuote(ctx context.Context, quoteID string) (*source.RfqQuoteStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, getTimeout)
	defer cancel()

	path := pathGetQuotePrefix + quoteID
	start := c.now()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	signRequest(httpReq.Header, c.apiKey, c.secretHash, http.MethodGet, path, nil, c.now)

	resp, err := c.hc.Do(httpReq)
	if err != nil {
		c.metrics.ObserveRequest("get", classifyTransportErr(err), c.now().Sub(start))
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, source.ErrTimeout
		}
		return nil, fmt.Errorf("transport: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	latency := c.now().Sub(start)

	if resp.StatusCode != http.StatusOK {
		code, typed := mapStatusCode(resp.StatusCode, respBody)
		c.metrics.ObserveRequest("get", code, latency)
		return nil, typed
	}

	var success getQuoteSuccess
	if err := json.Unmarshal(respBody, &success); err != nil {
		c.metrics.ObserveRequest("get", "BAD_RESPONSE", latency)
		return nil, fmt.Errorf("decode response: %w", err)
	}
	status, err := statusFromWire(success.Data)
	if err != nil {
		c.metrics.ObserveRequest("get", "BAD_RESPONSE", latency)
		return nil, fmt.Errorf("parse status: %w", err)
	}
	c.metrics.ObserveRequest("get", "OK", latency)
	return status, nil
}

// mapStatusCode translates a non-200 + body into one of source.Err* plus the
// MAKER_SPEC error code (used as the metrics outcome label).
func mapStatusCode(status int, body []byte) (code string, typed error) {
	var payload struct {
		Error *errorPayload `json:"error"`
	}
	_ = json.Unmarshal(body, &payload)
	if payload.Error != nil {
		code = payload.Error.Code
	}

	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return orFallback(code, "UNAUTHORIZED"), source.ErrUnauthorized
	case status == http.StatusTooManyRequests:
		return orFallback(code, "RATE_LIMITED"), source.ErrRateLimited
	case status == http.StatusUnprocessableEntity:
		switch code {
		case "RFQ_INSUFFICIENT_LIQUIDITY":
			return code, source.ErrInsufficientLiquidity
		case "unsupported_pair":
			return code, source.ErrUnsupportedMarket
		default:
			return orFallback(code, "UNPROCESSABLE"), source.ErrInternal
		}
	case status == http.StatusNotFound:
		// On GET, 404 is "quote not found" → bubble up as a status-side
		// internal so #11/#13 know to handle it.
		return orFallback(code, "NOT_FOUND"), source.ErrInternal
	case status >= 500:
		return orFallback(code, "INTERNAL"), source.ErrInternal
	default:
		return orFallback(code, fmt.Sprintf("HTTP_%d", status)), source.ErrInternal
	}
}

func orFallback(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// classifyTransportErr labels metrics for connection-layer failures.
func classifyTransportErr(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "TIMEOUT"
	}
	return "TRANSPORT"
}
