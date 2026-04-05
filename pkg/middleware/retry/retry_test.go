package retry

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestRetry_SuccessFirstAttempt(t *testing.T) {
	cfg := DefaultConfig()
	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	err := wrapped(context.Background(), msg)
	if err != nil {
		t.Fatalf("Expected success: %v", err)
	}

	if _, ok := msg.Metadata["retry_attempt"]; ok {
		t.Error("Should not have retry metadata on first success")
	}
}

func TestRetry_EventualSuccess(t *testing.T) {
	cfg := &Config{
		MaxRetries:     3,
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     100 * time.Millisecond,
		Multiplier:     2.0,
	}
	mw := New(cfg)

	attempts := 0
	handler := func(ctx context.Context, msg *message.Message) error {
		attempts++
		if attempts < 3 {
			return fmt.Errorf("temporary error")
		}
		return nil
	}

	wrapped := mw(handler)
	start := time.Now()
	msg := message.NewMessage([]byte("test"))
	err := wrapped(context.Background(), msg)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Expected eventual success: %v", err)
	}
	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
	if elapsed < 20*time.Millisecond {
		t.Errorf("Expected backoff delays, took %v", elapsed)
	}
	if retries, ok := msg.Metadata["retry_attempt"].(int); !ok || retries != 2 {
		t.Errorf("Expected 2 retries in metadata, got %v", msg.Metadata["retry_attempt"])
	}
}

func TestRetry_MaxRetriesExceeded(t *testing.T) {
	cfg := &Config{
		MaxRetries:     2,
		InitialBackoff: 1 * time.Millisecond,
		MaxBackoff:     10 * time.Millisecond,
		Multiplier:     2.0,
	}
	mw := New(cfg)

	attempts := 0
	handler := func(ctx context.Context, msg *message.Message) error {
		attempts++
		return fmt.Errorf("persistent error")
	}

	wrapped := mw(handler)
	msg := message.NewMessage([]byte("test"))
	err := wrapped(context.Background(), msg)

	if err == nil {
		t.Fatal("Expected error after max retries")
	}
	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}

func TestRetry_ShouldRetryFilter(t *testing.T) {
	cfg := &Config{
		MaxRetries:     3,
		InitialBackoff: 1 * time.Millisecond,
		MaxBackoff:     10 * time.Millisecond,
		Multiplier:     2.0,
		ShouldRetry: func(err error) bool {
			return err.Error() != "permanent error"
		},
	}
	mw := New(cfg)

	attempts := 0
	handler := func(ctx context.Context, msg *message.Message) error {
		attempts++
		return fmt.Errorf("permanent error")
	}

	wrapped := mw(handler)
	msg := message.NewMessage([]byte("test"))
	err := wrapped(context.Background(), msg)

	if err == nil {
		t.Fatal("Expected error")
	}
	if attempts != 1 {
		t.Errorf("Expected 1 attempt (no retries), got %d", attempts)
	}
	if err.Error() != "permanent error" {
		t.Errorf("Expected original error, got: %v", err)
	}
}

func TestRetry_ContextCancellation(t *testing.T) {
	cfg := &Config{
		MaxRetries:     5,
		InitialBackoff: 100 * time.Millisecond,
		MaxBackoff:     1 * time.Second,
		Multiplier:     2.0,
	}
	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return fmt.Errorf("always fails")
	}

	wrapped := mw(handler)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	msg := message.NewMessage([]byte("test"))
	err := wrapped(ctx, msg)

	if err == nil {
		t.Fatal("Expected error")
	}
}

func TestRetry_ExponentialBackoff(t *testing.T) {
	cfg := &Config{
		MaxRetries:     3,
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     50 * time.Millisecond,
		Multiplier:     2.0,
	}
	mw := New(cfg)

	attempts := 0
	handler := func(ctx context.Context, msg *message.Message) error {
		attempts++
		return fmt.Errorf("error")
	}

	wrapped := mw(handler)
	msg := message.NewMessage([]byte("test"))
	start := time.Now()
	_ = wrapped(context.Background(), msg)
	elapsed := time.Since(start)

	if attempts != 4 {
		t.Errorf("Expected 4 attempts, got %d", attempts)
	}
	// Backoff: 10ms + 20ms + 40ms(capped to 50ms) = 80ms minimum
	if elapsed < 70*time.Millisecond {
		t.Errorf("Expected ~80ms with backoff, got %v", elapsed)
	}
}
