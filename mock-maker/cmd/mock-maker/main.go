// Command mock-maker is the reference RFQ source — see docs/MAKER_SPEC.md.
// This binary boots the HTTP server with config, curves, and the persistent
// quote store loaded. POST /v1/quotes/request + EIP-712 signing arrive in #7.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/clove-labs/agg/mock-maker/internal/config"
	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/clove-labs/agg/mock-maker/internal/server"
	"github.com/clove-labs/agg/mock-maker/internal/state"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	logger.Info("config loaded", slog.Any("config", cfg.Redacted()))

	curves, err := quote.LoadCurves(cfg.CurvesFile)
	if err != nil {
		logger.Error("curves load failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	logger.Info("curves loaded",
		slog.Int("count", len(curves.MarketIDs())),
		slog.Any("markets", curves.MarketIDs()),
	)

	store, err := state.Open(cfg.StateFile, logger)
	if err != nil {
		logger.Error("state load failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Build the quote builder. The store's Exists hook prevents quoteId
	// reuse across restarts (the in-memory nonce zeroes on boot).
	builder := quote.NewBuilder(cfg.OperatorAddress, curves, quote.BuilderConfig{
		FeeBps:         cfg.FeeBps,
		TTLSeconds:     cfg.QuoteTTLSecs,
		MaxSlippageBps: cfg.MaxSlippageBps,
	})
	builder.SetExistsCheck(store.Exists)
	_ = builder // #7 picks this up.

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go state.RunSweeper(ctx, store, logger)

	srv := server.New(cfg, logger)
	srv.SetEIP712Domain(cfg.ChainID, cfg.RfqSettlementAddr)
	srv.MountQuotes(store)
	// Readiness gates: config + curves + state all loaded successfully.
	srv.MarkReady()

	startErr := make(chan error, 1)
	go func() {
		logger.Info("listening", slog.String("addr", cfg.HTTPAddr))
		startErr <- srv.Start()
	}()

	select {
	case err := <-startErr:
		if err != nil {
			logger.Error("server start failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", slog.String("error", err.Error()))
		os.Exit(1)
	}
	logger.Info("shutdown complete")
}
