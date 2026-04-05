// Package dlq provides Dead Letter Queue middleware.
package dlq

import (
	"context"
	"log/slog"
	"os"

	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
)

// Config contains DLQ middleware configuration.
type Config struct {
	// DLQTopic is the topic where failed messages are sent
	DLQTopic string

	// Broker is the message broker for publishing to DLQ
	Broker broker.Broker

	// MaxRetries is the maximum number of retries before sending to DLQ
	MaxRetries int

	// Logger is the logger instance
	Logger *slog.Logger

	// OnDLQ is called when a message is sent to the DLQ
	OnDLQ func(msg *message.Message, err error)
}

// DefaultConfig returns a default DLQ configuration.
func DefaultConfig() *Config {
	return &Config{
		DLQTopic:   "dlq",
		MaxRetries: 3,
		Logger:     slog.New(slog.NewTextHandler(os.Stdout, nil)),
	}
}

// DLQ wraps the configuration and provides the middleware.
type DLQ struct {
	config *Config
}

// New creates a new DLQ instance.
func New(cfg *Config) *DLQ {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	if cfg.Logger == nil {
		cfg.Logger = slog.New(slog.NewTextHandler(os.Stdout, nil))
	}

	return &DLQ{
		config: cfg,
	}
}

// Middleware returns the middleware function.
func (d *DLQ) Middleware() middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			// Execute the handler
			err := next(ctx, msg)
			if err == nil {
				return nil
			}

			// Get current retry count from metadata
			retryCount := 0
			if count, ok := msg.Metadata["retry_count"].(int); ok {
				retryCount = count
			}

			// Check if we should send to DLQ
			if retryCount >= d.config.MaxRetries {
				// Send to DLQ
				d.sendToDLQ(ctx, msg, err)
				return err
			}

			// Increment retry count
			retryCount++
			msg.Metadata["retry_count"] = retryCount

			d.config.Logger.Debug("Message retry",
				"message_id", msg.ID,
				"retry_count", retryCount,
				"max_retries", d.config.MaxRetries,
				"error", err.Error(),
			)

			return err
		}
	}
}

// sendToDLQ sends a message to the dead letter queue.
func (d *DLQ) sendToDLQ(ctx context.Context, msg *message.Message, originalErr error) {
	// Store original topic from headers
	originalTopic := msg.Headers["Topic"]

	// Set DLQ metadata
	msg.Metadata["dlq_reason"] = originalErr.Error()
	msg.Metadata["dlq_original_topic"] = originalTopic

	// Set DLQ headers
	msg.Headers["X-DLQ-Reason"] = originalErr.Error()
	if originalTopic != "" {
		msg.Headers["X-DLQ-Original-Topic"] = originalTopic
	}

	// Log the DLQ event
	d.config.Logger.Warn("Sending message to DLQ",
		"message_id", msg.ID,
		"original_topic", originalTopic,
		"reason", originalErr.Error(),
	)

	// Call the callback if provided
	if d.config.OnDLQ != nil {
		d.config.OnDLQ(msg, originalErr)
	}

	// Publish to DLQ if broker is configured
	if d.config.Broker != nil {
		if err := d.config.Broker.Publish(ctx, d.config.DLQTopic, msg); err != nil {
			d.config.Logger.Error("Failed to publish to DLQ",
				"message_id", msg.ID,
				"error", err.Error(),
			)
		}
	} else {
		d.config.Logger.Warn("No broker configured for DLQ",
			"message_id", msg.ID,
		)
	}
}
