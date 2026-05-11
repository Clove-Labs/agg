// Package registry maintains the in-process catalog of configured RFQ sources.
//
// #9 introduced it as a parsed-config holder; #10 adds the Source clients on
// top so #11/#13 can call RequestQuote / GetQuote against the configured
// implementations.
package registry

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/clove-labs/agg/backend/internal/config"
	"github.com/clove-labs/agg/backend/internal/source"
)

// Registry holds parsed source configs plus the wired Source clients.
type Registry struct {
	byName  map[string]config.SourceConfig
	clients map[string]source.Source
	ordered []string // preserves config-file order for deterministic iteration
	probeHC *http.Client
}

// New builds a registry from parsed configs alone. Source clients are nil
// until SetClient is called — useful for the boot path that constructs
// clients incrementally (config → registry → metrics → clients).
func New(sources []config.SourceConfig) *Registry {
	r := &Registry{
		byName:  make(map[string]config.SourceConfig, len(sources)),
		clients: make(map[string]source.Source, len(sources)),
		ordered: make([]string, 0, len(sources)),
		probeHC: &http.Client{Timeout: 2 * time.Second},
	}
	for _, s := range sources {
		r.byName[s.Name] = s
		r.ordered = append(r.ordered, s.Name)
	}
	return r
}

// SetClient attaches a Source implementation for the given source name.
// Idempotent; last write wins. Returns an error if the name isn't a
// configured source.
func (r *Registry) SetClient(name string, src source.Source) error {
	if _, ok := r.byName[name]; !ok {
		return fmt.Errorf("registry: unknown source %q", name)
	}
	r.clients[name] = src
	return nil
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

// Clients returns every wired Source in file order. Names without a
// SetClient call are skipped.
func (r *Registry) Clients() []source.Source {
	out := make([]source.Source, 0, len(r.ordered))
	for _, name := range r.ordered {
		if c, ok := r.clients[name]; ok {
			out = append(out, c)
		}
	}
	return out
}

// Get returns the config for `name` (false if not registered).
func (r *Registry) Get(name string) (config.SourceConfig, bool) {
	s, ok := r.byName[name]
	return s, ok
}

// Client returns the wired Source for `name`, false if not registered.
func (r *Registry) Client(name string) (source.Source, bool) {
	c, ok := r.clients[name]
	return c, ok
}

// ProbeHealth pings each source's configured health path for every configured
// source. Returns a map of name → error (nil error means the probe returned
// 2xx within the probe timeout). /readyz uses this to gate readiness — see
// internal/server.
func (r *Registry) ProbeHealth(ctx context.Context) map[string]error {
	out := make(map[string]error, len(r.ordered))
	for _, name := range r.ordered {
		s := r.byName[name]
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL+s.HealthPath(), nil)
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
