package validator

import (
	"context"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestValidateObject(t *testing.T) {
	schema := &Schema{
		Type:     "object",
		Required: []string{"name", "age"},
		Properties: map[string]*Schema{
			"name": {Type: "string"},
			"age":  {Type: "number"},
		},
	}

	err := ValidateBytes([]byte(`{"name":"Alice","age":30}`), schema)
	if err != nil {
		t.Errorf("expected valid, got: %v", err)
	}
}

func TestValidateMissingRequired(t *testing.T) {
	schema := &Schema{
		Type:     "object",
		Required: []string{"name"},
	}

	err := ValidateBytes([]byte(`{"age":30}`), schema)
	if err == nil {
		t.Error("expected error for missing required field")
	}
}

func TestValidateWrongType(t *testing.T) {
	schema := &Schema{Type: "string"}

	err := ValidateBytes([]byte(`42`), schema)
	if err == nil {
		t.Error("expected error for wrong type")
	}
}

func TestValidateEnum(t *testing.T) {
	schema := &Schema{
		Type: "string",
		Enum: []interface{}{"red", "green", "blue"},
	}

	if err := ValidateBytes([]byte(`"red"`), schema); err != nil {
		t.Errorf("expected valid enum: %v", err)
	}

	if err := ValidateBytes([]byte(`"yellow"`), schema); err == nil {
		t.Error("expected error for invalid enum")
	}
}

func TestValidateStringLength(t *testing.T) {
	min := 2
	max := 5
	schema := &Schema{
		Type:      "string",
		MinLength: &min,
		MaxLength: &max,
	}

	if err := ValidateBytes([]byte(`"abc"`), schema); err != nil {
		t.Errorf("expected valid: %v", err)
	}

	if err := ValidateBytes([]byte(`"a"`), schema); err == nil {
		t.Error("expected error for too short")
	}

	if err := ValidateBytes([]byte(`"toolong"`), schema); err == nil {
		t.Error("expected error for too long")
	}
}

func TestValidateNumberRange(t *testing.T) {
	min := 0.0
	max := 100.0
	schema := &Schema{
		Type:    "number",
		Minimum: &min,
		Maximum: &max,
	}

	if err := ValidateBytes([]byte(`50`), schema); err != nil {
		t.Errorf("expected valid: %v", err)
	}

	if err := ValidateBytes([]byte(`-1`), schema); err == nil {
		t.Error("expected error for below minimum")
	}

	if err := ValidateBytes([]byte(`101`), schema); err == nil {
		t.Error("expected error for above maximum")
	}
}

func TestValidateArray(t *testing.T) {
	minItems := 1
	maxItems := 3
	schema := &Schema{
		Type:     "array",
		MinItems: &minItems,
		MaxItems: &maxItems,
		Items:    &Schema{Type: "string"},
	}

	if err := ValidateBytes([]byte(`["a","b"]`), schema); err != nil {
		t.Errorf("expected valid: %v", err)
	}

	if err := ValidateBytes([]byte(`[]`), schema); err == nil {
		t.Error("expected error for empty array")
	}

	if err := ValidateBytes([]byte(`["a","b","c","d"]`), schema); err == nil {
		t.Error("expected error for too many items")
	}
}

func TestValidateNestedObject(t *testing.T) {
	schema := &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"address": {
				Type:     "object",
				Required: []string{"city"},
				Properties: map[string]*Schema{
					"city": {Type: "string"},
				},
			},
		},
	}

	err := ValidateBytes([]byte(`{"address":{"city":"NYC"}}`), schema)
	if err != nil {
		t.Errorf("expected valid: %v", err)
	}

	err = ValidateBytes([]byte(`{"address":{}}`), schema)
	if err == nil {
		t.Error("expected error for missing nested required field")
	}
}

func TestValidateInvalidJSON(t *testing.T) {
	schema := &Schema{Type: "object"}
	err := ValidateBytes([]byte(`not json`), schema)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestMiddleware(t *testing.T) {
	schema := &Schema{
		Type:     "object",
		Required: []string{"name"},
	}

	mw := New(schema)
	called := false
	handler := mw(func(ctx context.Context, msg *message.Message) error {
		called = true
		return nil
	})

	// Valid message
	msg := message.NewMessage([]byte(`{"name":"Alice"}`))
	if err := handler(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Error("handler should have been called")
	}

	// Invalid message
	called = false
	msg2 := message.NewMessage([]byte(`{"age":30}`))
	if err := handler(context.Background(), msg2); err == nil {
		t.Error("expected validation error")
	}
	if called {
		t.Error("handler should not have been called")
	}
}

func TestParseSchema(t *testing.T) {
	data := []byte(`{"type":"object","required":["name"],"properties":{"name":{"type":"string"}}}`)
	schema, err := ParseSchema(data)
	if err != nil {
		t.Fatal(err)
	}
	if schema.Type != "object" {
		t.Errorf("expected object, got %s", schema.Type)
	}
	if len(schema.Required) != 1 {
		t.Errorf("expected 1 required field")
	}
}
