// Package retry provides retry middleware with exponential backoff.
package retry

import (
	"context"
	"fmt"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
)

// Config configures the retry middleware.
type Config struct {
	MaxRetries     int           // Maximum retry attempts
	InitialBackoff time.Duration // Initial backoff duration
	MaxBackoff     time.Duration // Maximum backoff duration
	Multiplier     float64       // Backoff multiplier

	// ShouldRetry determines if error is retryable (nil = retry all)
	ShouldRetry func(error) bool
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		MaxRetries:     3,
		InitialBackoff: 100 * time.Millisecond,
		MaxBackoff:     10 * time.Second,
		Multiplier:     2.0,
		ShouldRetry:    nil, // Retry all errors
	}
}

// New creates retry middleware with the given configuration.
func New(cfg *Config) middleware.Middleware {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			var lastErr error
			backoff := cfg.InitialBackoff

			for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
				if attempt > 0 {
					// Check context before retrying
					select {
					case <-ctx.Done():
						return fmt.Errorf("retry cancelled: %w", ctx.Err())
					case <-time.After(backoff):
						// Exponential backoff
						backoff = time.Duration(float64(backoff) * cfg.Multiplier)
						if backoff > cfg.MaxBackoff {
							backoff = cfg.MaxBackoff
						}
					}
				}

				err := next(ctx, msg)
				if err == nil {
					return nil // Success
				}

				lastErr = err

				// Check if we should retry this error
				if cfg.ShouldRetry != nil && !cfg.ShouldRetry(err) {
					return err // Non-retryable error
				}

				// Add retry metadata
				if msg.Metadata == nil {
					msg.Metadata = make(map[string]interface{})
				}
				msg.Metadata["retry_attempt"] = attempt + 1
			}

			return fmt.Errorf("max retries exceeded: %w", lastErr)
		}
	}
}
