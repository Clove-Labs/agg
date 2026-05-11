// Command backend is the RFQ aggregator service.
// This binary boots the HTTP server with /healthz and /readyz. The quote
// endpoints are layered on by #10 (Source interface), #11 (POST /quote), and
// #13 (status endpoints).
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/clove-labs/agg/backend/internal/config"
	"github.com/clove-labs/agg/backend/internal/registry"
	"github.com/clove-labs/agg/backend/internal/server"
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

	reg := registry.New(cfg.Sources)
	srv := server.New(cfg, reg, logger)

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
