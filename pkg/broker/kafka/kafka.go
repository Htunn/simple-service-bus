// Package kafka provides a Kafka broker adapter using segmentio/kafka-go.
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	kafkalib "github.com/segmentio/kafka-go"

	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
)

// Broker implements the broker.Broker interface for Apache Kafka.
type Broker struct {
	mu            sync.RWMutex
	connected     bool
	brokers       []string
	subscriptions map[string]*subscription
	options       Options
}

type subscription struct {
	id      string
	topic   string
	handler broker.Handler
	reader  *kafkalib.Reader
	cancel  context.CancelFunc
}

// Options configures the Kafka broker.
type Options struct {
	Brokers        []string
	GroupID        string
	MinBytes       int
	MaxBytes       int
	CommitInterval time.Duration
	StartOffset    int64
	WriteTimeout   time.Duration
	ReadTimeout    time.Duration
}

// Option is a functional option for the Kafka broker.
type Option func(*Options)

// WithBrokers sets the Kafka broker addresses.
func WithBrokers(brokers []string) Option {
	return func(o *Options) { o.Brokers = brokers }
}

// WithGroupID sets the consumer group ID.
func WithGroupID(groupID string) Option {
	return func(o *Options) { o.GroupID = groupID }
}

// WithMinBytes sets the minimum batch size for reads.
func WithMinBytes(n int) Option {
	return func(o *Options) { o.MinBytes = n }
}

// WithMaxBytes sets the maximum batch size for reads.
func WithMaxBytes(n int) Option {
	return func(o *Options) { o.MaxBytes = n }
}

// WithCommitInterval sets the offset commit interval.
func WithCommitInterval(d time.Duration) Option {
	return func(o *Options) { o.CommitInterval = d }
}

// WithStartOffset sets the start offset for new consumers.
func WithStartOffset(offset int64) Option {
	return func(o *Options) { o.StartOffset = offset }
}

// New creates a new Kafka broker.
func New(opts ...Option) *Broker {
	options := Options{
		Brokers:        []string{"localhost:9092"},
		GroupID:        "ssb-consumer-group",
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
		StartOffset:    kafkalib.LastOffset,
		WriteTimeout:   10 * time.Second,
		ReadTimeout:    10 * time.Second,
	}
	for _, opt := range opts {
		opt(&options)
	}
	return &Broker{
		brokers:       options.Brokers,
		subscriptions: make(map[string]*subscription),
		options:       options,
	}
}

// Connect establishes a connection to the Kafka cluster.
func (b *Broker) Connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.connected {
		return fmt.Errorf("broker already connected")
	}
	conn, err := kafkalib.DialContext(ctx, "tcp", b.brokers[0])
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka broker %s: %w", b.brokers[0], err)
	}
	conn.Close()
	b.connected = true
	return nil
}

// Disconnect closes all readers and disconnects.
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
		if sub.reader != nil {
			sub.reader.Close()
		}
	}
	b.subscriptions = make(map[string]*subscription)
	b.connected = false
	return nil
}

// Publish publishes a message to a Kafka topic.
func (b *Broker) Publish(ctx context.Context, topic string, msg *message.Message) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.connected {
		return fmt.Errorf("broker not connected")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	headers := make([]kafkalib.Header, 0, len(msg.Headers))
	for k, v := range msg.Headers {
		headers = append(headers, kafkalib.Header{Key: k, Value: []byte(v)})
	}
	w := &kafkalib.Writer{
		Addr:         kafkalib.TCP(b.brokers...),
		Topic:        topic,
		Balancer:     &kafkalib.LeastBytes{},
		WriteTimeout: b.options.WriteTimeout,
	}
	defer w.Close()
	return w.WriteMessages(ctx, kafkalib.Message{
		Key:     []byte(msg.ID),
		Value:   data,
		Headers: headers,
		Time:    msg.Timestamp,
	})
}

// Subscribe subscribes to a Kafka topic.
func (b *Broker) Subscribe(ctx context.Context, topic string, handler broker.Handler) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.connected {
		return "", fmt.Errorf("broker not connected")
	}
	subID := uuid.New().String()
	subCtx, cancel := context.WithCancel(context.Background())
	reader := kafkalib.NewReader(kafkalib.ReaderConfig{
		Brokers:        b.brokers,
		Topic:          topic,
		GroupID:        b.options.GroupID,
		MinBytes:       b.options.MinBytes,
		MaxBytes:       b.options.MaxBytes,
		CommitInterval: b.options.CommitInterval,
		StartOffset:    b.options.StartOffset,
	})
	sub := &subscription{
		id:      subID,
		topic:   topic,
		handler: handler,
		reader:  reader,
		cancel:  cancel,
	}
	b.subscriptions[subID] = sub
	go b.consumeLoop(subCtx, sub)
	return subID, nil
}

// consumeLoop reads messages from Kafka and dispatches to the handler.
func (b *Broker) consumeLoop(ctx context.Context, sub *subscription) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		km, err := sub.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			continue
		}
		msg := kafkaMessageToMessage(km)
		if err := sub.handler(ctx, msg); err != nil {
			continue
		}
	}
}

// Unsubscribe removes a Kafka subscription.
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
	if sub.reader != nil {
		sub.reader.Close()
	}
	delete(b.subscriptions, subscriptionID)
	return nil
}

// Ack acknowledges a message (handled by consumer group commit).
func (b *Broker) Ack(ctx context.Context, msg *message.Message) error {
	return nil
}

// Nack indicates processing failure (Kafka retries via consumer group rebalance).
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
	return "kafka"
}

// kafkaMessageToMessage converts a Kafka message to a service bus message.
func kafkaMessageToMessage(km kafkalib.Message) *message.Message {
	var msg message.Message
	if err := json.Unmarshal(km.Value, &msg); err == nil && msg.ID != "" {
		if msg.Metadata == nil {
			msg.Metadata = make(map[string]interface{})
		}
		msg.Metadata["kafka_topic"] = km.Topic
		msg.Metadata["kafka_partition"] = km.Partition
		msg.Metadata["kafka_offset"] = km.Offset
		return &msg
	}
	m := message.NewMessage(km.Value)
	m.ContentType = "application/octet-stream"
	for _, h := range km.Headers {
		m.SetHeader(h.Key, string(h.Value))
	}
	m.Metadata["kafka_topic"] = km.Topic
	m.Metadata["kafka_partition"] = km.Partition
	m.Metadata["kafka_offset"] = km.Offset
	m.Metadata["kafka_key"] = string(km.Key)
	m.Timestamp = km.Time
	return m
}
