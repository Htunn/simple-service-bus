// Package memory provides an in-memory key-value store implementation.
package memory

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/htunn/simple-service-bus/pkg/store"
)

// Store implements an in-memory key-value store.
type Store struct {
	mu       sync.RWMutex
	data     map[string]*entry
	watchers map[string][]*watcherChan
	options  Options
	closed   bool
}

// entry holds a value with optional TTL.
type entry struct {
	value     []byte
	expiresAt *time.Time
}

// watcherChan wraps a channel with a closed flag.
type watcherChan struct {
	ch     chan *store.WatchEvent
	closed bool
	mu     sync.Mutex
}

// send safely sends to the channel.
func (w *watcherChan) send(event *store.WatchEvent) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.closed {
		select {
		case w.ch <- event:
		default:
			// Channel full, skip
		}
	}
}

// safeCclose safely closes the channel.
func (w *watcherChan) safeClose() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.closed {
		close(w.ch)
		w.closed = true
	}
}

// Options configures the in-memory store.
type Options struct {
	// CleanupInterval for removing expired entries
	CleanupInterval time.Duration
}

// New creates a new in-memory store.
func New(opts ...Option) *Store {
	options := Options{
		CleanupInterval: time.Minute,
	}

	for _, opt := range opts {
		opt(&options)
	}

	s := &Store{
		data:     make(map[string]*entry),
		watchers: make(map[string][]*watcherChan),
		options:  options,
	}

	// Start cleanup goroutine
	go s.cleanup()

	return s
}

// Option is a functional option for the store.
type Option func(*Options)

// WithCleanupInterval sets the TTL cleanup interval.
func WithCleanupInterval(interval time.Duration) Option {
	return func(o *Options) {
		o.CleanupInterval = interval
	}
}

// Get retrieves a value by key.
func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	e, exists := s.data[key]
	if !exists {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	// Check expiration
	if e.expiresAt != nil && time.Now().After(*e.expiresAt) {
		return nil, fmt.Errorf("key expired: %s", key)
	}

	// Return copy of value
	valueCopy := make([]byte, len(e.value))
	copy(valueCopy, e.value)

	return valueCopy, nil
}

// Put stores a value with a key.
func (s *Store) Put(ctx context.Context, key string, value []byte) error {
	return s.PutWithTTL(ctx, key, value, 0)
}

// PutWithTTL stores a value with a time-to-live.
func (s *Store) PutWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Store value
	valueCopy := make([]byte, len(value))
	copy(valueCopy, value)

	e := &entry{
		value: valueCopy,
	}

	if ttl > 0 {
		expiresAt := time.Now().Add(ttl)
		e.expiresAt = &expiresAt
	}

	s.data[key] = e

	// Notify watchers
	s.notifyWatchers(key, valueCopy, store.WatchEventTypePut)

	return nil
}

// Delete removes a key.
func (s *Store) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[key]; !exists {
		return fmt.Errorf("key not found: %s", key)
	}

	delete(s.data, key)

	// Notify watchers
	s.notifyWatchers(key, nil, store.WatchEventTypeDelete)

	return nil
}

// Exists checks if a key exists.
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	e, exists := s.data[key]
	if !exists {
		return false, nil
	}

	// Check expiration
	if e.expiresAt != nil && time.Now().After(*e.expiresAt) {
		return false, nil
	}

	return true, nil
}

// List returns all keys with a given prefix.
func (s *Store) List(ctx context.Context, prefix string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0)
	now := time.Now()

	for k, e := range s.data {
		// Check prefix
		if prefix != "" && !strings.HasPrefix(k, prefix) {
			continue
		}

		// Check expiration
		if e.expiresAt != nil && now.After(*e.expiresAt) {
			continue
		}

		keys = append(keys, k)
	}

	return keys, nil
}

// Watch watches for changes to a key.
func (s *Store) Watch(ctx context.Context, key string) (<-chan *store.WatchEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan *store.WatchEvent, 10)
	watcher := &watcherChan{ch: ch}

	if s.watchers[key] == nil {
		s.watchers[key] = make([]*watcherChan, 0)
	}
	s.watchers[key] = append(s.watchers[key], watcher)

	// Start goroutine to close channel when context is done
	go func() {
		<-ctx.Done()
		s.removeWatcher(key, watcher)
		watcher.safeClose()
	}()

	return ch, nil
}

// notifyWatchers notifies all watchers of a key change.
func (s *Store) notifyWatchers(key string, value []byte, eventType store.WatchEventType) {
	watchers, exists := s.watchers[key]
	if !exists {
		return
	}

	event := &store.WatchEvent{
		Key:       key,
		Value:     value,
		Type:      eventType,
		Timestamp: time.Now(),
	}

	for _, w := range watchers {
		w.send(event)
	}
}

// removeWatcher removes a watcher channel.
func (s *Store) removeWatcher(key string, watcher *watcherChan) {
	s.mu.Lock()
	defer s.mu.Unlock()

	watchers, exists := s.watchers[key]
	if !exists {
		return
	}

	newWatchers := make([]*watcherChan, 0, len(watchers)-1)
	for _, w := range watchers {
		if w != watcher {
			newWatchers = append(newWatchers, w)
		}
	}

	if len(newWatchers) > 0 {
		s.watchers[key] = newWatchers
	} else {
		delete(s.watchers, key)
	}
}

// cleanup periodically removes expired entries.
func (s *Store) cleanup() {
	ticker := time.NewTicker(s.options.CleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		expiredKeys := make([]string, 0)

		for k, e := range s.data {
			if e.expiresAt != nil && now.After(*e.expiresAt) {
				expiredKeys = append(expiredKeys, k)
			}
		}

		for _, k := range expiredKeys {
			delete(s.data, k)
			// Notify watchers
			s.notifyWatchers(k, nil, store.WatchEventTypeDelete)
		}

		s.mu.Unlock()
	}
}

// Close closes the store.
func (s *Store) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	// Close all watcher channels
	for _, watchers := range s.watchers {
		for _, w := range watchers {
			w.safeClose()
		}
	}

	s.watchers = make(map[string][]*watcherChan)
	s.data = make(map[string]*entry)
	s.closed = true

	return nil
}

// Name returns the store name.
func (s *Store) Name() string {
	return "memory"
}
