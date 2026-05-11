package sourcehttp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/clove-labs/agg/backend/internal/config"
	"github.com/clove-labs/agg/backend/internal/source"
	"github.com/ethereum/go-ethereum/common"
)

const (
	testKey    = "key-id"
	testSecret = "shhh"
)

func newClient(t *testing.T, baseURL string) *Client {
	t.Helper()
	c, err := NewClient(config.SourceConfig{
		Name:      "test",
		BaseURL:   baseURL,
		MarketIDs: []string{"MOCK-USDC"},
		APIKey:    testKey,
		APISecret: testSecret,
	}, NoopMetrics{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// expectAuthHeaders re-derives the expected signature on the server side and
// asserts the client got it right. Returns true if auth passed.
func expectAuthHeaders(t *testing.T, r *http.Request, body []byte) bool {
	t.Helper()
	apiKey := r.Header.Get("X-API-Key")
	ts := r.Header.Get("X-Timestamp")
	sig := r.Header.Get("X-Signature")
	if apiKey != testKey {
		t.Errorf("X-API-Key: got %q want %q", apiKey, testKey)
		return false
	}
	if _, err := strconv.ParseInt(ts, 10, 64); err != nil {
		t.Errorf("X-Timestamp not an int: %q", ts)
		return false
	}
	key := sha256.Sum256([]byte(testSecret))
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(ts + r.Method + r.URL.Path + string(body)))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(sig)) {
		t.Errorf("X-Signature mismatch: got %q want %q", sig, expected)
		return false
	}
	return true
}

const happyEnvelopeJSON = `{
  "success": true,
  "timestamp": 1715000000000,
  "data": {
    "quote": {
      "quoteId": "0x1111111111111111111111111111111111111111111111111111111111111111",
      "taker": "0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa",
      "recipient": "0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa",
      "sellToken": "0xBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbb",
      "buyToken":  "0xCCccCCccCCccCCccCCccCCccCCccCCccCCccCCcc",
      "sellAmount": "1000000",
      "buyAmount":  "999000",
      "feeAmount":  "500",
      "expiry":     "1700000008"
    },
    "slices": [{
      "reservationId": "0x2222222222222222222222222222222222222222222222222222222222222222",
      "orderId":       "0x3333333333333333333333333333333333333333333333333333333333333333",
      "maker":          "0xDDddDDddDDddDDddDDddDDddDDddDDddDDddDDdd",
      "proceedsReceiver":"0xDDddDDddDDddDDddDDddDDddDDddDDddDDddDDdd",
      "inputAmount":   "999500",
      "outputAmount":  "999000"
    }],
    "signature": "0xabcd",
    "eip712Domain": {
      "name":              "RfqSettlement",
      "version":           "1",
      "chainId":           31337,
      "verifyingContract": "0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f"
    }
  }
}`

func TestRequestQuote_Happy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path != PathRequestQuote {
			t.Errorf("path: got %q want %q", r.URL.Path, PathRequestQuote)
		}
		if !strings.Contains(string(body), `"marketId":"MOCK-USDC"`) {
			t.Errorf("body missing marketId: %s", body)
		}
		if !expectAuthHeaders(t, r, body) {
			http.Error(w, "auth", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(happyEnvelopeJSON))
	}))
	defer srv.Close()

	c := newClient(t, srv.URL)
	env, err := c.RequestQuote(context.Background(), source.QuoteRequest{
		MarketID:    "MOCK-USDC",
		Side:        source.SideSell,
		Quantity:    big.NewInt(10_000),
		TakerWallet: common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"),
		Recipient:   common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"),
	})
	if err != nil {
		t.Fatalf("RequestQuote: %v", err)
	}
	if env.Quote.SellAmount.Cmp(big.NewInt(1_000_000)) != 0 {
		t.Errorf("sellAmount parse: %s", env.Quote.SellAmount)
	}
	if env.Domain.ChainID != 31337 {
		t.Errorf("chainId: got %d", env.Domain.ChainID)
	}
	if len(env.Slices) != 1 || env.Slices[0].InputAmount.Cmp(big.NewInt(999_500)) != 0 {
		t.Errorf("slices: %+v", env.Slices)
	}
}

type errCase struct {
	name       string
	httpStatus int
	body       string
	wantErr    error
}

func TestRequestQuote_ErrorPaths(t *testing.T) {
	cases := []errCase{
		{"insufficient liquidity", 422, `{"success":false,"error":{"code":"RFQ_INSUFFICIENT_LIQUIDITY","message":"thin book"},"timestamp":1}`, source.ErrInsufficientLiquidity},
		{"unsupported pair", 422, `{"success":false,"error":{"code":"unsupported_pair","message":"nope"}}`, source.ErrUnsupportedMarket},
		{"unauthorized", 401, `{"success":false,"error":{"code":"UNAUTHORIZED","message":""}}`, source.ErrUnauthorized},
		{"forbidden", 403, `{"success":false,"error":{"code":"FORBIDDEN","message":""}}`, source.ErrUnauthorized},
		{"rate limited", 429, `{"success":false,"error":{"code":"RATE_LIMITED","message":""}}`, source.ErrRateLimited},
		{"server error", 500, `{"success":false,"error":{"code":"INTERNAL","message":""}}`, source.ErrInternal},
		{"unavailable", 503, `{"success":false,"error":{"code":"TEMPORARILY_UNAVAILABLE","message":""}}`, source.ErrInternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.httpStatus)
				w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c := newClient(t, srv.URL)
			_, err := c.RequestQuote(context.Background(), source.QuoteRequest{
				MarketID: "MOCK-USDC", Side: source.SideSell,
				Quantity: big.NewInt(1),
			})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("got %v want %v", err, tc.wantErr)
			}
		})
	}
}

func TestRequestQuote_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second) // > requestTimeout
		w.WriteHeader(200)
	}))
	defer srv.Close()

	c := newClient(t, srv.URL)
	_, err := c.RequestQuote(context.Background(), source.QuoteRequest{
		MarketID: "MOCK-USDC", Side: source.SideSell, Quantity: big.NewInt(1),
	})
	if !errors.Is(err, source.ErrTimeout) {
		t.Errorf("got %v want ErrTimeout", err)
	}
}

func TestRequestQuote_MalformedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte(`{"success":true,"data":{"quote":{"sellAmount":"not-a-number"}}}`))
	}))
	defer srv.Close()
	c := newClient(t, srv.URL)
	_, err := c.RequestQuote(context.Background(), source.QuoteRequest{
		MarketID: "MOCK-USDC", Side: source.SideSell, Quantity: big.NewInt(1),
	})
	if err == nil {
		t.Fatal("expected parse error")
	}
}

const happyStatusJSON = `{
  "success": true,
  "data": {
    "quoteId": "0x1111111111111111111111111111111111111111111111111111111111111111",
    "marketId": "MOCK-USDC",
    "status": "pending",
    "txHash": null,
    "signedPayload": null
  }
}`

func TestGetQuote_Happy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, pathGetQuotePrefix) {
			t.Errorf("path: %s", r.URL.Path)
		}
		expectAuthHeaders(t, r, nil)
		w.WriteHeader(200)
		w.Write([]byte(happyStatusJSON))
	}))
	defer srv.Close()
	c := newClient(t, srv.URL)
	status, err := c.GetQuote(context.Background(), "0x1111111111111111111111111111111111111111111111111111111111111111")
	if err != nil {
		t.Fatalf("GetQuote: %v", err)
	}
	if status.Status != "pending" {
		t.Errorf("status: got %q want pending", status.Status)
	}
	if status.MarketID != "MOCK-USDC" {
		t.Errorf("marketId: got %q", status.MarketID)
	}
}

func TestGetQuote_404(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte(`{"success":false,"error":{"code":"NOT_FOUND"}}`))
	}))
	defer srv.Close()
	c := newClient(t, srv.URL)
	_, err := c.GetQuote(context.Background(), "0xdeadbeef")
	if !errors.Is(err, source.ErrInternal) {
		t.Errorf("got %v want ErrInternal", err)
	}
}
