package bus

import (
	"context"
	"testing"
	"time"

	"github.com/htunn/simple-service-bus/pkg/broker/memory"
	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
	"github.com/htunn/simple-service-bus/pkg/router"
	"github.com/htunn/simple-service-bus/pkg/router/engine"
)

func TestNewBus(t *testing.T) {
	broker := memory.New()
	rtr := engine.New()

	bus := New(&Config{
		Broker: broker,
		Router: rtr,
	})

	if bus == nil {
		t.Fatal("Expected non-nil bus")
	}

	stats := bus.GetStats()
	if stats.TransportCount != 0 {
		t.Errorf("Expected 0 transports, got %d", stats.TransportCount)
	}
}

func TestBusPublishSubscribe(t *testing.T) {
	broker := memory.New()
	rtr := engine.New()

	bus := New(&Config{
		Broker: broker,
		Router: rtr,
	})

	ctx := context.Background()

	// Connect broker
	if err := broker.Connect(ctx); err != nil {
		t.Fatalf("Failed to connect broker: %v", err)
	}
	defer broker.Disconnect(ctx)

	// Subscribe to a topic
	received := make(chan *message.Message, 1)
	handler := func(ctx context.Context, msg *message.Message) error {
		received <- msg
		return nil
	}

	err := bus.Subscribe(ctx, "test.topic", handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	// Publish a message
	msg := message.NewMessage([]byte("test payload"))
	err = bus.Publish(ctx, "test.topic", msg)
	if err != nil {
		t.Fatalf("Failed to publish: %v", err)
	}

	// Wait for message
	select {
	case recvMsg := <-received:
		if string(recvMsg.Body) != "test payload" {
			t.Errorf("Expected payload 'test payload', got '%s'", string(recvMsg.Body))
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

func TestBusMiddleware(t *testing.T) {
	broker := memory.New()
	rtr := engine.New()

	// Create middleware that adds a header
	testMiddleware := func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			msg.Headers["Middleware"] = "executed"
			return next(ctx, msg)
		}
	}

	bus := New(&Config{
		Broker:     broker,
		Router:     rtr,
		Middleware: []middleware.Middleware{testMiddleware},
	})

	ctx := context.Background()

	// Connect broker
	if err := broker.Connect(ctx); err != nil {
		t.Fatalf("Failed to connect broker: %v", err)
	}
	defer broker.Disconnect(ctx)

	// Subscribe to verify middleware execution
	received := make(chan *message.Message, 1)
	handler := func(ctx context.Context, msg *message.Message) error {
		received <- msg
		return nil
	}

	err := bus.Subscribe(ctx, "test.topic", handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	// Publish a message
	msg := message.NewMessage([]byte("test"))
	err = bus.Publish(ctx, "test.topic", msg)
	if err != nil {
		t.Fatalf("Failed to publish: %v", err)
	}

	// Verify middleware was executed
	select {
	case recvMsg := <-received:
		if recvMsg.Headers["Middleware"] != "executed" {
			t.Error("Middleware was not executed")
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

func TestBusUnsubscribe(t *testing.T) {
	broker := memory.New()
	rtr := engine.New()
	bus := New(&Config{
		Broker: broker,
		Router: rtr,
	})

	ctx := context.Background()

	// Connect broker
	if err := broker.Connect(ctx); err != nil {
		t.Fatalf("Failed to connect broker: %v", err)
	}
	defer broker.Disconnect(ctx)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	// Subscribe
	err := bus.Subscribe(ctx, "test.topic", handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	stats := bus.GetStats()
	if stats.SubscriptionCount != 1 {
		t.Errorf("Expected 1 subscription, got %d", stats.SubscriptionCount)
	}

	// Unsubscribe
	err = bus.Unsubscribe("test.topic")
	if err != nil {
		t.Fatalf("Failed to unsubscribe: %v", err)
	}

	stats = bus.GetStats()
	if stats.SubscriptionCount != 0 {
		t.Errorf("Expected 0 subscriptions after unsubscribe, got %d", stats.SubscriptionCount)
	}
}

func TestBusStartStop(t *testing.T) {
	broker := memory.New()
	rtr := engine.New()
	bus := New(&Config{
		Broker: broker,
		Router: rtr,
	})

	ctx := context.Background()

	// Start
	err := bus.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start bus: %v", err)
	}

	stats := bus.GetStats()
	if !stats.Running {
		t.Error("Expected bus to be running")
	}

	// Stop
	err = bus.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop bus: %v", err)
	}

	stats = bus.GetStats()
	if stats.Running {
		t.Error("Expected bus to be stopped")
	}
}

func TestBusRoute(t *testing.T) {
	broker := memory.New()
	rtr := engine.New()

	// Add a route
	route := &router.Route{
		ID:           "test-route",
		Name:         "Test Route",
		Description:  "Route test messages",
		Condition:    &router.AlwaysCondition{},
		Destinations: []string{"destination.queue"},
		Priority:     10,
		Enabled:      true,
	}

	err := rtr.AddRoute(route)
	if err != nil {
		t.Fatalf("Failed to add route: %v", err)
	}

	bus := New(&Config{
		Broker: broker,
		Router: rtr,
	})

	ctx := context.Background()

	// Connect broker
	if err := broker.Connect(ctx); err != nil {
		t.Fatalf("Failed to connect broker: %v", err)
	}
	defer broker.Disconnect(ctx)

	// Subscribe to destination
	received := make(chan *message.Message, 1)
	handler := func(ctx context.Context, msg *message.Message) error {
		received <- msg
		return nil
	}

	err = bus.Subscribe(ctx, "destination.queue", handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	// Start bus to enable routing
	err = bus.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start bus: %v", err)
	}
	defer bus.Stop(ctx)

	// Publish to an incoming topic that will be routed
	msg := message.NewMessage([]byte("routed message"))
	env := message.NewEnvelope(msg)

	// Manually trigger routing (in real scenario this happens via transport)
	results, err := rtr.Route(ctx, env)
	if err != nil {
		t.Fatalf("Failed to route: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 route result, got %d", len(results))
	}

	if results[0].Destination != "destination.queue" {
		t.Errorf("Expected destination 'destination.queue', got '%s'", results[0].Destination)
	}
}

func TestBusGetStats(t *testing.T) {
	broker := memory.New()
	rtr := engine.New()
	bus := New(&Config{
		Broker: broker,
		Router: rtr,
	})

	stats := bus.GetStats()

	if stats.TransportCount != 0 {
		t.Errorf("Expected 0 transports, got %d", stats.TransportCount)
	}

	if stats.TransformerCount != 0 {
		t.Errorf("Expected 0 transformers, got %d", stats.TransformerCount)
	}

	if stats.SubscriptionCount != 0 {
		t.Errorf("Expected 0 subscriptions, got %d", stats.SubscriptionCount)
	}

	if stats.Running {
		t.Error("Expected bus not to be running initially")
	}
}
