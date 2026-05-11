// Command backend is the RFQ aggregator service.
// This binary boots the HTTP server with /healthz, /readyz, /metrics, and
// configured Source clients ready for the fan-out endpoint (#11).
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
	"github.com/clove-labs/agg/backend/internal/fanout"
	"github.com/clove-labs/agg/backend/internal/quotecache"
	"github.com/clove-labs/agg/backend/internal/source/sourcehttp"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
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

	promReg := prometheus.NewRegistry()
	// Register stdlib Go runtime + process collectors so /metrics returns a
	// useful baseline even before any quote traffic flows.
	promReg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	httpMetrics := sourcehttp.NewPromMetrics(promReg)

	reg := registry.New(cfg.Sources)
	for _, sc := range cfg.Sources {
		client, err := sourcehttp.NewClient(sc, httpMetrics.For(sc.Name))
		if err != nil {
			logger.Error("source client init failed",
				slog.String("source", sc.Name), slog.String("error", err.Error()))
			os.Exit(1)
		}
		if err := reg.SetClient(sc.Name, client); err != nil {
			logger.Error("source register failed",
				slog.String("source", sc.Name), slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	cache := quotecache.New()
	fanMetrics := fanout.NewPromMetrics(promReg)
	statusMetrics := server.NewPromStatusMetrics(promReg)

	srv := server.New(cfg, reg, logger)
	srv.MountMetrics(promReg)
	srv.MountQuoteEndpoints(cache, fanMetrics)
	srv.MountStatusEndpoints(statusMetrics)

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
