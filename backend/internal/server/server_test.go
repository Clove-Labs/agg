package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/clove-labs/agg/backend/internal/config"
	"github.com/clove-labs/agg/backend/internal/registry"
)

func mustGet(t *testing.T, url string) (int, map[string]any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, body
}

// TestHealthzAlwaysOK covers the trivial endpoint plus that the request
// logger doesn't error on a 200 path.
func TestHealthzAlwaysOK(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	reg := registry.New(nil) // no sources — /healthz doesn't depend on them
	s := New(&config.Config{HTTPAddr: ":0"}, reg, logger)

	srv := httptest.NewServer(s.Echo())
	defer srv.Close()

	code, body := mustGet(t, srv.URL+"/healthz")
	if code != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("/healthz: code=%d body=%v", code, body)
	}
}

// TestReadyzReflectsSourceProbes spins up two fake sources (one healthy, one
// returning 500) and asserts /readyz aggregates them and returns 503.
func TestReadyzReflectsSourceProbes(t *testing.T) {
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer healthy.Close()
	sick := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer sick.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	reg := registry.New([]config.SourceConfig{
		{Name: "good", BaseURL: healthy.URL},
		{Name: "bad", BaseURL: sick.URL},
	})
	s := New(&config.Config{HTTPAddr: ":0"}, reg, logger)

	srv := httptest.NewServer(s.Echo())
	defer srv.Close()

	code, body := mustGet(t, srv.URL+"/readyz")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("/readyz with sick source: code=%d body=%v", code, body)
	}
	sources, _ := body["sources"].(map[string]any)
	if sources["good"] != "ok" {
		t.Errorf("good source should be ok: %v", sources["good"])
	}
	if sources["bad"] == "ok" || sources["bad"] == nil {
		t.Errorf("bad source should carry an error string: %v", sources["bad"])
	}
}

// TestReadyzAllHealthy ensures /readyz returns 200 when every source is up.
func TestReadyzAllHealthy(t *testing.T) {
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer healthy.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	reg := registry.New([]config.SourceConfig{{Name: "good", BaseURL: healthy.URL}})
	s := New(&config.Config{HTTPAddr: ":0"}, reg, logger)
	srv := httptest.NewServer(s.Echo())
	defer srv.Close()

	code, body := mustGet(t, srv.URL+"/readyz")
	if code != http.StatusOK {
		t.Fatalf("/readyz all healthy: code=%d body=%v", code, body)
	}
}

// TestReadyzCustomHealthPath: the production CLOB exposes /health, not the
// legacy /healthz. Verify the probe hits the configured path.
func TestReadyzCustomHealthPath(t *testing.T) {
	var sawPath string
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer healthy.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	reg := registry.New([]config.SourceConfig{{
		Name: "clob", BaseURL: healthy.URL, HealthCheckPath: "/health",
	}})
	s := New(&config.Config{HTTPAddr: ":0"}, reg, logger)
	srv := httptest.NewServer(s.Echo())
	defer srv.Close()

	code, _ := mustGet(t, srv.URL+"/readyz")
	if code != http.StatusOK {
		t.Fatalf("/readyz: got %d want 200", code)
	}
	if sawPath != "/health" {
		t.Errorf("probe path: got %q want /health", sawPath)
	}
}
