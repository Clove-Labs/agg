package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/clove-labs/agg/backend/internal/config"
	"github.com/clove-labs/agg/backend/internal/fanout"
	"github.com/clove-labs/agg/backend/internal/quotecache"
	"github.com/clove-labs/agg/backend/internal/registry"
	"github.com/clove-labs/agg/backend/internal/source"
	"github.com/ethereum/go-ethereum/common"
)

// stubSource is a configurable Source for the integration tests in #13.
type stubSource struct {
	name        string
	markets     []string
	getResponse *source.RfqQuoteStatus
	getErr      error
}

func (s *stubSource) Name() string               { return s.name }
func (s *stubSource) SupportedMarkets() []string { return s.markets }
func (s *stubSource) RequestQuote(context.Context, source.QuoteRequest) (*source.RfqSignedEnvelope, error) {
	return nil, errors.New("not used in status tests")
}
func (s *stubSource) GetQuote(context.Context, string) (*source.RfqQuoteStatus, error) {
	return s.getResponse, s.getErr
}

// seedCache puts a pre-built entry in the cache for the chosen source.
func seedCache(t *testing.T, c *quotecache.Cache, srcName string) (*quotecache.Entry, source.RfqSignedEnvelope) {
	t.Helper()
	env := source.RfqSignedEnvelope{
		Quote: source.RfqQuote{
			QuoteID:    common.HexToHash("0xfeedface"),
			Taker:      common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"),
			Recipient:  common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"),
			SellToken:  common.HexToAddress("0xBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbbBBbb"),
			BuyToken:   common.HexToAddress("0xCCccCCccCCccCCccCCccCCccCCccCCccCCccCCcc"),
			SellAmount: big.NewInt(1000),
			BuyAmount:  big.NewInt(2000),
			FeeAmount:  big.NewInt(5),
			Expiry:     uint64(time.Now().Add(time.Minute).Unix()),
		},
		Signature: []byte{0x01},
		Domain: source.EIP712Domain{
			Name: "RfqSettlement", Version: "1", ChainID: 31337,
			VerifyingContract: common.HexToAddress("0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f"),
		},
	}
	id, _ := c.Put(srcName, env)
	got, _ := c.Get(id)
	return got, env
}

func newStatusServer(t *testing.T, stub *stubSource) (*httptest.Server, *quotecache.Cache, *registry.Registry) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	reg := registry.New([]config.SourceConfig{{Name: stub.name, BaseURL: "ignored", MarketIDs: stub.markets, APIKey: "k", APISecret: "s"}})
	_ = reg.SetClient(stub.name, stub)
	cache := quotecache.New()

	srv := New(&config.Config{HTTPAddr: ":0"}, reg, logger)
	srv.MountQuoteEndpoints(cache, fanout.NoopMetrics{})
	srv.MountStatusEndpoints(NoopStatusMetrics{})
	return httptest.NewServer(srv.Echo()), cache, reg
}

// TestStatus_UnknownID_404 covers the not-cached branch.
func TestStatus_UnknownID_404(t *testing.T) {
	ts, _, _ := newStatusServer(t, &stubSource{name: "mock", markets: []string{"M"}})
	defer ts.Close()
	resp, _ := http.Get(ts.URL + "/quote/00000000-0000-0000-0000-000000000000")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status: got %d want 404", resp.StatusCode)
	}
}

// TestStatus_IssuedNoRefresh: status=issued → backend does NOT poll the
// source. The stub source has no recorded calls because we never hand it a
// chance to be hit.
func TestStatus_IssuedNoRefresh(t *testing.T) {
	stub := &stubSource{name: "mock", markets: []string{"M"}, getErr: errors.New("should not be called")}
	ts, cache, _ := newStatusServer(t, stub)
	defer ts.Close()

	entry, _ := seedCache(t, cache, "mock")

	resp, _ := http.Get(ts.URL + "/quote/" + entry.ID.String())
	defer resp.Body.Close()
	var body struct {
		Status string `json:"status"`
	}
	json.NewDecoder(resp.Body).Decode(&body)
	if body.Status != "issued" {
		t.Errorf("status: got %q want issued", body.Status)
	}
}

// TestStatus_SubmittedRefreshesAndPromotesToConsumed.
func TestStatus_SubmittedRefreshesAndPromotesToConsumed(t *testing.T) {
	tx := common.HexToHash("0xCAFE")
	stub := &stubSource{
		name: "mock", markets: []string{"M"},
		getResponse: &source.RfqQuoteStatus{
			Status: "consumed",
			TxHash: &tx,
		},
	}
	ts, cache, _ := newStatusServer(t, stub)
	defer ts.Close()

	entry, _ := seedCache(t, cache, "mock")

	// Frontend marks submitted.
	pBody, _ := json.Marshal(map[string]string{"txHash": "0x" + repeat("11", 32)})
	resp, _ := http.Post(ts.URL+"/quote/"+entry.ID.String()+"/submitted", "application/json", bytes.NewReader(pBody))
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("submitted: got %d want 202", resp.StatusCode)
	}

	// First GET sees the source's "consumed" status and adopts it.
	resp, _ = http.Get(ts.URL + "/quote/" + entry.ID.String())
	defer resp.Body.Close()
	var body struct {
		Status string  `json:"status"`
		TxHash *string `json:"txHash"`
	}
	json.NewDecoder(resp.Body).Decode(&body)
	if body.Status != "consumed" {
		t.Errorf("status: got %q want consumed", body.Status)
	}
	if body.TxHash == nil || *body.TxHash != tx.Hex() {
		t.Errorf("txHash: got %v want %s", body.TxHash, tx.Hex())
	}
}

// TestSubmitted_RejectsMalformedTxHash.
func TestSubmitted_RejectsMalformedTxHash(t *testing.T) {
	stub := &stubSource{name: "mock", markets: []string{"M"}}
	ts, cache, _ := newStatusServer(t, stub)
	defer ts.Close()
	entry, _ := seedCache(t, cache, "mock")

	pBody, _ := json.Marshal(map[string]string{"txHash": "not-a-hash"})
	resp, _ := http.Post(ts.URL+"/quote/"+entry.ID.String()+"/submitted", "application/json", bytes.NewReader(pBody))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("got %d want 400", resp.StatusCode)
	}
}

func repeat(s string, n int) string {
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}
