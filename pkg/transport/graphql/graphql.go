// Package graphql provides a GraphQL transport implementation over HTTP.
// It exposes a GraphQL API for publishing, querying, and subscribing to messages.
package graphql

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

// Transport implements a GraphQL transport over HTTP.
type Transport struct {
	mu       sync.RWMutex
	server   *http.Server
	handler  transport.Handler
	listener net.Listener
	opts     *transport.Options
}

// New creates a new GraphQL transport.
func New(opts ...transport.Option) *Transport {
	options := &transport.Options{
		Address:        ":8082",
		MaxConnections: 1000,
		ReadTimeout:    30000,
		WriteTimeout:   30000,
		IdleTimeout:    60000,
		Metadata:       make(map[string]interface{}),
	}

	for _, opt := range opts {
		opt(options)
	}

	return &Transport{
		opts: options,
	}
}

// Name returns the transport name.
func (t *Transport) Name() string {
	return "graphql"
}

// Listen starts the GraphQL HTTP server.
func (t *Transport) Listen(ctx context.Context, addr string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.listener != nil {
		return fmt.Errorf("graphql transport already listening")
	}

	if addr != "" {
		t.opts.Address = addr
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/graphql", t.handleGraphQL)
	mux.HandleFunc("/health", t.handleHealth)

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
			fmt.Printf("graphql server error: %v\n", err)
		}
	}()

	return nil
}

// graphqlRequest represents an incoming GraphQL request.
type graphqlRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

// graphqlResponse represents a GraphQL response.
type graphqlResponse struct {
	Data   interface{} `json:"data,omitempty"`
	Errors []gqlError  `json:"errors,omitempty"`
}

// gqlError represents a GraphQL error.
type gqlError struct {
	Message string `json:"message"`
}

// handleGraphQL handles incoming GraphQL requests.
func (t *Transport) handleGraphQL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		t.writeGQLError(w, http.StatusMethodNotAllowed, "only POST method is supported")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.writeGQLError(w, http.StatusBadRequest, fmt.Sprintf("failed to read body: %v", err))
		return
	}
	defer r.Body.Close()

	var req graphqlRequest
	if err := json.Unmarshal(body, &req); err != nil {
		t.writeGQLError(w, http.StatusBadRequest, fmt.Sprintf("invalid GraphQL request: %v", err))
		return
	}

	result, err := t.executeQuery(r.Context(), req)
	if err != nil {
		t.writeGQLError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := graphqlResponse{Data: result}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// executeQuery routes the GraphQL query to the appropriate resolver.
func (t *Transport) executeQuery(ctx context.Context, req graphqlRequest) (interface{}, error) {
	t.mu.RLock()
	handler := t.handler
	t.mu.RUnlock()

	if handler == nil {
		return nil, fmt.Errorf("no handler configured")
	}

	op := parseOperation(req.Query)

	switch op {
	case "publishMessage", "publish", "sendMessage", "send":
		return t.handlePublish(ctx, handler, req.Variables)
	default:
		return t.handleGenericRequest(ctx, handler, req)
	}
}

// handlePublish handles the publishMessage mutation.
func (t *Transport) handlePublish(ctx context.Context, handler transport.Handler, vars map[string]interface{}) (interface{}, error) {
	msg := message.NewMessage(nil)

	if topic, ok := vars["topic"].(string); ok {
		msg.SetHeader("topic", topic)
	}
	if ct, ok := vars["contentType"].(string); ok {
		msg.ContentType = ct
	}
	if body, ok := vars["body"].(string); ok {
		msg.Body = []byte(body)
	}
	if headers, ok := vars["headers"].(map[string]interface{}); ok {
		for k, v := range headers {
			if s, ok := v.(string); ok {
				msg.SetHeader(k, s)
			}
		}
	}

	respMsg, err := handler(ctx, msg)
	if err != nil {
		return nil, err
	}

	if respMsg != nil {
		return messageToMap(respMsg), nil
	}

	return map[string]interface{}{
		"id":     msg.ID,
		"status": "accepted",
	}, nil
}

// handleGenericRequest wraps the full GraphQL request as a message.
func (t *Transport) handleGenericRequest(ctx context.Context, handler transport.Handler, req graphqlRequest) (interface{}, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	msg := message.NewMessage(data)
	msg.ContentType = "application/graphql+json"
	msg.SetHeader("graphql_query", req.Query)

	respMsg, err := handler(ctx, msg)
	if err != nil {
		return nil, err
	}

	if respMsg != nil {
		return messageToMap(respMsg), nil
	}

	return map[string]interface{}{
		"id":     msg.ID,
		"status": "accepted",
	}, nil
}

// Send sends a GraphQL mutation to a remote endpoint.
func (t *Transport) Send(ctx context.Context, endpoint string, msg *message.Message) (*message.Message, error) {
	mutation := graphqlRequest{
		Query: `mutation PublishMessage($body: String!, $contentType: String, $topic: String, $headers: JSON) {
			publishMessage(body: $body, contentType: $contentType, topic: $topic, headers: $headers) {
				id
				status
			}
		}`,
		Variables: map[string]interface{}{
			"body":        string(msg.Body),
			"contentType": msg.ContentType,
			"headers":     msg.Headers,
		},
	}

	if topic, ok := msg.Headers["topic"]; ok {
		mutation.Variables["topic"] = topic
	}

	data, err := json.Marshal(mutation)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal GraphQL request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: time.Duration(t.opts.WriteTimeout) * time.Millisecond,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send GraphQL request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("graphql error %d: %s", resp.StatusCode, string(respBody))
	}

	respMsg := message.NewMessage(respBody)
	respMsg.ContentType = "application/json"
	return respMsg, nil
}

// SetHandler sets the message handler.
func (t *Transport) SetHandler(handler transport.Handler) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handler = handler
}

// Close closes the GraphQL server.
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

// handleHealth handles health check requests.
func (t *Transport) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"transport": "graphql",
	})
}

// writeGQLError writes a GraphQL error response.
func (t *Transport) writeGQLError(w http.ResponseWriter, status int, msg string) {
	resp := graphqlResponse{
		Errors: []gqlError{{Message: msg}},
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

// parseOperation extracts the operation name from a simplified GraphQL query.
func parseOperation(query string) string {
	keywords := []string{"publishMessage", "publish", "sendMessage", "send"}
	for _, kw := range keywords {
		if containsWord(query, kw) {
			return kw
		}
	}
	return ""
}

// containsWord checks if query contains a keyword (case-insensitive simple check).
func containsWord(query, word string) bool {
	q := []byte(query)
	w := []byte(word)

	for i := 0; i <= len(q)-len(w); i++ {
		match := true
		for j := 0; j < len(w); j++ {
			qc := q[i+j]
			wc := w[j]
			if qc != wc && qc != wc+32 && qc != wc-32 {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// messageToMap converts a message to a map for GraphQL responses.
func messageToMap(msg *message.Message) map[string]interface{} {
	return map[string]interface{}{
		"id":          msg.ID,
		"body":        string(msg.Body),
		"contentType": msg.ContentType,
		"headers":     msg.Headers,
		"timestamp":   msg.Timestamp,
	}
}
