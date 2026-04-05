package template

import (
	"context"
	"strings"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestTransformBasic(t *testing.T) {
	tr := New(WithTemplateString(`{"greeting":"Hello, {{.body.name}}"}`))
	msg := &message.Message{
		ID:          "1",
		Headers:     map[string]string{},
		Body:        []byte(`{"name":"World"}`),
		ContentType: "application/json",
		Metadata:    map[string]interface{}{},
	}

	result, err := tr.Transform(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(result.Body), "Hello, World") {
		t.Errorf("expected Hello, World, got %s", result.Body)
	}
}

func TestTransformWithFunctions(t *testing.T) {
	tr := New(WithTemplateString(`{{upper .body.name}}`))
	msg := &message.Message{
		ID:          "1",
		Headers:     map[string]string{},
		Body:        []byte(`{"name":"alice"}`),
		ContentType: "application/json",
		Metadata:    map[string]interface{}{},
	}

	result, err := tr.Transform(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Body) != "ALICE" {
		t.Errorf("expected ALICE, got %s", result.Body)
	}
}

func TestTransformNoTemplate(t *testing.T) {
	tr := New()
	msg := message.NewMessage([]byte(`{}`))
	_, err := tr.Transform(context.Background(), msg)
	if err == nil {
		t.Error("expected error with no template")
	}
}

func TestTransformInvalidJSON(t *testing.T) {
	tr := New(WithTemplateString(`{{.body.name}}`))
	msg := &message.Message{
		ID:          "1",
		Headers:     map[string]string{},
		Body:        []byte(`not json`),
		ContentType: "application/json",
		Metadata:    map[string]interface{}{},
	}
	_, err := tr.Transform(context.Background(), msg)
	if err == nil {
		t.Error("expected error for invalid JSON body")
	}
}

func TestName(t *testing.T) {
	if New().Name() != "template" {
		t.Error("expected name 'template'")
	}
}

func TestSupportsContentType(t *testing.T) {
	tr := New()
	if !tr.SupportsContentType("application/json") {
		t.Error("should support application/json")
	}
	if tr.SupportsContentType("application/xml") {
		t.Error("should not support application/xml")
	}
}

func TestTransformPreservesHeaders(t *testing.T) {
	tr := New(WithTemplateString(`done`))
	msg := &message.Message{
		ID:          "1",
		Headers:     map[string]string{"x-key": "val"},
		Body:        []byte(`{}`),
		ContentType: "application/json",
		Metadata:    map[string]interface{}{},
	}

	result, err := tr.Transform(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}
	if result.Headers["x-key"] != "val" {
		t.Error("headers not preserved")
	}
}
