package logger

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestNew(t *testing.T) {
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

func TestLoggerMiddleware_ErrorLogging(t *testing.T) {
	cfg := DefaultConfig()
	cfg.LogLevel = slog.LevelDebug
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

	if cfg.Logger == nil {
		t.Error("DefaultConfig() returned nil Logger")
	}

	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("expected LogLevel %v, got %v", slog.LevelInfo, cfg.LogLevel)
	}

	if !cfg.LogHeaders {
		t.Error("expected LogHeaders to be true")
	}

	if cfg.LogBody {
		t.Error("expected LogBody to be false")
	}

	if cfg.MaxBodyLength != 1024 {
		t.Errorf("expected MaxBodyLength 1024, got %d", cfg.MaxBodyLength)
	}
}
