// Package message provides core message types for the service bus.
package message

import (
	"time"

	"github.com/google/uuid"
)

// Message represents a message in the service bus.
// It contains the payload, metadata, and routing information.
type Message struct {
	// ID is a unique identifier for the message
	ID string

	// Headers contains message metadata as key-value pairs
	Headers map[string]string

	// Body is the message payload
	Body []byte

	// ContentType indicates the format of the body (e.g., "application/json", "application/xml")
	ContentType string

	// Timestamp is when the message was created
	Timestamp time.Time

	// Metadata contains additional information about the message
	Metadata map[string]interface{}
}

// NewMessage creates a new message with generated ID and current timestamp.
func NewMessage(body []byte) *Message {
	return &Message{
		ID:          uuid.New().String(),
		Headers:     make(map[string]string),
		Body:        body,
		ContentType: "application/octet-stream",
		Timestamp:   time.Now().UTC(),
		Metadata:    make(map[string]interface{}),
	}
}

// NewMessageWithID creates a new message with a specific ID.
func NewMessageWithID(id string, body []byte) *Message {
	return &Message{
		ID:          id,
		Headers:     make(map[string]string),
		Body:        body,
		ContentType: "application/octet-stream",
		Timestamp:   time.Now().UTC(),
		Metadata:    make(map[string]interface{}),
	}
}

// Clone creates a deep copy  of the message.
func (m *Message) Clone() *Message {
	clone := &Message{
		ID:          m.ID,
		Headers:     make(map[string]string, len(m.Headers)),
		Body:        make([]byte, len(m.Body)),
		ContentType: m.ContentType,
		Timestamp:   m.Timestamp,
		Metadata:    make(map[string]interface{}, len(m.Metadata)),
	}

	// Copy headers
	for k, v := range m.Headers {
		clone.Headers[k] = v
	}

	// Copy body
	copy(clone.Body, m.Body)

	// Copy metadata (shallow copy for now)
	for k, v := range m.Metadata {
		clone.Metadata[k] = v
	}

	return clone
}

// GetHeader retrieves a header value.
func (m *Message) GetHeader(key string) (string, bool) {
	val, ok := m.Headers[key]
	return val, ok
}

// SetHeader sets a header value.
func (m *Message) SetHeader(key, value string) {
	if m.Headers == nil {
		m.Headers = make(map[string]string)
	}
	m.Headers[key] = value
}

// GetMetadata retrieves metadata by key.
func (m *Message) GetMetadata(key string) (interface{}, bool) {
	val, ok := m.Metadata[key]
	return val, ok
}

// SetMetadata sets metadata by key.
func (m *Message) SetMetadata(key string, value interface{}) {
	if m.Metadata == nil {
		m.Metadata = make(map[string]interface{})
	}
	m.Metadata[key] = value
}

// Envelope wraps a message with routing information.
// This is used for advanced routing scenarios where messages need
// additional context beyond the message itself.
type Envelope struct {
	// Message is the wrapped message
	Message *Message

	// Source is the origin of the message
	Source string

	// Destination is the target endpoint or service
	Destination string

	// CorrelationID is used to correlate related messages
	CorrelationID string

	// ReplyTo specifies where replies should be sent
	ReplyTo string

	// Topic is the message topic/subject
	Topic string

	// Priority indicates message priority (0-9, higher is more important)
	Priority int

	// TTL is the time-to-live for the message
	TTL time.Duration

	// RetryCount tracks how many times delivery has been attempted
	RetryCount int

	// ErrorMessage contains error information if delivery failed
	ErrorMessage string
}

// NewEnvelope creates a new envelope wrapping a message.
func NewEnvelope(msg *Message) *Envelope {
	return &Envelope{
		Message:       msg,
		CorrelationID: msg.ID,
		Priority:      5, // Default medium priority
	}
}

// WithSource sets the source and returns the envelope for chaining.
func (e *Envelope) WithSource(source string) *Envelope {
	e.Source = source
	return e
}

// WithDestination sets the destination and returns the envelope for chaining.
func (e *Envelope) WithDestination(destination string) *Envelope {
	e.Destination = destination
	return e
}

// WithTopic sets the topic and returns the envelope for chaining.
func (e *Envelope) WithTopic(topic string) *Envelope {
	e.Topic = topic
	return e
}

// WithPriority sets the priority and returns the envelope for chaining.
func (e *Envelope) WithPriority(priority int) *Envelope {
	if priority < 0 {
		priority = 0
	}
	if priority > 9 {
		priority = 9
	}
	e.Priority = priority
	return e
}

// WithTTL sets the time-to-live and returns the envelope for chaining.
func (e *Envelope) WithTTL(ttl time.Duration) *Envelope {
	e.TTL = ttl
	return e
}

// WithReplyTo sets the reply-to address and returns the envelope for chaining.
func (e *Envelope) WithReplyTo(replyTo string) *Envelope {
	e.ReplyTo = replyTo
	return e
}

// IsExpired checks if the message has exceeded its TTL.
func (e *Envelope) IsExpired() bool {
	if e.TTL <= 0 {
		return false
	}
	return time.Since(e.Message.Timestamp) > e.TTL
}

// IncrementRetry increments the retry count and returns the new count.
func (e *Envelope) IncrementRetry() int {
	e.RetryCount++
	return e.RetryCount
}
