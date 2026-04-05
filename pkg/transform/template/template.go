// Package template provides Go template-based message transformation.
package template

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transform"
)

// Transformer implements Go template-based message transformation.
type Transformer struct {
	opts *transform.Options
	tmpl *template.Template
}

// Option is a functional option.
type Option func(*Transformer)

// WithTemplateString sets the template from a string.
func WithTemplateString(tmplStr string) Option {
	return func(t *Transformer) {
		funcMap := template.FuncMap{
			"upper":  strings.ToUpper,
			"lower":  strings.ToLower,
			"title":  strings.Title,
			"trim":   strings.TrimSpace,
			"toJSON": toJSON,
		}
		tmpl, err := template.New("transform").Funcs(funcMap).Parse(tmplStr)
		if err == nil {
			t.tmpl = tmpl
		}
	}
}

func toJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// New creates a new template transformer.
func New(opts ...Option) *Transformer {
	t := &Transformer{
		opts: &transform.Options{
			InputFormat:  "application/json",
			OutputFormat: "application/json",
			Parameters:   make(map[string]interface{}),
		},
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// Name returns the transformer name.
func (t *Transformer) Name() string { return "template" }

// SupportsContentType returns true for JSON and text content types.
func (t *Transformer) SupportsContentType(contentType string) bool {
	return contentType == "application/json" ||
		contentType == "text/plain" ||
		contentType == "json"
}

// Transform applies the Go template to the message body.
func (t *Transformer) Transform(ctx context.Context, msg *message.Message) (*message.Message, error) {
	if t.tmpl == nil {
		return nil, fmt.Errorf("no template configured")
	}

	// Parse body as JSON data for the template
	var data map[string]interface{}
	if err := json.Unmarshal(msg.Body, &data); err != nil {
		return nil, fmt.Errorf("failed to parse message body as JSON: %w", err)
	}

	// Add message metadata to template data
	templateData := map[string]interface{}{
		"body":    data,
		"headers": msg.Headers,
		"id":      msg.ID,
	}

	var buf bytes.Buffer
	if err := t.tmpl.Execute(&buf, templateData); err != nil {
		return nil, fmt.Errorf("template execution failed: %w", err)
	}

	newMsg := &message.Message{
		ID:          msg.ID,
		Headers:     make(map[string]string),
		Body:        buf.Bytes(),
		ContentType: msg.ContentType,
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
