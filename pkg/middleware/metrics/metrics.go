// Package metrics provides Prometheus metrics middleware for the service bus.
package metrics

import (
	"context"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
	"github.com/prometheus/client_golang/prometheus"
)

// Config configures the metrics middleware.
type Config struct {
	// Namespace for metrics (e.g., "ssb")
	Namespace string

	// Subsystem for metrics (e.g., "messages")
	Subsystem string

	// Buckets for histogram (durations in seconds)
	Buckets []float64
}

// DefaultConfig returns a default metrics configuration.
func DefaultConfig() *Config {
	return &Config{
		Namespace: "ssb",
		Subsystem: "messages",
		Buckets:   []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0, 5.0},
	}
}

// metricsMiddleware holds the metrics collectors.
type metricsMiddleware struct {
	messagesTotal   *prometheus.CounterVec
	messageDuration *prometheus.HistogramVec
}

// New creates a new metrics middleware with the provided configuration.
func New(cfg *Config) middleware.Middleware {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// Create metrics collectors
	messagesTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: cfg.Namespace,
			Subsystem: cfg.Subsystem,
			Name:      "total",
			Help:      "Total number of messages processed",
		},
		[]string{"status"},
	)

	messageDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: cfg.Namespace,
			Subsystem: cfg.Subsystem,
			Name:      "duration_seconds",
			Help:      "Message processing duration in seconds",
			Buckets:   cfg.Buckets,
		},
		[]string{"status"},
	)

	// Register metrics with default registerer
	prometheus.MustRegister(messagesTotal)
	prometheus.MustRegister(messageDuration)

	m := &metricsMiddleware{
		messagesTotal:   messagesTotal,
		messageDuration: messageDuration,
	}

	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			start := time.Now()

			// Process message
			err := next(ctx, msg)

			// Record metrics
			duration := time.Since(start).Seconds()
			status := "success"
			if err != nil {
				status = "error"
			}

			m.messagesTotal.WithLabelValues(status).Inc()
			m.messageDuration.WithLabelValues(status).Observe(duration)

			return err
		}
	}
}
