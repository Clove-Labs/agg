package fanout

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// PromMetrics is the Prometheus-backed Metrics implementation.
type PromMetrics struct {
	perSource  *prometheus.CounterVec
	duration   *prometheus.HistogramVec
	dropped    *prometheus.CounterVec
}

// NewPromMetrics registers the fan-out timeseries on reg.
func NewPromMetrics(reg prometheus.Registerer) *PromMetrics {
	m := &PromMetrics{
		perSource: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "agg",
			Subsystem: "fanout",
			Name:      "source_responses_total",
			Help:      "Per-source fan-out responses by market and outcome (OK / typed-error code).",
		}, []string{"market", "source", "outcome"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "agg",
			Subsystem: "fanout",
			Name:      "duration_seconds",
			Help:      "Wall-clock duration of POST /quote fan-out (parent → ranked).",
			Buckets:   []float64{0.05, 0.1, 0.25, 0.5, 1, 2, 5},
		}, []string{"market"}),
		dropped: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "agg",
			Subsystem: "fanout",
			Name:      "dropped_total",
			Help:      "Sources still in-flight at the fan-out deadline (their responses are discarded).",
		}, []string{"market", "source"}),
	}
	reg.MustRegister(m.perSource, m.duration, m.dropped)
	return m
}

func (m *PromMetrics) ObserveFanout(market, src, outcome string, latency time.Duration) {
	m.perSource.WithLabelValues(market, src, outcome).Inc()
}
func (m *PromMetrics) ObserveDuration(market string, latency time.Duration) {
	m.duration.WithLabelValues(market).Observe(latency.Seconds())
}
func (m *PromMetrics) IncDropped(market, src string) {
	m.dropped.WithLabelValues(market, src).Inc()
}

// Compile-time check.
var _ Metrics = (*PromMetrics)(nil)
