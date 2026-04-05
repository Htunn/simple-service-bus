package dlq

import (
	"context"
	"fmt"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/broker/memory"
	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestDLQ_SuccessNoDLQ(t *testing.T) {
	broker := memory.New()
	broker.Connect(context.Background())
	defer broker.Disconnect(context.Background())

	cfg := &Config{
		DLQTopic:   "dlq",
		Broker:     broker,
		MaxRetries: 3,
	}

	dlq := New(cfg)
	mw := dlq.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil // Success
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	err := wrapped(context.Background(), msg)
	if err != nil {
		t.Fatalf("Expected success: %v", err)
	}

	// Message should not have DLQ metadata
	if _, ok := msg.Metadata["dlq_reason"]; ok {
		t.Error("Should not have DLQ metadata on success")
	}
}

func TestDLQ_RetryBeforeDLQ(t *testing.T) {
	broker := memory.New()
	broker.Connect(context.Background())
	defer broker.Disconnect(context.Background())

	cfg := &Config{
		DLQTopic:   "dlq",
		Broker:     broker,
		MaxRetries: 2,
	}

	dlq := New(cfg)
	mw := dlq.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return fmt.Errorf("test error")
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))

	// First attempt
	err := wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected error")
	}
	if retryCount, ok := msg.Metadata["retry_count"].(int); !ok || retryCount != 1 {
		t.Errorf("Expected retry_count=1, got %v", msg.Metadata["retry_count"])
	}

	// Second attempt
	err = wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected error")
	}
	if retryCount, ok := msg.Metadata["retry_count"].(int); !ok || retryCount != 2 {
		t.Errorf("Expected retry_count=2, got %v", msg.Metadata["retry_count"])
	}
}

func TestDLQ_SendToDLQAfterMaxRetries(t *testing.T) {
	broker := memory.New()
	broker.Connect(context.Background())
	defer broker.Disconnect(context.Background())

	dlqReceived := make(chan *message.Message, 1)
	_, err := broker.Subscribe(context.Background(), "dlq", func(ctx context.Context, msg *message.Message) error {
		dlqReceived <- msg
		return nil
	})
	if err != nil {
		t.Fatalf("Failed to subscribe to DLQ: %v", err)
	}

	cfg := &Config{
		DLQTopic:   "dlq",
		Broker:     broker,
		MaxRetries: 2,
	}

	dlq := New(cfg)
	mw := dlq.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return fmt.Errorf("persistent error")
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	msg.Headers["Topic"] = "original-topic"

	// Set retry count to max
	msg.Metadata = map[string]interface{}{
		"retry_count": 2,
	}

	err = wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected error")
	}

	// Should have sent to DLQ
	select {
	case dlqMsg := <-dlqReceived:
		if dlqMsg.Headers["X-DLQ-Reason"] != "persistent error" {
			t.Error("Expected DLQ reason header")
		}
		if dlqMsg.Metadata["dlq_original_topic"] != "original-topic" {
			t.Error("Expected original topic in metadata")
		}
	case <-make(chan struct{}):
		// Immediate timeout since publish is synchronous
		t.Fatal("Expected message in DLQ")
	}
}

func TestDLQ_CallbackOnDLQ(t *testing.T) {
	broker := memory.New()
	broker.Connect(context.Background())
	defer broker.Disconnect(context.Background())

	callbackCalled := false
	cfg := &Config{
		DLQTopic:   "dlq",
		Broker:     broker,
		MaxRetries: 0, // Send to DLQ immediately
		OnDLQ: func(msg *message.Message, err error) {
			callbackCalled = true
		},
	}

	dlq := New(cfg)
	mw := dlq.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return fmt.Errorf("test error")
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	_ = wrapped(context.Background(), msg)

	if !callbackCalled {
		t.Error("Expected OnDLQ callback to be called")
	}
}

func TestDLQ_NoBrokerConfigured(t *testing.T) {
	cfg := &Config{
		DLQTopic:   "dlq",
		Broker:     nil, // No broker
		MaxRetries: 0,
	}

	dlq := New(cfg)
	mw := dlq.Middleware()

	handler := func(ctx context.Context, msg *message.Message) error {
		return fmt.Errorf("test error")
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	err := wrapped(context.Background(), msg)

	// Should still return error even if can't send to DLQ
	if err == nil {
		t.Fatal("Expected error")
	}
}
