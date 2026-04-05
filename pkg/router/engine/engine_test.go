package engine

import (
	"context"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/router"
)

// mockCondition is a simple condition for testing.
type mockCondition struct {
	shouldMatch bool
}

func (c *mockCondition) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	return c.shouldMatch, nil
}

func (c *mockCondition) String() string {
	if c.shouldMatch {
		return "always-match"
	}
	return "never-match"
}

func TestRouterAddRoute(t *testing.T) {
	r := New()

	route := &router.Route{
		ID:           "route1",
		Name:         "Test Route",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1"},
		Enabled:      true,
		Priority:     5,
	}

	// Add route
	err := r.AddRoute(route)
	if err != nil {
		t.Fatalf("AddRoute failed: %v", err)
	}

	// Verify route was added
	routes := r.ListRoutes()
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
	if routes[0].ID != "route1" {
		t.Errorf("expected route1, got %s", routes[0].ID)
	}

	// Try adding duplicate
	err = r.AddRoute(route)
	if err == nil {
		t.Error("expected error when adding duplicate route")
	}

	// Test validation
	tests := []struct {
		name  string
		route *router.Route
		want  string
	}{
		{
			name:  "nil route",
			route: nil,
			want:  "route cannot be nil",
		},
		{
			name: "empty ID",
			route: &router.Route{
				Condition:    &mockCondition{shouldMatch: true},
				Destinations: []string{"dest1"},
			},
			want: "route ID required",
		},
		{
			name: "nil condition",
			route: &router.Route{
				ID:           "route2",
				Destinations: []string{"dest1"},
			},
			want: "route condition required",
		},
		{
			name: "no destinations",
			route: &router.Route{
				ID:        "route3",
				Condition: &mockCondition{shouldMatch: true},
			},
			want: "route must have at least one destination",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := r.AddRoute(tt.route)
			if err == nil {
				t.Error("expected error, got nil")
			} else if err.Error() != tt.want {
				t.Errorf("expected error %q, got %q", tt.want, err.Error())
			}
		})
	}
}

func TestRouterRemoveRoute(t *testing.T) {
	r := New()

	route := &router.Route{
		ID:           "route1",
		Name:         "Test Route",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1"},
		Enabled:      true,
	}

	// Add and remove
	r.AddRoute(route)
	err := r.RemoveRoute("route1")
	if err != nil {
		t.Fatalf("RemoveRoute failed: %v", err)
	}

	routes := r.ListRoutes()
	if len(routes) != 0 {
		t.Errorf("expected 0 routes after removal, got %d", len(routes))
	}

	// Try removing non-existent route
	err = r.RemoveRoute("nonexistent")
	if err == nil {
		t.Error("expected error when removing non-existent route")
	}
}

func TestRouterMatch(t *testing.T) {
	r := New()
	ctx := context.Background()

	// Add routes with different conditions
	r.AddRoute(&router.Route{
		ID:           "route1",
		Name:         "Always Match",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1"},
		Enabled:      true,
		Priority:     5,
	})

	r.AddRoute(&router.Route{
		ID:           "route2",
		Name:         "Never Match",
		Condition:    &mockCondition{shouldMatch: false},
		Destinations: []string{"dest2"},
		Enabled:      true,
		Priority:     3,
	})

	r.AddRoute(&router.Route{
		ID:           "route3",
		Name:         "Disabled",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest3"},
		Enabled:      false,
	})

	msg := &message.Message{
		ID:   "test-msg",
		Body: []byte("test"),
	}

	matched, err := r.Match(ctx, msg)
	if err != nil {
		t.Fatalf("Match failed: %v", err)
	}

	// Should only match route1 (route2 doesn't match, route3 is disabled)
	if len(matched) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matched))
	}
	if matched[0].ID != "route1" {
		t.Errorf("expected route1, got %s", matched[0].ID)
	}
}

func TestRouterRoute(t *testing.T) {
	r := New()
	ctx := context.Background()

	// Add route with multiple destinations
	r.AddRoute(&router.Route{
		ID:           "route1",
		Name:         "Multi-Destination",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1", "dest2", "dest3"},
		Enabled:      true,
	})

	env := &message.Envelope{
		Message: &message.Message{
			ID:   "test-msg",
			Body: []byte("test"),
		},
	}

	results, err := r.Route(ctx, env)
	if err != nil {
		t.Fatalf("Route failed: %v", err)
	}

	// Should have 3 results (one per destination)
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	// Verify destinations
	dests := make(map[string]bool)
	for _, result := range results {
		if result.Route.ID != "route1" {
			t.Errorf("unexpected route ID: %s", result.Route.ID)
		}
		if result.Error != nil {
			t.Errorf("unexpected error in result: %v", result.Error)
		}
		dests[result.Destination] = true
	}

	for _, expected := range []string{"dest1", "dest2", "dest3"} {
		if !dests[expected] {
			t.Errorf("missing destination: %s", expected)
		}
	}
}

func TestRouterPriority(t *testing.T) {
	r := New()

	// Add routes in random priority order
	r.AddRoute(&router.Route{
		ID:           "route1",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1"},
		Enabled:      true,
		Priority:     5,
	})

	r.AddRoute(&router.Route{
		ID:           "route2",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest2"},
		Enabled:      true,
		Priority:     10,
	})

	r.AddRoute(&router.Route{
		ID:           "route3",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest3"},
		Enabled:      true,
		Priority:     3,
	})

	routes := r.ListRoutes()

	// Verify they're sorted by priority (higher first)
	if routes[0].Priority != 10 {
		t.Errorf("expected first route priority 10, got %d", routes[0].Priority)
	}
	if routes[1].Priority != 5 {
		t.Errorf("expected second route priority 5, got %d", routes[1].Priority)
	}
	if routes[2].Priority != 3 {
		t.Errorf("expected third route priority 3, got %d", routes[2].Priority)
	}
}

func TestRouterExclusive(t *testing.T) {
	r := New()
	ctx := context.Background()

	// Add exclusive route
	r.AddRoute(&router.Route{
		ID:           "route1",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1"},
		Enabled:      true,
		Priority:     10,
		Metadata: map[string]interface{}{
			"exclusive": true,
		},
	})

	// Add another route that would match
	r.AddRoute(&router.Route{
		ID:           "route2",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest2"},
		Enabled:      true,
		Priority:     5,
	})

	msg := &message.Message{
		ID:      "test-msg",
		
		Body: []byte("test"),
	}

	matched, err := r.Match(ctx, msg)
	if err != nil {
		t.Fatalf("Match failed: %v", err)
	}

	// Should only match route1 due to exclusive flag
	if len(matched) != 1 {
		t.Fatalf("expected 1 match (exclusive), got %d", len(matched))
	}
	if matched[0].ID != "route1" {
		t.Errorf("expected route1, got %s", matched[0].ID)
	}
}

func TestRouterGetRoute(t *testing.T) {
	r := New()

	route := &router.Route{
		ID:           "route1",
		Name:         "Test Route",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1"},
		Enabled:      true,
	}

	r.AddRoute(route)

	// Get existing route
	got, err := r.GetRoute("route1")
	if err != nil {
		t.Fatalf("GetRoute failed: %v", err)
	}
	if got.ID != "route1" {
		t.Errorf("expected route1, got %s", got.ID)
	}

	// Get non-existent route
	_, err = r.GetRoute("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent route")
	}
}

func TestRouterUpdateRoute(t *testing.T) {
	r := New()

	original := &router.Route{
		ID:           "route1",
		Name:         "Original",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1"},
		Enabled:      true,
		Priority:     5,
	}

	r.AddRoute(original)

	// Update route
	updated := &router.Route{
		ID:           "route1",
		Name:         "Updated",
		Condition:    &mockCondition{shouldMatch: false},
		Destinations: []string{"dest2"},
		Enabled:      false,
		Priority:     10,
	}

	err := r.UpdateRoute(updated)
	if err != nil {
		t.Fatalf("UpdateRoute failed: %v", err)
	}

	// Verify update
	got, _ := r.GetRoute("route1")
	if got.Name != "Updated" {
		t.Errorf("expected name 'Updated', got %s", got.Name)
	}
	if got.Priority != 10 {
		t.Errorf("expected priority 10, got %d", got.Priority)
	}

	// Try updating non-existent route
	err = r.UpdateRoute(&router.Route{
		ID:           "nonexistent",
		Condition:    &mockCondition{shouldMatch: true},
		Destinations: []string{"dest1"},
	})
	if err == nil {
		t.Error("expected error when updating non-existent route")
	}
}
