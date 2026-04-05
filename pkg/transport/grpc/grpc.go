// Package grpc provides a gRPC-style transport using length-delimited JSON framing over TCP.
// Messages are framed as: [4-byte big-endian length][JSON payload].
package grpc

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

const (
	maxFrameSize = 4 * 1024 * 1024 // 4 MB max message size
)

// Transport implements a gRPC-style transport over TCP with length-delimited JSON framing.
type Transport struct {
	mu       sync.RWMutex
	handler  transport.Handler
	opts     *transport.Options
	listener net.Listener
	conns    map[net.Conn]struct{}
	closed   atomic.Bool
	wg       sync.WaitGroup
}

// New creates a new gRPC transport.
func New(opts ...transport.Option) *Transport {
	options := &transport.Options{
		Address:        ":50051",
		MaxConnections: 1000,
		ReadTimeout:    30000,
		WriteTimeout:   30000,
		Metadata:       make(map[string]interface{}),
	}

	for _, opt := range opts {
		opt(options)
	}

	return &Transport{
		opts:  options,
		conns: make(map[net.Conn]struct{}),
	}
}

// Name returns the transport name.
func (t *Transport) Name() string {
	return "grpc"
}

// Listen starts the gRPC TCP server.
func (t *Transport) Listen(ctx context.Context, addr string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.listener != nil {
		return fmt.Errorf("grpc transport already listening")
	}

	if addr != "" {
		t.opts.Address = addr
	}

	listener, err := net.Listen("tcp", t.opts.Address)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	t.listener = listener
	t.closed.Store(false)

	t.wg.Add(1)
	go t.acceptLoop(ctx)

	return nil
}

// acceptLoop accepts incoming TCP connections.
func (t *Transport) acceptLoop(ctx context.Context) {
	defer t.wg.Done()

	for {
		conn, err := t.listener.Accept()
		if err != nil {
			if t.closed.Load() {
				return
			}
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}

		t.mu.Lock()
		if len(t.conns) >= t.opts.MaxConnections {
			t.mu.Unlock()
			conn.Close()
			continue
		}
		t.conns[conn] = struct{}{}
		t.mu.Unlock()

		t.wg.Add(1)
		go t.handleConn(ctx, conn)
	}
}

// handleConn handles a single TCP connection.
func (t *Transport) handleConn(ctx context.Context, conn net.Conn) {
	defer func() {
		t.mu.Lock()
		delete(t.conns, conn)
		t.mu.Unlock()
		conn.Close()
		t.wg.Done()
	}()

	for {
		if t.opts.ReadTimeout > 0 {
			conn.SetReadDeadline(time.Now().Add(time.Duration(t.opts.ReadTimeout) * time.Millisecond))
		}

		msg, err := readFrame(conn)
		if err != nil {
			return
		}

		t.mu.RLock()
		handler := t.handler
		t.mu.RUnlock()

		if handler == nil {
			errResp := &message.Message{
				ID:          msg.ID,
				Headers:     map[string]string{"error": "no handler configured"},
				Body:        []byte(`{"error":"no handler configured"}`),
				ContentType: "application/json",
			}
			if t.opts.WriteTimeout > 0 {
				conn.SetWriteDeadline(time.Now().Add(time.Duration(t.opts.WriteTimeout) * time.Millisecond))
			}
			writeFrame(conn, errResp)
			continue
		}

		respMsg, err := handler(ctx, msg)
		if err != nil {
			errResp := &message.Message{
				ID:          msg.ID,
				Headers:     map[string]string{"error": err.Error()},
				Body:        []byte(fmt.Sprintf(`{"error":%q}`, err.Error())),
				ContentType: "application/json",
			}
			if t.opts.WriteTimeout > 0 {
				conn.SetWriteDeadline(time.Now().Add(time.Duration(t.opts.WriteTimeout) * time.Millisecond))
			}
			writeFrame(conn, errResp)
			continue
		}

		if respMsg != nil {
			if t.opts.WriteTimeout > 0 {
				conn.SetWriteDeadline(time.Now().Add(time.Duration(t.opts.WriteTimeout) * time.Millisecond))
			}
			if err := writeFrame(conn, respMsg); err != nil {
				return
			}
		}
	}
}

// Send sends a message to a gRPC endpoint and waits for a response.
func (t *Transport) Send(ctx context.Context, endpoint string, msg *message.Message) (*message.Message, error) {
	dialer := net.Dialer{
		Timeout: time.Duration(t.opts.WriteTimeout) * time.Millisecond,
	}
	conn, err := dialer.DialContext(ctx, "tcp", endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", endpoint, err)
	}
	defer conn.Close()

	if t.opts.WriteTimeout > 0 {
		conn.SetWriteDeadline(time.Now().Add(time.Duration(t.opts.WriteTimeout) * time.Millisecond))
	}
	if err := writeFrame(conn, msg); err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	if t.opts.ReadTimeout > 0 {
		conn.SetReadDeadline(time.Now().Add(time.Duration(t.opts.ReadTimeout) * time.Millisecond))
	}
	respMsg, err := readFrame(conn)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return respMsg, nil
}

// SetHandler sets the message handler.
func (t *Transport) SetHandler(handler transport.Handler) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handler = handler
}

// Close closes the gRPC server and all connections.
func (t *Transport) Close(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.listener == nil {
		return nil
	}

	t.closed.Store(true)

	err := t.listener.Close()
	t.listener = nil

	for conn := range t.conns {
		conn.Close()
	}
	t.conns = make(map[net.Conn]struct{})

	return err
}

// IsListening returns true if the server is listening.
func (t *Transport) IsListening() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.listener != nil
}

// readFrame reads a length-delimited JSON message from the connection.
func readFrame(r io.Reader) (*message.Message, error) {
	var length uint32
	if err := binary.Read(r, binary.BigEndian, &length); err != nil {
		return nil, err
	}

	if length > maxFrameSize {
		return nil, fmt.Errorf("frame size %d exceeds maximum %d", length, maxFrameSize)
	}

	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, err
	}

	var msg message.Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("failed to decode message: %w", err)
	}

	return &msg, nil
}

// writeFrame writes a length-delimited JSON message to the connection.
func writeFrame(w io.Writer, msg *message.Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to encode message: %w", err)
	}

	if len(data) > maxFrameSize {
		return fmt.Errorf("message size %d exceeds maximum %d", len(data), maxFrameSize)
	}

	if err := binary.Write(w, binary.BigEndian, uint32(len(data))); err != nil {
		return err
	}

	_, err = w.Write(data)
	return err
}
