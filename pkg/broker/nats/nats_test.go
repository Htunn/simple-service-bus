package nats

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
	if b.Name() != "nats" {
		t.Errorf("expected name 'nats', got %q", b.Name())
	}
}

func TestNewWithOptions(t *testing.T) {
	b := New(
		WithURL("nats://custom:4222"),
		WithName("test-client"),
		WithToken("secret"),
		WithMaxReconnects(10),
		WithReconnectWait(5*time.Second),
		WithJetStream("my-stream"),
	)
	if b.options.URL != "nats://custom:4222" {
		t.Errorf("expected custom URL, got %q", b.options.URL)
	}
	if b.options.Name != "test-client" {
		t.Errorf("expected name 'test-client', got %q", b.options.Name)
	}
	if b.options.Token != "secret" {
		t.Errorf("expected token 'secret', got %q", b.options.Token)
	}
	if b.options.MaxReconnects != 10 {
		t.Errorf("expected max reconnects 10, got %d", b.options.MaxReconnects)
	}
	if !b.options.UseJetStream {
		t.Error("expected JetStream enabled")
	}
	if b.options.StreamName != "my-stream" {
		t.Errorf("expected stream 'my-stream', got %q", b.options.StreamName)
	}
}

func TestDefaults(t *testing.T) {
	b := New()
	if b.options.URL != "nats://127.0.0.1:4222" {
		t.Errorf("expected default URL, got %q", b.options.URL)
	}
	if b.options.MaxReconnects != 60 {
		t.Errorf("expected 60 max reconnects, got %d", b.options.MaxReconnects)
	}
	if b.options.StreamName != "ssb-stream" {
		t.Errorf("expected default stream name, got %q", b.options.StreamName)
	}
}

func TestIsConnected(t *testing.T) {
	b := New()
	if b.IsConnected() {
		t.Fatal("should not be connected initially")
	}
}

func TestConnectFailsWithInvalidURL(t *testing.T) {
	b := New(WithURL("nats://invalid-host:9999"), WithMaxReconnects(0))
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
