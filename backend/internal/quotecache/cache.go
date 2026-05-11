// Package quotecache holds the agg-side mapping from agg id (UUID) to
// (sourceName, signed envelope). The mapping survives only as long as the
// envelope itself: TTL = min(quote.expiry - now - 1s, 30s) so a polled stale
// entry can't be served past its on-chain expiry.
//
// In-process only. v2 may swap this for a Redis or shared-mem store; for
// now agg is single-replica and the cache is a `sync.Map`-shaped struct.
package quotecache

import (
	"sync"
	"time"

	"github.com/clove-labs/agg/backend/internal/source"
	"github.com/google/uuid"
)

// Status is the agg-side view of the quote lifecycle. The source's own
// status (pending / consumed / expired) lives in source.RfqQuoteStatus and
// is fetched on demand by GET /quote/:id (#13).
type Status string

const (
	StatusIssued    Status = "issued"
	StatusSubmitted Status = "submitted"
	StatusConsumed  Status = "consumed"
	StatusExpired   Status = "expired"
)

// MaxTTL caps the cache window even if the quote's own expiry is far out.
// Long-lived cached envelopes leak memory and rarely help the user, who
// typically signs within seconds.
const MaxTTL = 30 * time.Second

// SafetyMargin is subtracted from quote.expiry to avoid serving an envelope
// whose on-chain expiry is about to pass.
const SafetyMargin = 1 * time.Second

// Entry is what every cache slot holds. The agg `id` is the wrapper; the
// envelope is the source-issued one (pass-through, never rewritten).
type Entry struct {
	ID         uuid.UUID
	Source     string
	Envelope   source.RfqSignedEnvelope
	Status     Status
	TxHash     *string // set after POST /quote/:id/submitted (#13)
	IssuedAt   time.Time
	ExpiresAt  time.Time
}

// Cache is a thread-safe in-memory map. Methods clone the Entry on read so
// callers can't mutate stored state.
type Cache struct {
	mu      sync.RWMutex
	entries map[uuid.UUID]*Entry
	now     func() time.Time
}

// New returns an empty cache. now is injected so tests can pin time.
func New() *Cache {
	return &Cache{
		entries: make(map[uuid.UUID]*Entry),
		now:     time.Now,
	}
}

// SetClock overrides the time source. Test-only.
func (c *Cache) SetClock(now func() time.Time) { c.now = now }

// Put inserts a fresh issued entry with TTL = min(quote.expiry-now-1s, 30s).
// Returns the assigned UUID + the computed expiry. Caller must hand the UUID
// back to the user as the agg `id`.
func (c *Cache) Put(srcName string, env source.RfqSignedEnvelope) (uuid.UUID, time.Time) {
	now := c.now()
	quoteExpiry := time.Unix(int64(env.Quote.Expiry), 0)
	ttl := time.Until(quoteExpiry) - SafetyMargin
	if ttl > MaxTTL {
		ttl = MaxTTL
	}
	expiresAt := now.Add(ttl)

	id := uuid.New()
	c.mu.Lock()
	c.entries[id] = &Entry{
		ID:        id,
		Source:    srcName,
		Envelope:  env,
		Status:    StatusIssued,
		IssuedAt:  now,
		ExpiresAt: expiresAt,
	}
	c.mu.Unlock()
	return id, expiresAt
}

// Get returns a copy of the entry. Treats an expired cache window as a
// miss — agg never serves an envelope past its safety-margin'd expiry.
func (c *Cache) Get(id uuid.UUID) (*Entry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[id]
	if !ok {
		return nil, false
	}
	if c.now().After(e.ExpiresAt) {
		return nil, false
	}
	cp := *e
	return &cp, true
}

// MarkSubmitted transitions an Issued entry to Submitted and stores the tx
// hash. Returns false if the id is unknown or expired.
func (c *Cache) MarkSubmitted(id uuid.UUID, txHash string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[id]
	if !ok || c.now().After(e.ExpiresAt) {
		return false
	}
	e.Status = StatusSubmitted
	e.TxHash = &txHash
	return true
}

// SetStatus is for #13's source refresh path. Only transitions to terminal
// states (consumed / expired) — Submitted is owned by MarkSubmitted.
func (c *Cache) SetStatus(id uuid.UUID, s Status, txHash *string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[id]
	if !ok {
		return false
	}
	e.Status = s
	if txHash != nil {
		e.TxHash = txHash
	}
	return true
}

// Sweep removes every entry whose ExpiresAt has passed. Returns the count.
// Not started automatically — main can wire a goroutine on startup if it
// wants the map to stay tight; otherwise garbage piles up at O(entries/sec).
func (c *Cache) Sweep() int {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	var removed int
	for id, e := range c.entries {
		if now.After(e.ExpiresAt) {
			delete(c.entries, id)
			removed++
		}
	}
	return removed
}
