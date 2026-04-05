// Package static provides a static configuration-based service registry.
package static

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/htunn/simple-service-bus/pkg/discovery"
)

// Registry is a static service registry backed by in-memory configuration.
type Registry struct {
	mu       sync.RWMutex
	services map[string]*discovery.Service
	watchers map[string][]*watcherChan
	closed   bool
}

type watcherChan struct {
	ch     chan *discovery.Event
	closed bool
	mu     sync.Mutex
}

func (w *watcherChan) send(event *discovery.Event) {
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

// New creates a new empty static registry.
func New() *Registry {
	return &Registry{
		services: make(map[string]*discovery.Service),
		watchers: make(map[string][]*watcherChan),
	}
}

// NewFromConfig creates a registry pre-populated with services.
func NewFromConfig(services []*discovery.Service) *Registry {
	r := New()
	for _, svc := range services {
		svc.RegisteredAt = time.Now()
		svc.LastHeartbeat = time.Now()
		if svc.Status == "" {
			svc.Status = discovery.ServiceStatusHealthy
		}
		r.services[svc.ID] = svc
	}
	return r
}

// Register registers a service.
func (r *Registry) Register(ctx context.Context, service *discovery.Service) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if service.ID == "" {
		return fmt.Errorf("service ID required")
	}

	service.RegisteredAt = time.Now()
	service.LastHeartbeat = time.Now()
	if service.Status == "" {
		service.Status = discovery.ServiceStatusHealthy
	}

	r.services[service.ID] = service
	r.notify(service.Name, &discovery.Event{
		Type:      discovery.EventTypeRegistered,
		Service:   service,
		Timestamp: time.Now(),
	})
	return nil
}

// Deregister removes a service registration.
func (r *Registry) Deregister(ctx context.Context, serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.services[serviceID]
	if !ok {
		return fmt.Errorf("service %s not found", serviceID)
	}

	delete(r.services, serviceID)
	r.notify(svc.Name, &discovery.Event{
		Type:      discovery.EventTypeDeregistered,
		Service:   svc,
		Timestamp: time.Now(),
	})
	return nil
}

// Discover finds services by name.
func (r *Registry) Discover(ctx context.Context, serviceName string) ([]*discovery.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var results []*discovery.Service
	for _, svc := range r.services {
		if svc.Name == serviceName && svc.Status == discovery.ServiceStatusHealthy {
			results = append(results, svc)
		}
	}
	return results, nil
}

// Watch watches for service changes.
func (r *Registry) Watch(ctx context.Context, serviceName string) (<-chan *discovery.Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	ch := make(chan *discovery.Event, 16)
	wc := &watcherChan{ch: ch}
	r.watchers[serviceName] = append(r.watchers[serviceName], wc)

	go func() {
		<-ctx.Done()
		wc.safeClose()
	}()

	return ch, nil
}

// GetService retrieves a specific service by ID.
func (r *Registry) GetService(ctx context.Context, serviceID string) (*discovery.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	svc, ok := r.services[serviceID]
	if !ok {
		return nil, fmt.Errorf("service %s not found", serviceID)
	}
	return svc, nil
}

// ListServices lists all registered services.
func (r *Registry) ListServices(ctx context.Context) ([]*discovery.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	services := make([]*discovery.Service, 0, len(r.services))
	for _, svc := range r.services {
		services = append(services, svc)
	}
	return services, nil
}

// Heartbeat sends a heartbeat for a service.
func (r *Registry) Heartbeat(ctx context.Context, serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	svc, ok := r.services[serviceID]
	if !ok {
		return fmt.Errorf("service %s not found", serviceID)
	}

	svc.LastHeartbeat = time.Now()
	if svc.Status == discovery.ServiceStatusUnhealthy {
		svc.Status = discovery.ServiceStatusHealthy
		r.notify(svc.Name, &discovery.Event{
			Type:      discovery.EventTypeHealthChanged,
			Service:   svc,
			Timestamp: time.Now(),
		})
	}
	return nil
}

func (r *Registry) notify(serviceName string, event *discovery.Event) {
	for _, w := range r.watchers[serviceName] {
		w.send(event)
	}
}
