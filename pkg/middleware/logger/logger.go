// Package logger provides structured logging middleware for the service bus.
package logger

import (
	"context"
	"log/slog"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
)

// Config configures the logger middleware.
type Config struct {
	// Logger is the slog logger instance to use
	Logger *slog.Logger

	// LogLevel is the logging level (Debug, Info, Warn, Error)
	LogLevel slog.Level

	// LogHeaders indicates whether to log message headers
	LogHeaders bool

	// LogBody indicates whether to log message body
	LogBody bool

	// MaxBodyLength limits the body length logged (0 = unlimited)
	MaxBodyLength int
}

// DefaultConfig returns a default logger configuration.
func DefaultConfig() *Config {
	return &Config{
		Logger:        slog.Default(),
		LogLevel:      slog.LevelInfo,
		LogHeaders:    true,
		LogBody:       false,
		MaxBodyLength: 1024,
	}
}

// New creates a new logger middleware with the provided configuration.
func New(cfg *Config) middleware.Middleware {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// Use default logger if none provided
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			start := time.Now()

			// Log before processing
			attrs := []slog.Attr{
				slog.String("message_id", msg.ID),
				slog.String("content_type", msg.ContentType),
				slog.Time("timestamp", msg.Timestamp),
			}

			if cfg.LogHeaders && len(msg.Headers) > 0 {
				attrs = append(attrs, slog.Any("headers", msg.Headers))
			}

			if cfg.LogBody && len(msg.Body) > 0 {
				body := msg.Body
				if cfg.MaxBodyLength > 0 && len(body) > cfg.MaxBodyLength {
					body = body[:cfg.MaxBodyLength]
				}
				attrs = append(attrs, slog.String("body", string(body)))
			}

			cfg.Logger.LogAttrs(ctx, cfg.LogLevel, "Processing message", attrs...)

			// Process message
			err := next(ctx, msg)

			// Log after processing with duration and result
			duration := time.Since(start)
			resultAttrs := []slog.Attr{
				slog.String("message_id", msg.ID),
				slog.Duration("duration", duration),
			}

			if err != nil {
				resultAttrs = append(resultAttrs, slog.String("error", err.Error()))
				cfg.Logger.LogAttrs(ctx, slog.LevelError, "Message processing failed", resultAttrs...)
			} else {
				cfg.Logger.LogAttrs(ctx, cfg.LogLevel, "Message processing completed", resultAttrs...)
			}

			return err
		}
	}
}

// WithLogger sets the logger instance.
func WithLogger(logger *slog.Logger) func(*Config) {
	return func(c *Config) {
		c.Logger = logger
	}
}

// WithLogLevel sets the log level.
func WithLogLevel(level slog.Level) func(*Config) {
	return func(c *Config) {
		c.LogLevel = level
	}
}

// WithLogHeaders enables/disables header logging.
func WithLogHeaders(enabled bool) func(*Config) {
	return func(c *Config) {
		c.LogHeaders = enabled
	}
}

// WithLogBody enables/disables body logging.
func WithLogBody(enabled bool) func(*Config) {
	return func(c *Config) {
		c.LogBody = enabled
	}
}

// WithMaxBodyLength sets the maximum body length to log.
func WithMaxBodyLength(length int) func(*Config) {
	return func(c *Config) {
		c.MaxBodyLength = length
	}
}
