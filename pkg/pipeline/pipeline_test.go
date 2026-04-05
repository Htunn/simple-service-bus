package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func upper() *StageFunc {
	return &StageFunc{
		StageName: "upper",
		Fn: func(ctx context.Context, msg *message.Message) (*message.Message, error) {
			msg.Body = []byte(strings.ToUpper(string(msg.Body)))
			return msg, nil
		},
	}
}

func prefix(p string) *StageFunc {
	return &StageFunc{
		StageName: "prefix",
		Fn: func(ctx context.Context, msg *message.Message) (*message.Message, error) {
			msg.Body = []byte(p + string(msg.Body))
			return msg, nil
		},
	}
}

func TestPipelineSequential(t *testing.T) {
	p := New("test", upper(), prefix(">> "))
	msg := message.NewMessage([]byte("hello"))

	result, err := p.Process(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Body) != ">> HELLO" {
		t.Errorf("expected '>> HELLO', got %q", result.Body)
	}
}

func TestPipelineName(t *testing.T) {
	p := New("my-pipeline")
	if p.Name() != "my-pipeline" {
		t.Errorf("expected my-pipeline, got %s", p.Name())
	}
}

func TestPipelineAddStage(t *testing.T) {
	p := New("test")
	p.AddStage(upper())

	msg := message.NewMessage([]byte("hello"))
	result, _ := p.Process(context.Background(), msg)
	if string(result.Body) != "HELLO" {
		t.Errorf("expected HELLO, got %s", result.Body)
	}
}

func TestPipelineError(t *testing.T) {
	errStage := &StageFunc{
		StageName: "err",
		Fn: func(ctx context.Context, msg *message.Message) (*message.Message, error) {
			return nil, fmt.Errorf("stage failed")
		},
	}
	p := New("test", errStage, upper())

	_, err := p.Process(context.Background(), message.NewMessage(nil))
	if err == nil {
		t.Error("expected error")
	}
}

func TestFanOut(t *testing.T) {
	merge := func(msgs []*message.Message) (*message.Message, error) {
		var parts []string
		for _, m := range msgs {
			parts = append(parts, string(m.Body))
		}
		return message.NewMessage([]byte(strings.Join(parts, ","))), nil
	}

	fan := NewFanOut("fan", merge, upper(), prefix("-> "))
	msg := message.NewMessage([]byte("hello"))

	result, err := fan.Process(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}
	body := string(result.Body)
	if !strings.Contains(body, "HELLO") || !strings.Contains(body, "-> hello") {
		t.Errorf("unexpected fan-out result: %s", body)
	}
}

func TestFilter_Pass(t *testing.T) {
	f := NewFilter("pass", func(ctx context.Context, msg *message.Message) (bool, error) {
		return true, nil
	})

	msg := message.NewMessage([]byte("test"))
	result, err := f.Process(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil {
		t.Error("expected message to pass filter")
	}
}

func TestFilter_Drop(t *testing.T) {
	f := NewFilter("drop", func(ctx context.Context, msg *message.Message) (bool, error) {
		return false, nil
	})

	result, _ := f.Process(context.Background(), message.NewMessage(nil))
	if result != nil {
		t.Error("expected message to be filtered")
	}
}

func TestConditional(t *testing.T) {
	cond := NewConditional("route",
		func(ctx context.Context, msg *message.Message) (bool, error) {
			var data map[string]interface{}
			json.Unmarshal(msg.Body, &data)
			return data["type"] == "urgent", nil
		},
		prefix("URGENT: "),
		prefix("NORMAL: "),
	)

	urgent := message.NewMessage([]byte(`{"type":"urgent"}`))
	result, _ := cond.Process(context.Background(), urgent)
	if !strings.HasPrefix(string(result.Body), "URGENT: ") {
		t.Errorf("expected URGENT prefix, got %s", result.Body)
	}

	normal := message.NewMessage([]byte(`{"type":"normal"}`))
	result, _ = cond.Process(context.Background(), normal)
	if !strings.HasPrefix(string(result.Body), "NORMAL: ") {
		t.Errorf("expected NORMAL prefix, got %s", result.Body)
	}
}

func TestIsFiltered(t *testing.T) {
	if !IsFiltered(nil) {
		t.Error("nil should be filtered")
	}

	msg := message.NewMessage(nil)
	if IsFiltered(msg) {
		t.Error("normal message should not be filtered")
	}

	msg.SetHeader("x-filtered", "true")
	if !IsFiltered(msg) {
		t.Error("message with x-filtered header should be filtered")
	}
}

func TestNestedPipeline(t *testing.T) {
	inner := New("inner", upper())
	outer := New("outer", inner, prefix(">> "))

	result, err := outer.Process(context.Background(), message.NewMessage([]byte("hi")))
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Body) != ">> HI" {
		t.Errorf("expected '>> HI', got %q", result.Body)
	}
}
