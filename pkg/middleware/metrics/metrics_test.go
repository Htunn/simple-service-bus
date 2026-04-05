package metrics

import (
	"context"
	"errors"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/prometheus/client_golang/prometheus"
)

func TestNew(t *testing.T) {
	// Clear default registry metrics
	registry := prometheus.NewRegistry()
	prometheus.DefaultRegisterer = registry

	cfg := DefaultConfig()
	mw := New(cfg)

	if mw == nil {
		t.Fatal("New() returned nil middleware")
	}

	// Test that middleware wraps a handler
	called := false
	handler := func(ctx context.Context, msg *message.Message) error {
		called = true
		return nil
	}

	wrapped := mw(handler)
	msg := message.NewMessage([]byte("test"))

	err := wrapped(context.Background(), msg)
	if err != nil {
		t.Errorf("wrapped handler returned error: %v", err)
	}

	if !called {
		t.Error("wrapped handler did not call next handler")
	}
}

func TestMetricsMiddleware_ErrorTracking(t *testing.T) {
	// Clear default registry metrics
	registry := prometheus.NewRegistry()
	prometheus.DefaultRegisterer = registry

	cfg := DefaultConfig()
	mw := New(cfg)

	expectedErr := errors.New("test error")
	handler := func(ctx context.Context, msg *message.Message) error {
		return expectedErr
	}

	wrapped := mw(handler)
	msg := message.NewMessage([]byte("test"))

	err := wrapped(context.Background(), msg)
	if err != expectedErr {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Namespace != "ssb" {
		t.Errorf("expected Namespace 'ssb', got %q", cfg.Namespace)
	}

	if cfg.Subsystem != "messages" {
		t.Errorf("expected Subsystem 'messages', got %q", cfg.Subsystem)
	}

	if len(cfg.Buckets) == 0 {
		t.Error("expected non-empty Buckets")
	}

	expectedBuckets := []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0, 5.0}
	if len(cfg.Buckets) != len(expectedBuckets) {
		t.Errorf("expected %d buckets, got %d", len(expectedBuckets), len(cfg.Buckets))
	}
}
