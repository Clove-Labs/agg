// Package state persists per-quote state for replay protection, status
// lookup, and reservation expiry. v1 is an in-memory store with JSON file
// persistence — every mutation rewrites the whole file. Pulling in a real
// DB is a non-goal; the mock-maker is a test fixture.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

// Status mirrors the MAKER_SPEC.md "status" field.
type Status string

const (
	// StatusPending: signed, not yet on-chain. Matches the production CLOB
	// gateway's wire value (see the CLOVE RFQ market maker guide).
	StatusPending  Status = "pending"
	StatusConsumed Status = "consumed"
	StatusExpired  Status = "expired"
)

// StoredQuote is everything the GET /v1/quotes/:id endpoint needs plus
// internal bookkeeping. SlicesHash is precomputed at save time so reads are
// free.
type StoredQuote struct {
	QuoteID    common.Hash
	MarketID   string
	Status     Status
	Quote      quote.Quote
	Slices     []quote.Slice
	Signature  []byte // 65-byte EIP-712 operator sig (#7 fills this)
	SlicesHash common.Hash
	TxHash     *common.Hash
	CreatedAt  time.Time
	ConsumedAt *time.Time
	ExpiredAt  *time.Time
}

// ErrUnknownQuote is returned by Get / mutation methods for an unrecognized
// quoteId. The HTTP layer maps it to MAKER_SPEC's NOT_FOUND.
var ErrUnknownQuote = errors.New("unknown quoteId")

// ErrDuplicateQuote is returned by Save if the quoteId is already stored.
// Should never happen given the builder's collision retry, but the store
// enforces it defensively.
var ErrDuplicateQuote = errors.New("duplicate quoteId")

// Store is the singleton in-memory + on-disk quote store. Safe for concurrent
// use.
type Store struct {
	mu     sync.RWMutex
	quotes map[common.Hash]*StoredQuote
	path   string
	logger *slog.Logger
}

// Open loads the persisted store from `path`. A missing file is treated as
// an empty store; everything else surfaces. Restart-safe: the loaded quoteIds
// remain known so the builder's sanity hook refuses to reissue them.
func Open(path string, logger *slog.Logger) (*Store, error) {
	s := &Store{
		quotes: make(map[common.Hash]*StoredQuote),
		path:   path,
		logger: logger,
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("state: read %s: %w", path, err)
	}
	var snap snapshotWire
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("state: parse %s: %w", path, err)
	}
	for _, entry := range snap.Quotes {
		sq, err := entry.toStored()
		if err != nil {
			return nil, fmt.Errorf("state: decode %s: %w", entry.QuoteID, err)
		}
		s.quotes[sq.QuoteID] = sq
	}
	logger.Info("state loaded", slog.String("path", path), slog.Int("quotes", len(s.quotes)))
	return s, nil
}

// Save inserts a fresh quote. Recomputes SlicesHash from the slices so the
// caller doesn't have to. Returns the stored entry. Persists to disk before
// returning.
func (s *Store) Save(marketID string, q quote.Quote, slices []quote.Slice, sig []byte) (*StoredQuote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.quotes[q.QuoteID]; exists {
		return nil, fmt.Errorf("%w: %s", ErrDuplicateQuote, q.QuoteID)
	}
	stored := &StoredQuote{
		QuoteID:  q.QuoteID,
		MarketID: marketID,
		Status:   StatusPending,
		Quote:      q,
		Slices:     slices,
		Signature:  append([]byte(nil), sig...),
		SlicesHash: quote.ComputeSlicesHash(slices),
		CreatedAt:  time.Now().UTC(),
	}
	s.quotes[q.QuoteID] = stored
	if err := s.persistLocked(); err != nil {
		// Roll back the in-memory write so the on-disk and in-memory views
		// stay in sync.
		delete(s.quotes, q.QuoteID)
		return nil, err
	}
	return stored, nil
}

// Get returns a copy of the stored quote. Mutation should go through the
// dedicated MarkConsumed / MarkExpired methods.
func (s *Store) Get(id common.Hash) (*StoredQuote, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q, ok := s.quotes[id]
	if !ok {
		return nil, false
	}
	cp := *q
	return &cp, true
}

// Exists is the builder's sanity hook — true iff the quoteId is already
// persisted. Cheap lock-on-read.
func (s *Store) Exists(id common.Hash) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.quotes[id]
	return ok
}

// MarkConsumed transitions an "issued" quote to "consumed" with the given tx
// hash. Idempotent if the tx hash matches; otherwise errors. Returns
// ErrUnknownQuote if the id isn't stored.
func (s *Store) MarkConsumed(id, txHash common.Hash, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	q, ok := s.quotes[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownQuote, id)
	}
	if q.Status == StatusConsumed {
		// Idempotent — same tx hash is a noop. Different tx hash means a
		// chain re-org or a double-watch bug; loudly preserve the first one.
		if q.TxHash != nil && *q.TxHash == txHash {
			return nil
		}
		return fmt.Errorf("already consumed (tx %s); refusing to overwrite with %s", *q.TxHash, txHash)
	}
	t := at.UTC()
	q.Status = StatusConsumed
	q.TxHash = &txHash
	q.ConsumedAt = &t
	return s.persistLocked()
}

// MarkExpired transitions an "issued" quote to "expired". Noop on already-
// expired quotes; refuses to transition consumed ones (settlement wins).
func (s *Store) MarkExpired(id common.Hash, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	q, ok := s.quotes[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownQuote, id)
	}
	if q.Status == StatusExpired {
		return nil
	}
	if q.Status == StatusConsumed {
		// Consumed beats expired — the on-chain settlement is the source of
		// truth.
		return nil
	}
	t := at.UTC()
	q.Status = StatusExpired
	q.ExpiredAt = &t
	return s.persistLocked()
}

// SweepExpired flips every "issued" quote whose expiry has passed to
// "expired". Returns the count of transitions. Called periodically by the
// sweeper goroutine (and exposed for tests).
func (s *Store) SweepExpired(now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	var transitions int
	nowSec := uint64(now.Unix())
	for _, q := range s.quotes {
		if q.Status != StatusPending {
			continue
		}
		if q.Quote.Expiry > nowSec {
			continue
		}
		t := now.UTC()
		q.Status = StatusExpired
		q.ExpiredAt = &t
		transitions++
	}
	if transitions > 0 {
		// Best-effort persist; failures here are recovered on the next
		// successful mutation. Logging is the only signal.
		if err := s.persistLocked(); err != nil {
			s.logger.Error("sweeper persist failed", slog.String("error", err.Error()))
		}
	}
	return transitions
}

// Snapshot returns a sorted list of every stored quote for debugging / tests.
func (s *Store) Snapshot() []StoredQuote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]StoredQuote, 0, len(s.quotes))
	for _, q := range s.quotes {
		out = append(out, *q)
	}
	return out
}

// persistLocked writes the full store to disk via temp file + rename. Caller
// holds s.mu. Atomic on POSIX file systems — a partial write never replaces
// the previous good snapshot.
func (s *Store) persistLocked() error {
	snap := snapshotWire{Quotes: make([]storedWire, 0, len(s.quotes))}
	for _, q := range s.quotes {
		snap.Quotes = append(snap.Quotes, storedFromMemory(q))
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("state: marshal: %w", err)
	}
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".mock-maker-state-*.tmp")
	if err != nil {
		return fmt.Errorf("state: tempfile: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("state: write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("state: close: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("state: rename: %w", err)
	}
	return nil
}

// ---- Wire types ------------------------------------------------------------
//
// We hand-roll JSON shapes because Quote/Slice carry *big.Int fields the
// stdlib serializer can't round-trip without a wrapper.

type snapshotWire struct {
	Quotes []storedWire `json:"quotes"`
}

type storedWire struct {
	QuoteID    string      `json:"quoteId"`
	MarketID   string      `json:"marketId"`
	Status     Status      `json:"status"`
	Quote      quoteWire   `json:"quote"`
	Slices     []sliceWire `json:"slices"`
	Signature  string      `json:"signature"` // 0x-prefixed hex
	SlicesHash string      `json:"slicesHash"`
	TxHash     *string     `json:"txHash,omitempty"`
	CreatedAt  time.Time   `json:"createdAt"`
	ConsumedAt *time.Time  `json:"consumedAt,omitempty"`
	ExpiredAt  *time.Time  `json:"expiredAt,omitempty"`
}

type quoteWire struct {
	QuoteID    string `json:"quoteId"`
	Taker      string `json:"taker"`
	Recipient  string `json:"recipient"`
	SellToken  string `json:"sellToken"`
	BuyToken   string `json:"buyToken"`
	SellAmount string `json:"sellAmount"`
	BuyAmount  string `json:"buyAmount"`
	FeeAmount  string `json:"feeAmount"`
	Expiry     string `json:"expiry"`
}

type sliceWire struct {
	ReservationID    string `json:"reservationId"`
	OrderID          string `json:"orderId"`
	Maker            string `json:"maker"`
	ProceedsReceiver string `json:"proceedsReceiver"`
	InputAmount      string `json:"inputAmount"`
	OutputAmount     string `json:"outputAmount"`
}

func storedFromMemory(q *StoredQuote) storedWire {
	w := storedWire{
		QuoteID:    q.QuoteID.Hex(),
		MarketID:   q.MarketID,
		Status:     q.Status,
		Quote:      quoteToWire(q.Quote),
		Slices:     slicesToWire(q.Slices),
		Signature:  hexutil.Encode(q.Signature),
		SlicesHash: q.SlicesHash.Hex(),
		CreatedAt:  q.CreatedAt,
		ConsumedAt: q.ConsumedAt,
		ExpiredAt:  q.ExpiredAt,
	}
	if q.TxHash != nil {
		h := q.TxHash.Hex()
		w.TxHash = &h
	}
	return w
}

func (w storedWire) toStored() (*StoredQuote, error) {
	qid := common.HexToHash(w.QuoteID)
	sig, err := hexutil.Decode(w.Signature)
	if err != nil && w.Signature != "" {
		return nil, fmt.Errorf("signature: %w", err)
	}
	q, err := quoteFromWire(w.Quote)
	if err != nil {
		return nil, err
	}
	slices, err := slicesFromWire(w.Slices)
	if err != nil {
		return nil, err
	}
	stored := &StoredQuote{
		QuoteID:    qid,
		MarketID:   w.MarketID,
		Status:     w.Status,
		Quote:      q,
		Slices:     slices,
		Signature:  sig,
		SlicesHash: common.HexToHash(w.SlicesHash),
		CreatedAt:  w.CreatedAt,
		ConsumedAt: w.ConsumedAt,
		ExpiredAt:  w.ExpiredAt,
	}
	if w.TxHash != nil {
		h := common.HexToHash(*w.TxHash)
		stored.TxHash = &h
	}
	return stored, nil
}

func quoteToWire(q quote.Quote) quoteWire {
	return quoteWire{
		QuoteID:    q.QuoteID.Hex(),
		Taker:      q.Taker.Hex(),
		Recipient:  q.Recipient.Hex(),
		SellToken:  q.SellToken.Hex(),
		BuyToken:   q.BuyToken.Hex(),
		SellAmount: bigString(q.SellAmount),
		BuyAmount:  bigString(q.BuyAmount),
		FeeAmount:  bigString(q.FeeAmount),
		Expiry:     fmt.Sprintf("%d", q.Expiry),
	}
}

func quoteFromWire(w quoteWire) (quote.Quote, error) {
	sellAmt, ok := new(big.Int).SetString(w.SellAmount, 10)
	if !ok {
		return quote.Quote{}, fmt.Errorf("sellAmount: not an int")
	}
	buyAmt, ok := new(big.Int).SetString(w.BuyAmount, 10)
	if !ok {
		return quote.Quote{}, fmt.Errorf("buyAmount: not an int")
	}
	feeAmt, ok := new(big.Int).SetString(w.FeeAmount, 10)
	if !ok {
		return quote.Quote{}, fmt.Errorf("feeAmount: not an int")
	}
	expiry, err := parseUint(w.Expiry)
	if err != nil {
		return quote.Quote{}, fmt.Errorf("expiry: %w", err)
	}
	return quote.Quote{
		QuoteID:    common.HexToHash(w.QuoteID),
		Taker:      common.HexToAddress(w.Taker),
		Recipient:  common.HexToAddress(w.Recipient),
		SellToken:  common.HexToAddress(w.SellToken),
		BuyToken:   common.HexToAddress(w.BuyToken),
		SellAmount: sellAmt,
		BuyAmount:  buyAmt,
		FeeAmount:  feeAmt,
		Expiry:     expiry,
	}, nil
}

func slicesToWire(slices []quote.Slice) []sliceWire {
	out := make([]sliceWire, len(slices))
	for i, s := range slices {
		out[i] = sliceWire{
			ReservationID:    s.ReservationID.Hex(),
			OrderID:          s.OrderID.Hex(),
			Maker:            s.Maker.Hex(),
			ProceedsReceiver: s.ProceedsReceiver.Hex(),
			InputAmount:      bigString(s.InputAmount),
			OutputAmount:     bigString(s.OutputAmount),
		}
	}
	return out
}

func slicesFromWire(slices []sliceWire) ([]quote.Slice, error) {
	out := make([]quote.Slice, len(slices))
	for i, w := range slices {
		in, ok := new(big.Int).SetString(w.InputAmount, 10)
		if !ok {
			return nil, fmt.Errorf("slice[%d].inputAmount: not an int", i)
		}
		o, ok := new(big.Int).SetString(w.OutputAmount, 10)
		if !ok {
			return nil, fmt.Errorf("slice[%d].outputAmount: not an int", i)
		}
		out[i] = quote.Slice{
			ReservationID:    common.HexToHash(w.ReservationID),
			OrderID:          common.HexToHash(w.OrderID),
			Maker:            common.HexToAddress(w.Maker),
			ProceedsReceiver: common.HexToAddress(w.ProceedsReceiver),
			InputAmount:      in,
			OutputAmount:     o,
		}
	}
	return out, nil
}

func bigString(v *big.Int) string {
	if v == nil {
		return "0"
	}
	return v.String()
}

func parseUint(s string) (uint64, error) {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok || v.Sign() < 0 || !v.IsUint64() {
		return 0, fmt.Errorf("not a uint64: %q", s)
	}
	return v.Uint64(), nil
}
