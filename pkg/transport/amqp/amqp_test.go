package amqp

import (
	"context"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

func TestNew(t *testing.T) {
	tr := New()
	if tr.Name() != "amqp" {
		t.Errorf("expected name amqp, got %q", tr.Name())
	}
	if tr.IsListening() {
		t.Error("should not be listening initially")
	}
}

func TestNewWithOptions(t *testing.T) {
	tr := New(
		transport.WithAddress("amqp://user:pass@broker:5672/vhost"),
		WithExchange("test-exchange"),
		WithQueue("test-queue"),
		WithRoutingKey("test.key"),
		WithAutoAck(true),
	)

	if tr.opts.Address != "amqp://user:pass@broker:5672/vhost" {
		t.Errorf("unexpected address: %q", tr.opts.Address)
	}
	if tr.exchange != "test-exchange" {
		t.Errorf("unexpected exchange: %q", tr.exchange)
	}
	if tr.queue != "test-queue" {
		t.Errorf("unexpected queue: %q", tr.queue)
	}
	if tr.routingKey != "test.key" {
		t.Errorf("unexpected routing key: %q", tr.routingKey)
	}
	if !tr.autoAck {
		t.Error("expected autoAck to be true")
	}
}

func TestSetHandler(t *testing.T) {
	tr := New()
	tr.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		return nil, nil
	})

	if tr.handler == nil {
		t.Error("handler should be set")
	}
}

func TestSendWithoutConnection(t *testing.T) {
	tr := New()
	ctx := context.Background()

	msg := message.NewMessage([]byte("test"))
	_, err := tr.Send(ctx, "test.queue", msg)
	if err == nil {
		t.Error("expected error when sending without connection")
	}
}

func TestListenFailsWithInvalidBroker(t *testing.T) {
	tr := New(transport.WithAddress("amqp://invalid:5672/"))
	ctx := context.Background()

	err := tr.Listen(ctx, "")
	if err == nil {
		t.Error("expected error when connecting to invalid broker")
	}
}

func TestCloseIdempotent(t *testing.T) {
	tr := New()
	ctx := context.Background()

	if err := tr.Close(ctx); err != nil {
		t.Fatalf("Close on unstarted transport failed: %v", err)
	}
}

func TestDefaults(t *testing.T) {
	tr := New()

	if tr.exchange != "" {
		t.Errorf("expected empty default exchange, got %q", tr.exchange)
	}
	if tr.queue != "ssb.default" {
		t.Errorf("expected default queue ssb.default, got %q", tr.queue)
	}
	if tr.routingKey != "ssb.default" {
		t.Errorf("expected default routing key ssb.default, got %q", tr.routingKey)
	}
	if tr.autoAck {
		t.Error("expected autoAck to be false by default")
	}
}

func init() {
	var _ transport.Transport = (*Transport)(nil)
}
