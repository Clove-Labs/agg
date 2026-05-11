// Command mock-maker is the reference RFQ source — see docs/MAKER_SPEC.md.
// This binary boots the HTTP server; the quote-engine, signing, and state
// layers are added by subsequent issues (#6, #7, #8).
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/clove-labs/agg/mock-maker/internal/config"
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

	srv := server.New(cfg, logger)
	// In the skeleton, every readiness gate (config / curves file existence /
	// operator key) was already checked in config.Load. Mark ready
	// synchronously so /readyz becomes 200 as soon as the listener is up.
	// #6/#7/#8 will move this behind their own initialization once they have
	// state to load.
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
