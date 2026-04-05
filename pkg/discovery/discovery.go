// Package discovery provides service discovery capabilities.
package discovery

import (
	"context"
	"time"
)

// Registry manages service registration and discovery.
type Registry interface {
	// Register registers a service
	Register(ctx context.Context, service *Service) error
	// Deregister removes a service registration
	Deregister(ctx context.Context, serviceID string) error
	// Discover finds services by name
	Discover(ctx context.Context, serviceName string) ([]*Service, error)
	// Watch watches for service changes
	Watch(ctx context.Context, serviceName string) (<-chan *Event, error)
	// GetService retrieves a specific service by ID
	GetService(ctx context.Context, serviceID string) (*Service, error)
	// ListServices lists all registered services
	ListServices(ctx context.Context) ([]*Service, error)
	// Heartbeat sends a heartbeat for a service
	Heartbeat(ctx context.Context, serviceID string) error
}

// Service represents a registered service.
type Service struct {
	// ID is the unique service instance ID
	ID string
	// Name is the service name
	Name string
	// Version is the service version
	Version string
	// Endpoints are the service endpoints
	Endpoints []Endpoint
	// Metadata contains additional service information
	Metadata map[string]string
	// RegisteredAt is when the service was registered
	RegisteredAt time.Time
	// LastHeartbeat is the last heartbeat timestamp
	LastHeartbeat time.Time
	// TTL is the time-to-live for the registration
	TTL time.Duration
	// Status is the service health status
	Status ServiceStatus
}

// Endpoint represents a service endpoint.
type Endpoint struct {
	// Protocol is the transport protocol (http, grpc, etc.)
	Protocol string
	// Address is the endpoint address
	Address string
	// Metadata contains additional endpoint information
	Metadata map[string]string
}

// ServiceStatus represents the health status of a service.
type ServiceStatus string

const (
	// ServiceStatusHealthy indicates the service is healthy
	ServiceStatusHealthy ServiceStatus = "healthy"
	// ServiceStatusUnhealthy indicates the service is unhealthy
	ServiceStatusUnhealthy ServiceStatus = "unhealthy"
	// ServiceStatusUnknown indicates the status is unknown
	ServiceStatusUnknown ServiceStatus = "unknown"
)

// Event represents a service registry event.
type Event struct {
	// Type is the event type
	Type EventType
	// Service is the affected service
	Service *Service
	// Timestamp is when the event occurred
	Timestamp time.Time
}

// EventType represents the type of registry event.
type EventType string

const (
	// EventTypeRegistered indicates a service was registered
	EventTypeRegistered EventType = "registered"
	// EventTypeDeregistered indicates a service was deregistered
	EventTypeDeregistered EventType = "deregistered"
	// EventTypeUpdated indicates a service was updated
	EventTypeUpdated EventType = "updated"
	// EventTypeHealthChanged indicates service health changed
	EventTypeHealthChanged EventType = "health_changed"
)

// Selector selects a service instance from multiple instances.
type Selector interface {
	// Select chooses a service instance
	Select(services []*Service) (*Service, error)
}

// Options configures service discovery.
type Options struct {
	// Address is the registry address
	Address string
	// Namespace is the service namespace
	Namespace string
	// TTL is the default registration TTL
	TTL time.Duration
	// HeartbeatInterval is the interval between heartbeats
	HeartbeatInterval time.Duration
	// Metadata contains registry-specific configuration
	Metadata map[string]interface{}
}

// Option is a functional option for configuring discovery.
type Option func(*Options)

// WithAddress sets the registry address.
func WithAddress(addr string) Option {
	return func(o *Options) {
		o.Address = addr
	}
}

// WithNamespace sets the service namespace.
func WithNamespace(namespace string) Option {
	return func(o *Options) {
		o.Namespace = namespace
	}
}

// WithTTL sets the registration TTL.
func WithTTL(ttl time.Duration) Option {
	return func(o *Options) {
		o.TTL = ttl
	}
}

// WithHeartbeatInterval sets the heartbeat interval.
func WithHeartbeatInterval(interval time.Duration) Option {
	return func(o *Options) {
		o.HeartbeatInterval = interval
	}
}
