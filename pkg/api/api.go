// Package api provides the management REST API for the service bus.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/htunn/simple-service-bus/pkg/broker"
	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/router"
	"github.com/htunn/simple-service-bus/pkg/router/engine"
)

// Config configures the API server.
type Config struct {
	Address string
	APIKey  string
}

// Server is the management API server.
type Server struct {
	broker broker.Broker
	router *engine.Router
	config *Config
	mux    *http.ServeMux
}

// New creates a new API server.
func New(b broker.Broker, r *engine.Router, cfg *Config) *Server {
	if cfg == nil {
		cfg = &Config{}
	}
	s := &Server{
		broker: b,
		router: r,
		config: cfg,
		mux:    http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.mux
}

// Start starts the API server.
func (s *Server) Start() error {
	addr := s.config.Address
	if addr == "" {
		addr = ":8081"
	}
	return http.ListenAndServe(addr, s.mux)
}

func (s *Server) registerRoutes() {
	// Public endpoints
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)

	// Protected endpoints
	s.mux.HandleFunc("GET /api/v1/info", s.withAuth(s.handleInfo))
	s.mux.HandleFunc("GET /api/v1/config", s.withAuth(s.handleConfig))

	// Route management
	s.mux.HandleFunc("GET /api/v1/routes", s.withAuth(s.handleListRoutes))
	s.mux.HandleFunc("POST /api/v1/routes", s.withAuth(s.handleCreateRoute))
	s.mux.HandleFunc("GET /api/v1/routes/{id}", s.withAuth(s.handleGetRoute))
	s.mux.HandleFunc("DELETE /api/v1/routes/{id}", s.withAuth(s.handleDeleteRoute))

	// Publish
	s.mux.HandleFunc("POST /api/v1/publish/{topic}", s.withAuth(s.handlePublish))
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.config.APIKey == "" {
			next(w, r)
			return
		}
		key := r.Header.Get("X-API-Key")
		if key == "" {
			key = r.URL.Query().Get("api_key")
		}
		if key != s.config.APIKey {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	info := map[string]interface{}{
		"name":    "simple-service-bus",
		"version": "1.0.0",
	}
	if s.broker != nil {
		info["broker"] = s.broker.Name()
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	cfg := map[string]interface{}{
		"address": s.config.Address,
	}
	writeJSON(w, http.StatusOK, cfg)
}

type createRouteRequest struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Destinations []string `json:"destinations"`
	Priority     int      `json:"priority"`
	Enabled      bool     `json:"enabled"`
}

type routeResponse struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Destinations []string `json:"destinations"`
	Priority     int      `json:"priority"`
	Enabled      bool     `json:"enabled"`
}

func (s *Server) handleListRoutes(w http.ResponseWriter, r *http.Request) {
	if s.router == nil {
		writeJSON(w, http.StatusOK, []interface{}{})
		return
	}
	routes := s.router.ListRoutes()
	resp := make([]routeResponse, 0, len(routes))
	for _, rt := range routes {
		resp = append(resp, routeToResponse(rt))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleCreateRoute(w http.ResponseWriter, r *http.Request) {
	var req createRouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	if req.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is required"})
		return
	}
	if len(req.Destinations) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "destinations required"})
		return
	}

	route := &router.Route{
		ID:           req.ID,
		Name:         req.Name,
		Description:  req.Description,
		Destinations: req.Destinations,
		Priority:     req.Priority,
		Enabled:      req.Enabled,
		Condition:    &router.AlwaysCondition{},
	}

	if s.router == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "router not configured"})
		return
	}

	if err := s.router.AddRoute(route); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return
	}

	writeJSON(w, http.StatusCreated, routeToResponse(route))
}

func (s *Server) handleGetRoute(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if s.router == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	route, err := s.router.GetRoute(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	writeJSON(w, http.StatusOK, routeToResponse(route))
}

func (s *Server) handleDeleteRoute(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if s.router == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	if err := s.router.RemoveRoute(id); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	topic := r.PathValue("topic")

	var body json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	if s.broker == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "broker not configured"})
		return
	}

	msg := message.NewMessage(body)
	msg.ContentType = "application/json"
	msg.SetHeader("topic", topic)

	if err := s.broker.Publish(context.Background(), topic, msg); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("publish failed: %v", err)})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "published", "message_id": msg.ID})
}

func routeToResponse(rt *router.Route) routeResponse {
	return routeResponse{
		ID:           rt.ID,
		Name:         rt.Name,
		Description:  rt.Description,
		Destinations: rt.Destinations,
		Priority:     rt.Priority,
		Enabled:      rt.Enabled,
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
