package bolt

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func tempDB(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	return filepath.Join(dir, "test.db")
}

func TestPutGet(t *testing.T) {
	s, err := New(WithPath(tempDB(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())

	ctx := context.Background()
	if err := s.Put(ctx, "k1", []byte("v1")); err != nil {
		t.Fatal(err)
	}

	val, err := s.Get(ctx, "k1")
	if err != nil {
		t.Fatal(err)
	}
	if string(val) != "v1" {
		t.Errorf("expected v1, got %s", val)
	}
}

func TestGetNotFound(t *testing.T) {
	s, err := New(WithPath(tempDB(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())

	_, err = s.Get(context.Background(), "missing")
	if err == nil {
		t.Error("expected error for missing key")
	}
}

func TestDelete(t *testing.T) {
	s, err := New(WithPath(tempDB(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())

	ctx := context.Background()
	s.Put(ctx, "k1", []byte("v1"))

	if err := s.Delete(ctx, "k1"); err != nil {
		t.Fatal(err)
	}

	_, err = s.Get(ctx, "k1")
	if err == nil {
		t.Error("expected error after delete")
	}
}

func TestDeleteNotFound(t *testing.T) {
	s, err := New(WithPath(tempDB(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())

	err = s.Delete(context.Background(), "missing")
	if err == nil {
		t.Error("expected error for missing key")
	}
}

func TestExists(t *testing.T) {
	s, err := New(WithPath(tempDB(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())

	ctx := context.Background()
	exists, _ := s.Exists(ctx, "k1")
	if exists {
		t.Error("expected key to not exist")
	}

	s.Put(ctx, "k1", []byte("v1"))
	exists, _ = s.Exists(ctx, "k1")
	if !exists {
		t.Error("expected key to exist")
	}
}

func TestList(t *testing.T) {
	s, err := New(WithPath(tempDB(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())

	ctx := context.Background()
	s.Put(ctx, "user:1", []byte("a"))
	s.Put(ctx, "user:2", []byte("b"))
	s.Put(ctx, "order:1", []byte("c"))

	keys, err := s.List(ctx, "user:")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d", len(keys))
	}

	allKeys, err := s.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(allKeys) != 3 {
		t.Errorf("expected 3 keys, got %d", len(allKeys))
	}
}

func TestWatch(t *testing.T) {
	s, err := New(WithPath(tempDB(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch, err := s.Watch(ctx, "k1")
	if err != nil {
		t.Fatal(err)
	}

	s.Put(context.Background(), "k1", []byte("v1"))

	event := <-ch
	if event.Key != "k1" || string(event.Value) != "v1" {
		t.Errorf("unexpected event: %+v", event)
	}
}

func TestName(t *testing.T) {
	s, err := New(WithPath(tempDB(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())

	if s.Name() != "bolt" {
		t.Errorf("expected bolt, got %s", s.Name())
	}
}

func TestNewInvalidPath(t *testing.T) {
	_, err := New(WithPath(filepath.Join(os.DevNull, "impossible", "db")))
	if err == nil {
		t.Error("expected error for invalid path")
	}
}
