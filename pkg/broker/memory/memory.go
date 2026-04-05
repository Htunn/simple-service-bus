// Package memory provides an in-memory broker implementation.
package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
)

// Broker implements an in-memory message broker using Go channels.
type Broker struct {
	mu            sync.RWMutex
	connected     bool
	subscriptions map[string]*subscription
	topics        map[string][]chan *message.Message
	options       Options
}

// subscription holds subscription state.
type subscription struct {
	id          string
	topic       string
	handler     broker.Handler
	ch          chan *message.Message
	cancel      context.CancelFunc
	queueGroup  string
	autoAck     bool
	maxInFlight int
}

// Options configures the in-memory broker.
type Options struct {
	// BufferSize for topic channels
	BufferSize int
	// MaxSubscribers per topic
	MaxSubscribers int
}

// New creates a new in-memory broker.
func New(opts ...Option) *Broker {
	options := Options{
		BufferSize:     100,
		MaxSubscribers: 1000,
	}

	for _, opt := range opts {
		opt(&options)
	}

	return &Broker{
		subscriptions: make(map[string]*subscription),
		topics:        make(map[string][]chan *message.Message),
		options:       options,
	}
}

// Option is a functional option for the broker.
type Option func(*Options)

// WithBufferSize sets the channel buffer size.
func WithBufferSize(size int) Option {
	return func(o *Options) {
		o.BufferSize = size
	}
}

// WithMaxSubscribers sets the maximum subscribers per topic.
func WithMaxSubscribers(max int) Option {
	return func(o *Options) {
		o.MaxSubscribers = max
	}
}

// Connect establishes a connection (no-op for in-memory).
func (b *Broker) Connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.connected {
		return fmt.Errorf("broker already connected")
	}

	b.connected = true
	return nil
}

// Disconnect closes the connection and cleans up resources.
func (b *Broker) Disconnect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.connected {
		return nil
	}

	// Cancel all subscriptions
	for _, sub := range b.subscriptions {
		if sub.cancel != nil {
			sub.cancel()
		}
		close(sub.ch)
	}

	// Close all topic channels
	for _, channels := range b.topics {
		for _, ch := range channels {
			select {
			case <-ch:
			default:
				close(ch)
			}
		}
	}

	b.subscriptions = make(map[string]*subscription)
	b.topics = make(map[string][]chan *message.Message)
	b.connected = false

	return nil
}

// Publish publishes a message to a topic.
func (b *Broker) Publish(ctx context.Context, topic string, msg *message.Message) error {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if !b.connected {
		return fmt.Errorf("broker not connected")
	}

	channels, exists := b.topics[topic]
	if !exists || len(channels) == 0 {
		// No subscribers, message is dropped (fire-and-forget)
		return nil
	}

	// Clone message for each subscriber
	for _, ch := range channels {
		msgCopy := &message.Message{
			ID:          msg.ID,
			Headers:     make(map[string]string),
			Body:        make([]byte, len(msg.Body)),
			ContentType: msg.ContentType,
			Timestamp:   msg.Timestamp,
			Metadata:    make(map[string]interface{}),
		}
		copy(msgCopy.Body, msg.Body)
		for k, v := range msg.Headers {
			msgCopy.Headers[k] = v
		}
		for k, v := range msg.Metadata {
			msgCopy.Metadata[k] = v
		}

		select {
		case ch <- msgCopy:
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
			// Subscriber too slow, drop message
			continue
		}
	}

	return nil
}

// Subscribe subscribes to a topic with a handler.
func (b *Broker) Subscribe(ctx context.Context, topic string, handler broker.Handler) (string, error) {
	return b.SubscribeWithOptions(ctx, topic, handler, broker.SubscriptionOptions{
		AutoAck:     true,
		MaxInFlight: 1,
	})
}

// SubscribeWithOptions subscribes with custom options.
func (b *Broker) SubscribeWithOptions(ctx context.Context, topic string, handler broker.Handler, opts broker.SubscriptionOptions) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.connected {
		return "", fmt.Errorf("broker not connected")
	}

	// Check max subscribers
	if len(b.topics[topic]) >= b.options.MaxSubscribers {
		return "", fmt.Errorf("max subscribers reached for topic %s", topic)
	}

	// Create subscription
	subID := uuid.New().String()
	ch := make(chan *message.Message, b.options.BufferSize)
	subCtx, cancel := context.WithCancel(context.Background())

	sub := &subscription{
		id:          subID,
		topic:       topic,
		handler:     handler,
		ch:          ch,
		cancel:      cancel,
		queueGroup:  opts.QueueGroup,
		autoAck:     opts.AutoAck,
		maxInFlight: opts.MaxInFlight,
	}

	b.subscriptions[subID] = sub

	// Add channel to topic
	if b.topics[topic] == nil {
		b.topics[topic] = make([]chan *message.Message, 0)
	}
	b.topics[topic] = append(b.topics[topic], ch)

	// Start message processor
	go b.processMessages(subCtx, sub)

	return subID, nil
}

// processMessages processes messages for a subscription.
func (b *Broker) processMessages(ctx context.Context, sub *subscription) {
	semaphore := make(chan struct{}, sub.maxInFlight)

	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-sub.ch:
			if !ok {
				return
			}

			// Acquire semaphore
			semaphore <- struct{}{}

			go func(m *message.Message) {
				defer func() { <-semaphore }()

				err := sub.handler(ctx, m)
				if err != nil && sub.autoAck {
					// Auto-ack failed, could log or retry here
					_ = err
				}
			}(msg)
		}
	}
}

// Unsubscribe removes a subscription.
func (b *Broker) Unsubscribe(ctx context.Context, subscriptionID string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	sub, exists := b.subscriptions[subscriptionID]
	if !exists {
		return fmt.Errorf("subscription %s not found", subscriptionID)
	}

	// Cancel subscription context
	if sub.cancel != nil {
		sub.cancel()
	}

	// Remove channel from topic
	if channels, ok := b.topics[sub.topic]; ok {
		newChannels := make([]chan *message.Message, 0, len(channels)-1)
		for _, ch := range channels {
			if ch != sub.ch {
				newChannels = append(newChannels, ch)
			}
		}
		if len(newChannels) > 0 {
			b.topics[sub.topic] = newChannels
		} else {
			delete(b.topics, sub.topic)
		}
	}

	// Close channel
	close(sub.ch)

	// Remove subscription
	delete(b.subscriptions, subscriptionID)

	return nil
}

// Ack acknowledges successful processing (no-op for in-memory).
func (b *Broker) Ack(ctx context.Context, msg *message.Message) error {
	return nil
}

// Nack indicates processing failure (no-op for in-memory).
func (b *Broker) Nack(ctx context.Context, msg *message.Message) error {
	return nil
}

// IsConnected returns true if connected.
func (b *Broker) IsConnected() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.connected
}

// Name returns the broker name.
func (b *Broker) Name() string {
	return "memory"
}
