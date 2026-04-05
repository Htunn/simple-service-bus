package main

import (
	"context"
	"fmt"
	"log"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/router"
	"github.com/htunn/simple-service-bus/pkg/router/engine"
)

func main() {
	fmt.Println("Simple Service Bus - Routing Example")
	fmt.Println("=====================================")
	fmt.Println()

	ctx := context.Background()
	r := engine.New()

	r.AddRoute(&router.Route{
		ID:           "express-orders",
		Name:         "Express Orders",
		Destinations: []string{"orders.express"},
		Priority:     100,
		Enabled:      true,
		Condition: &router.AllCondition{
			Conditions: []router.Condition{
				&router.HeaderCondition{Key: "Type", Value: "order", Operator: "equals"},
				&router.HeaderCondition{Key: "Priority", Value: "high", Operator: "equals"},
			},
		},
	})

	r.AddRoute(&router.Route{
		ID:           "standard-orders",
		Name:         "Standard Orders",
		Destinations: []string{"orders.standard"},
		Priority:     50,
		Enabled:      true,
		Condition:    &router.HeaderCondition{Key: "Type", Value: "order", Operator: "equals"},
	})

	r.AddRoute(&router.Route{
		ID:           "catch-all",
		Name:         "Default",
		Destinations: []string{"unrouted"},
		Priority:     1,
		Enabled:      true,
		Condition:    &router.AlwaysCondition{},
	})

	envelopes := []*message.Envelope{
		newEnvelope("High priority order", map[string]string{"Type": "order", "Priority": "high"}),
		newEnvelope("Normal order", map[string]string{"Type": "order", "Priority": "normal"}),
		newEnvelope("A notification", map[string]string{"Type": "notification"}),
	}

	for _, env := range envelopes {
		results, err := r.Route(ctx, env)
		if err != nil {
			log.Fatalf("routing error: %v", err)
		}
		dests := []string{}
		for _, rr := range results {
			dests = append(dests, rr.Destination)
		}
		fmt.Printf("Message %q (Type=%s, Priority=%s) -> %v\n",
			string(env.Message.Body), env.Message.Headers["Type"], env.Message.Headers["Priority"], dests)
	}

	fmt.Println("\nRouting example completed!")
}

func newEnvelope(body string, headers map[string]string) *message.Envelope {
	msg := message.NewMessage([]byte(body))
	for k, v := range headers {
		msg.Headers[k] = v
	}
	return message.NewEnvelope(msg)
}
