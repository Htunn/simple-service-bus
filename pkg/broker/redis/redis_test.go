package redis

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
	if b.Name() != "redis" {
		t.Errorf("expected name 'redis', got %q", b.Name())
	}
}

func TestNewWithOptions(t *testing.T) {
	b := New(
		WithAddr("redis:6380"),
		WithPassword("secret"),
		WithDB(1),
		WithConsumerGroup("my-group"),
		WithConsumerName("my-consumer"),
		WithMaxLen(10000),
		WithBlockDuration(10*time.Second),
		WithBatchSize(50),
	)
	if b.options.Addr != "redis:6380" {
		t.Errorf("expected custom addr, got %q", b.options.Addr)
	}
	if b.options.Password != "secret" {
		t.Errorf("expected password 'secret', got %q", b.options.Password)
	}
	if b.options.DB != 1 {
		t.Errorf("expected DB 1, got %d", b.options.DB)
	}
	if b.options.ConsumerGroup != "my-group" {
		t.Errorf("expected group 'my-group', got %q", b.options.ConsumerGroup)
	}
	if b.options.ConsumerName != "my-consumer" {
		t.Errorf("expected consumer 'my-consumer', got %q", b.options.ConsumerName)
	}
	if b.options.MaxLen != 10000 {
		t.Errorf("expected maxlen 10000, got %d", b.options.MaxLen)
	}
	if b.options.BatchSize != 50 {
		t.Errorf("expected batch size 50, got %d", b.options.BatchSize)
	}
}

func TestDefaults(t *testing.T) {
	b := New()
	if b.options.Addr != "localhost:6379" {
		t.Errorf("unexpected default addr: %q", b.options.Addr)
	}
	if b.options.ConsumerGroup != "ssb-consumer-group" {
		t.Errorf("unexpected default group: %q", b.options.ConsumerGroup)
	}
	if b.options.BatchSize != 10 {
		t.Errorf("unexpected default batch size: %d", b.options.BatchSize)
	}
	if b.options.BlockDuration != 5*time.Second {
		t.Errorf("unexpected default block duration: %v", b.options.BlockDuration)
	}
}

func TestIsConnected(t *testing.T) {
	b := New()
	if b.IsConnected() {
		t.Fatal("should not be connected initially")
	}
}

func TestConnectFailsWithInvalidAddr(t *testing.T) {
	b := New(WithAddr("invalid-host:9999"))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := b.Connect(ctx)
	if err == nil {
		b.Disconnect(context.Background())
		t.Fatal("expected connection error for invalid addr")
	}
}

func TestPublishWithoutConnection(t *testing.T) {
	b := New()
	msg := message.NewMessage([]byte("test"))
	err := b.Publish(context.Background(), "stream", msg)
	if err == nil {
		t.Fatal("expected error publishing without connection")
	}
}

func TestSubscribeWithoutConnection(t *testing.T) {
	b := New()
	_, err := b.Subscribe(context.Background(), "stream", func(ctx context.Context, msg *message.Message) error {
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
