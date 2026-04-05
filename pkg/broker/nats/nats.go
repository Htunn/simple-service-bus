// Package nats provides a NATS/JetStream broker adapter.
package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	natslib "github.com/nats-io/nats.go"

	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
)

// Broker implements the broker.Broker interface for NATS and JetStream.
type Broker struct {
	mu            sync.RWMutex
	conn          *natslib.Conn
	js            natslib.JetStreamContext
	subscriptions map[string]*subscription
	options       Options
}

type subscription struct {
	id     string
	topic  string
	sub    *natslib.Subscription
	jsSub  *natslib.Subscription
	cancel context.CancelFunc
}

// Options configures the NATS broker.
type Options struct {
	URL           string
	Name          string
	Token         string
	MaxReconnects int
	ReconnectWait time.Duration
	UseJetStream  bool
	StreamName    string
}

// Option is a functional option for the NATS broker.
type Option func(*Options)

// WithURL sets the NATS server URL.
func WithURL(url string) Option {
	return func(o *Options) { o.URL = url }
}

// WithName sets the client connection name.
func WithName(name string) Option {
	return func(o *Options) { o.Name = name }
}

// WithToken sets the auth token.
func WithToken(token string) Option {
	return func(o *Options) { o.Token = token }
}

// WithMaxReconnects sets the max reconnection attempts.
func WithMaxReconnects(n int) Option {
	return func(o *Options) { o.MaxReconnects = n }
}

// WithReconnectWait sets the delay between reconnects.
func WithReconnectWait(d time.Duration) Option {
	return func(o *Options) { o.ReconnectWait = d }
}

// WithJetStream enables JetStream mode.
func WithJetStream(streamName string) Option {
	return func(o *Options) {
		o.UseJetStream = true
		o.StreamName = streamName
	}
}

// New creates a new NATS broker.
func New(opts ...Option) *Broker {
	options := Options{
		URL:           natslib.DefaultURL,
		Name:          "ssb-nats-client",
		MaxReconnects: 60,
		ReconnectWait: 2 * time.Second,
		StreamName:    "ssb-stream",
	}
	for _, opt := range opts {
		opt(&options)
	}
	return &Broker{
		subscriptions: make(map[string]*subscription),
		options:       options,
	}
}

// Connect establishes a connection to the NATS server.
func (b *Broker) Connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn != nil && b.conn.IsConnected() {
		return fmt.Errorf("broker already connected")
	}
	natsOpts := []natslib.Option{
		natslib.Name(b.options.Name),
		natslib.MaxReconnects(b.options.MaxReconnects),
		natslib.ReconnectWait(b.options.ReconnectWait),
	}
	if b.options.Token != "" {
		natsOpts = append(natsOpts, natslib.Token(b.options.Token))
	}
	conn, err := natslib.Connect(b.options.URL, natsOpts...)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS at %s: %w", b.options.URL, err)
	}
	b.conn = conn
	if b.options.UseJetStream {
		js, err := conn.JetStream()
		if err != nil {
			conn.Close()
			b.conn = nil
			return fmt.Errorf("failed to create JetStream context: %w", err)
		}
		b.js = js
		_, err = js.AddStream(&natslib.StreamConfig{
			Name:     b.options.StreamName,
			Subjects: []string{b.options.StreamName + ".>"},
			Storage:  natslib.FileStorage,
		})
		if err != nil && err != natslib.ErrStreamNameAlreadyInUse {
			// Not fatal; stream may already exist.
		}
	}
	return nil
}

// Disconnect closes the NATS connection and cleans up subscriptions.
func (b *Broker) Disconnect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn == nil {
		return nil
	}
	for _, sub := range b.subscriptions {
		if sub.cancel != nil {
			sub.cancel()
		}
		if sub.sub != nil {
			sub.sub.Unsubscribe()
		}
		if sub.jsSub != nil {
			sub.jsSub.Unsubscribe()
		}
	}
	b.subscriptions = make(map[string]*subscription)
	b.conn.Close()
	b.conn = nil
	b.js = nil
	return nil
}

// Publish publishes a message to a NATS subject.
func (b *Broker) Publish(ctx context.Context, topic string, msg *message.Message) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.conn == nil || !b.conn.IsConnected() {
		return fmt.Errorf("broker not connected")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	natsMsg := &natslib.Msg{
		Subject: topic,
		Data:    data,
		Header:  natslib.Header{},
	}
	for k, v := range msg.Headers {
		natsMsg.Header.Set(k, v)
	}
	natsMsg.Header.Set("ssb-message-id", msg.ID)
	natsMsg.Header.Set("ssb-content-type", msg.ContentType)
	if b.js != nil {
		_, err = b.js.PublishMsg(natsMsg)
	} else {
		err = b.conn.PublishMsg(natsMsg)
	}
	if err != nil {
		return fmt.Errorf("failed to publish to %s: %w", topic, err)
	}
	return nil
}

// Subscribe subscribes to a NATS subject with a handler.
func (b *Broker) Subscribe(ctx context.Context, topic string, handler broker.Handler) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn == nil || !b.conn.IsConnected() {
		return "", fmt.Errorf("broker not connected")
	}
	subID := uuid.New().String()
	subCtx, cancel := context.WithCancel(context.Background())
	s := &subscription{
		id:     subID,
		topic:  topic,
		cancel: cancel,
	}
	msgHandler := func(natsMsg *natslib.Msg) {
		select {
		case <-subCtx.Done():
			return
		default:
		}
		msg := natsMessageToMessage(natsMsg)
		if err := handler(subCtx, msg); err != nil {
			if natsMsg.Sub != nil && b.js != nil {
				natsMsg.Nak()
			}
			return
		}
		if natsMsg.Sub != nil && b.js != nil {
			natsMsg.Ack()
		}
	}
	var err error
	if b.js != nil {
		s.jsSub, err = b.js.Subscribe(topic, msgHandler, natslib.Durable(subID))
	} else {
		s.sub, err = b.conn.Subscribe(topic, msgHandler)
	}
	if err != nil {
		cancel()
		return "", fmt.Errorf("failed to subscribe to %s: %w", topic, err)
	}
	b.subscriptions[subID] = s
	return subID, nil
}

// Unsubscribe removes a NATS subscription.
func (b *Broker) Unsubscribe(ctx context.Context, subscriptionID string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	sub, exists := b.subscriptions[subscriptionID]
	if !exists {
		return fmt.Errorf("subscription %s not found", subscriptionID)
	}
	if sub.cancel != nil {
		sub.cancel()
	}
	if sub.sub != nil {
		sub.sub.Unsubscribe()
	}
	if sub.jsSub != nil {
		sub.jsSub.Unsubscribe()
	}
	delete(b.subscriptions, subscriptionID)
	return nil
}

// Ack acknowledges a message.
func (b *Broker) Ack(ctx context.Context, msg *message.Message) error {
	return nil
}

// Nack indicates processing failure.
func (b *Broker) Nack(ctx context.Context, msg *message.Message) error {
	return nil
}

// IsConnected returns true if the NATS connection is active.
func (b *Broker) IsConnected() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.conn != nil && b.conn.IsConnected()
}

// Name returns the broker name.
func (b *Broker) Name() string {
	return "nats"
}

// natsMessageToMessage converts a NATS message to a service bus message.
func natsMessageToMessage(nm *natslib.Msg) *message.Message {
	var msg message.Message
	if err := json.Unmarshal(nm.Data, &msg); err == nil && msg.ID != "" {
		if msg.Metadata == nil {
			msg.Metadata = make(map[string]interface{})
		}
		msg.Metadata["nats_subject"] = nm.Subject
		return &msg
	}
	m := message.NewMessage(nm.Data)
	m.ContentType = "application/octet-stream"
	m.Metadata["nats_subject"] = nm.Subject
	if nm.Header != nil {
		for k := range nm.Header {
			m.SetHeader(k, nm.Header.Get(k))
		}
		if ct := nm.Header.Get("ssb-content-type"); ct != "" {
			m.ContentType = ct
		}
	}
	return m
}
