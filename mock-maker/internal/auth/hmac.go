// Package auth implements the CLOVE Exchange's API-key + HMAC scheme.
//
// Three request headers are required:
//
//	X-API-Key   — the public key id
//	X-Timestamp — milliseconds since the unix epoch
//	X-Signature — hex(hmac_sha256(secretHash, payload))
//
// where:
//
//	secretHash = sha256(plaintextSecret)
//	payload    = timestamp + METHOD + path + body
//
// The reference is the CLOVE RFQ market-maker guide. Production agg sources
// generate these headers; the mock verifies them so the integration matches
// the real CLOB end-to-end.
package auth

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
)

// MaxSkew is the per-side timestamp drift the verifier tolerates. Generous
// enough for clock skew on a developer's laptop, tight enough to short-window
// replay-attack value.
const MaxSkew = 60 * time.Second

// Error codes match the MAKER_SPEC.md error envelope so the HTTP layer can
// surface them without re-mapping.
var (
	ErrMissingHeaders = errors.New("missing auth headers")
	ErrBadTimestamp   = errors.New("bad timestamp")
	ErrStaleRequest   = errors.New("stale request")
	ErrBadSignature   = errors.New("bad signature")
	ErrUnknownAPIKey  = errors.New("unknown api key")
)

// Verifier carries the configured (apiKey, secretHash) pair plus the clock
// hook tests override.
type Verifier struct {
	apiKey     string
	secretHash []byte
	now        func() time.Time
}

// NewVerifier hashes the plaintext secret once at construction so the per-
// request HMAC path stays allocation-free.
func NewVerifier(apiKey, plaintextSecret string) *Verifier {
	h := sha256.Sum256([]byte(plaintextSecret))
	return &Verifier{
		apiKey:     apiKey,
		secretHash: h[:],
		now:        time.Now,
	}
}

// Middleware returns an Echo middleware that verifies every wrapped request.
// On failure it short-circuits with the MAKER_SPEC error envelope.
func (v *Verifier) Middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			body, err := readAndRestoreBody(c)
			if err != nil {
				return apiErr(c, http.StatusBadRequest, "BAD_REQUEST", "could not read body")
			}
			if err := v.verifyRequest(c.Request().Method, c.Request().URL.Path, c.Request().Header, body); err != nil {
				code, status := classify(err)
				return apiErr(c, status, code, err.Error())
			}
			return next(c)
		}
	}
}

// verifyRequest is the pure check — the middleware feeds it the request
// pieces. Exported via Verify so tests don't need an Echo context.
func (v *Verifier) verifyRequest(method, path string, h http.Header, body []byte) error {
	apiKey := h.Get("X-API-Key")
	tsHeader := h.Get("X-Timestamp")
	sigHex := h.Get("X-Signature")
	if apiKey == "" || tsHeader == "" || sigHex == "" {
		return ErrMissingHeaders
	}
	if apiKey != v.apiKey {
		return ErrUnknownAPIKey
	}

	tsMs, err := strconv.ParseInt(tsHeader, 10, 64)
	if err != nil {
		return ErrBadTimestamp
	}
	ts := time.UnixMilli(tsMs)
	skew := v.now().Sub(ts)
	if skew < 0 {
		skew = -skew
	}
	if skew > MaxSkew {
		return ErrStaleRequest
	}

	payload := tsHeader + method + path + string(body)
	mac := hmac.New(sha256.New, v.secretHash)
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(sigHex)) {
		return ErrBadSignature
	}
	return nil
}

// Verify exposes the same check for non-Echo callers (tests, the test-vectors
// CLI in #7).
func (v *Verifier) Verify(method, path string, h http.Header, body []byte) error {
	return v.verifyRequest(method, path, h, body)
}

// SetClock replaces the now-source. Tests use this to pin a frozen clock.
func (v *Verifier) SetClock(now func() time.Time) { v.now = now }

func readAndRestoreBody(c echo.Context) ([]byte, error) {
	req := c.Request()
	if req.Body == nil {
		return nil, nil
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	req.Body.Close()
	req.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}

func classify(err error) (code string, httpStatus int) {
	switch {
	case errors.Is(err, ErrMissingHeaders), errors.Is(err, ErrBadTimestamp):
		return "UNAUTHORIZED", http.StatusUnauthorized
	case errors.Is(err, ErrStaleRequest):
		return "UNAUTHORIZED", http.StatusUnauthorized
	case errors.Is(err, ErrUnknownAPIKey), errors.Is(err, ErrBadSignature):
		return "UNAUTHORIZED", http.StatusUnauthorized
	default:
		return "FORBIDDEN", http.StatusForbidden
	}
}

func apiErr(c echo.Context, status int, code, msg string) error {
	return c.JSON(status, map[string]any{
		"success":   false,
		"error":     map[string]string{"code": code, "message": msg},
		"timestamp": time.Now().UnixMilli(),
	})
}
