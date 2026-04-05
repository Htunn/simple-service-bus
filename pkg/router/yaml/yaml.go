// Package yaml provides YAML-based routing rule configuration.
package yaml

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/router"
	"go.yaml.in/yaml/v2"
)

// RuleSet is a collection of routing rules defined in YAML.
type RuleSet struct {
	Rules []Rule `yaml:"rules"`
}

// Rule defines a single routing rule in YAML.
type Rule struct {
	ID           string   `yaml:"id"`
	Name         string   `yaml:"name"`
	Description  string   `yaml:"description,omitempty"`
	Destinations []string `yaml:"destinations"`
	Priority     int      `yaml:"priority,omitempty"`
	Enabled      *bool    `yaml:"enabled,omitempty"`
	Transform    string   `yaml:"transform,omitempty"`
	Condition    CondDef  `yaml:"condition"`
}

// CondDef is a YAML condition definition.
type CondDef struct {
	Type     string    `yaml:"type"`
	Key      string    `yaml:"key,omitempty"`
	Value    string    `yaml:"value,omitempty"`
	Pattern  string    `yaml:"pattern,omitempty"`
	Operator string    `yaml:"operator,omitempty"`
	Children []CondDef `yaml:"conditions,omitempty"`
}

// ParseRules parses YAML bytes into router routes.
func ParseRules(data []byte) ([]*router.Route, error) {
	var rs RuleSet
	if err := yaml.Unmarshal(data, &rs); err != nil {
		return nil, fmt.Errorf("failed to parse YAML rules: %w", err)
	}

	routes := make([]*router.Route, 0, len(rs.Rules))
	for _, rule := range rs.Rules {
		cond, err := buildCondition(rule.Condition)
		if err != nil {
			return nil, fmt.Errorf("rule %s: %w", rule.ID, err)
		}

		enabled := true
		if rule.Enabled != nil {
			enabled = *rule.Enabled
		}

		routes = append(routes, &router.Route{
			ID:           rule.ID,
			Name:         rule.Name,
			Description:  rule.Description,
			Condition:    cond,
			Destinations: rule.Destinations,
			Priority:     rule.Priority,
			Enabled:      enabled,
			Transform:    rule.Transform,
		})
	}

	return routes, nil
}

func buildCondition(def CondDef) (router.Condition, error) {
	switch def.Type {
	case "header":
		return &headerCond{key: def.Key, value: def.Value, pattern: def.Pattern, operator: def.Operator}, nil
	case "content":
		return &router.ContentCondition{Path: def.Key, Value: def.Value, Operator: def.Operator}, nil
	case "topic":
		return &topicCond{pattern: def.Pattern}, nil
	case "always":
		return &router.AlwaysCondition{}, nil
	case "all":
		children, err := buildChildren(def.Children)
		if err != nil {
			return nil, err
		}
		return &router.AllCondition{Conditions: children}, nil
	case "any":
		children, err := buildChildren(def.Children)
		if err != nil {
			return nil, err
		}
		return &router.AnyCondition{Conditions: children}, nil
	default:
		return nil, fmt.Errorf("unknown condition type: %s", def.Type)
	}
}

func buildChildren(defs []CondDef) ([]router.Condition, error) {
	conditions := make([]router.Condition, 0, len(defs))
	for _, d := range defs {
		c, err := buildCondition(d)
		if err != nil {
			return nil, err
		}
		conditions = append(conditions, c)
	}
	return conditions, nil
}

// headerCond matches messages based on header values.
type headerCond struct {
	key      string
	value    string
	pattern  string
	operator string
}

func (c *headerCond) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	val, ok := msg.Headers[c.key]
	if !ok {
		return false, nil
	}

	if c.pattern != "" {
		re, err := regexp.Compile(c.pattern)
		if err != nil {
			return false, fmt.Errorf("invalid regex pattern %q: %w", c.pattern, err)
		}
		return re.MatchString(val), nil
	}

	switch c.operator {
	case "contains":
		return strings.Contains(val, c.value), nil
	case "starts_with":
		return strings.HasPrefix(val, c.value), nil
	case "ends_with":
		return strings.HasSuffix(val, c.value), nil
	case "", "equals":
		return val == c.value, nil
	default:
		return false, fmt.Errorf("unknown operator: %s", c.operator)
	}
}

func (c *headerCond) String() string {
	return fmt.Sprintf("header:%s", c.key)
}

// topicCond matches messages based on topic patterns with wildcards.
type topicCond struct {
	pattern string
}

func (c *topicCond) Evaluate(ctx context.Context, msg *message.Message) (bool, error) {
	topic, ok := msg.Headers["topic"]
	if !ok {
		return false, nil
	}
	return matchTopic(c.pattern, topic), nil
}

func (c *topicCond) String() string {
	return fmt.Sprintf("topic:%s", c.pattern)
}

// matchTopic matches a topic against a pattern with wildcards.
// * matches a single level, ** matches multiple levels.
func matchTopic(pattern, topic string) bool {
	patternParts := strings.Split(pattern, ".")
	topicParts := strings.Split(topic, ".")
	return matchParts(patternParts, topicParts)
}

func matchParts(pattern, topic []string) bool {
	if len(pattern) == 0 && len(topic) == 0 {
		return true
	}
	if len(pattern) == 0 {
		return false
	}

	if pattern[0] == "**" {
		// ** matches zero or more levels
		if matchParts(pattern[1:], topic) {
			return true
		}
		if len(topic) > 0 {
			return matchParts(pattern, topic[1:])
		}
		return false
	}

	if len(topic) == 0 {
		return false
	}

	if pattern[0] == "*" || pattern[0] == topic[0] {
		return matchParts(pattern[1:], topic[1:])
	}

	return false
}
