package saga

import (
	"context"
	"fmt"
	"testing"
)

func TestSagaSuccess(t *testing.T) {
	s := New("order")
	s.AddStep(Step{
		Name:    "reserve-stock",
		Execute: func(ctx context.Context, data map[string]interface{}) error { data["reserved"] = true; return nil },
	})
	s.AddStep(Step{
		Name:    "charge-payment",
		Execute: func(ctx context.Context, data map[string]interface{}) error { data["charged"] = true; return nil },
	})

	data := make(map[string]interface{})
	result := s.Execute(context.Background(), data)

	if !result.Success {
		t.Error("expected success")
	}
	if len(result.CompletedSteps) != 2 {
		t.Errorf("expected 2 completed steps, got %d", len(result.CompletedSteps))
	}
	if data["reserved"] != true || data["charged"] != true {
		t.Error("expected data to be modified")
	}
}

func TestSagaCompensation(t *testing.T) {
	compensated := false
	s := New("order")
	s.AddStep(Step{
		Name:       "reserve-stock",
		Execute:    func(ctx context.Context, data map[string]interface{}) error { return nil },
		Compensate: func(ctx context.Context, data map[string]interface{}) error { compensated = true; return nil },
	})
	s.AddStep(Step{
		Name:    "charge-payment",
		Execute: func(ctx context.Context, data map[string]interface{}) error { return fmt.Errorf("payment failed") },
	})

	result := s.Execute(context.Background(), make(map[string]interface{}))

	if result.Success {
		t.Error("expected failure")
	}
	if result.FailedStep != "charge-payment" {
		t.Errorf("expected failed step charge-payment, got %s", result.FailedStep)
	}
	if !compensated {
		t.Error("expected compensation to run")
	}
	if !result.Compensated {
		t.Error("expected compensated flag")
	}
}

func TestSagaName(t *testing.T) {
	s := New("test-saga")
	if s.Name() != "test-saga" {
		t.Errorf("expected test-saga, got %s", s.Name())
	}
}

func TestSagaTimestamps(t *testing.T) {
	s := New("timing")
	s.AddStep(Step{
		Name:    "step-1",
		Execute: func(ctx context.Context, data map[string]interface{}) error { return nil },
	})

	result := s.Execute(context.Background(), nil)
	if result.StartTime.IsZero() || result.EndTime.IsZero() {
		t.Error("expected timestamps")
	}
}

func TestSagaEmptySteps(t *testing.T) {
	s := New("empty")
	result := s.Execute(context.Background(), nil)
	if !result.Success {
		t.Error("expected success with no steps")
	}
}

func TestSagaSharedData(t *testing.T) {
	s := New("data-flow")
	s.AddStep(Step{
		Name: "produce",
		Execute: func(ctx context.Context, data map[string]interface{}) error {
			data["value"] = "hello"
			return nil
		},
	})
	s.AddStep(Step{
		Name: "consume",
		Execute: func(ctx context.Context, data map[string]interface{}) error {
			if data["value"] != "hello" {
				return fmt.Errorf("expected hello")
			}
			return nil
		},
	})

	result := s.Execute(context.Background(), make(map[string]interface{}))
	if !result.Success {
		t.Errorf("expected success: %v", result.Error)
	}
}

func TestOrchestratorRegisterAndExecute(t *testing.T) {
	orch := NewOrchestrator()
	s := New("test")
	s.AddStep(Step{
		Name:    "step-1",
		Execute: func(ctx context.Context, data map[string]interface{}) error { return nil },
	})
	orch.Register(s)

	result, err := orch.Execute(context.Background(), "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Error("expected success")
	}
}

func TestOrchestratorNotFound(t *testing.T) {
	orch := NewOrchestrator()
	_, err := orch.Execute(context.Background(), "missing", nil)
	if err == nil {
		t.Error("expected error for missing saga")
	}
}

func TestOrchestratorList(t *testing.T) {
	orch := NewOrchestrator()
	orch.Register(New("a"))
	orch.Register(New("b"))

	names := orch.List()
	if len(names) != 2 {
		t.Errorf("expected 2, got %d", len(names))
	}
}

func TestCompensationFailure(t *testing.T) {
	s := New("comp-fail")
	s.AddStep(Step{
		Name:       "step-1",
		Execute:    func(ctx context.Context, data map[string]interface{}) error { return nil },
		Compensate: func(ctx context.Context, data map[string]interface{}) error { return fmt.Errorf("comp error") },
	})
	s.AddStep(Step{
		Name:    "step-2",
		Execute: func(ctx context.Context, data map[string]interface{}) error { return fmt.Errorf("fail") },
	})

	result := s.Execute(context.Background(), nil)
	if result.Success {
		t.Error("expected failure")
	}
	// Error should mention both the step failure and compensation failure
	if result.Error == nil {
		t.Error("expected error")
	}
}
