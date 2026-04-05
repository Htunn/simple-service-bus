package engine

import (
	"context"
	"fmt"
	"sync"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/router"
)

// Router implements message routing based on conditions.
type Router struct {
	mu     sync.RWMutex
	routes []*router.Route
}

// New creates a new router.
func New() *Router {
	return &Router{
		routes: make([]*router.Route, 0),
	}
}

// AddRoute adds a new route.
func (r *Router) AddRoute(route *router.Route) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Validate route
	if route == nil {
		return fmt.Errorf("route cannot be nil")
	}
	if route.ID == "" {
		return fmt.Errorf("route ID required")
	}
	if route.Condition == nil {
		return fmt.Errorf("route condition required")
	}
	if len(route.Destinations) == 0 {
		return fmt.Errorf("route must have at least one destination")
	}

	// Check for duplicate ID
	for _, existing := range r.routes {
		if existing.ID == route.ID {
			return fmt.Errorf("route with ID %s already exists", route.ID)
		}
	}

	r.routes = append(r.routes, route)
	// Sort by priority (higher priority first)
	r.sortRoutes()

	return nil
}

// RemoveRoute removes a route by ID.
func (r *Router) RemoveRoute(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, route := range r.routes {
		if route.ID == id {
			r.routes = append(r.routes[:i], r.routes[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("route %s not found", id)
}

// Match matches a message against all routes and returns matching routes.
func (r *Router) Match(ctx context.Context, msg *message.Message) ([]*router.Route, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	results := make([]*router.Route, 0)

	for _, route := range r.routes {
		if !route.Enabled {
			continue
		}

		matches, err := route.Condition.Evaluate(ctx, msg)
		if err != nil {
			return nil, fmt.Errorf("error evaluating route %s: %w", route.ID, err)
		}

		if matches {
			results = append(results, route)

			// If route is exclusive, stop processing more routes
			if route.Metadata != nil {
				if exclusive, ok := route.Metadata["exclusive"].(bool); ok && exclusive {
					break
				}
			}
		}
	}

	return results, nil
}

// Route processes a message through matching routes and returns results.
func (r *Router) Route(ctx context.Context, env *message.Envelope) ([]*router.RouteResult, error) {
	// Match the message against routes
	routes, err := r.Match(ctx, env.Message)
	if err != nil {
		return nil, err
	}

	// Build results for each matching route and destination
	results := make([]*router.RouteResult, 0)
	for _, route := range routes {
		for _, dest := range route.Destinations {
			result := &router.RouteResult{
				Route:       route,
				Envelope:    env,
				Destination: dest,
				Error:       nil,
			}
			results = append(results, result)
		}
	}

	return results, nil
}

// GetRoute retrieves a route by ID.
func (r *Router) GetRoute(id string) (*router.Route, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, route := range r.routes {
		if route.ID == id {
			return route, nil
		}
	}

	return nil, fmt.Errorf("route %s not found", id)
}

// ListRoutes returns all routes.
func (r *Router) ListRoutes() []*router.Route {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return copy
	routes := make([]*router.Route, len(r.routes))
	copy(routes, r.routes)

	return routes
}

// UpdateRoute updates an existing route.
func (r *Router) UpdateRoute(route *router.Route) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, existing := range r.routes {
		if existing.ID == route.ID {
			r.routes[i] = route
			r.sortRoutes()
			return nil
		}
	}

	return fmt.Errorf("route %s not found", route.ID)
}

// sortRoutes sorts routes by priority (higher first).
func (r *Router) sortRoutes() {
	// Simple bubble sort (fine for small number of routes)
	for i := 0; i < len(r.routes); i++ {
		for j := i + 1; j < len(r.routes); j++ {
			if r.routes[j].Priority > r.routes[i].Priority {
				r.routes[i], r.routes[j] = r.routes[j], r.routes[i]
			}
		}
	}
}
