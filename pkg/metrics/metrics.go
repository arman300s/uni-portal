package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	queueEnqueuedTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "queue_enqueued_total",
			Help: "Total number of tasks enqueued.",
		},
		[]string{"type"},
	)

	queueEnqueueErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "queue_enqueue_errors_total",
			Help: "Total number of enqueue errors.",
		},
		[]string{"type"},
	)

	taskProcessedTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "task_processed_total",
			Help: "Total number of processed tasks.",
		},
		[]string{"type"},
	)

	taskFailedTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "task_failed_total",
			Help: "Total number of failed tasks.",
		},
		[]string{"type"},
	)

	taskDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "task_duration_seconds",
			Help:    "Task processing duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"type", "status"},
	)
)

func init() {
	prometheus.MustRegister(
		httpRequestsTotal,
		httpRequestDuration,
		queueEnqueuedTotal,
		queueEnqueueErrorsTotal,
		taskProcessedTotal,
		taskFailedTotal,
		taskDuration,
	)
}

func ObserveHTTP(method, path, status string, duration time.Duration) {
	httpRequestsTotal.WithLabelValues(method, path, status).Inc()
	httpRequestDuration.WithLabelValues(method, path, status).Observe(duration.Seconds())
}

func IncEnqueue(taskType string, err error) {
	queueEnqueuedTotal.WithLabelValues(taskType).Inc()
	if err != nil {
		queueEnqueueErrorsTotal.WithLabelValues(taskType).Inc()
	}
}

func ObserveTask(taskType string, duration time.Duration, err error) {
	if err != nil {
		taskFailedTotal.WithLabelValues(taskType).Inc()
		taskDuration.WithLabelValues(taskType, "error").Observe(duration.Seconds())
		return
	}
	taskProcessedTotal.WithLabelValues(taskType).Inc()
	taskDuration.WithLabelValues(taskType, "ok").Observe(duration.Seconds())
}
