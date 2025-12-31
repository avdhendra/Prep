package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

// Metrics defines the interface for metrics collection.
type Metrics interface {
	IncJobsProcessed()
}

// PrometheusMetrics is a concrete implementation of Metrics.
type PrometheusMetrics struct {
	jobsProcessed prometheus.Counter
}

func NewPrometheusMetrics() *PrometheusMetrics {
	jobsProcessed := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "jobs_processed_total",
			Help: "Total number of jobs processed.",
		},
	)
	prometheus.MustRegister(jobsProcessed)
	return &PrometheusMetrics{jobsProcessed: jobsProcessed}
}

func (m *PrometheusMetrics) IncJobsProcessed() {
	m.jobsProcessed.Inc()
}
