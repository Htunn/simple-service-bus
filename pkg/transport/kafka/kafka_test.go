package kafka

import (
	"context"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

func TestNew(t *testing.T) {
	tr := New()
	if tr.Name() != "kafka" {
		t.Errorf("expected name kafka, got %q", tr.Name())
	}
	if tr.IsListening() {
		t.Error("should not be listening initially")
	}
}

func TestNewWithOptions(t *testing.T) {
	tr := New(
		transport.WithAddress("broker1:9092"),
		WithKafkaTopic("my-topic"),
		WithGroupID("my-group"),
		WithBrokers([]string{"broker1:9092", "broker2:9092"}),
	)

	if tr.topic != "my-topic" {
		t.Errorf("unexpected topic: %q", tr.topic)
	}
	if tr.groupID != "my-group" {
		t.Errorf("unexpected group ID: %q", tr.groupID)
	}
	if len(tr.brokers) != 2 {
		t.Errorf("expected 2 brokers, got %d", len(tr.brokers))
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
	_, err := tr.Send(ctx, "test-topic", msg)
	if err == nil {
		t.Error("expected error when sending without connection")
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

	if tr.topic != "ssb-default" {
		t.Errorf("expected default topic ssb-default, got %q", tr.topic)
	}
	if tr.groupID != "ssb-consumer-group" {
		t.Errorf("expected default group ID ssb-consumer-group, got %q", tr.groupID)
	}
	if len(tr.brokers) != 1 || tr.brokers[0] != "localhost:9092" {
		t.Errorf("unexpected default brokers: %v", tr.brokers)
	}
}

func init() {
	var _ transport.Transport = (*Transport)(nil)
}
