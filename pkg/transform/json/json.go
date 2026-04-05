// Package json provides JSON transformation utilities.
package json

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transform"
)

// Transformer implements JSON transformation.
type Transformer struct {
	opts *transform.Options
}

// New creates a new JSON transformer.
func New(opts ...transform.Option) *Transformer {
	options := &transform.Options{
		InputFormat:  "application/json",
		OutputFormat: "application/json",
		Parameters:   make(map[string]interface{}),
	}

	for _, opt := range opts {
		opt(options)
	}

	return &Transformer{
		opts: options,
	}
}

// Name returns the transformer name.
func (t *Transformer) Name() string {
	return "json"
}

// SupportsContentType returns true if the content type is supported.
func (t *Transformer) SupportsContentType(contentType string) bool {
	return contentType == "application/json" ||
		contentType == "text/json" ||
		contentType == "json"
}

// Transform transforms a JSON message.
func (t *Transformer) Transform(ctx context.Context, msg *message.Message) (*message.Message, error) {
	var data map[string]interface{}

	if err := json.Unmarshal(msg.Body, &data); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	if mappings, ok := t.opts.Parameters["mappings"].(map[string]string); ok {
		transformed := make(map[string]interface{})
		for oldKey, newKey := range mappings {
			if value, exists := data[oldKey]; exists {
				transformed[newKey] = value
			}
		}
		data = transformed
	}

	if fields, ok := t.opts.Parameters["fields"].([]string); ok && len(fields) > 0 {
		filtered := make(map[string]interface{})
		for _, field := range fields {
			if value, exists := data[field]; exists {
				filtered[field] = value
			}
		}
		data = filtered
	}

	if exclude, ok := t.opts.Parameters["exclude"].([]string); ok && len(exclude) > 0 {
		for _, field := range exclude {
			delete(data, field)
		}
	}

	body, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	newMsg := &message.Message{
		ID:          msg.ID,
		Headers:     make(map[string]string),
		Body:        body,
		ContentType: t.opts.OutputFormat,
		Timestamp:   msg.Timestamp,
		Metadata:    make(map[string]interface{}),
	}

	for k, v := range msg.Headers {
		newMsg.Headers[k] = v
	}

	for k, v := range msg.Metadata {
		newMsg.Metadata[k] = v
	}

	return newMsg, nil
}

// PrettyPrint formats JSON with indentation.
func PrettyPrint(data []byte) ([]byte, error) {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}
	return json.MarshalIndent(obj, "", "  ")
}

// Minify removes whitespace from JSON.
func Minify(data []byte) ([]byte, error) {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}
	return json.Marshal(obj)
}
