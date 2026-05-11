package state

import (
	"errors"
	"io"
	"log/slog"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/ethereum/go-ethereum/common"
)

func mkQuote(id byte) (quote.Quote, []quote.Slice) {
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

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.json")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s, err := Open(path, logger)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return s, path
}

// TestSave_PersistsAndRoundTrips covers the happy path: Save writes to disk,
// Open reads it back exactly.
func TestSave_PersistsAndRoundTrips(t *testing.T) {
	s, path := newStore(t)
	q, sl := mkQuote(1)
	sig := []byte{0x01, 0x02, 0x03}

	stored, err := s.Save("MOCK-USDC", q, sl, sig)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if stored.Status != StatusPending {
		t.Errorf("new save should be pending, got %q", stored.Status)
	}
	if stored.SlicesHash == (common.Hash{}) {
		t.Error("slicesHash should be precomputed")
	}

	// Reopen and verify.
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s2, err := Open(path, logger)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	got, ok := s2.Get(q.QuoteID)
	if !ok {
		t.Fatal("reopened store should know the persisted quoteId")
	}
	if got.Quote.SellAmount.Cmp(big.NewInt(1000)) != 0 {
		t.Errorf("round-trip sellAmount: got %s want 1000", got.Quote.SellAmount)
	}
	if got.SlicesHash != stored.SlicesHash {
		t.Errorf("slicesHash didn't round-trip: %s vs %s", got.SlicesHash, stored.SlicesHash)
	}
}

func TestSave_RejectsDuplicates(t *testing.T) {
	s, _ := newStore(t)
	q, sl := mkQuote(1)
	if _, err := s.Save("M", q, sl, nil); err != nil {
		t.Fatalf("first Save: %v", err)
	}
	if _, err := s.Save("M", q, sl, nil); !errors.Is(err, ErrDuplicateQuote) {
		t.Fatalf("duplicate Save: want ErrDuplicateQuote, got %v", err)
	}
}

func TestMarkConsumed_TransitionAndPersist(t *testing.T) {
	s, path := newStore(t)
	q, sl := mkQuote(1)
	s.Save("M", q, sl, nil)

	tx := common.Hash{0xCA, 0xFE}
	if err := s.MarkConsumed(q.QuoteID, tx, time.Now()); err != nil {
		t.Fatalf("MarkConsumed: %v", err)
	}

	// Reopen and ensure persisted.
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s2, _ := Open(path, logger)
	got, _ := s2.Get(q.QuoteID)
	if got.Status != StatusConsumed {
		t.Errorf("post-consume status: %q want consumed", got.Status)
	}
	if got.TxHash == nil || *got.TxHash != tx {
		t.Errorf("txHash not persisted: %v", got.TxHash)
	}

	// Idempotent re-consume with same tx is a noop.
	if err := s.MarkConsumed(q.QuoteID, tx, time.Now()); err != nil {
		t.Errorf("idempotent re-consume should noop, got %v", err)
	}
	// Different tx → error (preserves the first).
	if err := s.MarkConsumed(q.QuoteID, common.Hash{0xBE, 0xEF}, time.Now()); err == nil {
		t.Error("re-consume with different tx should error")
	}
}

func TestSweepExpired_FlipsOnlyDueQuotes(t *testing.T) {
	s, _ := newStore(t)
	now := time.Now()

	// Pending, expires later.
	qLive, sl1 := mkQuote(1)
	qLive.Expiry = uint64(now.Add(time.Hour).Unix())
	s.Save("M", qLive, sl1, nil)

	// Pending, already expired.
	qDead, sl2 := mkQuote(2)
	qDead.Expiry = uint64(now.Add(-time.Hour).Unix())
	s.Save("M", qDead, sl2, nil)

	// Consumed quote whose expiry is past — should NOT flip.
	qOld, sl3 := mkQuote(3)
	qOld.Expiry = uint64(now.Add(-time.Hour).Unix())
	s.Save("M", qOld, sl3, nil)
	s.MarkConsumed(qOld.QuoteID, common.Hash{0x11}, now)

	flipped := s.SweepExpired(now)
	if flipped != 1 {
		t.Errorf("flipped: got %d want 1", flipped)
	}
	if got, _ := s.Get(qLive.QuoteID); got.Status != StatusPending {
		t.Errorf("live quote got flipped: %q", got.Status)
	}
	if got, _ := s.Get(qDead.QuoteID); got.Status != StatusExpired {
		t.Errorf("dead quote not flipped: %q", got.Status)
	}
	if got, _ := s.Get(qOld.QuoteID); got.Status != StatusConsumed {
		t.Errorf("consumed quote was downgraded: %q", got.Status)
	}
}

func TestMissingFileBootsEmpty(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s, err := Open(filepath.Join(t.TempDir(), "does-not-exist.json"), logger)
	if err != nil {
		t.Fatalf("Open on missing file should not error: %v", err)
	}
	if got := s.Snapshot(); len(got) != 0 {
		t.Errorf("empty store should have 0 quotes, got %d", len(got))
	}
}

func TestExistsHook(t *testing.T) {
	s, _ := newStore(t)
	q, sl := mkQuote(1)
	if s.Exists(q.QuoteID) {
		t.Fatal("Exists should be false pre-save")
	}
	s.Save("M", q, sl, nil)
	if !s.Exists(q.QuoteID) {
		t.Fatal("Exists should be true post-save")
	}
}
