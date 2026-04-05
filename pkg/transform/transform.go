// Package transform provides message transformation capabilities.
package transform

import (
	"context"

	"github.com/htunn/simple-service-bus/pkg/message"
)

// Transformer transforms messages from one format to another.
type Transformer interface {
	// Transform transforms a message
	Transform(ctx context.Context, msg *message.Message) (*message.Message, error)

	// Name returns the transformer name
	Name() string

	// SupportsContentType returns true if this transformer can handle the content type
	SupportsContentType(contentType string) bool
}

// Registry manages available transformers.
type Registry interface {
	// Register registers a transformer by name
	Register(name string, transformer Transformer) error

	// Get retrieves a transformer by name
	Get(name string) (Transformer, error)

	// List returns all registered transformer names
	List() []string

	// Unregister removes a transformer
	Unregister(name string) error
}

// TransformFunc is a function-based transformer.
type TransformFunc func(ctx context.Context, msg *message.Message) (*message.Message, error)

// TransformChain applies multiple transformations in sequence.
type TransformChain struct {
	Transformers []Transformer
}

// Transform applies all transformers in the chain.
func (c *TransformChain) Transform(ctx context.Context, msg *message.Message) (*message.Message, error) {
	current := msg
	var err error

	for _, t := range c.Transformers {
		current, err = t.Transform(ctx, current)
		if err != nil {
			return nil, err
		}
	}

	return current, nil
}

// Name returns the chain name.
func (c *TransformChain) Name() string {
	return "chain"
}

// SupportsContentType returns true if all transformers support the type.
func (c *TransformChain) SupportsContentType(contentType string) bool {
	for _, t := range c.Transformers {
		if !t.SupportsContentType(contentType) {
			return false
		}
	}
	return true
}

// Options configures a transformer.
type Options struct {
	// InputFormat is the expected input content type
	InputFormat string

	// OutputFormat is the output content type
	OutputFormat string

	// Schema is an optional schema for validation
	Schema string

	// Parameters contains transformer-specific configuration
	Parameters map[string]interface{}
}

// Option is a functional option for configuring a transformer.
type Option func(*Options)

// WithInputFormat sets the input format.
func WithInputFormat(format string) Option {
	return func(o *Options) {
		o.InputFormat = format
	}
}

// WithOutputFormat sets the output format.
func WithOutputFormat(format string) Option {
	return func(o *Options) {
		o.OutputFormat = format
	}
}

// WithSchema sets the validation schema.
func WithSchema(schema string) Option {
	return func(o *Options) {
		o.Schema = schema
	}
}

// WithParameters sets transformer parameters.
func WithParameters(params map[string]interface{}) Option {
	return func(o *Options) {
		o.Parameters = params
	}
}
