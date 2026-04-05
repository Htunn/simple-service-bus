// Package middleware provides the middleware pipeline pattern.
package middleware

import (
	"context"

	"github.com/htunn/simple-service-bus/pkg/message"
)

// Handler is a function that processes a message.
type Handler func(ctx context.Context, msg *message.Message) error

// Middleware is a function that wraps a Handler.
type Middleware func(Handler) Handler

// Chain composes multiple middlewares into a single middleware.
func Chain(middlewares ...Middleware) Middleware {
	return func(next Handler) Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			next = middlewares[i](next)
		}
		return next
	}
}

// Apply applies middlewares to a handler.
func Apply(handler Handler, middlewares ...Middleware) Handler {
	return Chain(middlewares...)(handler)
}

// Registry manages middleware instances.
type Registry interface {
	// Register registers a middleware by name
	Register(name string, m Middleware) error
	// Get retrieves a middleware by name
	Get(name string) (Middleware, error)
	// List returns all registered middleware names
	List() []string
	// Unregister removes a middleware
	Unregister(name string) error
}

// Options configures middleware behavior.
type Options struct {
	// Enabled determines if the middleware is active
	Enabled bool
	// Priority determines the order (lower runs first)
	Priority int
	// Config contains middleware-specific configuration
	Config map[string]interface{}
}

// Option is a functional option for configuring middleware.
type Option func(*Options)

// WithEnabled sets the enabled state.
func WithEnabled(enabled bool) Option {
	return func(o *Options) {
		o.Enabled = enabled
	}
}

// WithPriority sets the priority.
func WithPriority(priority int) Option {
	return func(o *Options) {
		o.Priority = priority
	}
}

// WithConfig sets the configuration.
func WithConfig(config map[string]interface{}) Option {
	return func(o *Options) {
		o.Config = config
	}
}
