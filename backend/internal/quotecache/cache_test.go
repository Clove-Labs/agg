package quotecache

import (
	"math/big"
	"testing"
	"time"

	"github.com/clove-labs/agg/backend/internal/source"
	"github.com/ethereum/go-ethereum/common"
)

func mkEnv(expiry int64) source.RfqSignedEnvelope {
	return source.RfqSignedEnvelope{
		Quote: source.RfqQuote{
			QuoteID:    common.HexToHash("0x1"),
			SellAmount: big.NewInt(1000),
			BuyAmount:  big.NewInt(2000),
			FeeAmount:  big.NewInt(5),
			Expiry:     uint64(expiry),
		},
	}
}

func TestPutGet_HappyPath(t *testing.T) {
	c := New()
	env := mkEnv(time.Now().Add(time.Minute).Unix())

	id, exp := c.Put("mock", env)
	if id.String() == "" {
		t.Fatal("id is empty")
	}
	if exp.Before(time.Now()) {
		t.Fatal("expiry already past")
	}
	got, ok := c.Get(id)
	if !ok {
		t.Fatal("Get miss for freshly Put id")
	}
	if got.Source != "mock" || got.Status != StatusIssued {
		t.Errorf("entry: %+v", got)
	}
}

// TestPut_TTLCappedAt30s: a quote with a 5-minute expiry should still cap
// the cache window at 30s.
func TestPut_TTLCappedAt30s(t *testing.T) {
	c := New()
	now := time.Now()
	c.SetClock(func() time.Time { return now })

	env := mkEnv(now.Add(5 * time.Minute).Unix())
	_, exp := c.Put("mock", env)
	ttl := exp.Sub(now)
	if ttl > MaxTTL {
		t.Errorf("ttl: got %v want ≤ %v", ttl, MaxTTL)
	}
}

// TestPut_TTLClampedToQuoteExpiry: a quote with 3s expiry gets ~2s cache
// (3s - 1s safety margin).
func TestPut_TTLClampedToQuoteExpiry(t *testing.T) {
	c := New()
	now := time.Now()
	c.SetClock(func() time.Time { return now })

	env := mkEnv(now.Add(3 * time.Second).Unix())
	_, exp := c.Put("mock", env)
	ttl := exp.Sub(now)
	if ttl >= 3*time.Second || ttl < 1*time.Second {
		t.Errorf("ttl: got %v want ~2s", ttl)
	}
}

// TestGet_ExpiredEntryMisses: after the cache window, Get returns false.
func TestGet_ExpiredEntryMisses(t *testing.T) {
	c := New()
	now := time.Now()
	tick := now
	c.SetClock(func() time.Time { return tick })

	env := mkEnv(now.Add(10 * time.Second).Unix())
	id, _ := c.Put("mock", env)

	tick = now.Add(15 * time.Second)
	if _, ok := c.Get(id); ok {
		t.Error("expired entry should miss")
	}
}

// TestMarkSubmitted_UpdatesStateAndTxHash.
func TestMarkSubmitted_UpdatesStateAndTxHash(t *testing.T) {
	c := New()
	env := mkEnv(time.Now().Add(time.Minute).Unix())
	id, _ := c.Put("mock", env)
	if !c.MarkSubmitted(id, "0xCAFE") {
		t.Fatal("MarkSubmitted should succeed")
	}
	got, _ := c.Get(id)
	if got.Status != StatusSubmitted || got.TxHash == nil || *got.TxHash != "0xCAFE" {
		t.Errorf("entry: %+v", got)
	}
}

// TestSweep_RemovesExpired.
func TestSweep_RemovesExpired(t *testing.T) {
	c := New()
	now := time.Now()
	tick := now
	c.SetClock(func() time.Time { return tick })

	env := mkEnv(now.Add(5 * time.Second).Unix())
	c.Put("a", env)
	c.Put("b", env)
	tick = now.Add(time.Minute)

	if removed := c.Sweep(); removed != 2 {
		t.Errorf("removed: got %d want 2", removed)
	}
}
