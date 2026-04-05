package static

import (
	"context"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/discovery"
)

func TestRegisterAndDiscover(t *testing.T) {
	r := New()
	ctx := context.Background()

	svc := &discovery.Service{
		ID:   "svc-1",
		Name: "test-service",
		Endpoints: []discovery.Endpoint{
			{Protocol: "http", Address: "localhost:8080"},
		},
	}

	if err := r.Register(ctx, svc); err != nil {
		t.Fatal(err)
	}

	services, err := r.Discover(ctx, "test-service")
	if err != nil {
		t.Fatal(err)
	}
	if len(services) != 1 {
		t.Errorf("expected 1 service, got %d", len(services))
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
		t.Error("expected no services after deregister")
	}
}

func TestDeregisterNotFound(t *testing.T) {
	r := New()
	err := r.Deregister(context.Background(), "missing")
	if err == nil {
		t.Error("expected error for missing service")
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

func TestGetServiceNotFound(t *testing.T) {
	r := New()
	_, err := r.GetService(context.Background(), "missing")
	if err == nil {
		t.Error("expected error")
	}
}

func TestListServices(t *testing.T) {
	r := New()
	ctx := context.Background()

	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "a"})
	r.Register(ctx, &discovery.Service{ID: "svc-2", Name: "b"})

	services, err := r.ListServices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(services) != 2 {
		t.Errorf("expected 2 services, got %d", len(services))
	}
}

func TestHeartbeat(t *testing.T) {
	r := New()
	ctx := context.Background()
	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "test"})

	if err := r.Heartbeat(ctx, "svc-1"); err != nil {
		t.Fatal(err)
	}
}

func TestHeartbeatNotFound(t *testing.T) {
	r := New()
	err := r.Heartbeat(context.Background(), "missing")
	if err == nil {
		t.Error("expected error")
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

func TestNewFromConfig(t *testing.T) {
	r := NewFromConfig([]*discovery.Service{
		{ID: "svc-1", Name: "a"},
		{ID: "svc-2", Name: "b"},
	})

	services, _ := r.ListServices(context.Background())
	if len(services) != 2 {
		t.Errorf("expected 2 services, got %d", len(services))
	}
}

func TestDiscoverOnlyHealthy(t *testing.T) {
	r := New()
	ctx := context.Background()

	r.Register(ctx, &discovery.Service{ID: "svc-1", Name: "test"})
	r.Register(ctx, &discovery.Service{ID: "svc-2", Name: "test", Status: discovery.ServiceStatusUnhealthy})

	services, _ := r.Discover(ctx, "test")
	if len(services) != 1 {
		t.Errorf("expected 1 healthy service, got %d", len(services))
	}
}
