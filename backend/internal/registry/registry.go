// Package registry maintains the in-process catalog of configured RFQ sources.
//
// The skeleton (#9) only stores `SourceConfig`. #10 wires the `Source`
// interface implementations and the HTTP client; the registry will expose them
// alongside the configs at that point.
package registry

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/clove-labs/agg/backend/internal/config"
)

// Registry holds parsed source configs indexed by name.
type Registry struct {
	byName  map[string]config.SourceConfig
	ordered []string // preserves config-file order for deterministic iteration
	probeHC *http.Client
}

// New builds a registry from a parsed config. It validates each entry exists
// and indexes them. HTTP probe client uses a short timeout so /readyz doesn't
// stall the whole service when a source is sick.
func New(sources []config.SourceConfig) *Registry {
	r := &Registry{
		byName:  make(map[string]config.SourceConfig, len(sources)),
		ordered: make([]string, 0, len(sources)),
		probeHC: &http.Client{Timeout: 2 * time.Second},
	}
	for _, s := range sources {
		r.byName[s.Name] = s
		r.ordered = append(r.ordered, s.Name)
	}
	return r
}

// Sources returns every configured source in file order. Mutating the slice
// has no effect on the registry.
func (r *Registry) Sources() []config.SourceConfig {
	out := make([]config.SourceConfig, 0, len(r.ordered))
	for _, name := range r.ordered {
		out = append(out, r.byName[name])
	}
	return out
}

// Get returns the config for `name` (false if not registered).
func (r *Registry) Get(name string) (config.SourceConfig, bool) {
	s, ok := r.byName[name]
	return s, ok
}

// ProbeHealth pings `GET {baseUrl}/healthz` for every configured source.
// Returns a map of name → error (nil error means the source's healthz
// returned 2xx within the probe timeout). /readyz uses this to gate
// readiness — see internal/server.
func (r *Registry) ProbeHealth(ctx context.Context) map[string]error {
	out := make(map[string]error, len(r.ordered))
	for _, name := range r.ordered {
		s := r.byName[name]
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL+"/healthz", nil)
		if err != nil {
			out[name] = err
			continue
		}
		resp, err := r.probeHC.Do(req)
		if err != nil {
			out[name] = err
			continue
		}
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			out[name] = fmt.Errorf("status %d", resp.StatusCode)
			continue
		}
		out[name] = nil
	}
	return out
}
