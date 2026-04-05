package mdns

import (
	"context"
	"testing"
	"time"

	"github.com/htunn/simple-service-bus/pkg/discovery"
)

func TestRegisterAndDiscover(t *testing.T) {
	r := New()
	ctx := context.Background()

	svc := &discovery.Service{
		ID:   "svc-1",
		Name: "api",
		Endpoints: []discovery.Endpoint{
			{Protocol: "http", Address: "localhost:8080"},
		},
	}

	if err := r.Register(ctx, svc); err != nil {
		t.Fatal(err)
	}

	services, err := r.Discover(ctx, "api")
	if err != nil {
		t.Fatal(err)
	}
	if len(services) != 1 {
		t.Fatalf("expected 1 service, got %d", len(services))
	}
	if services[0].Metadata["mdns.domain"] != "local" {
		t.Error("expected mdns.domain metadata")
	}
}

func TestRegisterEmptyID(t *testing.T) {
	r := New()
	err := r.Register(context.Background(), &discovery.Service{})
	if err == nil {
		t.Error("expected error for empty ID")
	}
}

func TestDeregister(t *testing.T) {
	r := New()
	ctx := context.Background()
	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "test"})

	if err := r.Deregister(ctx, "svc-1"); err != nil {
		t.Fatal(err)
	}

	services, _ := r.Discover(ctx, "test")
	if len(services) != 0 {
		t.Error("expected no services")
	}
}

func TestDeregisterNotFound(t *testing.T) {
	r := New()
	err := r.Deregister(context.Background(), "missing")
	if err == nil {
		t.Error("expected error")
	}
}

func TestTTLExpiry(t *testing.T) {
	r := New(WithTTL(1 * time.Millisecond))
	ctx := context.Background()

	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "test"})

	// Wait for TTL to expire
	time.Sleep(5 * time.Millisecond)

	services, _ := r.Discover(ctx, "test")
	if len(services) != 0 {
		t.Error("expected expired service to be excluded")
	}
}

func TestHeartbeatKeepsAlive(t *testing.T) {
	r := New(WithTTL(50 * time.Millisecond))
	ctx := context.Background()

	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "test"})
	time.Sleep(30 * time.Millisecond)

	r.Heartbeat(ctx, "svc-1")

	services, _ := r.Discover(ctx, "test")
	if len(services) != 1 {
		t.Error("expected heartbeat to keep service alive")
	}
}

func TestGetService(t *testing.T) {
	r := New()
	ctx := context.Background()
	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "test"})

	svc, err := r.GetService(ctx, "svc-1")
	if err != nil {
		t.Fatal(err)
	}
	if svc.Name != "test" {
		t.Errorf("expected test, got %s", svc.Name)
	}
}

func TestListServices(t *testing.T) {
	r := New()
	ctx := context.Background()
	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "a"})
	r.Register(ctx, &discovery.Service{ID: "svc-2", Name: "b"})

	services, _ := r.ListServices(ctx)
	if len(services) != 2 {
		t.Errorf("expected 2, got %d", len(services))
	}
}

func TestWatch(t *testing.T) {
	r := New()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch, err := r.Watch(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}

	r.Register(context.Background(), &discovery.Service{ID: "svc-1", Name: "test"})
	event := <-ch
	if event.Type != discovery.EventTypeRegistered {
		t.Errorf("expected registered, got %s", event.Type)
	}
}

func TestDetectLocalAddress(t *testing.T) {
	addr, err := DetectLocalAddress()
	if err != nil {
		t.Fatal(err)
	}
	if addr == "" {
		t.Error("expected non-empty address")
	}
}

func TestCustomDomain(t *testing.T) {
	r := New(WithDomain("mynet"))
	ctx := context.Background()
	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "test"})

	svc, _ := r.GetService(ctx, "svc-1")
	if svc.Metadata["mdns.domain"] != "mynet" {
		t.Errorf("expected mynet domain, got %s", svc.Metadata["mdns.domain"])
	}
}
