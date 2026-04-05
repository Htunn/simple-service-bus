package graphql

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transport"
)

func TestNew(t *testing.T) {
	tr := New()
	if tr.Name() != "graphql" {
		t.Errorf("expected name graphql, got %q", tr.Name())
	}
	if tr.IsListening() {
		t.Error("should not be listening initially")
	}
}

func TestNewWithOptions(t *testing.T) {
	tr := New(
		transport.WithAddress(":9999"),
		transport.WithMaxConnections(200),
	)
	if tr.opts.Address != ":9999" {
		t.Errorf("expected address :9999, got %q", tr.opts.Address)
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

func TestPublishMessageMutation(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	var receivedMsg *message.Message
	tr.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		receivedMsg = msg
		return msg, nil
	})

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()

	reqBody := graphqlRequest{
		Query: `mutation { publishMessage(body: $body, topic: $topic) { id status } }`,
		Variables: map[string]interface{}{
			"body":  `{"order":"12345"}`,
			"topic": "orders",
		},
	}

	data, _ := json.Marshal(reqBody)
	resp, err := http.Post(
		fmt.Sprintf("http://%s/graphql", addr),
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 200, got %d: %s", resp.StatusCode, string(body))
	}

	if receivedMsg == nil {
		t.Fatal("handler was not called")
	}

	if string(receivedMsg.Body) != `{"order":"12345"}` {
		t.Errorf("unexpected body: %q", string(receivedMsg.Body))
	}

	topic, _ := receivedMsg.GetHeader("topic")
	if topic != "orders" {
		t.Errorf("expected topic orders, got %q", topic)
	}
}

func TestGenericQuery(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	var receivedMsg *message.Message
	tr.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		receivedMsg = msg
		resp := message.NewMessage([]byte(`{"result":"ok"}`))
		resp.ContentType = "application/json"
		return resp, nil
	})

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()

	reqBody := graphqlRequest{
		Query: `query { messages { id body } }`,
	}

	data, _ := json.Marshal(reqBody)
	resp, err := http.Post(
		fmt.Sprintf("http://%s/graphql", addr),
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	if receivedMsg == nil {
		t.Fatal("handler was not called")
	}

	if receivedMsg.ContentType != "application/graphql+json" {
		t.Errorf("unexpected content type: %q", receivedMsg.ContentType)
	}
}

func TestNoHandler(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()

	reqBody := graphqlRequest{Query: `mutation { publishMessage(body: "test") { id } }`}
	data, _ := json.Marshal(reqBody)
	resp, err := http.Post(
		fmt.Sprintf("http://%s/graphql", addr),
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", resp.StatusCode)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()

	resp, err := http.Get(fmt.Sprintf("http://%s/graphql", addr))
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", resp.StatusCode)
	}
}

func TestHealthEndpoint(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()

	resp, err := http.Get(fmt.Sprintf("http://%s/health", addr))
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)
	if body["transport"] != "graphql" {
		t.Errorf("expected transport graphql, got %q", body["transport"])
	}
}

func TestSendToRemote(t *testing.T) {
	server := New(transport.WithAddress(":0"))
	ctx := context.Background()

	server.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		resp := message.NewMessage([]byte(`{"accepted":true}`))
		return resp, nil
	})

	if err := server.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer server.Close(ctx)

	addr := server.listener.Addr().String()

	client := New()
	msg := message.NewMessage([]byte(`{"data":"test"}`))
	msg.ContentType = "application/json"
	msg.SetHeader("topic", "test-topic")

	resp, err := client.Send(ctx, fmt.Sprintf("http://%s/graphql", addr), msg)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if resp == nil {
		t.Fatal("expected response, got nil")
	}
}

func TestCloseIdempotent(t *testing.T) {
	tr := New()
	ctx := context.Background()

	if err := tr.Close(ctx); err != nil {
		t.Fatalf("Close on unstarted transport failed: %v", err)
	}
}

func TestInvalidJSON(t *testing.T) {
	tr := New(transport.WithAddress(":0"))
	ctx := context.Background()

	if err := tr.Listen(ctx, ""); err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer tr.Close(ctx)

	addr := tr.listener.Addr().String()

	resp, err := http.Post(
		fmt.Sprintf("http://%s/graphql", addr),
		"application/json",
		bytes.NewReader([]byte("not json")),
	)
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestParseOperation(t *testing.T) {
	tests := []struct {
		query    string
		expected string
	}{
		{"mutation { publishMessage(body: $body) { id } }", "publishMessage"},
		{"mutation Publish { publish(body: $body) { id } }", "publish"},
		{"mutation { sendMessage(body: $body) { id } }", "sendMessage"},
		{"query { messages { id } }", ""},
	}

	for _, tt := range tests {
		got := parseOperation(tt.query)
		if got != tt.expected {
			t.Errorf("parseOperation(%q) = %q, want %q", tt.query, got, tt.expected)
		}
	}
}

func TestContainsWord(t *testing.T) {
	if !containsWord("mutation { publishMessage }", "publishMessage") {
		t.Error("expected to find publishMessage")
	}
	if containsWord("mutation { query }", "publishMessage") {
		t.Error("did not expect to find publishMessage")
	}
}

func init() {
	var _ transport.Transport = (*Transport)(nil)
}
