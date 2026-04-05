// Package rabbitmq provides a RabbitMQ broker adapter using AMQP 0-9-1.
package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	amqplib "github.com/rabbitmq/amqp091-go"

	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
)

// Broker implements the broker.Broker interface for RabbitMQ via AMQP 0-9-1.
type Broker struct {
	mu            sync.RWMutex
	conn          *amqplib.Connection
	channel       *amqplib.Channel
	subscriptions map[string]*subscription
	options       Options
}

type subscription struct {
	id       string
	topic    string
	queue    string
	handler  broker.Handler
	cancel   context.CancelFunc
	autoAck  bool
	consumer string
}

// Options configures the RabbitMQ broker.
type Options struct {
	URL            string
	Exchange       string
	ExchangeType   string
	Durable        bool
	AutoDelete     bool
	PrefetchCount  int
	ReconnectDelay time.Duration
}

// Option is a functional option for the RabbitMQ broker.
type Option func(*Options)

// WithURL sets the AMQP connection URL.
func WithURL(url string) Option {
	return func(o *Options) { o.URL = url }
}

// WithExchange sets the exchange name.
func WithExchange(exchange string) Option {
	return func(o *Options) { o.Exchange = exchange }
}

// WithExchangeType sets the exchange type.
func WithExchangeType(exchangeType string) Option {
	return func(o *Options) { o.ExchangeType = exchangeType }
}

// WithDurable sets the durable flag on queues and exchanges.
func WithDurable(durable bool) Option {
	return func(o *Options) { o.Durable = durable }
}

// WithAutoDelete sets the auto-delete flag.
func WithAutoDelete(autoDelete bool) Option {
	return func(o *Options) { o.AutoDelete = autoDelete }
}

// WithPrefetchCount sets the QoS prefetch count.
func WithPrefetchCount(count int) Option {
	return func(o *Options) { o.PrefetchCount = count }
}

// New creates a new RabbitMQ broker.
func New(opts ...Option) *Broker {
	options := Options{
		URL:            "amqp://guest:guest@localhost:5672/",
		Exchange:       "ssb.exchange",
		ExchangeType:   "topic",
		Durable:        true,
		AutoDelete:     false,
		PrefetchCount:  10,
		ReconnectDelay: 5 * time.Second,
	}
	for _, opt := range opts {
		opt(&options)
	}
	return &Broker{
		subscriptions: make(map[string]*subscription),
		options:       options,
	}
}

// Connect establishes a connection to RabbitMQ and sets up the channel.
func (b *Broker) Connect(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn != nil && !b.conn.IsClosed() {
		return fmt.Errorf("broker already connected")
	}
	conn, err := amqplib.Dial(b.options.URL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ at %s: %w", b.options.URL, err)
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}
	err = ch.ExchangeDeclare(
		b.options.Exchange,
		b.options.ExchangeType,
		b.options.Durable,
		b.options.AutoDelete,
		false, // internal
		false, // no-wait
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("failed to declare exchange %s: %w", b.options.Exchange, err)
	}
	if err := ch.Qos(b.options.PrefetchCount, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("failed to set QoS: %w", err)
	}
	b.conn = conn
	b.channel = ch
	return nil
}

// Disconnect closes the channel, connection, and cleans up subscriptions.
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
	}
	b.subscriptions = make(map[string]*subscription)
	var errs []error
	if b.channel != nil {
		if err := b.channel.Close(); err != nil {
			errs = append(errs, err)
		}
		b.channel = nil
	}
	if b.conn != nil {
		if err := b.conn.Close(); err != nil {
			errs = append(errs, err)
		}
		b.conn = nil
	}
	if len(errs) > 0 {
		return fmt.Errorf("disconnect errors: %v", errs)
	}
	return nil
}

// Publish publishes a message to a topic via the configured exchange.
func (b *Broker) Publish(ctx context.Context, topic string, msg *message.Message) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.conn == nil || b.conn.IsClosed() {
		return fmt.Errorf("broker not connected")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	headers := amqplib.Table{}
	for k, v := range msg.Headers {
		headers[k] = v
	}
	return b.channel.PublishWithContext(ctx,
		b.options.Exchange,
		topic,
		false, // mandatory
		false, // immediate
		amqplib.Publishing{
			ContentType:  msg.ContentType,
			MessageId:    msg.ID,
			Timestamp:    msg.Timestamp,
			Headers:      headers,
			Body:         data,
			DeliveryMode: amqplib.Persistent,
		},
	)
}

// Subscribe subscribes to a topic by creating a queue bound to the exchange.
func (b *Broker) Subscribe(ctx context.Context, topic string, handler broker.Handler) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn == nil || b.conn.IsClosed() {
		return "", fmt.Errorf("broker not connected")
	}
	subID := uuid.New().String()
	queueName := fmt.Sprintf("ssb.%s.%s", topic, subID[:8])
	q, err := b.channel.QueueDeclare(
		queueName,
		b.options.Durable,
		b.options.AutoDelete,
		false, // exclusive
		false, // no-wait
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("failed to declare queue %s: %w", queueName, err)
	}
	err = b.channel.QueueBind(q.Name, topic, b.options.Exchange, false, nil)
	if err != nil {
		return "", fmt.Errorf("failed to bind queue %s: %w", q.Name, err)
	}
	consumerTag := fmt.Sprintf("ssb-consumer-%s", subID[:8])
	deliveries, err := b.channel.Consume(
		q.Name,
		consumerTag,
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("failed to start consuming from %s: %w", q.Name, err)
	}
	subCtx, cancel := context.WithCancel(context.Background())
	sub := &subscription{
		id:       subID,
		topic:    topic,
		queue:    q.Name,
		handler:  handler,
		cancel:   cancel,
		consumer: consumerTag,
	}
	b.subscriptions[subID] = sub
	go b.consumeLoop(subCtx, sub, deliveries)
	return subID, nil
}

// consumeLoop processes deliveries from a queue.
func (b *Broker) consumeLoop(ctx context.Context, sub *subscription, deliveries <-chan amqplib.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-deliveries:
			if !ok {
				return
			}
			msg := deliveryToMessage(d)
			if err := sub.handler(ctx, msg); err != nil {
				d.Nack(false, true)
				continue
			}
			d.Ack(false)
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
	if b.channel != nil {
		b.channel.Cancel(sub.consumer, false)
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
	return b.conn != nil && !b.conn.IsClosed()
}

// Name returns the broker name.
func (b *Broker) Name() string {
	return "rabbitmq"
}

// deliveryToMessage converts an AMQP delivery to a service bus message.
func deliveryToMessage(d amqplib.Delivery) *message.Message {
	var msg message.Message
	if err := json.Unmarshal(d.Body, &msg); err == nil && msg.ID != "" {
		if msg.Metadata == nil {
			msg.Metadata = make(map[string]interface{})
		}
		msg.Metadata["amqp_exchange"] = d.Exchange
		msg.Metadata["amqp_routing_key"] = d.RoutingKey
		msg.Metadata["amqp_delivery_tag"] = d.DeliveryTag
		return &msg
	}
	m := message.NewMessage(d.Body)
	m.ContentType = d.ContentType
	if m.ContentType == "" {
		m.ContentType = "application/octet-stream"
	}
	for k, v := range d.Headers {
		if s, ok := v.(string); ok {
			m.SetHeader(k, s)
		}
	}
	m.Metadata["amqp_exchange"] = d.Exchange
	m.Metadata["amqp_routing_key"] = d.RoutingKey
	m.Metadata["amqp_delivery_tag"] = d.DeliveryTag
	m.Metadata["amqp_message_id"] = d.MessageId
	m.Timestamp = d.Timestamp
	return m
}
