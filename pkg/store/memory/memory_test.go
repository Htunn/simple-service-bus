package memory

import (
	"context"
	"testing"
	"time"

	"github.com/htunn/simple-service-bus/pkg/store"
)

func TestStore_PutGet(t *testing.T) {
	s := New()
	defer s.Close(context.Background())
	ctx := context.Background()

	key := "test-key"
	value := []byte("test-value")

	if err := s.Put(ctx, key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	retrieved, err := s.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if string(retrieved) != string(value) {
		t.Errorf("Expected '%s', got '%s'", string(value), string(retrieved))
	}
}

func TestStore_Delete(t *testing.T) {
	s := New()
	defer s.Close(context.Background())
	ctx := context.Background()

	key := "test-key"
	value := []byte("test-value")

	s.Put(ctx, key, value)

	if err := s.Delete(ctx, key); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err := s.Get(ctx, key)
	if err == nil {
		t.Fatal("Expected error when getting deleted key")
	}
}

func TestStore_Exists(t *testing.T) {
	s := New()
	defer s.Close(context.Background())
	ctx := context.Background()

	key := "test-key"

	exists, err := s.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if exists {
		t.Fatal("Key should not exist")
	}

	s.Put(ctx, key, []byte("value"))

	exists, err = s.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exists {
		t.Fatal("Key should exist")
	}
}

func TestStore_List(t *testing.T) {
	s := New()
	defer s.Close(context.Background())
	ctx := context.Background()

	s.Put(ctx, "user:1", []byte("alice"))
	s.Put(ctx, "user:2", []byte("bob"))
	s.Put(ctx, "order:1", []byte("order1"))

	keys, err := s.List(ctx, "user:")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(keys) != 2 {
		t.Errorf("Expected 2 keys, got %d", len(keys))
	}
}

func TestStore_TTL(t *testing.T) {
	s := New(WithCleanupInterval(100 * time.Millisecond))
	defer s.Close(context.Background())
	ctx := context.Background()

	key := "ttl-key"
	value := []byte("expires-soon")

	// Set with 200ms TTL
	if err := s.PutWithTTL(ctx, key, value, 200*time.Millisecond); err != nil {
		t.Fatalf("PutWithTTL failed: %v", err)
	}

	// Should exist immediately
	exists, _ := s.Exists(ctx, key)
	if !exists {
		t.Fatal("Key should exist")
	}

	// Wait for expiration
	time.Sleep(300 * time.Millisecond)

	// Should not exist
	exists, _ = s.Exists(ctx, key)
	if exists {
		t.Fatal("Key should have expired")
	}
}

func TestStore_Watch(t *testing.T) {
	s := New()
	defer s.Close(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	key := "watched-key"

	// Start watching
	eventCh, err := s.Watch(ctx, key)
	if err != nil {
		t.Fatalf("Watch failed: %v", err)
	}

	// Put a value
	go func() {
		time.Sleep(100 * time.Millisecond)
		s.Put(context.Background(), key, []byte("new-value"))
	}()

	// Wait for event
	select {
	case event := <-eventCh:
		if event.Type != store.WatchEventTypePut {
			t.Errorf("Expected PUT event, got %s", event.Type)
		}
		if event.Key != key {
			t.Errorf("Expected key '%s', got '%s'", key, event.Key)
		}
		if string(event.Value) != "new-value" {
			t.Errorf("Expected value 'new-value', got '%s'", string(event.Value))
		}
	case <-time.After(time.Second):
		t.Fatal("Did not receive watch event")
	}

	// Delete the value
	go func() {
		time.Sleep(100 * time.Millisecond)
		s.Delete(context.Background(), key)
	}()

	// Wait for delete event
	select {
	case event := <-eventCh:
		if event.Type != store.WatchEventTypeDelete {
			t.Errorf("Expected DELETE event, got %s", event.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("Did not receive delete event")
	}
}

func TestStore_Name(t *testing.T) {
	s := New()
	if s.Name() != "memory" {
		t.Errorf("Expected name 'memory', got '%s'", s.Name())
	}
}
