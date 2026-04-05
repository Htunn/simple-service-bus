// Package ratelimit provides rate limiting middleware using token bucket algorithm.
package ratelimit

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
)

// Config configures the rate limiter.
type Config struct {
	Rate     float64 // Tokens per second
	Burst    int     // Maximum tokens
	PerTopic bool    // Enable per-topic limiting

	// GetTopicKey extracts topic from message (defaults to "Topic" header)
	GetTopicKey func(*message.Message) string
}

// DefaultConfig returns sensible defaults (100 msg/sec, burst 200).
func DefaultConfig() *Config {
	return &Config{
		Rate:     100.0,
		Burst:    200,
		PerTopic: false,
		GetTopicKey: func(msg *message.Message) string {
			if topic, ok := msg.Headers["Topic"]; ok {
				return topic
			}
			return "default"
		},
	}
}

type tokenBucket struct {
	mu         sync.Mutex
	tokens     float64
	rate       float64
	burst      int
	lastUpdate time.Time
}

func newTokenBucket(rate float64, burst int) *tokenBucket {
	return &tokenBucket{
		tokens:     float64(burst),
		rate:       rate,
		burst:      burst,
		lastUpdate: time.Now(),
	}
}

func (tb *tokenBucket) allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastUpdate).Seconds()
	tb.lastUpdate = now

	tb.tokens += elapsed * tb.rate
	if tb.tokens > float64(tb.burst) {
		tb.tokens = float64(tb.burst)
	}

	if tb.tokens >= 1.0 {
		tb.tokens -= 1.0
		return true
	}
	return false
}

// RateLimiter provides rate limiting middleware.
type RateLimiter struct {
	config  *Config
	global  *tokenBucket
	buckets map[string]*tokenBucket
	mu      sync.RWMutex
}

// New creates a new rate limiter.
func New(cfg *Config) *RateLimiter {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	rl := &RateLimiter{
		config:  cfg,
		buckets: make(map[string]*tokenBucket),
	}

	if !cfg.PerTopic {
		rl.global = newTokenBucket(cfg.Rate, cfg.Burst)
	}

	return rl
}

// Middleware returns the rate limiting middleware function.
func (rl *RateLimiter) Middleware() middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			var bucket *tokenBucket

			if rl.config.PerTopic {
				key := rl.config.GetTopicKey(msg)
				rl.mu.RLock()
				bucket = rl.buckets[key]
				rl.mu.RUnlock()

				if bucket == nil {
					rl.mu.Lock()
					if bucket = rl.buckets[key]; bucket == nil {
						bucket = newTokenBucket(rl.config.Rate, rl.config.Burst)
						rl.buckets[key] = bucket
					}
					rl.mu.Unlock()
				}
			} else {
				bucket = rl.global
			}

			if !bucket.allow() {
				return fmt.Errorf("rate limit exceeded")
			}

			return next(ctx, msg)
		}
	}
}
