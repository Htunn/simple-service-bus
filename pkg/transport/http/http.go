// Package http provides HTTP/REST transport implementation.
package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

// Transport implements the HTTP transport.
type Transport struct {
	mu       sync.RWMutex
	server   *http.Server
	handler  transport.Handler
	listener net.Listener
	opts     *transport.Options
}

// New creates a new HTTP transport.
func New(opts ...transport.Option) *Transport {
	options := &transport.Options{
		Address:        ":8080",
		MaxConnections: 1000,
		ReadTimeout:    30000,
		WriteTimeout:   30000,
		IdleTimeout:    60000,
		Metadata:       make(map[string]interface{}),
	}

	for _, opt := range opts {
		opt(options)
	}

	if options.Codec == nil {
		options.Codec = &JSONCodec{}
	}

	return &Transport{
		opts: options,
	}
}

// Name returns the transport name.
func (t *Transport) Name() string {
	return "http"
}

// Listen starts the HTTP server.
func (t *Transport) Listen(ctx context.Context, addr string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.listener != nil {
		return fmt.Errorf("http transport already listening")
	}

	if addr != "" {
		t.opts.Address = addr
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", t.handleRequest)
	mux.HandleFunc("/health", t.handleHealth)
	mux.HandleFunc("/ready", t.handleReady)

	t.server = &http.Server{
		Addr:         t.opts.Address,
		Handler:      mux,
		ReadTimeout:  time.Duration(t.opts.ReadTimeout) * time.Millisecond,
		WriteTimeout: time.Duration(t.opts.WriteTimeout) * time.Millisecond,
		IdleTimeout:  time.Duration(t.opts.IdleTimeout) * time.Millisecond,
	}

	listener, err := net.Listen("tcp", t.opts.Address)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	t.listener = listener

	go func() {
		var err error
		if t.opts.TLSEnabled {
			err = t.server.ServeTLS(listener, t.opts.TLSCertFile, t.opts.TLSKeyFile)
		} else {
			err = t.server.Serve(listener)
		}
		if err != nil && err != http.ErrServerClosed {
			fmt.Printf("http server error: %v\n", err)
		}
	}()

	return nil
}

// Send sends a message via HTTP.
func (t *Transport) Send(ctx context.Context, endpoint string, msg *message.Message) (*message.Message, error) {
	data, err := t.opts.Codec.Encode(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to encode message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", t.opts.Codec.ContentType())
	for k, v := range msg.Headers {
		req.Header.Set("X-Message-"+k, v)
	}

	client := &http.Client{
		Timeout: time.Duration(t.opts.WriteTimeout) * time.Millisecond,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("http error %d: %s", resp.StatusCode, string(body))
	}

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if len(respData) == 0 {
		return nil, nil
	}

	respMsg, err := t.opts.Codec.Decode(respData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return respMsg, nil
}

// SetHandler sets the message handler.
func (t *Transport) SetHandler(handler transport.Handler) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handler = handler
}

// Close closes the HTTP server.
func (t *Transport) Close(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.server == nil {
		return nil
	}

	err := t.server.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("failed to shutdown server: %w", err)
	}

	t.listener = nil
	t.server = nil
	return nil
}

// IsListening returns true if the server is listening.
func (t *Transport) IsListening() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.listener != nil
}

// handleRequest handles incoming HTTP requests.
func (t *Transport) handleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	t.mu.RLock()
	handler := t.handler
	t.mu.RUnlock()

	if handler == nil {
		http.Error(w, "No handler configured", http.StatusServiceUnavailable)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read body: %v", err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	msg, err := t.opts.Codec.Decode(body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to decode message: %v", err), http.StatusBadRequest)
		return
	}

	for k, v := range r.Header {
		if len(k) > 10 && k[:10] == "X-Message-" {
			if len(v) > 0 {
				msg.SetHeader(k[10:], v[0])
			}
		}
	}

	respMsg, err := handler(r.Context(), msg)
	if err != nil {
		http.Error(w, fmt.Sprintf("Handler error: %v", err), http.StatusInternalServerError)
		return
	}

	if respMsg == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	respData, err := t.opts.Codec.Encode(respMsg)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to encode response: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", t.opts.Codec.ContentType())
	w.WriteHeader(http.StatusOK)
	w.Write(respData)
}

// handleHealth handles health check requests.
func (t *Transport) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"transport": "http",
	})
}

// handleReady handles readiness check requests.
func (t *Transport) handleReady(w http.ResponseWriter, r *http.Request) {
	t.mu.RLock()
	ready := t.listener != nil && t.handler != nil
	t.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if ready {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ready",
		})
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "not ready",
		})
	}
}

// JSONCodec implements JSON encoding/decoding.
type JSONCodec struct{}

// Encode encodes a message to JSON.
func (c *JSONCodec) Encode(msg *message.Message) ([]byte, error) {
	return json.Marshal(msg)
}

// Decode decodes JSON to a message.
func (c *JSONCodec) Decode(data []byte) (*message.Message, error) {
	var msg message.Message
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// ContentType returns the content type.
func (c *JSONCodec) ContentType() string {
	return "application/json"
}
