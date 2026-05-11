package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/clove-labs/agg/mock-maker/internal/config"
	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/clove-labs/agg/mock-maker/internal/state"
	"github.com/ethereum/go-ethereum/common"
)

func newTestServer(t *testing.T) (*httptest.Server, *state.Store) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	store, err := state.Open(filepath.Join(t.TempDir(), "state.json"), logger)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	srv := New(&config.Config{HTTPAddr: ":0"}, logger)
	srv.SetEIP712Domain(146, common.HexToAddress("0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f"))
	// No auth middleware in these GET tests — auth-protected variants live
	// in handlers_test.go.
	srv.MountAPI(store, nil, nil, nil)
	return httptest.NewServer(srv.Echo()), store
}

func mkStoredQuote(id byte) (quote.Quote, []quote.Slice) {
	qid := common.Hash{}
	qid[0] = id
	q := quote.Quote{
		QuoteID:    qid,
		Taker:      common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"),
		Recipient:  common.HexToAddress("0xAAaaAAAaaAAAaAAaAAaAAAaAaaaaaAaaAaAaAaAa"),
		SellToken:  common.HexToAddress("0x1111111111111111111111111111111111111111"),
		BuyToken:   common.HexToAddress("0x2222222222222222222222222222222222222222"),
		SellAmount: big.NewInt(1000),
		BuyAmount:  big.NewInt(2000),
		FeeAmount:  big.NewInt(5),
		Expiry:     uint64(time.Now().Unix() + 60),
	}
	sl := []quote.Slice{{
		ReservationID:    common.Hash{0x11},
		OrderID:          common.Hash{0x22},
		Maker:            common.HexToAddress("0x3333333333333333333333333333333333333333"),
		ProceedsReceiver: common.HexToAddress("0x3333333333333333333333333333333333333333"),
		InputAmount:      big.NewInt(995),
		OutputAmount:     big.NewInt(2000),
	}}
	return q, sl
}

func TestGetQuote_404OnUnknown(t *testing.T) {
	ts, _ := newTestServer(t)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/v1/rfq/quotes/0xdeadbeef")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status: got %d want 404", resp.StatusCode)
	}
	var body struct {
		Success bool `json:"success"`
		Error   struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&body)
	if body.Success || body.Error.Code != "NOT_FOUND" {
		t.Errorf("error envelope: %+v", body)
	}
}

func TestGetQuote_ReturnsPersistedShape(t *testing.T) {
	ts, store := newTestServer(t)
	defer ts.Close()

	q, sl := mkStoredQuote(1)
	stored, err := store.Save("MOCK-USDC", q, sl, []byte{0xAB, 0xCD})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	resp, err := http.Get(ts.URL + "/v1/rfq/quotes/" + stored.QuoteID.Hex())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: got %d want 200", resp.StatusCode)
	}

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			QuoteID  string `json:"quoteId"`
			MarketID string `json:"marketId"`
			Status   string `json:"status"`
			Expiry   string `json:"expiry"`
			SignedPayload struct {
				Signature string `json:"signature"`
				Domain    struct {
					ChainID           int    `json:"chainId"`
					VerifyingContract string `json:"verifyingContract"`
				} `json:"eip712Domain"`
			} `json:"signedPayload"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.Success {
		t.Fatal("success should be true")
	}
	if body.Data.MarketID != "MOCK-USDC" {
		t.Errorf("marketId: got %q", body.Data.MarketID)
	}
	if body.Data.Status != "pending" {
		t.Errorf("status: got %q want pending", body.Data.Status)
	}
	if body.Data.SignedPayload.Domain.ChainID != 146 {
		t.Errorf("domain.chainId: got %d want 146", body.Data.SignedPayload.Domain.ChainID)
	}
	if body.Data.SignedPayload.Signature != "0xabcd" {
		t.Errorf("signature: got %q want 0xabcd", body.Data.SignedPayload.Signature)
	}
}

func TestGetQuote_ReflectsConsumed(t *testing.T) {
	ts, store := newTestServer(t)
	defer ts.Close()

	q, sl := mkStoredQuote(1)
	stored, _ := store.Save("M", q, sl, nil)
	tx := common.Hash{0xCA, 0xFE}
	store.MarkConsumed(stored.QuoteID, tx, time.Now())

	resp, _ := http.Get(ts.URL + "/v1/rfq/quotes/" + stored.QuoteID.Hex())
	defer resp.Body.Close()
	var body struct {
		Data struct {
			Status string  `json:"status"`
			TxHash *string `json:"txHash"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&body)
	if body.Data.Status != "consumed" {
		t.Errorf("status: got %q want consumed", body.Data.Status)
	}
	if body.Data.TxHash == nil || *body.Data.TxHash != tx.Hex() {
		t.Errorf("txHash: got %v want %s", body.Data.TxHash, tx.Hex())
	}
}
