// Package store provides key-value storage abstraction.
package store

import (
	"context"
	"time"
)

// Store is a key-value store interface.
type Store interface {
	// Get retrieves a value by key
	Get(ctx context.Context, key string) ([]byte, error)
	// Put stores a value with a key
	Put(ctx context.Context, key string, value []byte) error
	// PutWithTTL stores a value with a time-to-live
	PutWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration) error
	// Delete removes a key
	Delete(ctx context.Context, key string) error
	// Exists checks if a key exists
	Exists(ctx context.Context, key string) (bool, error)
	// List returns all keys with a given prefix
	List(ctx context.Context, prefix string) ([]string, error)
	// Watch watches for changes to a key
	// Returns a channel that receives events when the key changes
	Watch(ctx context.Context, key string) (<-chan *WatchEvent, error)
	// Close closes the store
	Close(ctx context.Context) error
	// Name returns the store name/type
	Name() string
}

// WatchEvent represents a change to a watched key.
type WatchEvent struct {
	// Key is the key that changed
	Key string
	// Value is the new value (nil if deleted)
	Value []byte
	// Type is the event type (put, delete)
	Type WatchEventType
	// Timestamp is when the event occurred
	Timestamp time.Time
}

// WatchEventType represents the type of watch event.
type WatchEventType string

const (
	// WatchEventTypePut indicates a key was created or updated
	WatchEventTypePut WatchEventType = "put"
	// WatchEventTypeDelete indicates a key was deleted
	WatchEventTypeDelete WatchEventType = "delete"
)

// TransactionalStore supports transactions.
type TransactionalStore interface {
	Store
	// Begin starts a new transaction
	Begin(ctx context.Context) (Transaction, error)
}

// Transaction represents a store transaction.
type Transaction interface {
	// Get retrieves a value within the transaction
	Get(ctx context.Context, key string) ([]byte, error)
	// Put stores a value within the transaction
	Put(ctx context.Context, key string, value []byte) error
	// Delete removes a key within the transaction
	Delete(ctx context.Context, key string) error
	// Commit commits the transaction
	Commit(ctx context.Context) error
	// Rollback rolls back the transaction
	Rollback(ctx context.Context) error
}

// Options configures a store.
type Options struct {
	// ConnectionString for the store backend
	ConnectionString string
	// Namespace/prefix for all keys
	Namespace string
	// DefaultTTL for keys (0 means no expiration)
	DefaultTTL time.Duration
	// MaxConnections for connection pooling
	MaxConnections int
	// Timeout for operations
	Timeout time.Duration
	// Codec for encoding/decoding values
	Codec Codec
	// Metadata contains store-specific configuration
	Metadata map[string]interface{}
}

// Option is a functional option for configuring a store.
type Option func(*Options)

// Codec handles encoding/decoding of values.
type Codec interface {
	// Encode encodes a value to bytes
	Encode(value interface{}) ([]byte, error)
	// Decode decodes bytes to a value
	Decode(data []byte, value interface{}) error
}

// WithConnectionString sets the connection string.
func WithConnectionString(connStr string) Option {
	return func(o *Options) {
		o.ConnectionString = connStr
	}
}

// WithNamespace sets the key namespace.
func WithNamespace(namespace string) Option {
	return func(o *Options) {
		o.Namespace = namespace
	}
}

// WithDefaultTTL sets the default TTL.
func WithDefaultTTL(ttl time.Duration) Option {
	return func(o *Options) {
		o.DefaultTTL = ttl
	}
}

// WithTimeout sets the operation timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.Timeout = timeout
	}
}
