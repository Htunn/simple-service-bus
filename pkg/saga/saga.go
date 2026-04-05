// Package saga provides the saga pattern for distributed transaction orchestration.
package saga

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Step represents a single step in a saga with execute and compensate actions.
type Step struct {
	Name       string
	Execute    func(ctx context.Context, data map[string]interface{}) error
	Compensate func(ctx context.Context, data map[string]interface{}) error
}

// Result records the outcome of a saga execution.
type Result struct {
	Success        bool
	CompletedSteps []string
	FailedStep     string
	Error          error
	StartTime      time.Time
	EndTime        time.Time
	Compensated    bool
}

// Saga defines a sequence of steps to execute as a saga.
type Saga struct {
	name  string
	steps []Step
}

// New creates a new saga.
func New(name string) *Saga {
	return &Saga{name: name}
}

// AddStep adds a step to the saga.
func (s *Saga) AddStep(step Step) *Saga {
	s.steps = append(s.steps, step)
	return s
}

// Execute runs the saga steps in order. On failure, compensates in reverse.
func (s *Saga) Execute(ctx context.Context, data map[string]interface{}) *Result {
	result := &Result{
		StartTime: time.Now(),
	}

	var completedSteps []Step

	for _, step := range s.steps {
		if err := step.Execute(ctx, data); err != nil {
			result.FailedStep = step.Name
			result.Error = fmt.Errorf("step %s failed: %w", step.Name, err)
			result.EndTime = time.Now()

			// Compensate in reverse order
			for i := len(completedSteps) - 1; i >= 0; i-- {
				cs := completedSteps[i]
				if cs.Compensate != nil {
					if cErr := cs.Compensate(ctx, data); cErr != nil {
						result.Error = fmt.Errorf("%w; compensation for %s failed: %v", result.Error, cs.Name, cErr)
					}
				}
			}
			result.Compensated = true
			return result
		}
		result.CompletedSteps = append(result.CompletedSteps, step.Name)
		completedSteps = append(completedSteps, step)
	}

	result.Success = true
	result.EndTime = time.Now()
	return result
}

// Name returns the saga name.
func (s *Saga) Name() string { return s.name }

// Orchestrator manages multiple saga definitions and executions.
type Orchestrator struct {
	mu    sync.RWMutex
	sagas map[string]*Saga
}

// NewOrchestrator creates a new orchestrator.
func NewOrchestrator() *Orchestrator {
	return &Orchestrator{
		sagas: make(map[string]*Saga),
	}
}

// Register registers a saga definition.
func (o *Orchestrator) Register(saga *Saga) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.sagas[saga.name] = saga
}

// Execute runs a named saga.
func (o *Orchestrator) Execute(ctx context.Context, name string, data map[string]interface{}) (*Result, error) {
	o.mu.RLock()
	saga, ok := o.sagas[name]
	o.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("saga %s not found", name)
	}

	return saga.Execute(ctx, data), nil
}

// List returns all registered saga names.
func (o *Orchestrator) List() []string {
	o.mu.RLock()
	defer o.mu.RUnlock()

	names := make([]string, 0, len(o.sagas))
	for name := range o.sagas {
		names = append(names, name)
	}
	return names
}
