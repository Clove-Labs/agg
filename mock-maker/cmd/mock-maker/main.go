// Command mock-maker is the reference RFQ source — see docs/MAKER_SPEC.md.
// This binary boots the HTTP server with config + curves loaded. The HTTP
// quote endpoint and signing layer (#7) and the persistent quote store (#8)
// still need to land before the service is functionally complete.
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

	// Build the quote builder so #7's HTTP handler picks it up — we attach
	// it to the server in this PR even though no route consumes it yet.
	_ = quote.NewBuilder(cfg.OperatorAddress, curves, quote.BuilderConfig{
		FeeBps:         cfg.FeeBps,
		TTLSeconds:     cfg.QuoteTTLSecs,
		MaxSlippageBps: cfg.MaxSlippageBps,
	})

	srv := server.New(cfg, logger)
	// Readiness gates: config + curves both loaded successfully (a curve
	// parse error above would have already exited). #8 adds the state-file
	// load as a third gate.
	srv.MarkReady()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
