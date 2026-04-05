package json

import (
	"context"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestNew(t *testing.T) {
	transformer := New()
	if transformer == nil {
		t.Fatal("New() returned nil")
	}
	if transformer.Name() != "json" {
		t.Errorf("expected name 'json', got %q", transformer.Name())
	}
}

func TestSupportsContentType(t *testing.T) {
	transformer := New()
	tests := []struct {
		contentType string
		expected    bool
	}{
		{"application/json", true},
		{"text/json", true},
		{"json", true},
		{"application/xml", false},
		{"text/plain", false},
	}

	for _, tt := range tests {
		result := transformer.SupportsContentType(tt.contentType)
		if result != tt.expected {
			t.Errorf("SupportsContentType(%q) = %v, want %v", tt.contentType, result, tt.expected)
		}
	}
}

func TestTransform(t *testing.T) {
	transformer := New()
	msg := &message.Message{
		Body:        []byte(`{"name":"John","age":30}`),
		ContentType: "application/json",
	}

	result, err := transformer.Transform(context.Background(), msg)
	if err != nil {
		t.Fatalf("Transform failed: %v", err)
	}

	if result == nil {
		t.Fatal("Transform returned nil result")
	}

	if result.ContentType != "application/json" {
		t.Errorf("expected content type 'application/json', got %q", result.ContentType)
	}
}

func TestPrettyPrint(t *testing.T) {
	input := []byte(`{"name":"John","age":30}`)
	result, err := PrettyPrint(input)
	if err != nil {
		t.Fatalf("PrettyPrint failed: %v", err)
	}
	if len(result) <= len(input) {
		t.Error("expected pretty printed JSON to be longer")
	}
}

func TestMinify(t *testing.T) {
	input := []byte(`{"name": "John", "age": 30}`)
	result, err := Minify(input)
	if err != nil {
		t.Fatalf("Minify failed: %v", err)
	}
	if len(result) >= len(input) {
		t.Error("expected minified JSON to be shorter")
	}
}
