// Package bus provides the core service bus engine that integrates all components.
package bus

import (
	"context"
	"fmt"
	"sync"

	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
	"github.com/htunn/simple-service-bus/pkg/router"
	"github.com/htunn/simple-service-bus/pkg/store"
	"github.com/htunn/simple-service-bus/pkg/transform"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

// Bus is the core service bus that integrates broker, router, transports, and middleware.
type Bus struct {
	mu            sync.RWMutex
	broker        broker.Broker
	router        router.Router
	store         store.Store
	transports    map[string]transport.Transport
	transformers  map[string]transform.Transformer
	middleware    []middleware.Middleware
	running       bool
	subscriptions map[string]context.CancelFunc
}

// Config configures the service bus.
type Config struct {
	Broker     broker.Broker
	Router     router.Router
	Store      store.Store
	Middleware []middleware.Middleware
}

// New creates a new service bus with the given configuration.
func New(cfg *Config) *Bus {
	if cfg == nil {
		cfg = &Config{}
	}

	return &Bus{
		broker:        cfg.Broker,
		router:        cfg.Router,
		store:         cfg.Store,
		transports:    make(map[string]transport.Transport),
		transformers:  make(map[string]transform.Transformer),
		middleware:    cfg.Middleware,
		subscriptions: make(map[string]context.CancelFunc),
	}
}

// RegisterTransport registers a transport with the bus.
func (b *Bus) RegisterTransport(t transport.Transport) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	name := t.Name()
	if _, exists := b.transports[name]; exists {
		return fmt.Errorf("transport %s already registered", name)
	}

	b.transports[name] = t
	t.SetHandler(b.handleIncomingMessage)
	return nil
}

// RegisterTransformer registers a transformer with the bus.
func (b *Bus) RegisterTransformer(t transform.Transformer) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	name := t.Name()
	if _, exists := b.transformers[name]; exists {
		return fmt.Errorf("transformer %s already registered", name)
	}

	b.transformers[name] = t
	return nil
}

// Start starts the service bus and all registered transports.
func (b *Bus) Start(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.running {
		return fmt.Errorf("bus already running")
	}

	for name, t := range b.transports {
		if !t.IsListening() {
			if err := t.Listen(ctx, ""); err != nil {
				return fmt.Errorf("failed to start transport %s: %w", name, err)
			}
		}
	}

	b.running = true
	return nil
}

// Stop stops the service bus and all transports gracefully.
func (b *Bus) Stop(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.running {
		return nil
	}

	for topic, cancel := range b.subscriptions {
		cancel()
		delete(b.subscriptions, topic)
	}

	var errors []error
	for name, t := range b.transports {
		if err := t.Close(ctx); err != nil {
			errors = append(errors, fmt.Errorf("failed to stop transport %s: %w", name, err))
		}
	}

	b.running = false

	if len(errors) > 0 {
		return fmt.Errorf("errors stopping bus: %v", errors)
	}

	return nil
}

// Publish publishes a message to a topic through the broker.
func (b *Bus) Publish(ctx context.Context, topic string, msg *message.Message) error {
	b.mu.RLock()
	broker := b.broker
	mw := b.middleware
	b.mu.RUnlock()

	if broker == nil {
		return fmt.Errorf("no broker configured")
	}

	// Apply middleware
	handler := func(ctx context.Context, msg *message.Message) error {
		return broker.Publish(ctx, topic, msg)
	}

	for i := len(mw) - 1; i >= 0; i-- {
		handler = mw[i](handler)
	}

	return handler(ctx, msg)
}

// Subscribe subscribes to a topic and processes messages with the given handler.
func (b *Bus) Subscribe(ctx context.Context, topic string, handler func(context.Context, *message.Message) error) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.broker == nil {
		return fmt.Errorf("no broker configured")
	}

	if _, exists := b.subscriptions[topic]; exists {
		return fmt.Errorf("already subscribed to topic %s", topic)
	}

	subCtx, cancel := context.WithCancel(ctx)
	b.subscriptions[topic] = cancel

	subID, err := b.broker.Subscribe(subCtx, topic, handler)
	if err != nil {
		cancel()
		delete(b.subscriptions, topic)
		return fmt.Errorf("failed to subscribe: %w", err)
	}

	// Store subscription ID for later unsubscribe
	_ = subID

	return nil
}

// Unsubscribe unsubscribes from a topic.
func (b *Bus) Unsubscribe(topic string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	cancel, exists := b.subscriptions[topic]
	if !exists {
		return fmt.Errorf("not subscribed to topic %s", topic)
	}

	cancel()
	delete(b.subscriptions, topic)
	return nil
}

// handleIncomingMessage processes incoming messages from transports.
func (b *Bus) handleIncomingMessage(ctx context.Context, msg *message.Message) (*message.Message, error) {
	b.mu.RLock()
	router := b.router
	broker := b.broker
	transformers := b.transformers
	b.mu.RUnlock()

	// Apply transformations if content type is supported
	for _, transformer := range transformers {
		if transformer.SupportsContentType(msg.ContentType) {
			transformed, err := transformer.Transform(ctx, msg)
			if err != nil {
				return nil, fmt.Errorf("transformation failed: %w", err)
			}
			msg = transformed
			break
		}
	}

	// Route the message if router is configured
	if router != nil {
		// Wrap message in envelope for routing
		env := message.NewEnvelope(msg)
		results, err := router.Route(ctx, env)
		if err != nil {
			return nil, fmt.Errorf("routing failed: %w", err)
		}

		// Publish to all destination topics
		if broker != nil {
			for _, result := range results {
				for _, dest := range result.Route.Destinations {
					if err := broker.Publish(ctx, dest, msg); err != nil {
						return nil, fmt.Errorf("failed to publish to %s: %w", dest, err)
					}
				}
			}
		}
	}

	return msg, nil
}

// GetTransport returns a registered transport by name.
func (b *Bus) GetTransport(name string) (transport.Transport, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	t, exists := b.transports[name]
	return t, exists
}

// GetTransformer returns a registered transformer by name.
func (b *Bus) GetTransformer(name string) (transform.Transformer, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	t, exists := b.transformers[name]
	return t, exists
}

// IsRunning returns true if the bus is currently running.
func (b *Bus) IsRunning() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.running
}

// Stats returns statistics about the bus.
type Stats struct {
	TransportCount    int
	TransformerCount  int
	SubscriptionCount int
	Running           bool
}

// GetStats returns current bus statistics.
func (b *Bus) GetStats() Stats {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return Stats{
		TransportCount:    len(b.transports),
		TransformerCount:  len(b.transformers),
		SubscriptionCount: len(b.subscriptions),
		Running:           b.running,
	}
}
