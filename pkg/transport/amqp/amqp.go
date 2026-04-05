// Package amqp provides AMQP 0-9-1 transport implementation for RabbitMQ and compatible brokers.
package amqp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	amqplib "github.com/rabbitmq/amqp091-go"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

// Transport implements AMQP transport.
type Transport struct {
	mu        sync.RWMutex
	handler   transport.Handler
	opts      *transport.Options
	conn      *amqplib.Connection
	channel   *amqplib.Channel
	listening bool
	done      chan struct{}

	// AMQP-specific options
	exchange   string
	queue      string
	routingKey string
	autoAck    bool
}

// New creates a new AMQP transport.
func New(opts ...transport.Option) *Transport {
	options := &transport.Options{
		Address:        "amqp://guest:guest@localhost:5672/",
		MaxConnections: 1000,
		ReadTimeout:    30000,
		WriteTimeout:   30000,
		Metadata:       make(map[string]interface{}),
	}

	for _, opt := range opts {
		opt(options)
	}

	t := &Transport{
		opts:       options,
		exchange:   "",
		queue:      "ssb.default",
		routingKey: "ssb.default",
		autoAck:    false,
		done:       make(chan struct{}),
	}

	if v, ok := options.Metadata["exchange"].(string); ok {
		t.exchange = v
	}
	if v, ok := options.Metadata["queue"].(string); ok {
		t.queue = v
	}
	if v, ok := options.Metadata["routing_key"].(string); ok {
		t.routingKey = v
	}
	if v, ok := options.Metadata["auto_ack"].(bool); ok {
		t.autoAck = v
	}

	return t
}

// Name returns the transport name.
func (t *Transport) Name() string {
	return "amqp"
}

// Listen connects to the AMQP broker and starts consuming messages.
func (t *Transport) Listen(ctx context.Context, addr string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.listening {
		return fmt.Errorf("amqp transport already listening")
	}

	if addr != "" {
		t.opts.Address = addr
	}

	conn, err := amqplib.Dial(t.opts.Address)
	if err != nil {
		return fmt.Errorf("failed to connect to AMQP broker: %w", err)
	}
	t.conn = conn

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}
	t.channel = ch

	// Declare the queue
	_, err = ch.QueueDeclare(
		t.queue, // name
		true,    // durable
		false,   // auto-delete
		false,   // exclusive
		false,   // no-wait
		nil,     // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// If exchange is specified, declare and bind
	if t.exchange != "" {
		err = ch.ExchangeDeclare(
			t.exchange, // name
			"topic",    // type
			true,       // durable
			false,      // auto-deleted
			false,      // internal
			false,      // no-wait
			nil,        // arguments
		)
		if err != nil {
			ch.Close()
			conn.Close()
			return fmt.Errorf("failed to declare exchange: %w", err)
		}

		err = ch.QueueBind(
			t.queue,      // queue name
			t.routingKey, // routing key
			t.exchange,   // exchange
			false,        // no-wait
			nil,          // arguments
		)
		if err != nil {
			ch.Close()
			conn.Close()
			return fmt.Errorf("failed to bind queue: %w", err)
		}
	}

	msgs, err := ch.Consume(
		t.queue,   // queue
		"",        // consumer tag (auto-generated)
		t.autoAck, // auto-ack
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	t.listening = true
	t.done = make(chan struct{})

	go t.consumeLoop(ctx, msgs)

	return nil
}

// consumeLoop processes incoming AMQP deliveries.
func (t *Transport) consumeLoop(ctx context.Context, msgs <-chan amqplib.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.done:
			return
		case delivery, ok := <-msgs:
			if !ok {
				return
			}

			t.mu.RLock()
			handler := t.handler
			t.mu.RUnlock()

			if handler == nil {
				if !t.autoAck {
					delivery.Nack(false, true)
				}
				continue
			}

			msg := deliveryToMessage(delivery)

			_, err := handler(ctx, msg)
			if err != nil {
				if !t.autoAck {
					delivery.Nack(false, true)
				}
				continue
			}

			if !t.autoAck {
				delivery.Ack(false)
			}
		}
	}
}

// Send publishes a message to the AMQP broker.
func (t *Transport) Send(ctx context.Context, endpoint string, msg *message.Message) (*message.Message, error) {
	t.mu.RLock()
	ch := t.channel
	t.mu.RUnlock()

	if ch == nil {
		return nil, fmt.Errorf("amqp transport not connected")
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}

	exchange := t.exchange
	routingKey := endpoint
	if routingKey == "" {
		routingKey = t.routingKey
	}

	publishing := amqplib.Publishing{
		ContentType:  "application/json",
		Body:         data,
		MessageId:    msg.ID,
		Timestamp:    msg.Timestamp,
		DeliveryMode: amqplib.Persistent,
		Headers:      amqplib.Table{},
	}

	for k, v := range msg.Headers {
		publishing.Headers[k] = v
	}

	timeout := time.Duration(t.opts.WriteTimeout) * time.Millisecond
	pubCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	err = ch.PublishWithContext(pubCtx,
		exchange,   // exchange
		routingKey, // routing key
		false,      // mandatory
		false,      // immediate
		publishing,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to publish message: %w", err)
	}

	return nil, nil
}

// SetHandler sets the message handler.
func (t *Transport) SetHandler(handler transport.Handler) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handler = handler
}

// Close closes the AMQP connection.
func (t *Transport) Close(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.listening {
		return nil
	}

	t.listening = false
	close(t.done)

	var errs []error

	if t.channel != nil {
		if err := t.channel.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close channel: %w", err))
		}
		t.channel = nil
	}

	if t.conn != nil {
		if err := t.conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close connection: %w", err))
		}
		t.conn = nil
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

// deliveryToMessage converts an AMQP delivery to a service bus message.
func deliveryToMessage(d amqplib.Delivery) *message.Message {
	msg := &message.Message{
		ID:          d.MessageId,
		Headers:     make(map[string]string),
		ContentType: d.ContentType,
		Timestamp:   d.Timestamp,
		Metadata:    make(map[string]interface{}),
	}

	// Try to unmarshal the body as a full message first
	var parsed message.Message
	if err := json.Unmarshal(d.Body, &parsed); err == nil && parsed.ID != "" {
		return &parsed
	}

	// Otherwise use the raw body
	msg.Body = d.Body

	for k, v := range d.Headers {
		if s, ok := v.(string); ok {
			msg.Headers[k] = s
		}
	}

	msg.Metadata["amqp_exchange"] = d.Exchange
	msg.Metadata["amqp_routing_key"] = d.RoutingKey
	msg.Metadata["amqp_consumer_tag"] = d.ConsumerTag

	return msg
}

// PublishOptions configures AMQP publishing.
type PublishOptions struct {
	Exchange   string
	RoutingKey string
	Mandatory  bool
	Immediate  bool
	Headers    map[string]interface{}
}

// ConsumeOptions configures AMQP consuming.
type ConsumeOptions struct {
	Queue     string
	Consumer  string
	AutoAck   bool
	Exclusive bool
	NoLocal   bool
	NoWait    bool
	Args      map[string]interface{}
}

// WithExchange sets the AMQP exchange.
func WithExchange(exchange string) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["exchange"] = exchange
	}
}

// WithQueue sets the AMQP queue name.
func WithQueue(queue string) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["queue"] = queue
	}
}

// WithRoutingKey sets the AMQP routing key.
func WithRoutingKey(key string) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["routing_key"] = key
	}
}

// WithAutoAck enables automatic message acknowledgment.
func WithAutoAck(autoAck bool) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["auto_ack"] = autoAck
	}
}
