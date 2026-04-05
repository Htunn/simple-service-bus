package tracing

import (
	"context"
	"fmt"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestTracingMiddleware(t *testing.T) {
	exp := NewInMemoryExporter()
	mw := New(WithExporter(exp), WithServiceName("test"))

	handler := mw(func(ctx context.Context, msg *message.Message) error {
		return nil
	})

	msg := message.NewMessage([]byte("test"))
	if err := handler(context.Background(), msg); err != nil {
		t.Fatal(err)
	}

	spans := exp.Spans()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	if spans[0].TraceID == "" {
		t.Error("expected trace ID")
	}
}

func TestTracePropagation(t *testing.T) {
	exp := NewInMemoryExporter()
	mw := New(WithExporter(exp))

	handler := mw(func(ctx context.Context, msg *message.Message) error {
		return nil
	})

	msg := message.NewMessage([]byte("test"))
	msg.Headers["trace-id"] = "existing-trace"
	msg.Headers["span-id"] = "parent-span"

	handler(context.Background(), msg)

	spans := exp.Spans()
	if spans[0].TraceID != "existing-trace" {
		t.Error("expected trace ID to be propagated")
	}
	if spans[0].ParentID != "parent-span" {
		t.Error("expected parent span to be set")
	}
	if msg.Headers["parent-span-id"] != "parent-span" {
		t.Error("expected parent-span-id header")
	}
}

func TestTracingWithError(t *testing.T) {
	exp := NewInMemoryExporter()
	mw := New(WithExporter(exp))

	expectedErr := fmt.Errorf("handler error")
	handler := mw(func(ctx context.Context, msg *message.Message) error {
		return expectedErr
	})

	msg := message.NewMessage(nil)
	err := handler(context.Background(), msg)
	if err != expectedErr {
		t.Errorf("expected error to propagate")
	}

	spans := exp.Spans()
	if spans[0].Error != expectedErr {
		t.Error("expected error in span")
	}
}

func TestInMemoryExporterReset(t *testing.T) {
	exp := NewInMemoryExporter()
	exp.ExportSpan(&Span{TraceID: "1"})
	exp.ExportSpan(&Span{TraceID: "2"})

	if len(exp.Spans()) != 2 {
		t.Fatal("expected 2 spans")
	}

	exp.Reset()
	if len(exp.Spans()) != 0 {
		t.Error("expected 0 spans after reset")
	}
}

func TestSpanTimestamps(t *testing.T) {
	exp := NewInMemoryExporter()
	mw := New(WithExporter(exp))

	handler := mw(func(ctx context.Context, msg *message.Message) error {
		return nil
	})

	handler(context.Background(), message.NewMessage(nil))

	spans := exp.Spans()
	if spans[0].StartTime.IsZero() || spans[0].EndTime.IsZero() {
		t.Error("expected timestamps")
	}
	if !spans[0].EndTime.After(spans[0].StartTime) && !spans[0].EndTime.Equal(spans[0].StartTime) {
		t.Error("end should be after or equal to start")
	}
}

func TestNewTraceIDGenerated(t *testing.T) {
	exp := NewInMemoryExporter()
	mw := New(WithExporter(exp))

	handler := mw(func(ctx context.Context, msg *message.Message) error {
		return nil
	})

	msg := message.NewMessage(nil)
	handler(context.Background(), msg)

	if msg.Headers["trace-id"] == "" {
		t.Error("expected trace-id to be generated")
	}
	if msg.Headers["span-id"] == "" {
		t.Error("expected span-id to be generated")
	}
}
