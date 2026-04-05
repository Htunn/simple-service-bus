// Package kafka provides a Kafka transport implementation using segmentio/kafka-go.
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	kafkalib "github.com/segmentio/kafka-go"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

// Transport implements a Kafka transport.
type Transport struct {
	mu        sync.RWMutex
	handler   transport.Handler
	opts      *transport.Options
	reader    *kafkalib.Reader
	writer    *kafkalib.Writer
	listening bool
	done      chan struct{}

	// Kafka-specific options
	topic   string
	groupID string
	brokers []string
}

// New creates a new Kafka transport.
func New(opts ...transport.Option) *Transport {
	options := &transport.Options{
		Address:        "localhost:9092",
		MaxConnections: 1000,
		ReadTimeout:    30000,
		WriteTimeout:   30000,
		Metadata:       make(map[string]interface{}),
	}

	for _, opt := range opts {
		opt(options)
	}

	t := &Transport{
		opts:    options,
		topic:   "ssb-default",
		groupID: "ssb-consumer-group",
		brokers: []string{options.Address},
		done:    make(chan struct{}),
	}

	if v, ok := options.Metadata["topic"].(string); ok {
		t.topic = v
	}
	if v, ok := options.Metadata["group_id"].(string); ok {
		t.groupID = v
	}
	if v, ok := options.Metadata["brokers"].([]string); ok {
		t.brokers = v
	}

	return t
}

// Name returns the transport name.
func (t *Transport) Name() string {
	return "kafka"
}

// Listen connects to Kafka and starts consuming messages from the configured topic.
func (t *Transport) Listen(ctx context.Context, addr string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.listening {
		return fmt.Errorf("kafka transport already listening")
	}

	if addr != "" {
		t.brokers = []string{addr}
	}

	t.reader = kafkalib.NewReader(kafkalib.ReaderConfig{
		Brokers:        t.brokers,
		Topic:          t.topic,
		GroupID:        t.groupID,
		MinBytes:       1,
		MaxBytes:       10e6, // 10 MB
		CommitInterval: time.Second,
		StartOffset:    kafkalib.LastOffset,
	})

	t.writer = &kafkalib.Writer{
		Addr:         kafkalib.TCP(t.brokers...),
		Topic:        t.topic,
		Balancer:     &kafkalib.LeastBytes{},
		WriteTimeout: time.Duration(t.opts.WriteTimeout) * time.Millisecond,
		ReadTimeout:  time.Duration(t.opts.ReadTimeout) * time.Millisecond,
	}

	t.listening = true
	t.done = make(chan struct{})

	go t.consumeLoop(ctx)

	return nil
}

// consumeLoop reads messages from Kafka and passes them to the handler.
func (t *Transport) consumeLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.done:
			return
		default:
		}

		t.mu.RLock()
		reader := t.reader
		t.mu.RUnlock()

		if reader == nil {
			return
		}

		kafkaMsg, err := reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			select {
			case <-t.done:
				return
			default:
				continue
			}
		}

		t.mu.RLock()
		handler := t.handler
		t.mu.RUnlock()

		if handler == nil {
			continue
		}

		msg := kafkaMessageToMessage(kafkaMsg)
		handler(ctx, msg)
	}
}

// Send publishes a message to the Kafka topic.
func (t *Transport) Send(ctx context.Context, endpoint string, msg *message.Message) (*message.Message, error) {
	t.mu.RLock()
	writer := t.writer
	t.mu.RUnlock()

	if writer == nil {
		return nil, fmt.Errorf("kafka transport not connected")
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}

	topic := endpoint
	if topic == "" {
		topic = t.topic
	}

	headers := make([]kafkalib.Header, 0, len(msg.Headers))
	for k, v := range msg.Headers {
		headers = append(headers, kafkalib.Header{
			Key:   k,
			Value: []byte(v),
		})
	}

	kafkaMsg := kafkalib.Message{
		Topic:   topic,
		Key:     []byte(msg.ID),
		Value:   data,
		Headers: headers,
		Time:    msg.Timestamp,
	}

	if err := writer.WriteMessages(ctx, kafkaMsg); err != nil {
		return nil, fmt.Errorf("failed to publish to Kafka topic %s: %w", topic, err)
	}

	return nil, nil
}

// SetHandler sets the message handler.
func (t *Transport) SetHandler(handler transport.Handler) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handler = handler
}

// Close closes the Kafka reader and writer.
func (t *Transport) Close(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.listening {
		return nil
	}

	t.listening = false
	close(t.done)

	var errs []error

	if t.reader != nil {
		if err := t.reader.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close kafka reader: %w", err))
		}
		t.reader = nil
	}

	if t.writer != nil {
		if err := t.writer.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close kafka writer: %w", err))
		}
		t.writer = nil
	}

	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// IsListening returns true if listening.
func (t *Transport) IsListening() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.listening
}

// kafkaMessageToMessage converts a Kafka message to a service bus message.
func kafkaMessageToMessage(km kafkalib.Message) *message.Message {
	var msg message.Message
	if err := json.Unmarshal(km.Value, &msg); err == nil && msg.ID != "" {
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

// WithKafkaTopic sets the Kafka topic.
func WithKafkaTopic(topic string) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["topic"] = topic
	}
}

// WithGroupID sets the Kafka consumer group ID.
func WithGroupID(groupID string) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["group_id"] = groupID
	}
}

// WithBrokers sets the Kafka broker addresses.
func WithBrokers(brokers []string) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["brokers"] = brokers
	}
}
