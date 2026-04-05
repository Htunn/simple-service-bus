// Package mqtt provides MQTT transport implementation for MQTT 3.1.1/5.0 brokers.
package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	pahomqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

// Transport implements MQTT transport.
type Transport struct {
	mu        sync.RWMutex
	handler   transport.Handler
	opts      *transport.Options
	client    pahomqtt.Client
	listening bool
	done      chan struct{}

	// MQTT-specific options
	clientID string
	topic    string
	qos      QoS
	retained bool
}

// New creates a new MQTT transport.
func New(opts ...transport.Option) *Transport {
	options := &transport.Options{
		Address:        "tcp://localhost:1883",
		MaxConnections: 1000,
		ReadTimeout:    30000,
		WriteTimeout:   30000,
		Metadata:       make(map[string]interface{}),
	}

	for _, opt := range opts {
		opt(options)
	}

	t := &Transport{
		opts:     options,
		clientID: "ssb-default",
		topic:    "ssb/#",
		qos:      QoS1,
		retained: false,
		done:     make(chan struct{}),
	}

	if v, ok := options.Metadata["client_id"].(string); ok {
		t.clientID = v
	}
	if v, ok := options.Metadata["topic"].(string); ok {
		t.topic = v
	}
	if v, ok := options.Metadata["qos"].(QoS); ok {
		t.qos = v
	}
	if v, ok := options.Metadata["retained"].(bool); ok {
		t.retained = v
	}

	return t
}

// Name returns the transport name.
func (t *Transport) Name() string {
	return "mqtt"
}

// Listen connects to the MQTT broker and subscribes to the configured topic.
func (t *Transport) Listen(ctx context.Context, addr string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.listening {
		return fmt.Errorf("mqtt transport already listening")
	}

	if addr != "" {
		t.opts.Address = addr
	}

	mqttOpts := pahomqtt.NewClientOptions().
		AddBroker(t.opts.Address).
		SetClientID(t.clientID).
		SetAutoReconnect(true).
		SetCleanSession(true).
		SetConnectTimeout(time.Duration(t.opts.WriteTimeout) * time.Millisecond).
		SetKeepAlive(60 * time.Second).
		SetOrderMatters(false)

	if t.opts.TLSEnabled {
		// TLS configuration can be added here via tls.Config
	}

	mqttOpts.SetDefaultPublishHandler(func(client pahomqtt.Client, mqttMsg pahomqtt.Message) {
		t.mu.RLock()
		handler := t.handler
		t.mu.RUnlock()

		if handler == nil {
			return
		}

		msg := mqttMessageToMessage(mqttMsg)
		handler(ctx, msg)
	})

	client := pahomqtt.NewClient(mqttOpts)
	token := client.Connect()
	token.Wait()
	if err := token.Error(); err != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %w", err)
	}

	// Subscribe to the configured topic
	subToken := client.Subscribe(t.topic, byte(t.qos), func(client pahomqtt.Client, mqttMsg pahomqtt.Message) {
		t.mu.RLock()
		handler := t.handler
		t.mu.RUnlock()

		if handler == nil {
			return
		}

		msg := mqttMessageToMessage(mqttMsg)
		handler(ctx, msg)
	})
	subToken.Wait()
	if err := subToken.Error(); err != nil {
		client.Disconnect(250)
		return fmt.Errorf("failed to subscribe to topic %s: %w", t.topic, err)
	}

	t.client = client
	t.listening = true
	t.done = make(chan struct{})

	return nil
}

// Send publishes a message to an MQTT topic.
func (t *Transport) Send(ctx context.Context, endpoint string, msg *message.Message) (*message.Message, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil || !client.IsConnected() {
		return nil, fmt.Errorf("mqtt transport not connected")
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}

	topic := endpoint
	if topic == "" {
		topic = t.topic
	}

	token := client.Publish(topic, byte(t.qos), t.retained, data)
	token.Wait()
	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("failed to publish to topic %s: %w", topic, err)
	}

	return nil, nil
}

// SetHandler sets the message handler.
func (t *Transport) SetHandler(handler transport.Handler) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handler = handler
}

// Close disconnects from the MQTT broker.
func (t *Transport) Close(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.listening {
		return nil
	}

	t.listening = false
	close(t.done)

	if t.client != nil && t.client.IsConnected() {
		t.client.Unsubscribe(t.topic)
		t.client.Disconnect(250)
		t.client = nil
	}

	return nil
}

// IsListening returns true if listening.
func (t *Transport) IsListening() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.listening
}

// mqttMessageToMessage converts an MQTT message to a service bus message.
func mqttMessageToMessage(mqttMsg pahomqtt.Message) *message.Message {
	// Try to unmarshal as a full service bus message
	var msg message.Message
	if err := json.Unmarshal(mqttMsg.Payload(), &msg); err == nil && msg.ID != "" {
		msg.SetHeader("mqtt_topic", mqttMsg.Topic())
		return &msg
	}

	// Otherwise wrap the raw payload
	m := message.NewMessage(mqttMsg.Payload())
	m.ContentType = "application/octet-stream"
	m.SetHeader("mqtt_topic", mqttMsg.Topic())
	m.Metadata["mqtt_qos"] = mqttMsg.Qos()
	m.Metadata["mqtt_retained"] = mqttMsg.Retained()
	m.Metadata["mqtt_message_id"] = mqttMsg.MessageID()
	return m
}

// QoS represents MQTT Quality of Service levels.
type QoS int

const (
	// QoS0 — At most once delivery.
	QoS0 QoS = 0
	// QoS1 — At least once delivery.
	QoS1 QoS = 1
	// QoS2 — Exactly once delivery.
	QoS2 QoS = 2
)

// PublishOptions configures MQTT publishing.
type PublishOptions struct {
	QoS      QoS
	Retained bool
	Timeout  time.Duration
}

// WithClientID sets the MQTT client ID.
func WithClientID(id string) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["client_id"] = id
	}
}

// WithTopic sets the MQTT subscription topic.
func WithTopic(topic string) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["topic"] = topic
	}
}

// WithQoS sets the MQTT quality of service level.
func WithQoS(qos QoS) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["qos"] = qos
	}
}

// WithRetained sets whether published messages should be retained.
func WithRetained(retained bool) transport.Option {
	return func(o *transport.Options) {
		if o.Metadata == nil {
			o.Metadata = make(map[string]interface{})
		}
		o.Metadata["retained"] = retained
	}
}
