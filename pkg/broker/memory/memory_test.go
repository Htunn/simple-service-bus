package memory

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestBroker_ConnectDisconnect(t *testing.T) {
	b := New()

	if b.IsConnected() {
		t.Fatal("broker should not be connected initially")
	}

	ctx := context.Background()
	if err := b.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	if !b.IsConnected() {
		t.Fatal("broker should be connected")
	}

	if err := b.Disconnect(ctx); err != nil {
		t.Fatalf("Disconnect failed: %v", err)
	}

	if b.IsConnected() {
		t.Fatal("broker should not be connected after disconnect")
	}
}

func TestBroker_PublishSubscribe(t *testing.T) {
	b := New()
	ctx := context.Background()

	if err := b.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer b.Disconnect(ctx)

	received := make(chan *message.Message, 1)
	handler := func(ctx context.Context, msg *message.Message) error {
		received <- msg
		return nil
	}

	// Subscribe
	subID, err := b.Subscribe(ctx, "test.topic", handler)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	// Publish
	msg := message.NewMessage([]byte("test message"))
	if err := b.Publish(ctx, "test.topic", msg); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Wait for message
	select {
	case receivedMsg := <-received:
		if string(receivedMsg.Body) != "test message" {
			t.Errorf("Expected 'test message', got '%s'", string(receivedMsg.Body))
		}
	case <-time.After(time.Second):
		t.Fatal("Did not receive message within timeout")
	}

	// Unsubscribe
	if err := b.Unsubscribe(ctx, subID); err != nil {
		t.Fatalf("Unsubscribe failed: %v", err)
	}
}

func TestBroker_MultipleSubscribers(t *testing.T) {
	b := New()
	ctx := context.Background()

	if err := b.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer b.Disconnect(ctx)

	var wg sync.WaitGroup
	numSubscribers := 3
	wg.Add(numSubscribers)

	for i := 0; i < numSubscribers; i++ {
		handler := func(ctx context.Context, msg *message.Message) error {
			wg.Done()
			return nil
		}

		_, err := b.Subscribe(ctx, "test.topic", handler)
		if err != nil {
			t.Fatalf("Subscribe failed: %v", err)
		}
	}

	// Publish one message
	msg := message.NewMessage([]byte("broadcast"))
	if err := b.Publish(ctx, "test.topic", msg); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Wait for all subscribers to receive
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(2 * time.Second):
		t.Fatal("Not all subscribers received message")
	}
}

func TestBroker_PublishWithoutSubscribers(t *testing.T) {
	b := New()
	ctx := context.Background()

	if err := b.Connect(ctx); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer b.Disconnect(ctx)

	// Publish to topic with no subscribers should not error
	msg := message.NewMessage([]byte("test"))
	if err := b.Publish(ctx, "empty.topic", msg); err != nil {
		t.Fatalf("Publish to empty topic failed: %v", err)
	}
}

func TestBroker_Name(t *testing.T) {
	b := New()
	if b.Name() != "memory" {
		t.Errorf("Expected name 'memory', got '%s'", b.Name())
	}
}

func TestBroker_Options(t *testing.T) {
	b := New(
		WithBufferSize(50),
		WithMaxSubscribers(100),
	)

	if b.options.BufferSize != 50 {
		t.Errorf("Expected buffer size 50, got %d", b.options.BufferSize)
	}

	if b.options.MaxSubscribers != 100 {
		t.Errorf("Expected max subscribers 100, got %d", b.options.MaxSubscribers)
	}
}
