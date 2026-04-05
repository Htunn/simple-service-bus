package kafka

import (
	"context"
	"testing"
	"time"

	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
)

// Compile-time interface check.
var _ broker.Broker = (*Broker)(nil)

func TestNew(t *testing.T) {
	b := New()
	if b == nil {
		t.Fatal("expected non-nil broker")
	}
	if b.Name() != "kafka" {
		t.Errorf("expected name 'kafka', got %q", b.Name())
	}
}

func TestNewWithOptions(t *testing.T) {
	b := New(
		WithBrokers([]string{"broker1:9092", "broker2:9092"}),
		WithGroupID("my-group"),
		WithMinBytes(100),
		WithMaxBytes(1e6),
		WithCommitInterval(2*time.Second),
		WithStartOffset(-1),
	)
	if len(b.brokers) != 2 {
		t.Errorf("expected 2 brokers, got %d", len(b.brokers))
	}
	if b.options.GroupID != "my-group" {
		t.Errorf("expected group 'my-group', got %q", b.options.GroupID)
	}
	if b.options.MinBytes != 100 {
		t.Errorf("expected min bytes 100, got %d", b.options.MinBytes)
	}
	if b.options.MaxBytes != 1e6 {
		t.Errorf("expected max bytes 1e6, got %v", b.options.MaxBytes)
	}
}

func TestDefaults(t *testing.T) {
	b := New()
	if b.options.GroupID != "ssb-consumer-group" {
		t.Errorf("expected default group 'ssb-consumer-group', got %q", b.options.GroupID)
	}
	if len(b.brokers) != 1 || b.brokers[0] != "localhost:9092" {
		t.Errorf("expected default broker localhost:9092, got %v", b.brokers)
	}
}

func TestIsConnected(t *testing.T) {
	b := New()
	if b.IsConnected() {
		t.Fatal("should not be connected initially")
	}
}

func TestConnectFailsWithInvalidBroker(t *testing.T) {
	b := New(WithBrokers([]string{"invalid-host:9999"}))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := b.Connect(ctx)
	if err == nil {
		b.Disconnect(context.Background())
		t.Fatal("expected connection error for invalid broker")
	}
}

func TestPublishWithoutConnection(t *testing.T) {
	b := New()
	msg := message.NewMessage([]byte("test"))
	err := b.Publish(context.Background(), "topic", msg)
	if err == nil {
		t.Fatal("expected error publishing without connection")
	}
}

func TestSubscribeWithoutConnection(t *testing.T) {
	b := New()
	_, err := b.Subscribe(context.Background(), "topic", func(ctx context.Context, msg *message.Message) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected error subscribing without connection")
	}
}

func TestDisconnectIdempotent(t *testing.T) {
	b := New()
	ctx := context.Background()
	// Disconnect without connecting should be fine.
	if err := b.Disconnect(ctx); err != nil {
		t.Fatalf("disconnect failed: %v", err)
	}
	if err := b.Disconnect(ctx); err != nil {
		t.Fatalf("second disconnect failed: %v", err)
	}
}

func TestUnsubscribeNotFound(t *testing.T) {
	b := New()
	err := b.Unsubscribe(context.Background(), "nonexistent-id")
	if err == nil {
		t.Fatal("expected error unsubscribing with invalid ID")
	}
}

func TestAckNack(t *testing.T) {
	b := New()
	msg := message.NewMessage([]byte("test"))
	if err := b.Ack(context.Background(), msg); err != nil {
		t.Fatalf("Ack failed: %v", err)
	}
	if err := b.Nack(context.Background(), msg); err != nil {
		t.Fatalf("Nack failed: %v", err)
	}
}
