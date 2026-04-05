// Package circuitbreaker provides circuit breaker middleware for fault tolerance.
package circuitbreaker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
)

// State represents the circuit breaker state.
type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

// Config configures the circuit breaker.
type Config struct {
	MaxFailures     int           // Failures before opening
	Timeout         time.Duration // Time in open state before half-open
	HalfOpenSuccess int           // Successes needed in half-open to close
	PerTopic        bool          // Enable per-topic circuit breakers

	// GetTopicKey extracts topic from message
	GetTopicKey func(*message.Message) string
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		MaxFailures:     5,
		Timeout:         30 * time.Second,
		HalfOpenSuccess: 2,
		PerTopic:        false,
		GetTopicKey: func(msg *message.Message) string {
			if topic, ok := msg.Headers["Topic"]; ok {
				return topic
			}
			return "default"
		},
	}
}

type breaker struct {
	mu              sync.Mutex
	state           State
	failures        int
	successes       int
	lastFailureTime time.Time
	config          *Config
}

func newBreaker(cfg *Config) *breaker {
	return &breaker{
		state:  StateClosed,
		config: cfg,
	}
}

func (b *breaker) call(ctx context.Context, fn func() error) error {
	b.mu.Lock()

	switch b.state {
	case StateOpen:
		if time.Since(b.lastFailureTime) > b.config.Timeout {
			b.state = StateHalfOpen
			b.successes = 0
		} else {
			b.mu.Unlock()
			return fmt.Errorf("circuit breaker open")
		}
	case StateHalfOpen:
		// Allow call in half-open state
	case StateClosed:
		// Allow call in closed state
	}

	b.mu.Unlock()

	err := fn()

	b.mu.Lock()
	defer b.mu.Unlock()

	if err != nil {
		b.failures++
		b.lastFailureTime = time.Now()

		if b.state == StateHalfOpen {
			b.state = StateOpen
		} else if b.failures >= b.config.MaxFailures {
			b.state = StateOpen
		}
		return err
	}

	// Success
	if b.state == StateHalfOpen {
		b.successes++
		if b.successes >= b.config.HalfOpenSuccess {
			b.state = StateClosed
			b.failures = 0
		}
	} else {
		b.failures = 0
	}

	return nil
}

// CircuitBreaker provides circuit breaker middleware.
type CircuitBreaker struct {
	config   *Config
	global   *breaker
	breakers map[string]*breaker
	mu       sync.RWMutex
}

// New creates a new circuit breaker.
func New(cfg *Config) *CircuitBreaker {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	cb := &CircuitBreaker{
		config:   cfg,
		breakers: make(map[string]*breaker),
	}

	if !cfg.PerTopic {
		cb.global = newBreaker(cfg)
	}

	return cb
}

// Middleware returns the circuit breaker middleware function.
func (cb *CircuitBreaker) Middleware() middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			var b *breaker

			if cb.config.PerTopic {
				key := cb.config.GetTopicKey(msg)
				cb.mu.RLock()
				b = cb.breakers[key]
				cb.mu.RUnlock()

				if b == nil {
					cb.mu.Lock()
					if b = cb.breakers[key]; b == nil {
						b = newBreaker(cb.config)
						cb.breakers[key] = b
					}
					cb.mu.Unlock()
				}
			} else {
				b = cb.global
			}

			return b.call(ctx, func() error {
				return next(ctx, msg)
			})
		}
	}
}

// GetState returns the current state (for testing/monitoring).
func (cb *CircuitBreaker) GetState() State {
	if cb.global != nil {
		cb.global.mu.Lock()
		defer cb.global.mu.Unlock()
		return cb.global.state
	}
	return StateClosed
}
