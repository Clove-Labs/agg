package server

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/clove-labs/agg/mock-maker/internal/auth"
	"github.com/clove-labs/agg/mock-maker/internal/config"
	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/clove-labs/agg/mock-maker/internal/state"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const (
	testAPIKey    = "key-id-abc"
	testAPISecret = "topsecret"
	testKeyHex    = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
)

func newAuthedServer(t *testing.T) (*httptest.Server, *state.Store, *quote.Signer) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	store, _ := state.Open(filepath.Join(t.TempDir(), "state.json"), logger)

	key, _ := crypto.HexToECDSA(testKeyHex)
	op := crypto.PubkeyToAddress(key.PublicKey)

	// Single-market curve sized so a 10k sell is well within slippage caps.
	curve := &quote.Curve{
		MarketID:      "MOCK-USDC",
		BaseToken:     common.HexToAddress("0x1111111111111111111111111111111111111111"),
		BaseDecimals:  18,
		QuoteToken:    common.HexToAddress("0x2222222222222222222222222222222222222222"),
		QuoteDecimals: 6,
		BaseReserve:   big.NewInt(1_000_000_000),
		QuoteReserve:  big.NewInt(2_000_000_000),
	}
	curves := quote.NewCurveSetForTest([]*quote.Curve{curve})
	builder := quote.NewBuilder(op, curves, quote.DefaultBuilderConfig())
	builder.SetExistsCheck(store.Exists)

	signer, err := quote.NewSigner(key, 31337, common.HexToAddress("0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f"))
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}

	verifier := auth.NewVerifier(testAPIKey, testAPISecret)
	verifier.SetClock(time.Now)

	srv := New(&config.Config{HTTPAddr: ":0"}, logger)
	srv.SetEIP712Domain(31337, common.HexToAddress("0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f"))
	srv.MountAPI(store, builder, signer, verifier.Middleware())
	return httptest.NewServer(srv.Echo()), store, signer
}

func signedRequest(t *testing.T, method, fullURL, path, body string) *http.Request {
	t.Helper()
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	keyHash := sha256.Sum256([]byte(testAPISecret))
	mac := hmac.New(sha256.New, keyHash[:])
	mac.Write([]byte(ts + method + path + body))
	sig := hex.EncodeToString(mac.Sum(nil))

	req, err := http.NewRequest(method, fullURL, bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", testAPIKey)
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Signature", sig)
	return req
}

func TestRequestQuote_HappyPath(t *testing.T) {
	ts, store, signer := newAuthedServer(t)
	defer ts.Close()

	body := `{"marketId":"MOCK-USDC","side":"sell","quantity":"10000","takerWallet":"0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa","recipient":"0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"}`
	req := signedRequest(t, "POST", ts.URL+"/v1/rfq/quotes/request", "/v1/rfq/quotes/request", body)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("status %d: %s", resp.StatusCode, raw)
	}

	var out struct {
		Success bool `json:"success"`
		Data    struct {
			Quote struct {
				QuoteID    string `json:"quoteId"`
				SellAmount string `json:"sellAmount"`
				BuyAmount  string `json:"buyAmount"`
			} `json:"quote"`
			Signature string `json:"signature"`
			Domain    struct {
				ChainID int `json:"chainId"`
			} `json:"eip712Domain"`
			Slices []struct {
				InputAmount string `json:"inputAmount"`
			} `json:"slices"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !out.Success {
		t.Fatal("success should be true")
	}
	if out.Data.Quote.SellAmount != "10000" {
		t.Errorf("sellAmount: got %q", out.Data.Quote.SellAmount)
	}
	if out.Data.Domain.ChainID != 31337 {
		t.Errorf("chainId: got %d", out.Data.Domain.ChainID)
	}
	if len(out.Data.Signature) != 132 { // "0x" + 130 hex
		t.Errorf("signature length: got %d want 132", len(out.Data.Signature))
	}

	// Persistence — the store now knows the quoteId.
	id := common.HexToHash(out.Data.Quote.QuoteID)
	if !store.Exists(id) {
		t.Errorf("store should have persisted quoteId %s", id)
	}

	// Recovered signer must equal the operator. Belt-and-suspenders on
	// the unit test in quote/signer_test.go.
	if stored, _ := store.Get(id); stored != nil {
		digest := signer.Digest(stored.Quote, stored.Slices)
		canonical := make([]byte, 65)
		copy(canonical, stored.Signature)
		canonical[64] -= 27
		pub, _ := crypto.SigToPub(digest.Bytes(), canonical)
		if got := crypto.PubkeyToAddress(*pub); got != signer.Address() {
			t.Errorf("end-to-end recovery: got %s want %s", got, signer.Address())
		}
	}
}

func TestRequestQuote_Auth401_NoHeaders(t *testing.T) {
	ts, _, _ := newAuthedServer(t)
	defer ts.Close()
	body := `{"marketId":"MOCK-USDC","side":"sell","quantity":"1","takerWallet":"0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa","recipient":"0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"}`
	resp, _ := http.Post(ts.URL+"/v1/rfq/quotes/request", "application/json", bytes.NewBufferString(body))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("got %d want 401", resp.StatusCode)
	}
}

func TestRequestQuote_UnsupportedMarket_422(t *testing.T) {
	ts, _, _ := newAuthedServer(t)
	defer ts.Close()
	body := `{"marketId":"NOPE-USDC","side":"sell","quantity":"1","takerWallet":"0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa","recipient":"0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"}`
	req := signedRequest(t, "POST", ts.URL+"/v1/rfq/quotes/request", "/v1/rfq/quotes/request", body)
	resp, _ := http.DefaultClient.Do(req)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("got %d want 422", resp.StatusCode)
	}
	var out struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	if out.Error.Code != "unsupported_pair" {
		t.Errorf("error code: got %q", out.Error.Code)
	}
}

func TestRequestQuote_BadBody_400(t *testing.T) {
	ts, _, _ := newAuthedServer(t)
	defer ts.Close()
	body := `{"side":"sideways"}`
	req := signedRequest(t, "POST", ts.URL+"/v1/rfq/quotes/request", "/v1/rfq/quotes/request", body)
	resp, _ := http.DefaultClient.Do(req)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("got %d want 400", resp.StatusCode)
	}
}
