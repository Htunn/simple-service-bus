// Package redis provides a Redis Streams broker adapter.
package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	redislib "github.com/redis/go-redis/v9"

	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
)

// Broker implements the broker.Broker interface using Redis Streams.
type Broker struct {
	mu            sync.RWMutex
	client        *redislib.Client
	connected     bool
	subscriptions map[string]*subscription
	options       Options
}

type subscription struct {
	id      string
	stream  string
	handler broker.Handler
	cancel  context.CancelFunc
}

// Options configures the Redis broker.
type Options struct {
	Addr          string
	Password      string
	DB            int
	ConsumerGroup string
	ConsumerName  string
	MaxLen        int64
	BlockDuration time.Duration
	BatchSize     int64
}

// Option is a functional option for the Redis broker.
type Option func(*Options)

// WithAddr sets the Redis server address.
func WithAddr(addr string) Option {
	return func(o *Options) { o.Addr = addr }
}

// WithPassword sets the Redis password.
func WithPassword(password string) Option {
	return func(o *Options) { o.Password = password }
}

// WithDB sets the Redis database number.
func WithDB(db int) Option {
	return func(o *Options) { o.DB = db }
}

// WithConsumerGroup sets the consumer group name.
func WithConsumerGroup(group string) Option {
	return func(o *Options) { o.ConsumerGroup = group }
}

// WithConsumerName sets the consumer name.
func WithConsumerName(name string) Option {
	return func(o *Options) { o.ConsumerName = name }
}

// WithMaxLen sets the maximum stream length.
func WithMaxLen(maxLen int64) Option {
	return func(o *Options) { o.MaxLen = maxLen }
}

// WithBlockDuration sets the XREADGROUP block duration.
func WithBlockDuration(d time.Duration) Option {
	return func(o *Options) { o.BlockDuration = d }
}

// WithBatchSize sets the number of messages read per batch.
func WithBatchSize(n int64) Option {
	return func(o *Options) { o.BatchSize = n }
}

// New creates a new Redis Streams broker.
func New(opts ...Option) *Broker {
	options := Options{
		Addr:          "localhost:6379",
		Password:      "",
		DB:            0,
		ConsumerGroup: "ssb-consumer-group",
		ConsumerName:  "ssb-consumer-" + uuid.New().String()[:8],
		MaxLen:        0,
		BlockDuration: 5 * time.Second,
		BatchSize:     10,
	}
	for _, opt := range opts {
		opt(&options)
	}
	return &Broker{
		subscriptions: make(map[string]*subscription),
		options:       options,
	}
}

// Connect establishes a connection to the Redis server.
func (b *Broker) Connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.connected {
		return fmt.Errorf("broker already connected")
	}
	client := redislib.NewClient(&redislib.Options{
		Addr:     b.options.Addr,
		Password: b.options.Password,
		DB:       b.options.DB,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return fmt.Errorf("failed to connect to Redis at %s: %w", b.options.Addr, err)
	}
	b.client = client
	b.connected = true
	return nil
}

// Disconnect closes the Redis connection and stops all consumers.
func (b *Broker) Disconnect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.connected {
		return nil
	}
	for _, sub := range b.subscriptions {
		if sub.cancel != nil {
			sub.cancel()
		}
	}
	b.subscriptions = make(map[string]*subscription)
	if b.client != nil {
		if err := b.client.Close(); err != nil {
			b.connected = false
			return fmt.Errorf("failed to close Redis connection: %w", err)
		}
		b.client = nil
	}
	b.connected = false
	return nil
}

// Publish publishes a message to a Redis Stream (XADD).
func (b *Broker) Publish(ctx context.Context, topic string, msg *message.Message) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.connected || b.client == nil {
		return fmt.Errorf("broker not connected")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	args := &redislib.XAddArgs{
		Stream: topic,
		Values: map[string]interface{}{
			"id":           msg.ID,
			"data":         string(data),
			"content_type": msg.ContentType,
		},
	}
	if b.options.MaxLen > 0 {
		args.MaxLen = b.options.MaxLen
		args.Approx = true
	}
	_, err = b.client.XAdd(ctx, args).Result()
	if err != nil {
		return fmt.Errorf("failed to publish to stream %s: %w", topic, err)
	}
	return nil
}

// Subscribe subscribes to a Redis Stream using consumer groups (XREADGROUP).
func (b *Broker) Subscribe(ctx context.Context, topic string, handler broker.Handler) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.connected || b.client == nil {
		return "", fmt.Errorf("broker not connected")
	}
	err := b.client.XGroupCreateMkStream(ctx, topic, b.options.ConsumerGroup, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return "", fmt.Errorf("failed to create consumer group: %w", err)
	}
	subID := uuid.New().String()
	subCtx, cancel := context.WithCancel(context.Background())
	sub := &subscription{
		id:      subID,
		stream:  topic,
		handler: handler,
		cancel:  cancel,
	}
	b.subscriptions[subID] = sub
	go b.consumeLoop(subCtx, sub)
	return subID, nil
}

// consumeLoop reads messages from a Redis Stream via XREADGROUP.
func (b *Broker) consumeLoop(ctx context.Context, sub *subscription) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		b.mu.RLock()
		client := b.client
		b.mu.RUnlock()
		if client == nil {
			return
		}
		streams, err := client.XReadGroup(ctx, &redislib.XReadGroupArgs{
			Group:    b.options.ConsumerGroup,
			Consumer: b.options.ConsumerName,
			Streams:  []string{sub.stream, ">"},
			Count:    b.options.BatchSize,
			Block:    b.options.BlockDuration,
		}).Result()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		for _, stream := range streams {
			for _, xMsg := range stream.Messages {
				msg := streamMessageToMessage(xMsg, stream.Stream)
				if err := sub.handler(ctx, msg); err != nil {
					continue
				}
				client.XAck(ctx, sub.stream, b.options.ConsumerGroup, xMsg.ID)
			}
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
	if sub.cancel != nil {
		sub.cancel()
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

// IsConnected returns true if connected.
func (b *Broker) IsConnected() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.connected
}

// Name returns the broker name.
func (b *Broker) Name() string {
	return "redis"
}

// streamMessageToMessage converts a Redis stream message to a service bus message.
func streamMessageToMessage(xm redislib.XMessage, stream string) *message.Message {
	if dataStr, ok := xm.Values["data"].(string); ok {
		var msg message.Message
		if err := json.Unmarshal([]byte(dataStr), &msg); err == nil && msg.ID != "" {
			if msg.Metadata == nil {
				msg.Metadata = make(map[string]interface{})
			}
			msg.Metadata["redis_stream"] = stream
			msg.Metadata["redis_message_id"] = xm.ID
			return &msg
		}
	}
	data, _ := json.Marshal(xm.Values)
	m := message.NewMessage(data)
	m.ContentType = "application/json"
	if ct, ok := xm.Values["content_type"].(string); ok {
		m.ContentType = ct
	}
	if id, ok := xm.Values["id"].(string); ok {
		m.SetHeader("original_id", id)
	}
	m.Metadata["redis_stream"] = stream
	m.Metadata["redis_message_id"] = xm.ID
	return m
}
