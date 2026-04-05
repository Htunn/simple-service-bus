// Package pipeline provides composable message processing pipelines.
package pipeline

import (
	"context"
	"fmt"
	"sync"

	"github.com/htunn/simple-service-bus/pkg/message"
)

// Stage is a single processing step in a pipeline.
type Stage interface {
	Process(ctx context.Context, msg *message.Message) (*message.Message, error)
	Name() string
}

// StageFunc wraps a function as a Stage.
type StageFunc struct {
	Fn        func(ctx context.Context, msg *message.Message) (*message.Message, error)
	StageName string
}

// Process implements Stage.
func (s *StageFunc) Process(ctx context.Context, msg *message.Message) (*message.Message, error) {
	return s.Fn(ctx, msg)
}

// Name implements Stage.
func (s *StageFunc) Name() string { return s.StageName }

// Pipeline is a sequence of stages executed in order.
type Pipeline struct {
	stages []Stage
	name   string
}

// New creates a new pipeline.
func New(name string, stages ...Stage) *Pipeline {
	return &Pipeline{
		stages: stages,
		name:   name,
	}
}

// Process executes all stages sequentially.
func (p *Pipeline) Process(ctx context.Context, msg *message.Message) (*message.Message, error) {
	current := msg
	for _, stage := range p.stages {
		var err error
		current, err = stage.Process(ctx, current)
		if err != nil {
			return nil, fmt.Errorf("stage %s: %w", stage.Name(), err)
		}
		if current == nil {
			return nil, nil
		}
	}
	return current, nil
}

// Name returns the pipeline name.
func (p *Pipeline) Name() string { return p.name }

// AddStage appends a stage to the pipeline.
func (p *Pipeline) AddStage(stage Stage) {
	p.stages = append(p.stages, stage)
}

// FanOut runs multiple stages in parallel and merges results.
type FanOut struct {
	stages  []Stage
	merge   func([]*message.Message) (*message.Message, error)
	fanName string
}

// NewFanOut creates a fan-out stage.
func NewFanOut(name string, merge func([]*message.Message) (*message.Message, error), stages ...Stage) *FanOut {
	return &FanOut{
		stages:  stages,
		merge:   merge,
		fanName: name,
	}
}

// Process runs all stages in parallel and merges results.
func (f *FanOut) Process(ctx context.Context, msg *message.Message) (*message.Message, error) {
	results := make([]*message.Message, len(f.stages))
	errs := make([]error, len(f.stages))

	var wg sync.WaitGroup
	for i, stage := range f.stages {
		wg.Add(1)
		go func(idx int, s Stage) {
			defer wg.Done()
			cloned := msg.Clone()
			results[idx], errs[idx] = s.Process(ctx, cloned)
		}(i, stage)
	}
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	valid := make([]*message.Message, 0, len(results))
	for _, r := range results {
		if r != nil {
			valid = append(valid, r)
		}
	}

	if f.merge != nil {
		return f.merge(valid)
	}

	if len(valid) > 0 {
		return valid[0], nil
	}
	return nil, nil
}

// Name returns the fan-out name.
func (f *FanOut) Name() string { return f.fanName }

// Filter is a stage that conditionally drops messages.
type Filter struct {
	predicate  func(ctx context.Context, msg *message.Message) (bool, error)
	filterName string
}

// NewFilter creates a filter stage. Messages pass if predicate returns true.
func NewFilter(name string, predicate func(ctx context.Context, msg *message.Message) (bool, error)) *Filter {
	return &Filter{predicate: predicate, filterName: name}
}

// Process returns the message if the predicate passes, nil otherwise.
func (f *Filter) Process(ctx context.Context, msg *message.Message) (*message.Message, error) {
	pass, err := f.predicate(ctx, msg)
	if err != nil {
		return nil, err
	}
	if !pass {
		msg.SetHeader("x-filtered", "true")
		return nil, nil
	}
	return msg, nil
}

// Name returns the filter name.
func (f *Filter) Name() string { return f.filterName }

// Conditional runs one of two stages based on a condition.
type Conditional struct {
	condition func(ctx context.Context, msg *message.Message) (bool, error)
	ifTrue    Stage
	ifFalse   Stage
	condName  string
}

// NewConditional creates a conditional stage.
func NewConditional(name string, condition func(ctx context.Context, msg *message.Message) (bool, error), ifTrue, ifFalse Stage) *Conditional {
	return &Conditional{
		condition: condition,
		ifTrue:    ifTrue,
		ifFalse:   ifFalse,
		condName:  name,
	}
}

// Process evaluates the condition and routes to the appropriate stage.
func (c *Conditional) Process(ctx context.Context, msg *message.Message) (*message.Message, error) {
	result, err := c.condition(ctx, msg)
	if err != nil {
		return nil, err
	}
	if result {
		return c.ifTrue.Process(ctx, msg)
	}
	if c.ifFalse != nil {
		return c.ifFalse.Process(ctx, msg)
	}
	return msg, nil
}

// Name returns the conditional name.
func (c *Conditional) Name() string { return c.condName }

// IsFiltered checks if a message was filtered out.
func IsFiltered(msg *message.Message) bool {
	if msg == nil {
		return true
	}
	val, ok := msg.Headers["x-filtered"]
	return ok && val == "true"
}
