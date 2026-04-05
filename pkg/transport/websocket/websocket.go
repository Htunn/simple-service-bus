// Package websocket provides WebSocket transport implementation.
package websocket

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Transport implements WebSocket transport.
type Transport struct {
	mu       sync.RWMutex
	server   *http.Server
	handler  transport.Handler
	listener net.Listener
	opts     *transport.Options
	clients  map[*websocket.Conn]bool
}

// New creates a new WebSocket transport.
func New(opts ...transport.Option) *Transport {
	options := &transport.Options{
		Address:        ":8081",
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
		opts:    options,
		clients: make(map[*websocket.Conn]bool),
	}
}

// Name returns the transport name.
func (t *Transport) Name() string {
	return "websocket"
}

// Listen starts the WebSocket server.
func (t *Transport) Listen(ctx context.Context, addr string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.listener != nil {
		return fmt.Errorf("websocket transport already listening")
	}

	if addr != "" {
		t.opts.Address = addr
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", t.handleWebSocket)

	t.server = &http.Server{
		Addr:    t.opts.Address,
		Handler: mux,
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
			fmt.Printf("websocket server error: %v\n", err)
		}
	}()

	return nil
}

// handleWebSocket handles WebSocket connections.
func (t *Transport) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer conn.Close()

	t.mu.Lock()
	t.clients[conn] = true
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		delete(t.clients, conn)
		t.mu.Unlock()
	}()

	for {
		var msg message.Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			break
		}

		t.mu.RLock()
		handler := t.handler
		t.mu.RUnlock()

		if handler != nil {
			respMsg, err := handler(r.Context(), &msg)
			if err != nil {
				conn.WriteJSON(map[string]string{"error": err.Error()})
				continue
			}

			if respMsg != nil {
				conn.WriteJSON(respMsg)
			}
		}
	}
}

// Send sends a message via WebSocket.
func (t *Transport) Send(ctx context.Context, endpoint string, msg *message.Message) (*message.Message, error) {
	dialer := websocket.DefaultDialer
	conn, _, err := dialer.DialContext(ctx, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to dial: %w", err)
	}
	defer conn.Close()

	if err := conn.WriteJSON(msg); err != nil {
		return nil, fmt.Errorf("failed to write message: %w", err)
	}

	var respMsg message.Message
	if err := conn.ReadJSON(&respMsg); err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return &respMsg, nil
}

// SetHandler sets the message handler.
func (t *Transport) SetHandler(handler transport.Handler) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handler = handler
}

// Close closes the WebSocket server.
func (t *Transport) Close(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	for conn := range t.clients {
		conn.Close()
	}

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
