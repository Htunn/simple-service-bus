// Package tracing provides OpenTelemetry-compatible distributed tracing middleware.
package tracing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
)

// SpanExporter receives completed spans.
type SpanExporter interface {
	ExportSpan(span *Span)
}

// Span represents a trace span.
type Span struct {
	TraceID    string
	SpanID     string
	ParentID   string
	Name       string
	StartTime  time.Time
	EndTime    time.Time
	Attributes map[string]string
	Events     []SpanEvent
	Error      error
}

// SpanEvent is a timestamped event within a span.
type SpanEvent struct {
	Name       string
	Timestamp  time.Time
	Attributes map[string]string
}

// Options configures the tracing middleware.
type Options struct {
	ServiceName  string
	SamplingRate float64
	Exporter     SpanExporter
}

// Option is a functional option.
type Option func(*Options)

// WithServiceName sets the service name.
func WithServiceName(name string) Option {
	return func(o *Options) { o.ServiceName = name }
}

// WithSamplingRate sets the sampling rate (0.0-1.0).
func WithSamplingRate(rate float64) Option {
	return func(o *Options) { o.SamplingRate = rate }
}

// WithExporter sets the span exporter.
func WithExporter(exp SpanExporter) Option {
	return func(o *Options) { o.Exporter = exp }
}

// New creates a tracing middleware.
func New(opts ...Option) middleware.Middleware {
	options := &Options{
		ServiceName:  "ssb",
		SamplingRate: 1.0,
	}
	for _, opt := range opts {
		opt(options)
	}

	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			// Extract or create trace context
			traceID := msg.Headers["trace-id"]
			if traceID == "" {
				traceID = generateID(16)
			}
			parentID := msg.Headers["span-id"]
			spanID := generateID(8)

			// Inject trace context into message
			msg.Headers["trace-id"] = traceID
			msg.Headers["span-id"] = spanID
			if parentID != "" {
				msg.Headers["parent-span-id"] = parentID
			}

			span := &Span{
				TraceID:    traceID,
				SpanID:     spanID,
				ParentID:   parentID,
				Name:       fmt.Sprintf("%s.process", options.ServiceName),
				StartTime:  time.Now(),
				Attributes: map[string]string{"message.id": msg.ID, "service": options.ServiceName},
				Events:     make([]SpanEvent, 0),
			}

			err := next(ctx, msg)
			span.EndTime = time.Now()
			span.Error = err

			if options.Exporter != nil {
				options.Exporter.ExportSpan(span)
			}

			return err
		}
	}
}

func generateID(byteLen int) string {
	b := make([]byte, byteLen)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// InMemoryExporter stores spans in memory for testing.
type InMemoryExporter struct {
	mu    sync.Mutex
	spans []*Span
}

// NewInMemoryExporter creates a new in-memory exporter.
func NewInMemoryExporter() *InMemoryExporter {
	return &InMemoryExporter{}
}

// ExportSpan adds a span.
func (e *InMemoryExporter) ExportSpan(span *Span) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spans = append(e.spans, span)
}

// Spans returns all exported spans.
func (e *InMemoryExporter) Spans() []*Span {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]*Span, len(e.spans))
	copy(out, e.spans)
	return out
}

// Reset clears all spans.
func (e *InMemoryExporter) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spans = nil
}

// LogExporter logs spans to stdout.
type LogExporter struct{}

// ExportSpan prints the span.
func (e *LogExporter) ExportSpan(span *Span) {
	fmt.Printf("[TRACE] %s span=%s trace=%s parent=%s duration=%s\n",
		span.Name, span.SpanID, span.TraceID, span.ParentID,
		span.EndTime.Sub(span.StartTime))
}
