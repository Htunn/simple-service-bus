package rabbitmq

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
	if b.Name() != "rabbitmq" {
		t.Errorf("expected name 'rabbitmq', got %q", b.Name())
	}
}

func TestNewWithOptions(t *testing.T) {
	b := New(
		WithURL("amqp://user:pass@remote:5672/vhost"),
		WithExchange("custom.exchange"),
		WithExchangeType("direct"),
		WithDurable(false),
		WithAutoDelete(true),
		WithPrefetchCount(50),
	)
	if b.options.URL != "amqp://user:pass@remote:5672/vhost" {
		t.Errorf("expected custom URL, got %q", b.options.URL)
	}
	if b.options.Exchange != "custom.exchange" {
		t.Errorf("expected custom exchange, got %q", b.options.Exchange)
	}
	if b.options.ExchangeType != "direct" {
		t.Errorf("expected direct exchange type, got %q", b.options.ExchangeType)
	}
	if b.options.Durable {
		t.Error("expected non-durable")
	}
	if !b.options.AutoDelete {
		t.Error("expected auto-delete")
	}
	if b.options.PrefetchCount != 50 {
		t.Errorf("expected prefetch 50, got %d", b.options.PrefetchCount)
	}
}

func TestDefaults(t *testing.T) {
	b := New()
	if b.options.URL != "amqp://guest:guest@localhost:5672/" {
		t.Errorf("unexpected default URL: %q", b.options.URL)
	}
	if b.options.Exchange != "ssb.exchange" {
		t.Errorf("unexpected default exchange: %q", b.options.Exchange)
	}
	if b.options.ExchangeType != "topic" {
		t.Errorf("unexpected default exchange type: %q", b.options.ExchangeType)
	}
	if !b.options.Durable {
		t.Error("expected default durable=true")
	}
	if b.options.PrefetchCount != 10 {
		t.Errorf("unexpected default prefetch: %d", b.options.PrefetchCount)
	}
}

func TestIsConnected(t *testing.T) {
	b := New()
	if b.IsConnected() {
		t.Fatal("should not be connected initially")
	}
}

func TestConnectFailsWithInvalidURL(t *testing.T) {
	b := New(WithURL("amqp://invalid-host:9999/"))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := b.Connect(ctx)
	if err == nil {
		b.Disconnect(context.Background())
		t.Fatal("expected connection error for invalid URL")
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
