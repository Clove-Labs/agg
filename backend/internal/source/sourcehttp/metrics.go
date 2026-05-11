package sourcehttp

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// PromMetrics is the production Prometheus-backed Metrics implementation. One
// instance is shared across every Client, with the source name as a label.
type PromMetrics struct {
	reqs    *prometheus.CounterVec
	latency *prometheus.HistogramVec
}

// NewPromMetrics registers the metrics on the provided registerer. Safe to
// pass prometheus.DefaultRegisterer; tests use a fresh registry.
func NewPromMetrics(reg prometheus.Registerer) *PromMetrics {
	m := &PromMetrics{
		reqs: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "agg",
			Subsystem: "source_http",
			Name:      "requests_total",
			Help:      "Per-source HTTP requests, partitioned by operation and outcome code.",
		}, []string{"source", "operation", "outcome"}),
		latency: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "agg",
			Subsystem: "source_http",
			Name:      "latency_seconds",
			Help:      "Per-source HTTP request latency.",
			Buckets:   []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2, 5},
		}, []string{"source", "operation", "outcome"}),
	}
	reg.MustRegister(m.reqs, m.latency)
	return m
}

// For returns a Metrics bound to `sourceName` — the constructor labels every
// observation by source so dashboards can split across them.
func (m *PromMetrics) For(sourceName string) Metrics {
	return &boundMetrics{m: m, source: sourceName}
}

type boundMetrics struct {
	m      *PromMetrics
	source string
}

func (b *boundMetrics) ObserveRequest(operation, outcome string, latency time.Duration) {
	b.m.reqs.WithLabelValues(b.source, operation, outcome).Inc()
	b.m.latency.WithLabelValues(b.source, operation, outcome).Observe(latency.Seconds())
}

// NoopMetrics is the default when nil is passed. Useful in tests and in the
// boot path before metrics wiring exists.
type NoopMetrics struct{}

func (NoopMetrics) ObserveRequest(string, string, time.Duration) {}

// Compile-time guarantee that boundMetrics + NoopMetrics implement Metrics.
var (
	_ Metrics = (*boundMetrics)(nil)
	_ Metrics = NoopMetrics{}
	_ = sync.Once{}
)
