package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

const (
	apiKey = "key-id-abc"
	secret = "topsecret"
)

func signHeaders(ts int64, method, path, body string) http.Header {
	keyHash := sha256.Sum256([]byte(secret))
	payload := strconv.FormatInt(ts, 10) + method + path + body
	mac := hmac.New(sha256.New, keyHash[:])
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))

	h := http.Header{}
	h.Set("X-API-Key", apiKey)
	h.Set("X-Timestamp", strconv.FormatInt(ts, 10))
	h.Set("X-Signature", sig)
	return h
}

func newVerifier(now time.Time) *Verifier {
	v := NewVerifier(apiKey, secret)
	v.SetClock(func() time.Time { return now })
	return v
}

func TestVerify_HappyPath(t *testing.T) {
	now := time.Now()
	v := newVerifier(now)
	h := signHeaders(now.UnixMilli(), "POST", "/v1/rfq/quotes/request", `{"x":1}`)
	if err := v.Verify("POST", "/v1/rfq/quotes/request", h, []byte(`{"x":1}`)); err != nil {
		t.Fatalf("happy path: %v", err)
	}
}

func TestVerify_MissingHeaders(t *testing.T) {
	v := newVerifier(time.Now())
	if err := v.Verify("GET", "/x", http.Header{}, nil); !errors.Is(err, ErrMissingHeaders) {
		t.Fatalf("got %v want ErrMissingHeaders", err)
	}
}

func TestVerify_StaleTimestamp(t *testing.T) {
	now := time.Now()
	v := newVerifier(now)
	stale := now.Add(-2 * MaxSkew).UnixMilli()
	h := signHeaders(stale, "GET", "/x", "")
	if err := v.Verify("GET", "/x", h, nil); !errors.Is(err, ErrStaleRequest) {
		t.Fatalf("got %v want ErrStaleRequest", err)
	}
}

func TestVerify_UnknownAPIKey(t *testing.T) {
	now := time.Now()
	v := newVerifier(now)
	h := signHeaders(now.UnixMilli(), "GET", "/x", "")
	h.Set("X-API-Key", "different-key")
	if err := v.Verify("GET", "/x", h, nil); !errors.Is(err, ErrUnknownAPIKey) {
		t.Fatalf("got %v want ErrUnknownAPIKey", err)
	}
}

func TestVerify_BadSignature_TamperedBody(t *testing.T) {
	now := time.Now()
	v := newVerifier(now)
	h := signHeaders(now.UnixMilli(), "POST", "/v1/rfq/quotes/request", `{"x":1}`)
	// Body tampered without re-signing → must fail.
	if err := v.Verify("POST", "/v1/rfq/quotes/request", h, []byte(`{"x":2}`)); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("got %v want ErrBadSignature", err)
	}
}

func TestVerify_BadSignature_TamperedPath(t *testing.T) {
	now := time.Now()
	v := newVerifier(now)
	h := signHeaders(now.UnixMilli(), "POST", "/v1/rfq/quotes/request", "")
	// Path swapped → must fail.
	if err := v.Verify("POST", "/v1/rfq/quotes/other", h, nil); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("got %v want ErrBadSignature", err)
	}
}
