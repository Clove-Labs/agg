package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/clove-labs/agg/mock-maker/internal/config"
)

// healthEndpoints: /healthz always 200; /readyz flips to 200 only after MarkReady.
// Tests the skeleton's only behavior — quote endpoints land in later issues.
func TestHealthEndpoints(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(&config.Config{HTTPAddr: ":0"}, logger)

	srv := httptest.NewServer(s.Echo())
	defer srv.Close()

	get := func(path string) (int, map[string]string) {
		t.Helper()
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer resp.Body.Close()
		var body map[string]string
		_ = json.NewDecoder(resp.Body).Decode(&body)
		return resp.StatusCode, body
	}

	code, body := get("/healthz")
	if code != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("/healthz before ready: code=%d body=%v", code, body)
	}

	code, body = get("/readyz")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("/readyz before MarkReady: code=%d body=%v", code, body)
	}

	s.MarkReady()

	code, body = get("/readyz")
	if code != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("/readyz after MarkReady: code=%d body=%v", code, body)
	}
}
