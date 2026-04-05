package message

import (
	"testing"
	"time"
)

func TestNewMessage(t *testing.T) {
	body := []byte("test body")
	msg := NewMessage(body)

	if msg == nil {
		t.Fatal("Expected non-nil message")
	}
	if msg.Headers == nil {
		t.Error("Expected initialized Headers map")
	}
	if msg.Metadata == nil {
		t.Error("Expected initialized Metadata map")
	}
	if string(msg.Body) != string(body) {
		t.Errorf("Expected body %s, got %s", body, msg.Body)
	}
	if msg.ContentType != "application/octet-stream" {
		t.Errorf("Expected content type application/octet-stream, got %s", msg.ContentType)
	}
	if msg.Timestamp.IsZero() {
		t.Error("Expected non-zero timestamp")
	}
}

func TestNewMessageWithID(t *testing.T) {
	id := "test-id-123"
	body := []byte("test body")
	msg := NewMessageWithID(id, body)

	if msg.ID != id {
		t.Errorf("Expected ID %s, got %s", id, msg.ID)
	}
}

func TestMessage_Clone(t *testing.T) {
	original := NewMessage([]byte("original body"))
	original.SetHeader("key1", "value1")
	original.SetMetadata("meta1", "metavalue1")
	original.ContentType = "application/json"

	clone := original.Clone()

	// Verify clone has same values
	if clone.ID != original.ID {
		t.Error("Clone ID should match original")
	}
	if clone.ContentType != original.ContentType {
		t.Error("Clone ContentType should match original")
	}
	if string(clone.Body) != string(original.Body) {
		t.Error("Clone Body should match original")
	}

	// Verify clone is independent
	clone.SetHeader("key1", "modified")
	if original.Headers["key1"] == "modified" {
		t.Error("Modifying clone should not affect original")
	}

	clone.Body[0] = 'X'
	if original.Body[0] == 'X' {
		t.Error("Modifying clone body should not affect original")
	}
}

func TestMessage_Headers(t *testing.T) {
	msg := NewMessage([]byte("test"))

	// Test SetHeader
	msg.SetHeader("Content-Type", "application/json")
	msg.SetHeader("Authorization", "Bearer token")

	// Test GetHeader
	val, ok := msg.GetHeader("Content-Type")
	if !ok {
		t.Error("Expected header to exist")
	}
	if val != "application/json" {
		t.Errorf("Expected application/json, got %s", val)
	}

	// Test non-existent header
	_, ok = msg.GetHeader("NonExistent")
	if ok {
		t.Error("Expected header to not exist")
	}
}

func TestMessage_Metadata(t *testing.T) {
	msg := NewMessage([]byte("test"))

	// Test SetMetadata
	msg.SetMetadata("retries", 3)
	msg.SetMetadata("source", "service-a")

	// Test GetMetadata
	val, ok := msg.GetMetadata("retries")
	if !ok {
		t.Error("Expected metadata to exist")
	}
	if val != 3 {
		t.Errorf("Expected 3, got %v", val)
	}

	// Test non-existent metadata
	_, ok = msg.GetMetadata("NonExistent")
	if ok {
		t.Error("Expected metadata to not exist")
	}
}

func TestNewEnvelope(t *testing.T) {
	msg := NewMessage([]byte("test"))
	env := NewEnvelope(msg)

	if env.Message != msg {
		t.Error("Expected envelope to wrap the message")
	}
	if env.CorrelationID != msg.ID {
		t.Error("Expected correlation ID to match message ID")
	}
	if env.Priority != 5 {
		t.Errorf("Expected default priority 5, got %d", env.Priority)
	}
}

func TestEnvelope_Chaining(t *testing.T) {
	msg := NewMessage([]byte("test"))
	env := NewEnvelope(msg).
		WithSource("service-a").
		WithDestination("service-b").
		WithTopic("orders.new").
		WithPriority(8).
		WithTTL(5 * time.Second).
		WithReplyTo("service-a.responses")

	if env.Source != "service-a" {
		t.Errorf("Expected source service-a, got %s", env.Source)
	}
	if env.Destination != "service-b" {
		t.Errorf("Expected destination service-b, got %s", env.Destination)
	}
	if env.Topic != "orders.new" {
		t.Errorf("Expected topic orders.new, got %s", env.Topic)
	}
	if env.Priority != 8 {
		t.Errorf("Expected priority 8, got %d", env.Priority)
	}
	if env.TTL != 5*time.Second {
		t.Errorf("Expected TTL 5s, got %v", env.TTL)
	}
	if env.ReplyTo != "service-a.responses" {
		t.Errorf("Expected replyTo service-a.responses, got %s", env.ReplyTo)
	}
}

func TestEnvelope_Priority(t *testing.T) {
	msg := NewMessage([]byte("test"))

	// Test priority clamping - too low
	env := NewEnvelope(msg).WithPriority(-5)
	if env.Priority != 0 {
		t.Errorf("Expected priority clamped to 0, got %d", env.Priority)
	}

	// Test priority clamping - too high
	env = NewEnvelope(msg).WithPriority(15)
	if env.Priority != 9 {
		t.Errorf("Expected priority clamped to 9, got %d", env.Priority)
	}

	// Test valid priority
	env = NewEnvelope(msg).WithPriority(7)
	if env.Priority != 7 {
		t.Errorf("Expected priority 7, got %d", env.Priority)
	}
}

func TestEnvelope_IsExpired(t *testing.T) {
	msg := NewMessage([]byte("test"))

	// Test without TTL (should never expire)
	env := NewEnvelope(msg)
	if env.IsExpired() {
		t.Error("Message without TTL should not expire")
	}

	// Test with TTL in the future
	env = NewEnvelope(msg).WithTTL(10 * time.Second)
	if env.IsExpired() {
		t.Error("Message with future TTL should not be expired")
	}

	// Test with expired TTL
	pastMsg := NewMessage([]byte("test"))
	pastMsg.Timestamp = time.Now().UTC().Add(-10 * time.Second)
	env = NewEnvelope(pastMsg).WithTTL(5 * time.Second)
	if !env.IsExpired() {
		t.Error("Message with past TTL should be expired")
	}
}

func TestEnvelope_IncrementRetry(t *testing.T) {
	msg := NewMessage([]byte("test"))
	env := NewEnvelope(msg)

	if env.RetryCount != 0 {
		t.Errorf("Expected initial retry count 0, got %d", env.RetryCount)
	}

	count := env.IncrementRetry()
	if count != 1 {
		t.Errorf("Expected retry count 1, got %d", count)
	}
	if env.RetryCount != 1 {
		t.Errorf("Expected envelope retry count 1, got %d", env.RetryCount)
	}

	env.IncrementRetry()
	if env.RetryCount != 2 {
		t.Errorf("Expected envelope retry count 2, got %d", env.RetryCount)
	}
}
