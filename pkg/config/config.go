// Package config provides configuration management.
package config

import (
	"time"
)

// Config is the root configuration structure.
type Config struct {
	// Server is the main server configuration
	Server ServerConfig `yaml:"server" json:"server"`
	// Broker is the message broker configuration
	Broker BrokerConfig `yaml:"broker" json:"broker"`
	// Transports is the list of enabled transports
	Transports []TransportConfig `yaml:"transports" json:"transports"`
	// Routes is the routing configuration
	Routes []RouteConfig `yaml:"routes" json:"routes"`
	// Middleware is the middleware configuration
	Middleware []MiddlewareConfig `yaml:"middleware" json:"middleware"`
	// Store is the key-value store configuration
	Store StoreConfig `yaml:"store" json:"store"`
	// Discovery is the service discovery configuration
	Discovery DiscoveryConfig `yaml:"discovery" json:"discovery"`
	// Observability contains metrics, logging, and tracing configuration
	Observability ObservabilityConfig `yaml:"observability" json:"observability"`
	// Security contains authentication and authorization configuration
	Security SecurityConfig `yaml:"security" json:"security"`
}

// ServerConfig configures the main server.
type ServerConfig struct {
	// Name is the server instance name
	Name string `yaml:"name" json:"name"`
	// Version is the server version
	Version string `yaml:"version" json:"version"`
	// Environment is the deployment environment (dev, staging, prod)
	Environment string `yaml:"environment" json:"environment"`
	// GracefulShutdownTimeout is the timeout for graceful shutdown
	GracefulShutdownTimeout time.Duration `yaml:"graceful_shutdown_timeout" json:"graceful_shutdown_timeout"`
}

// BrokerConfig configures the message broker.
type BrokerConfig struct {
	// Type is the broker type (memory, nats, kafka, amqp, mqtt)
	Type string `yaml:"type" json:"type"`
	// URL is the broker connection URL
	URL string `yaml:"url" json:"url"`
	// Options contains broker-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// TransportConfig configures a transport.
type TransportConfig struct {
	// Name is the transport name (http, grpc, websocket, graphql)
	Name string `yaml:"name" json:"name"`
	// Enabled determines if the transport is active
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Address is the listen address
	Address string `yaml:"address" json:"address"`
	// TLS contains TLS configuration
	TLS TLSConfig `yaml:"tls" json:"tls"`
	// Options contains transport-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// TLSConfig configures TLS/SSL.
type TLSConfig struct {
	// Enabled determines if TLS is enabled
	Enabled bool `yaml:"enabled" json:"enabled"`
	// CertFile is the path to the certificate file
	CertFile string `yaml:"cert_file" json:"cert_file"`
	// KeyFile is the path to the key file
	KeyFile string `yaml:"key_file" json:"key_file"`
	// CAFile is the path to the CA certificate file
	CAFile string `yaml:"ca_file" json:"ca_file"`
}

// RouteConfig configures a route.
type RouteConfig struct {
	// ID is the route ID
	ID string `yaml:"id" json:"id"`
	// Name is the route name
	Name string `yaml:"name" json:"name"`
	// Description describes the route
	Description string `yaml:"description" json:"description"`
	// Condition is the routing condition
	Condition map[string]interface{} `yaml:"condition" json:"condition"`
	// Destinations are the target endpoints
	Destinations []string `yaml:"destinations" json:"destinations"`
	// Transform is optional transformation to apply
	Transform string `yaml:"transform" json:"transform"`
	// Priority is the route priority
	Priority int `yaml:"priority" json:"priority"`
	// Enabled determines if the route is active
	Enabled bool `yaml:"enabled" json:"enabled"`
}

// MiddlewareConfig configures middleware.
type MiddlewareConfig struct {
	// Name is the middleware name
	Name string `yaml:"name" json:"name"`
	// Type is the middleware type
	Type string `yaml:"type" json:"type"`
	// Enabled determines if the middleware is active
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Priority determines execution order
	Priority int `yaml:"priority" json:"priority"`
	// Options contains middleware-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// StoreConfig configures the key-value store.
type StoreConfig struct {
	// Type is the store type (memory, redis, etcd)
	Type string `yaml:"type" json:"type"`
	// URL is the store connection URL
	URL string `yaml:"url" json:"url"`
	// Namespace is the key prefix/namespace
	Namespace string `yaml:"namespace" json:"namespace"`
	// Options contains store-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// DiscoveryConfig configures service discovery.
type DiscoveryConfig struct {
	// Enabled determines if service discovery is enabled
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Type is the discovery type (consul, etcd, kubernetes)
	Type string `yaml:"type" json:"type"`
	// URL is the discovery service URL
	URL string `yaml:"url" json:"url"`
	// Namespace is the service namespace
	Namespace string `yaml:"namespace" json:"namespace"`
	// Options contains discovery-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// ObservabilityConfig configures observability features.
type ObservabilityConfig struct {
	// Metrics configures metrics collection
	Metrics MetricsConfig `yaml:"metrics" json:"metrics"`
	// Logging configures logging
	Logging LoggingConfig `yaml:"logging" json:"logging"`
	// Tracing configures distributed tracing
	Tracing TracingConfig `yaml:"tracing" json:"tracing"`
}

// MetricsConfig configures metrics.
type MetricsConfig struct {
	// Enabled determines if metrics are enabled
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Type is the metrics backend (prometheus, statsd)
	Type string `yaml:"type" json:"type"`
	// Address is the metrics endpoint address
	Address string `yaml:"address" json:"address"`
	// Options contains metrics-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// LoggingConfig configures logging.
type LoggingConfig struct {
	// Level is the log level (debug, info, warn, error)
	Level string `yaml:"level" json:"level"`
	// Format is the log format (json, text)
	Format string `yaml:"format" json:"format"`
	// Output is the log output (stdout, stderr, file)
	Output string `yaml:"output" json:"output"`
	// File is the log file path (if output is file)
	File string `yaml:"file" json:"file"`
}

// TracingConfig configures distributed tracing.
type TracingConfig struct {
	// Enabled determines if tracing is enabled
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Type is the tracing backend (jaeger, zipkin, otlp)
	Type string `yaml:"type" json:"type"`
	// Endpoint is the tracing collector endpoint
	Endpoint string `yaml:"endpoint" json:"endpoint"`
	// SamplingRate is the trace sampling rate (0.0 to 1.0)
	SamplingRate float64 `yaml:"sampling_rate" json:"sampling_rate"`
	// Options contains tracing-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// SecurityConfig configures security features.
type SecurityConfig struct {
	// Auth configures authentication and authorization
	Auth AuthConfig `yaml:"auth" json:"auth"`
	// RateLimit configures rate limiting
	RateLimit RateLimitConfig `yaml:"rate_limit" json:"rate_limit"`
}

// AuthConfig configures authentication.
type AuthConfig struct {
	// Enabled determines if authentication is enabled
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Type is the auth type (jwt, oauth2, basic, apikey)
	Type string `yaml:"type" json:"type"`
	// Options contains auth-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// RateLimitConfig configures rate limiting.
type RateLimitConfig struct {
	// Enabled determines if rate limiting is enabled
	Enabled bool `yaml:"enabled" json:"enabled"`
	// RequestsPerSecond is the global rate limit
	RequestsPerSecond int `yaml:"requests_per_second" json:"requests_per_second"`
	// Burst is the burst size
	Burst int `yaml:"burst" json:"burst"`
	// Options contains rate limit-specific configuration
	Options map[string]interface{} `yaml:"options" json:"options"`
}

// Loader loads configuration from various sources.
type Loader interface {
	// Load loads configuration
	Load() (*Config, error)
	// Watch watches for configuration changes
	Watch() (<-chan *Config, error)
}
