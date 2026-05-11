package server

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// PromStatusMetrics is the Prometheus-backed StatusMetrics implementation.
type PromStatusMetrics struct {
	polls *prometheus.CounterVec
	fetch *prometheus.HistogramVec
}

// NewPromStatusMetrics registers the status timeseries on reg.
func NewPromStatusMetrics(reg prometheus.Registerer) *PromStatusMetrics {
	m := &PromStatusMetrics{
		polls: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "agg",
			Subsystem: "status",
			Name:      "polls_total",
			Help:      "GET /quote/:id polls by terminal-status outcome.",
		}, []string{"outcome"}),
		fetch: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "agg",
			Subsystem: "status",
			Name:      "source_fetch_seconds",
			Help:      "Latency of the on-demand source.GetQuote refresh during a status poll.",
			Buckets:   []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2},
		}, []string{"source", "outcome"}),
	}
	reg.MustRegister(m.polls, m.fetch)
	return m
}

func (m *PromStatusMetrics) IncPoll(outcome string) {
	m.polls.WithLabelValues(outcome).Inc()
}
func (m *PromStatusMetrics) ObserveFetch(src, outcome string, latency time.Duration) {
	m.fetch.WithLabelValues(src, outcome).Observe(latency.Seconds())
}

var _ StatusMetrics = (*PromStatusMetrics)(nil)
