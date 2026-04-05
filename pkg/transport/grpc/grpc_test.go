package grpc

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

func TestNew(t *testing.T) {
	tr := New()
	if tr.Name() != "grpc" {
		t.Errorf("expected name grpc, got %q", tr.Name())
	}
	if tr.IsListening() {
		t.Error("should not be listening initially")
	}
}

func TestNewWithOptions(t *testing.T) {
	tr := New(
		transport.WithAddress(":60000"),
		transport.WithMaxConnections(500),
	)
	if tr.opts.Address != ":60000" {
		t.Errorf("expected address :60000, got %q", tr.opts.Address)
	}
	if tr.opts.MaxConnections != 500 {
		t.Errorf("expected max connections 500, got %d", tr.opts.MaxConnections)
	}
}

func TestListenAndClose(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}

	if !tr.IsListening() {
		t.Error("should be listening after Listen()")
	}

	if err := tr.Listen(ctx, ""); err == nil {
		t.Error("expected error on double listen")
	}

	if err := tr.Close(ctx); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if tr.IsListening() {
		t.Error("should not be listening after Close()")
	}
}

func TestSendReceive(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	tr.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		resp := msg.Clone()
		resp.SetHeader("handled", "true")
		return resp, nil
	})

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()

	msg := message.NewMessage([]byte(`{"hello":"world"}`))
	msg.ContentType = "application/json"
	msg.SetHeader("test", "value")

	resp, err := tr.Send(ctx, addr, msg)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	handled, ok := resp.GetHeader("handled")
	if !ok || handled != "true" {
		t.Errorf("expected handled header, got %q (ok=%v)", handled, ok)
	}
}

func TestSendHandlerError(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	tr.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		return nil, fmt.Errorf("handler error")
	})

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()
	msg := message.NewMessage([]byte("test"))

	resp, err := tr.Send(ctx, addr, msg)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	errHeader, _ := resp.GetHeader("error")
	if errHeader != "handler error" {
		t.Errorf("expected error header, got %q", errHeader)
	}
}

func TestSendNoHandler(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()
	msg := message.NewMessage([]byte("test"))

	resp, err := tr.Send(ctx, addr, msg)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	errHeader, _ := resp.GetHeader("error")
	if errHeader != "no handler configured" {
		t.Errorf("expected no handler error, got %q", errHeader)
	}
}

func TestSendToInvalidEndpoint(t *testing.T) {
	tr := New()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	msg := message.NewMessage([]byte("test"))
	_, err := tr.Send(ctx, "localhost:99999", msg)
	if err == nil {
		t.Error("expected error when sending to invalid endpoint")
	}
}

func TestMultipleClients(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	var count int
	var mu = make(chan struct{}, 1)

	tr.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		mu <- struct{}{}
		count++
		<-mu
		return msg, nil
	})

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()

	done := make(chan error, 5)
	for i := 0; i < 5; i++ {
		go func(i int) {
			msg := message.NewMessage([]byte(fmt.Sprintf("msg-%d", i)))
			_, err := tr.Send(ctx, addr, msg)
			done <- err
		}(i)
	}

	for i := 0; i < 5; i++ {
		if err := <-done; err != nil {
			t.Errorf("client %d failed: %v", i, err)
		}
	}

	if count != 5 {
		t.Errorf("expected 5 handled messages, got %d", count)
	}
}

func TestCloseIdempotent(t *testing.T) {
	tr := New()
	ctx := context.Background()

	if err := tr.Close(ctx); err != nil {
		t.Fatalf("Close on unstarted transport failed: %v", err)
	}
}
