// Package mdns provides mDNS-based service discovery using multicast DNS.
package mdns

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/htunn/simple-service-bus/pkg/discovery"
)

// Registry implements mDNS-based service discovery.
type Registry struct {
	mu       sync.RWMutex
	services map[string]*discovery.Service
	watchers map[string][]*watcherChan
	domain   string
	ttl      time.Duration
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

// Options configures the mDNS registry.
type Options struct {
	Domain string
	TTL    time.Duration
}

// Option is a functional option.
type Option func(*Options)

// WithDomain sets the mDNS domain.
func WithDomain(domain string) Option {
	return func(o *Options) { o.Domain = domain }
}

// WithTTL sets the service TTL.
func WithTTL(ttl time.Duration) Option {
	return func(o *Options) { o.TTL = ttl }
}

// New creates a new mDNS registry.
func New(opts ...Option) *Registry {
	options := Options{
		Domain: "local",
		TTL:    30 * time.Second,
	}
	for _, opt := range opts {
		opt(&options)
	}

	return &Registry{
		services: make(map[string]*discovery.Service),
		watchers: make(map[string][]*watcherChan),
		domain:   options.Domain,
		ttl:      options.TTL,
	}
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
	service.TTL = r.ttl
	if service.Status == "" {
		service.Status = discovery.ServiceStatusHealthy
	}
	if service.Metadata == nil {
		service.Metadata = make(map[string]string)
	}
	service.Metadata["mdns.domain"] = r.domain
	service.Metadata["mdns.hostname"] = fmt.Sprintf("%s.%s.%s", service.ID, service.Name, r.domain)

	r.services[service.ID] = service
	r.notify(service.Name, &discovery.Event{
		Type:      discovery.EventTypeRegistered,
		Service:   service,
		Timestamp: time.Now(),
	})
	return nil
}

// Deregister removes a service.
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

// Discover finds services by name, excluding expired ones.
func (r *Registry) Discover(ctx context.Context, serviceName string) ([]*discovery.Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	now := time.Now()
	var results []*discovery.Service
	for _, svc := range r.services {
		if svc.Name != serviceName {
			continue
		}
		if svc.TTL > 0 && now.Sub(svc.LastHeartbeat) > svc.TTL {
			continue
		}
		if svc.Status == discovery.ServiceStatusHealthy {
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

// GetService retrieves a service by ID.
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
	return nil
}

func (r *Registry) notify(serviceName string, event *discovery.Event) {
	for _, w := range r.watchers[serviceName] {
		w.send(event)
	}
}

// DetectLocalAddress returns the first non-loopback IPv4 address.
func DetectLocalAddress() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.IP.String(), nil
			}
		}
	}
	return "127.0.0.1", nil
}
