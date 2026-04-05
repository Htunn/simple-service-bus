// Package bolt provides a BoltDB-backed key-value store implementation.
package bolt

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/htunn/simple-service-bus/pkg/store"
	bolt "go.etcd.io/bbolt"
)

var defaultBucket = []byte("ssb")

// Store implements a BoltDB-backed key-value store.
type Store struct {
	mu       sync.RWMutex
	db       *bolt.DB
	bucket   []byte
	watchers map[string][]*watcherChan
	closed   bool
}

type watcherChan struct {
	ch     chan *store.WatchEvent
	closed bool
	mu     sync.Mutex
}

func (w *watcherChan) send(event *store.WatchEvent) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.closed {
		select {
		case w.ch <- event:
		default:
		}
	}
}

func (w *watcherChan) safeClose() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.closed {
		close(w.ch)
		w.closed = true
	}
}

// Options configures the BoltDB store.
type Options struct {
	Path    string
	Bucket  string
	Timeout time.Duration
}

// Option is a functional option for the store.
type Option func(*Options)

// WithPath sets the database file path.
func WithPath(path string) Option {
	return func(o *Options) { o.Path = path }
}

// WithBucket sets the bucket name.
func WithBucket(bucket string) Option {
	return func(o *Options) { o.Bucket = bucket }
}

// WithTimeout sets the file lock timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(o *Options) { o.Timeout = timeout }
}

// New creates a new BoltDB store.
func New(opts ...Option) (*Store, error) {
	options := Options{
		Path:    "ssb.db",
		Bucket:  "ssb",
		Timeout: 1 * time.Second,
	}
	for _, opt := range opts {
		opt(&options)
	}

	bucket := []byte(options.Bucket)
	if len(bucket) == 0 {
		bucket = defaultBucket
	}

	db, err := bolt.Open(options.Path, 0600, &bolt.Options{
		Timeout: options.Timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open bolt database: %w", err)
	}

	err = db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(bucket)
		return err
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create bucket: %w", err)
	}

	return &Store{
		db:       db,
		bucket:   bucket,
		watchers: make(map[string][]*watcherChan),
	}, nil
}

// Get retrieves a value by key.
func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var value []byte
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(s.bucket)
		if b == nil {
			return fmt.Errorf("bucket not found")
		}
		v := b.Get([]byte(key))
		if v == nil {
			return fmt.Errorf("key not found: %s", key)
		}
		value = make([]byte, len(v))
		copy(value, v)
		return nil
	})
	return value, err
}

// Put stores a value with a key.
func (s *Store) Put(ctx context.Context, key string, value []byte) error {
	return s.PutWithTTL(ctx, key, value, 0)
}

// PutWithTTL stores a value with a TTL. BoltDB does not natively support TTL,
// so the TTL parameter is ignored.
func (s *Store) PutWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(s.bucket)
		if b == nil {
			return fmt.Errorf("bucket not found")
		}
		return b.Put([]byte(key), value)
	})
	if err != nil {
		return err
	}

	s.notifyWatchers(key, value, store.WatchEventTypePut)
	return nil
}

// Delete removes a key.
func (s *Store) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(s.bucket)
		if b == nil {
			return fmt.Errorf("bucket not found")
		}
		if b.Get([]byte(key)) == nil {
			return fmt.Errorf("key not found: %s", key)
		}
		return b.Delete([]byte(key))
	})
	if err != nil {
		return err
	}

	s.notifyWatchers(key, nil, store.WatchEventTypeDelete)
	return nil
}

// Exists checks if a key exists.
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var exists bool
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(s.bucket)
		if b == nil {
			return nil
		}
		exists = b.Get([]byte(key)) != nil
		return nil
	})
	return exists, err
}

// List returns all keys with a given prefix.
func (s *Store) List(ctx context.Context, prefix string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var keys []string
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(s.bucket)
		if b == nil {
			return nil
		}
		c := b.Cursor()
		if prefix == "" {
			for k, _ := c.First(); k != nil; k, _ = c.Next() {
				keys = append(keys, string(k))
			}
		} else {
			p := []byte(prefix)
			for k, _ := c.Seek(p); k != nil && strings.HasPrefix(string(k), prefix); k, _ = c.Next() {
				keys = append(keys, string(k))
			}
		}
		return nil
	})
	return keys, err
}

// Watch watches for changes to a key.
func (s *Store) Watch(ctx context.Context, key string) (<-chan *store.WatchEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan *store.WatchEvent, 16)
	wc := &watcherChan{ch: ch}
	s.watchers[key] = append(s.watchers[key], wc)

	go func() {
		<-ctx.Done()
		wc.safeClose()
	}()

	return ch, nil
}

// Close closes the store.
func (s *Store) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}
	s.closed = true

	for _, watchers := range s.watchers {
		for _, w := range watchers {
			w.safeClose()
		}
	}

	return s.db.Close()
}

// Name returns the store name.
func (s *Store) Name() string {
	return "bolt"
}

func (s *Store) notifyWatchers(key string, value []byte, eventType store.WatchEventType) {
	event := &store.WatchEvent{
		Key:       key,
		Value:     value,
		Type:      eventType,
		Timestamp: time.Now(),
	}
	if watchers, ok := s.watchers[key]; ok {
		for _, w := range watchers {
			w.send(event)
		}
	}
}
