// Package server wires the aggregator HTTP server. The skeleton (#9) ships
// /healthz and /readyz; POST /quote (#11) and GET /quote/:id (#13) attach
// onto the returned Echo instance.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/clove-labs/agg/backend/internal/config"
	"github.com/clove-labs/agg/backend/internal/fanout"
	"github.com/clove-labs/agg/backend/internal/quotecache"
	"github.com/clove-labs/agg/backend/internal/registry"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Server bundles the Echo instance with the source registry. #11 attaches
// the quote cache + fanout metrics; #13 layers the status metrics.
type Server struct {
	echo          *echo.Echo
	cfg           *config.Config
	logger        *slog.Logger
	registry      *registry.Registry
	cache         *quotecache.Cache // wired by MountQuoteEndpoints (#11)
	fanoutMetrics fanout.Metrics    // wired by MountQuoteEndpoints (#11)
	statusMetrics StatusMetrics     // wired by MountStatusEndpoints (#13)
}

// New builds an Echo with structured logging, recovery, request IDs, and the
// two health endpoints.
func New(cfg *config.Config, reg *registry.Registry, logger *slog.Logger) *Server {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	s := &Server{echo: e, cfg: cfg, logger: logger, registry: reg}

	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(requestLogger(logger))

	e.GET("/healthz", s.handleHealthz)
	e.GET("/readyz", s.handleReadyz)

	return s
}

// Echo exposes the underlying instance so #11/#13 can attach handlers.
func (s *Server) Echo() *echo.Echo { return s.echo }

// MountMetrics registers Prometheus's standard /metrics endpoint backed by
// the given registry. Wire from main once the source metrics are
// constructed. Safe to omit in tests.
func (s *Server) MountMetrics(reg *prometheus.Registry) {
	s.echo.GET("/metrics", echo.WrapHandler(promhttp.HandlerFor(reg, promhttp.HandlerOpts{})))
}

// Start blocks until the listener returns. Pair with Shutdown for graceful
// termination.
func (s *Server) Start() error {
	if err := s.echo.Start(s.cfg.HTTPAddr); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Shutdown drains in-flight requests with the given deadline.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.echo.Shutdown(ctx)
}

func (s *Server) handleHealthz(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// handleReadyz returns 200 only when every configured source's /healthz
// answers 2xx within the probe timeout. A degraded source fails the whole
// service ready — load-balancer behavior is opinionated upstream of agg.
func (s *Server) handleReadyz(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	results := s.registry.ProbeHealth(ctx)
	sources := make(map[string]string, len(results))
	allOK := true
	for name, err := range results {
		if err != nil {
			allOK = false
			sources[name] = err.Error()
		} else {
			sources[name] = "ok"
		}
	}

	body := map[string]any{
		"sources": sources,
	}
	if !allOK {
		body["status"] = "not ready"
		return c.JSON(http.StatusServiceUnavailable, body)
	}
	body["status"] = "ok"
	return c.JSON(http.StatusOK, body)
}

func requestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:    true,
		LogURI:       true,
		LogMethod:    true,
		LogLatency:   true,
		LogRequestID: true,
		LogError:     true,
		HandleError:  true,
		Skipper: func(c echo.Context) bool {
			p := c.Path()
			return p == "/healthz" || p == "/readyz"
		},
		LogValuesFunc: func(_ echo.Context, v middleware.RequestLoggerValues) error {
			lvl := slog.LevelInfo
			switch {
			case v.Status >= 500:
				lvl = slog.LevelError
			case v.Status >= 400:
				lvl = slog.LevelWarn
			}
			attrs := []slog.Attr{
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("requestId", v.RequestID),
			}
			if v.Error != nil {
				attrs = append(attrs, slog.String("error", v.Error.Error()))
			}
			logger.LogAttrs(context.Background(), lvl, "http", attrs...)
			return nil
		},
	})
}

// ShutdownTimeout is the Echo drain deadline on SIGTERM, mirroring
// mock-maker's value for operational consistency.
const ShutdownTimeout = 10 * time.Second
