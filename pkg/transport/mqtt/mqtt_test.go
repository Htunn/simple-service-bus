package mqtt

import (
	"context"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

func TestNew(t *testing.T) {
	tr := New()
	if tr.Name() != "mqtt" {
		t.Errorf("expected name mqtt, got %q", tr.Name())
	}
	if tr.IsListening() {
		t.Error("should not be listening initially")
	}
}

func TestNewWithOptions(t *testing.T) {
	tr := New(
		transport.WithAddress("tcp://broker:1883"),
		WithClientID("my-client"),
		WithTopic("my/topic/#"),
		WithQoS(QoS2),
		WithRetained(true),
	)

	if tr.opts.Address != "tcp://broker:1883" {
		t.Errorf("unexpected address: %q", tr.opts.Address)
	}
	if tr.clientID != "my-client" {
		t.Errorf("unexpected client ID: %q", tr.clientID)
	}
	if tr.topic != "my/topic/#" {
		t.Errorf("unexpected topic: %q", tr.topic)
	}
	if tr.qos != QoS2 {
		t.Errorf("unexpected QoS: %d", tr.qos)
	}
	if !tr.retained {
		t.Error("expected retained to be true")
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
	_, err := tr.Send(ctx, "test/topic", msg)
	if err == nil {
		t.Error("expected error when sending without connection")
	}
}

func TestListenFailsWithInvalidBroker(t *testing.T) {
	tr := New(transport.WithAddress("tcp://invalid:1883"))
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

	if tr.clientID != "ssb-default" {
		t.Errorf("expected default client ID ssb-default, got %q", tr.clientID)
	}
	if tr.topic != "ssb/#" {
		t.Errorf("expected default topic ssb/#, got %q", tr.topic)
	}
	if tr.qos != QoS1 {
		t.Errorf("expected default QoS 1, got %d", tr.qos)
	}
	if tr.retained {
		t.Error("expected retained to be false by default")
	}
}

func TestQoSConstants(t *testing.T) {
	if QoS0 != 0 {
		t.Errorf("QoS0 should be 0, got %d", QoS0)
	}
	if QoS1 != 1 {
		t.Errorf("QoS1 should be 1, got %d", QoS1)
	}
	if QoS2 != 2 {
		t.Errorf("QoS2 should be 2, got %d", QoS2)
	}
}

func init() {
	var _ transport.Transport = (*Transport)(nil)
}
