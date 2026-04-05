package yaml

import (
	"context"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestParseRules(t *testing.T) {
	data := []byte(`
rules:
  - id: route-1
    name: Test Route
    destinations: [dest-1, dest-2]
    priority: 5
    condition:
      type: always
`)
	routes, err := ParseRules(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
	if routes[0].ID != "route-1" {
		t.Errorf("expected ID route-1, got %s", routes[0].ID)
	}
	if len(routes[0].Destinations) != 2 {
		t.Errorf("expected 2 destinations, got %d", len(routes[0].Destinations))
	}
}

func TestParseInvalid(t *testing.T) {
	_, err := ParseRules([]byte(`not: [valid: yaml:`))
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestHeaderCondition(t *testing.T) {
	data := []byte(`
rules:
  - id: r1
    name: Header Route
    destinations: [d1]
    condition:
      type: header
      key: content-type
      value: application/json
`)
	routes, err := ParseRules(data)
	if err != nil {
		t.Fatal(err)
	}

	msg := message.NewMessage([]byte("test"))
	msg.Headers["content-type"] = "application/json"

	match, err := routes[0].Condition.Evaluate(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}
	if !match {
		t.Error("expected match")
	}

	msg2 := message.NewMessage([]byte("test"))
	msg2.Headers["content-type"] = "text/plain"
	match2, _ := routes[0].Condition.Evaluate(context.Background(), msg2)
	if match2 {
		t.Error("expected no match")
	}
}

func TestAlwaysCondition(t *testing.T) {
	data := []byte(`
rules:
  - id: r1
    name: Always
    destinations: [d1]
    condition:
      type: always
`)
	routes, err := ParseRules(data)
	if err != nil {
		t.Fatal(err)
	}
	match, _ := routes[0].Condition.Evaluate(context.Background(), message.NewMessage(nil))
	if !match {
		t.Error("expected always to match")
	}
}

func TestCompositeAll(t *testing.T) {
	data := []byte(`
rules:
  - id: r1
    name: All
    destinations: [d1]
    condition:
      type: all
      conditions:
        - type: header
          key: env
          value: prod
        - type: header
          key: region
          value: us
`)
	routes, err := ParseRules(data)
	if err != nil {
		t.Fatal(err)
	}

	msg := message.NewMessage(nil)
	msg.Headers["env"] = "prod"
	msg.Headers["region"] = "us"
	match, _ := routes[0].Condition.Evaluate(context.Background(), msg)
	if !match {
		t.Error("expected match with all conditions")
	}

	msg2 := message.NewMessage(nil)
	msg2.Headers["env"] = "prod"
	msg2.Headers["region"] = "eu"
	match2, _ := routes[0].Condition.Evaluate(context.Background(), msg2)
	if match2 {
		t.Error("expected no match when one condition fails")
	}
}

func TestTopicPattern(t *testing.T) {
	data := []byte(`
rules:
  - id: r1
    name: Topic
    destinations: [d1]
    condition:
      type: topic
      pattern: "orders.**"
`)
	routes, err := ParseRules(data)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		topic string
		want  bool
	}{
		{"orders.created", true},
		{"orders.us.created", true},
		{"users.created", false},
	}
	for _, tt := range tests {
		msg := message.NewMessage(nil)
		msg.Headers["topic"] = tt.topic
		got, _ := routes[0].Condition.Evaluate(context.Background(), msg)
		if got != tt.want {
			t.Errorf("topic %s: got %v, want %v", tt.topic, got, tt.want)
		}
	}
}

func TestHeaderPattern(t *testing.T) {
	data := []byte(`
rules:
  - id: r1
    name: Regex
    destinations: [d1]
    condition:
      type: header
      key: path
      pattern: "^/api/v[0-9]+"
`)
	routes, err := ParseRules(data)
	if err != nil {
		t.Fatal(err)
	}

	msg := message.NewMessage(nil)
	msg.Headers["path"] = "/api/v2/users"
	match, _ := routes[0].Condition.Evaluate(context.Background(), msg)
	if !match {
		t.Error("expected regex match")
	}
}

func TestAnyCondition(t *testing.T) {
	data := []byte(`
rules:
  - id: r1
    name: Any
    destinations: [d1]
    condition:
      type: any
      conditions:
        - type: header
          key: env
          value: prod
        - type: header
          key: env
          value: staging
`)
	routes, err := ParseRules(data)
	if err != nil {
		t.Fatal(err)
	}

	msg := message.NewMessage(nil)
	msg.Headers["env"] = "staging"
	match, _ := routes[0].Condition.Evaluate(context.Background(), msg)
	if !match {
		t.Error("expected any to match")
	}
}

func TestUnknownConditionType(t *testing.T) {
	data := []byte(`
rules:
  - id: r1
    name: Bad
    destinations: [d1]
    condition:
      type: unknown_type
`)
	_, err := ParseRules(data)
	if err == nil {
		t.Error("expected error for unknown condition type")
	}
}
