// Package transport defines the transport abstraction for different protocols.
package transport

import (
	"context"

	"github.com/htunn/simple-service-bus/pkg/message"
)

// Transport represents a protocol transport (HTTP, gRPC, AMQP, etc.).
type Transport interface {
	// Name returns the transport name/type (e.g., "http", "grpc")
	Name() string
	// Listen starts listening for incoming connections
	Listen(ctx context.Context, addr string) error
	// Send sends a message to an endpoint
	Send(ctx context.Context, endpoint string, msg *message.Message) (*message.Message, error)
	// SetHandler sets the message handler for incoming messages
	SetHandler(handler Handler)
	// Close closes the transport
	Close(ctx context.Context) error
	// IsListening returns true if the transport is actively listening
	IsListening() bool
}

// Handler processes incoming messages and optionally returns a response.
// If the transport supports request/reply (like HTTP), a response can be returned.
// For fire-and-forget transports, return nil.
type Handler func(ctx context.Context, msg *message.Message) (*message.Message, error)

// Server represents a transport server that can handle multiple connections.
type Server interface {
	// Start starts the server
	Start(ctx context.Context) error
	// Stop stops the server gracefully
	Stop(ctx context.Context) error
	// Addr returns the address the server is listening on
	Addr() string
}

// Client represents a transport client for sending messages.
type Client interface {
	// Connect establishes a connection
	Connect(ctx context.Context, addr string) error
	// Send sends a message
	Send(ctx context.Context, msg *message.Message) (*message.Message, error)
	// Close closes the connection
	Close(ctx context.Context) error
}

// Codec handles message encoding/decoding for a transport.
type Codec interface {
	// Encode encodes a message to bytes
	Encode(msg *message.Message) ([]byte, error)
	// Decode decodes bytes to a message
	Decode(data []byte) (*message.Message, error)
	// ContentType returns the content type this codec handles
	ContentType() string
}

// Options configures a transport.
type Options struct {
	// Address to listen on or connect to
	Address string
	// TLSEnabled enables TLS/SSL
	TLSEnabled bool
	// TLSCertFile is the path to the TLS certificate
	TLSCertFile string
	// TLSKeyFile is the path to the TLS key
	TLSKeyFile string
	// MaxConnections limits concurrent connections
	MaxConnections int
	// ReadTimeout for reading requests (milliseconds)
	ReadTimeout int64
	// WriteTimeout for writing responses (milliseconds)
	WriteTimeout int64
	// IdleTimeout for idle connections (milliseconds)
	IdleTimeout int64
	// Codec for encoding/decoding messages
	Codec Codec
	// Metadata contains transport-specific configuration
	Metadata map[string]interface{}
}

// Option is a functional option for configuring a transport.
type Option func(*Options)

// WithAddress sets the address.
func WithAddress(addr string) Option {
	return func(o *Options) {
		o.Address = addr
	}
}

// WithTLS enables TLS with certificate and key files.
func WithTLS(certFile, keyFile string) Option {
	return func(o *Options) {
		o.TLSEnabled = true
		o.TLSCertFile = certFile
		o.TLSKeyFile = keyFile
	}
}

// WithMaxConnections sets the maximum number of connections.
func WithMaxConnections(max int) Option {
	return func(o *Options) {
		o.MaxConnections = max
	}
}

// WithCodec sets the message codec.
func WithCodec(codec Codec) Option {
	return func(o *Options) {
		o.Codec = codec
	}
}
