// Package router provides message routing capabilities.
package router

import (
	"context"

	"github.com/htunn/simple-service-bus/pkg/message"
)

// Router routes messages based on rules and conditions.
type Router interface {
	// AddRoute adds a routing rule
	AddRoute(route *Route) error
	// RemoveRoute removes a routing rule by ID
	RemoveRoute(id string) error
	// GetRoute retrieves a route by ID
	GetRoute(id string) (*Route, error)
	// ListRoutes returns all routes
	ListRoutes() []*Route
	// Match finds all routes that match a message
	Match(ctx context.Context, msg *message.Message) ([]*Route, error)
	// Route processes a message through matching routes
	// Returns the transformed messages and destinations
	Route(ctx context.Context, env *message.Envelope) ([]*RouteResult, error)
}

// Route defines a routing rule.
type Route struct {
	// ID is the unique identifier for this route
	ID string
	// Name is a human-readable name
	Name string
	// Description describes what this route does
	Description string
	// Condition determines if this route matches a message
	Condition Condition
	// Destinations are the target endpoints for matched messages
	Destinations []string
	// Transform is an optional transformation to apply
	Transform string
	// Priority higher priority routes are evaluated first (0-9)
	Priority int
	// Enabled indicates if the route is active
	Enabled bool
	// Metadata contains additional route configuration
	Metadata map[string]interface{}
}

// Condition evaluates whether a route matches a message.
type Condition interface {
	// Evaluate returns true if the message matches this condition
	Evaluate(ctx context.Context, msg *message.Message) (bool, error)
	// String returns a string representation of the condition
	String() string
}

// RouteResult represents the result of routing a message.
type RouteResult struct {
	// Route is the matched route
	Route *Route
	// Envelope is the (possibly transformed) message envelope
	Envelope *message.Envelope
	// Destination is the target endpoint
	Destination string
	// Error if routing failed
	Error error
}

// ConditionType represents different types of routing conditions.
type ConditionType string

const (
	// ConditionTypeHeader matches based on message headers
	ConditionTypeHeader ConditionType = "header"
	// ConditionTypeContent matches based on message body content
	ConditionTypeContent ConditionType = "content"
	// ConditionTypeTopic matches based on topic patterns
	ConditionTypeTopic ConditionType = "topic"
	// ConditionTypeAny matches any message
	ConditionTypeAny ConditionType = "any"
	// ConditionTypeAll requires all sub-conditions to match
	ConditionTypeAll ConditionType = "all"
	// ConditionTypeNot negates a condition
	ConditionTypeNot ConditionType = "not"
)

// HeaderCondition matches messages based on header values.
type HeaderCondition struct {
	// Key is the header key to check
	Key string
	// Value is the expected value (supports regex if Pattern is true)
	Value string
	// Pattern indicates if Value should be treated as a regex pattern
	Pattern bool
	// Operator is the comparison operator (equals, contains, starts_with, ends_with)
	Operator string
}

// Evaluate implements Condition.
func (c *HeaderCondition) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	// Implementation will be added
	return false, nil
}

// String implements Condition.
func (c *HeaderCondition) String() string {
	return "header:" + c.Key + " " + c.Operator + " " + c.Value
}

// ContentCondition matches messages based on body content.
type ContentCondition struct {
	// Path is the JSONPath or XPath expression
	Path string
	// Value is the expected value
	Value string
	// Operator is the comparison operator
	Operator string
	// Format is the content format (json, xml, text)
	Format string
}

// Evaluate implements Condition.
func (c *ContentCondition) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	// Implementation will be added
	return false, nil
}

// String implements Condition.
func (c *ContentCondition) String() string {
	return "content:" + c.Path + " " + c.Operator + " " + c.Value
}

// TopicCondition matches messages based on topic patterns.
type TopicCondition struct {
	// Pattern is the topic pattern (* and ** wildcards supported)
	Pattern string
}

// Evaluate checks if a topic matches the pattern.
// Implementation will check against envelope topic.
func (c *TopicCondition) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	// Implementation will be added
	return false, nil
}

// String implements Condition.
func (c *TopicCondition) String() string {
	return "topic:" + c.Pattern
}

// AllCondition requires all sub-conditions to match.
type AllCondition struct {
	Conditions []Condition
}

// Evaluate implements Condition.
func (c *AllCondition) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	for _, cond := range c.Conditions {
		match, err := cond.Evaluate(ctx, msg)
		if err != nil {
			return false, err
		}
		if !match {
			return false, nil
		}
	}
	return true, nil
}

// String implements Condition.
func (c *AllCondition) String() string {
	return "all"
}

// AnyCondition matches if any sub-condition matches.
type AnyCondition struct {
	Conditions []Condition
}

// Evaluate implements Condition.
func (c *AnyCondition) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	for _, cond := range c.Conditions {
		match, err := cond.Evaluate(ctx, msg)
		if err != nil {
			return false, err
		}
		if match {
			return true, nil
		}
	}
	return false, nil
}

// String implements Condition.
func (c *AnyCondition) String() string {
	return "any"
}

// AlwaysCondition always matches.
type AlwaysCondition struct{}

// Evaluate implements Condition.
func (c *AlwaysCondition) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	return true, nil
}

// String implements Condition.
func (c *AlwaysCondition) String() string {
	return "always"
}
