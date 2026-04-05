// Package validator provides JSON Schema validation middleware.
package validator

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
)

// Schema defines a JSON Schema for validation.
type Schema struct {
	Type       string             `json:"type"`
	Properties map[string]*Schema `json:"properties,omitempty"`
	Required   []string           `json:"required,omitempty"`
	Items      *Schema            `json:"items,omitempty"`
	Enum       []interface{}      `json:"enum,omitempty"`
	MinLength  *int               `json:"minLength,omitempty"`
	MaxLength  *int               `json:"maxLength,omitempty"`
	Minimum    *float64           `json:"minimum,omitempty"`
	Maximum    *float64           `json:"maximum,omitempty"`
	MinItems   *int               `json:"minItems,omitempty"`
	MaxItems   *int               `json:"maxItems,omitempty"`
}

// New creates a validation middleware with the given schema.
func New(schema *Schema) middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			if err := ValidateBytes(msg.Body, schema); err != nil {
				return fmt.Errorf("validation failed: %w", err)
			}
			return next(ctx, msg)
		}
	}
}

// ValidateBytes validates JSON bytes against a schema.
func ValidateBytes(data []byte, schema *Schema) error {
	var value interface{}
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return Validate(value, schema, "")
}

// Validate validates a value against a schema.
func Validate(value interface{}, schema *Schema, path string) error {
	if schema == nil {
		return nil
	}

	if path == "" {
		path = "$"
	}

	// Type validation
	if schema.Type != "" {
		if err := validateType(value, schema.Type, path); err != nil {
			return err
		}
	}

	// Enum validation
	if len(schema.Enum) > 0 {
		if err := validateEnum(value, schema.Enum, path); err != nil {
			return err
		}
	}

	switch v := value.(type) {
	case map[string]interface{}:
		return validateObject(v, schema, path)
	case []interface{}:
		return validateArray(v, schema, path)
	case string:
		return validateString(v, schema, path)
	case float64:
		return validateNumber(v, schema, path)
	}

	return nil
}

func validateType(value interface{}, expectedType, path string) error {
	var actualType string
	switch value.(type) {
	case map[string]interface{}:
		actualType = "object"
	case []interface{}:
		actualType = "array"
	case string:
		actualType = "string"
	case float64:
		actualType = "number"
	case bool:
		actualType = "boolean"
	case nil:
		actualType = "null"
	default:
		actualType = "unknown"
	}

	if expectedType == "integer" {
		if f, ok := value.(float64); ok && f == float64(int(f)) {
			return nil
		}
		return fmt.Errorf("%s: expected integer, got %s", path, actualType)
	}

	if actualType != expectedType {
		return fmt.Errorf("%s: expected %s, got %s", path, expectedType, actualType)
	}
	return nil
}

func validateEnum(value interface{}, enum []interface{}, path string) error {
	for _, e := range enum {
		if fmt.Sprintf("%v", value) == fmt.Sprintf("%v", e) {
			return nil
		}
	}
	return fmt.Errorf("%s: value not in enum %v", path, enum)
}

func validateObject(obj map[string]interface{}, schema *Schema, path string) error {
	// Check required fields
	for _, req := range schema.Required {
		if _, ok := obj[req]; !ok {
			return fmt.Errorf("%s: missing required field %q", path, req)
		}
	}

	// Validate properties
	for key, propSchema := range schema.Properties {
		if val, ok := obj[key]; ok {
			propPath := path + "." + key
			if err := Validate(val, propSchema, propPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func validateArray(arr []interface{}, schema *Schema, path string) error {
	if schema.MinItems != nil && len(arr) < *schema.MinItems {
		return fmt.Errorf("%s: array has %d items, minimum %d", path, len(arr), *schema.MinItems)
	}
	if schema.MaxItems != nil && len(arr) > *schema.MaxItems {
		return fmt.Errorf("%s: array has %d items, maximum %d", path, len(arr), *schema.MaxItems)
	}

	if schema.Items != nil {
		for i, item := range arr {
			itemPath := fmt.Sprintf("%s[%d]", path, i)
			if err := Validate(item, schema.Items, itemPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func validateString(s string, schema *Schema, path string) error {
	if schema.MinLength != nil && len(s) < *schema.MinLength {
		return fmt.Errorf("%s: string length %d is less than minimum %d", path, len(s), *schema.MinLength)
	}
	if schema.MaxLength != nil && len(s) > *schema.MaxLength {
		return fmt.Errorf("%s: string length %d exceeds maximum %d", path, len(s), *schema.MaxLength)
	}
	return nil
}

func validateNumber(n float64, schema *Schema, path string) error {
	if schema.Minimum != nil && n < *schema.Minimum {
		return fmt.Errorf("%s: %v is less than minimum %v", path, n, *schema.Minimum)
	}
	if schema.Maximum != nil && n > *schema.Maximum {
		return fmt.Errorf("%s: %v exceeds maximum %v", path, n, *schema.Maximum)
	}
	return nil
}

// ParseSchema parses a JSON Schema from bytes.
func ParseSchema(data []byte) (*Schema, error) {
	var schema Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, fmt.Errorf("invalid schema: %w", err)
	}
	return &schema, nil
}

// intPtr returns a pointer to an int.
func intPtr(i int) *int { return &i }

// floatPtr returns a pointer to a float64.
func floatPtr(f float64) *float64 { return &f }
