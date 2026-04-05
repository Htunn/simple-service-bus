package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	memBroker "github.com/htunn/simple-service-bus/pkg/broker/memory"
	"github.com/htunn/simple-service-bus/pkg/router/engine"
)

func newTestServer() *Server {
	b := memBroker.New()
	b.Connect(context.Background())
	r := engine.New()
	s := New(b, r, &Config{Address: ":0"})
	return s
}

func TestHealth(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["status"] != "healthy" {
		t.Errorf("expected healthy status")
	}
}

func TestInfo_NoAuth(t *testing.T) {
	s := New(nil, nil, &Config{APIKey: "secret"})
	req := httptest.NewRequest("GET", "/api/v1/info", nil)
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestInfo_WithAuth(t *testing.T) {
	s := New(nil, nil, &Config{APIKey: "secret"})
	req := httptest.NewRequest("GET", "/api/v1/info", nil)
	req.Header.Set("X-API-Key", "secret")
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestListRoutes_Empty(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("GET", "/api/v1/routes", nil)
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestCreateRoute(t *testing.T) {
	s := newTestServer()

	body, _ := json.Marshal(createRouteRequest{
		ID:           "route-1",
		Name:         "Test Route",
		Destinations: []string{"dest-1"},
		Priority:     5,
		Enabled:      true,
	})

	req := httptest.NewRequest("POST", "/api/v1/routes", bytes.NewReader(body))
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp routeResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.ID != "route-1" {
		t.Errorf("expected route ID 'route-1', got %q", resp.ID)
	}
}

func TestCreateRoute_MissingID(t *testing.T) {
	s := newTestServer()
	body, _ := json.Marshal(createRouteRequest{Destinations: []string{"dest"}})
	req := httptest.NewRequest("POST", "/api/v1/routes", bytes.NewReader(body))
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateRoute_Duplicate(t *testing.T) {
	s := newTestServer()

	body, _ := json.Marshal(createRouteRequest{
		ID:           "route-1",
		Name:         "Test",
		Destinations: []string{"dest"},
		Enabled:      true,
	})

	// First create
	req := httptest.NewRequest("POST", "/api/v1/routes", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)

	// Duplicate
	req = httptest.NewRequest("POST", "/api/v1/routes", bytes.NewReader(body))
	w = httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestGetRoute(t *testing.T) {
	s := newTestServer()

	// Create route first
	body, _ := json.Marshal(createRouteRequest{
		ID: "route-1", Name: "Test", Destinations: []string{"dest"}, Enabled: true,
	})
	req := httptest.NewRequest("POST", "/api/v1/routes", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)

	// Get route
	req = httptest.NewRequest("GET", "/api/v1/routes/route-1", nil)
	w = httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGetRoute_NotFound(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("GET", "/api/v1/routes/missing", nil)
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestDeleteRoute(t *testing.T) {
	s := newTestServer()

	body, _ := json.Marshal(createRouteRequest{
		ID: "route-1", Name: "Test", Destinations: []string{"dest"}, Enabled: true,
	})
	req := httptest.NewRequest("POST", "/api/v1/routes", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)

	req = httptest.NewRequest("DELETE", "/api/v1/routes/route-1", nil)
	w = httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestPublish(t *testing.T) {
	s := newTestServer()

	body, _ := json.Marshal(map[string]string{"key": "value"})
	req := httptest.NewRequest("POST", "/api/v1/publish/test-topic", bytes.NewReader(body))
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPublish_InvalidJSON(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("POST", "/api/v1/publish/test-topic", bytes.NewReader([]byte("not json")))
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGetConfig(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("GET", "/api/v1/config", nil)
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestAuth_QueryParam(t *testing.T) {
	s := New(nil, nil, &Config{APIKey: "secret"})
	req := httptest.NewRequest("GET", "/api/v1/info?api_key=secret", nil)
	w := httptest.NewRecorder()

	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
