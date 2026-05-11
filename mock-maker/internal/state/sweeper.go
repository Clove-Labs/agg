package state

import (
	"context"
	"log/slog"
	"time"
)

// SweeperInterval is how often the background goroutine flips expired quotes.
// Tuned per the #8 spec.
const SweeperInterval = 5 * time.Second

// RunSweeper blocks until ctx is cancelled, flipping issued-but-expired
// quotes on every tick. Always returns nil; runs purely on the goroutine
// running it (callers typically `go state.RunSweeper(ctx, store, logger)`).
func RunSweeper(ctx context.Context, store *Store, logger *slog.Logger) {
	t := time.NewTicker(SweeperInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			n := store.SweepExpired(now)
			if n > 0 {
				logger.Info("sweeper: expired quotes", slog.Int("count", n))
			}
		}
	}
}
