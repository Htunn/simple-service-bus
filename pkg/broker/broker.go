// Package broker defines the message broker abstraction.
package broker

import (
	"context"

	"github.com/htunn/simple-service-bus/pkg/message"
)

// Broker is the interface that message brokers must implement.
// It provides pub/sub functionality for asynchronous messaging.
type Broker interface {
	// Connect establishes a connection to the broker
	Connect(ctx context.Context) error

	// Disconnect closes the connection to the broker
	Disconnect(ctx context.Context) error

	// Publish publishes a message to a topic
	Publish(ctx context.Context, topic string, msg *message.Message) error

	// Subscribe subscribes to a topic with a handler
	// Returns a subscription ID that can be used to unsubscribe
	Subscribe(ctx context.Context, topic string, handler Handler) (string, error)

	// Unsubscribe removes a subscription
	Unsubscribe(ctx context.Context, subscriptionID string) error

	// Ack acknowledges successful processing of a message
	Ack(ctx context.Context, msg *message.Message) error

	// Nack indicates a message could not be processed
	// The message may be redelivered or sent to a dead letter queue
	Nack(ctx context.Context, msg *message.Message) error

	// IsConnected returns true if the broker is connected
	IsConnected() bool

	// Name returns the broker name/type
	Name() string
}

// Handler is a function that processes messages.
// It receives a message and returns an error if processing fails.
type Handler func(ctx context.Context, msg *message.Message) error

// Subscription represents an active subscription to a topic.
type Subscription struct {
	// ID is the unique identifier for this subscription
	ID string

	// Topic is the topic being subscribed to
	Topic string

	// Handler is the message handler function
	Handler Handler

	// Options contains subscription-specific options
	Options SubscriptionOptions
}

// SubscriptionOptions configures subscriber behavior.
type SubscriptionOptions struct {
	// QueueGroup for load balancing (optional)
	// Messages are distributed among subscribers in the same queue group
	QueueGroup string

	// AutoAck enables automatic acknowledgment
	// If false, handler must manually call Ack/Nack
	AutoAck bool

	// MaxInFlight limits concurrent message processing
	MaxInFlight int

	// RetryPolicy defines retry behavior
	RetryPolicy *RetryPolicy
}

// RetryPolicy defines how failed messages should be retried.
type RetryPolicy struct {
	// MaxRetries is the maximum number of retry attempts
	MaxRetries int

	// BackoffMultiplier for exponential backoff (e.g., 2.0 for doubling)
	BackoffMultiplier float64

	// InitialInterval is the initial retry delay
	InitialInterval int64 // milliseconds

	// MaxInterval caps the retry delay
	MaxInterval int64 // milliseconds
}

// PublishOptions configures message publishing behavior.
type PublishOptions struct {
	// Headers to add to the message
	Headers map[string]string

	// Priority for the message (0-9)
	Priority int

	// TTL is the message time-to-live
	TTL int64 // milliseconds

	// PersistMessage ensures the message is persisted to disk
	PersistMessage bool
}

// Option is a functional option for configuring a broker.
type Option func(interface{})
