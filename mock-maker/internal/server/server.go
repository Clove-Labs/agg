// Package server wires the Echo HTTP server: middleware, routes, and the
// readiness state machine. The skeleton (#5) ships only /healthz and /readyz;
// the quote endpoints land in #7 and #8.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/clove-labs/agg/mock-maker/internal/config"
	"github.com/clove-labs/agg/mock-maker/internal/quote"
	"github.com/clove-labs/agg/mock-maker/internal/state"
	"github.com/ethereum/go-ethereum/common"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// Server bundles the Echo instance with its readiness signal. Feature
// subsystems (state store, builder, signer) are attached via MountAPI; the
// bare server only owns config + lifecycle.
type Server struct {
	echo         *echo.Echo
	cfg          *config.Config
	logger       *slog.Logger
	ready        atomic.Bool
	store        *state.Store   // wired by MountAPI (#7)
	builder      *quote.Builder // wired by MountAPI (#7)
	signer       *quote.Signer  // wired by MountAPI (#7)
	eip712Domain domainSnap     // wired by SetEIP712Domain (#8)
}

// domainSnap is the immutable EIP-712 domain triplet baked into every quote
// response. Stored on the Server so handlers reach it without globals.
type domainSnap struct {
	chainID           uint64
	verifyingContract common.Address
}

// New builds an Echo with structured logging, recovery, request IDs, and
// health endpoints. The /readyz gate stays closed until MarkReady is called.
func New(cfg *config.Config, logger *slog.Logger) *Server {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	s := &Server{echo: e, cfg: cfg, logger: logger}

	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(requestLogger(logger))

	e.GET("/healthz", s.handleHealthz)
	e.GET("/readyz", s.handleReadyz)

	return s
}

// Echo exposes the underlying instance so feature wiring (#7, #8) can attach
// route handlers without leaking the framework type through this skeleton's
// public surface.
func (s *Server) Echo() *echo.Echo {
	return s.echo
}

// MarkReady flips /readyz to 200. Called by the bootstrapper after config +
// curves + operator key are confirmed loaded.
func (s *Server) MarkReady() {
	s.ready.Store(true)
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

func (s *Server) handleReadyz(c echo.Context) error {
	if !s.ready.Load() {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"status": "not ready",
		})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// requestLogger logs one structured line per request, skipping health endpoints
// to keep readiness-probe noise out of the logs.
func requestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogMethod:   true,
		LogLatency:  true,
		LogRequestID: true,
		LogError:    true,
		HandleError: true,
		Skipper: func(c echo.Context) bool {
			p := c.Path()
			return p == "/healthz" || p == "/readyz"
		},
		LogValuesFunc: func(_ echo.Context, v middleware.RequestLoggerValues) error {
			// Status drives level; v.Error alone (which Echo populates for 4xx
			// too) would otherwise inflate every 404 to ERROR.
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
			logger.LogAttrs(context.Background(), lvl, "http",
				attrs...)
			return nil
		},
	})
}

// ShutdownTimeout is the deadline Echo gets to drain in-flight requests on
// SIGTERM. Set in one place so #7 + #8 can reuse it without re-deciding.
const ShutdownTimeout = 10 * time.Second
