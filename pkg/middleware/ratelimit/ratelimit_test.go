package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestRateLimiter_AllowsWithinLimit(t *testing.T) {
	cfg := &Config{
		Rate:  10.0,
		Burst: 10,
	}

	rl := New(cfg)
	mw := rl.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	// Should allow 10 messages (burst capacity)
	for i := 0; i < 10; i++ {
		msg := message.NewMessage([]byte("test"))
		err := wrapped(context.Background(), msg)
		if err != nil {
			t.Fatalf("Message %d should be allowed: %v", i+1, err)
		}
	}
}

func TestRateLimiter_ExceedsLimit(t *testing.T) {
	cfg := &Config{
		Rate:  10.0,
		Burst: 5,
	}

	rl := New(cfg)
	mw := rl.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	// First 5 should succeed
	for i := 0; i < 5; i++ {
		msg := message.NewMessage([]byte("test"))
		err := wrapped(context.Background(), msg)
		if err != nil {
			t.Fatalf("Message %d should be allowed: %v", i+1, err)
		}
	}

	// 6th should fail
	msg := message.NewMessage([]byte("test"))
	err := wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected rate limit error")
	}
}

func TestRateLimiter_PerTopic(t *testing.T) {
	cfg := &Config{
		Rate:     10.0,
		Burst:    2,
		PerTopic: true,
		GetTopicKey: func(msg *message.Message) string {
			return msg.Headers["Topic"]
		},
	}

	rl := New(cfg)
	mw := rl.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	// Consume tokens for topic A
	for i := 0; i < 2; i++ {
		msg := message.NewMessage([]byte("test"))
		msg.Headers["Topic"] = "topicA"
		_ = wrapped(context.Background(), msg)
	}

	// Topic A should be rate limited
	msgA := message.NewMessage([]byte("test"))
	msgA.Headers["Topic"] = "topicA"
	err := wrapped(context.Background(), msgA)
	if err == nil {
		t.Error("Expected topic A to be rate limited")
	}

	// Topic B should still work
	msgB := message.NewMessage([]byte("test"))
	msgB.Headers["Topic"] = "topicB"
	err = wrapped(context.Background(), msgB)
	if err != nil {
		t.Errorf("Topic B should be allowed: %v", err)
	}
}

func TestRateLimiter_TokenRefill(t *testing.T) {
	cfg := &Config{
		Rate:  100.0,
		Burst: 1,
	}

	rl := New(cfg)
	mw := rl.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	// Consume token
	msg := message.NewMessage([]byte("test"))
	_ = wrapped(context.Background(), msg)

	// Should fail immediately
	msg = message.NewMessage([]byte("test"))
	err := wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected rate limit error")
	}

	// Wait for refill
	time.Sleep(15 * time.Millisecond)

	// Should succeed
	msg = message.NewMessage([]byte("test"))
	err = wrapped(context.Background(), msg)
	if err != nil {
		t.Errorf("Expected success after refill: %v", err)
	}
}
