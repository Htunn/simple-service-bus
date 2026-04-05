# Getting Started with Simple Service Bus

Welcome to Simple Service Bus! This guide will help you get started with building event-driven applications using the service bus.

## Installation

```bash
go get github.com/htunn/simple-service-bus
```

## Your First Message

Let's start by creating and working with messages:

```go
package main

import (
    "fmt"
    "github.com/htunn/simple-service-bus/pkg/message"
)

func main() {
    // Create a message
    msg := message.NewMessage([]byte("Hello, Service Bus!"))
    msg.ContentType = "text/plain"
    msg.SetHeader("X-Source", "getting-started")
    
    fmt.Printf("Message ID: %s\n", msg.ID)
    fmt.Printf("Content: %s\n", string(msg.Body))
}
```

## Working with JSON Messages

Most applications work with JSON data:

```go
import (
    "encoding/json"
    "github.com/htunn/simple-service-bus/pkg/message"
)

type Order struct {
    ID       string  `json:"id"`
    Customer string  `json:"customer"`
    Amount   float64 `json:"amount"`
}

func main() {
    // Create order
    order := Order{
        ID:       "order-123",
        Customer: "john@example.com",
        Amount:   99.99,
    }
    
    // Marshal to JSON
    data, _ := json.Marshal(order)
    
    // Create message
    msg := message.NewMessage(data)
    msg.ContentType = "application/json"
    msg.Set Header("X-Request-ID", "req-001")
    msg.SetHeader("Priority", "high")
    
    fmt.Printf("Created order message: %s\n", msg.ID)
}
```

## Routing Messages

Route messages based on conditions:

```go
import (
    "context"
    "github.com/htunn/simple-service-bus/pkg/message"
    "github.com/htunn/simple-service-bus/pkg/router"
)

func main() {
    ctx := context.Background()
    
    // Create message
    msg := message.NewMessage([]byte("Order data"))
    msg.SetHeader("Priority", "high")
    msg.SetHeader("Type", "order")
    
    // Create routing condition
    condition := &router.HeaderCondition{
        Key:      "Priority",
        Value:    "high",
        Operator: "equals",
    }
    
    // Create route
    route := &router.Route{
        ID:          "high-priority",
        Name:        "High Priority Route",
        Description: "Routes high priority messages",
        Condition:   condition,
        Destinations: []string{
            "express-queue",
            "notification-service",
        },
        Priority: 9,
        Enabled:  true,
    }
    
    // Check if message matches
    matches, _ := route.Condition.Evaluate(ctx, msg)
    if matches {
        fmt.Printf("Message routed to: %v\n", route.Destinations)
    }
}
```

## Using Envelopes for Routing

Envelopes provide rich routing metadata:

```go
import (
    "time"
    "github.com/htunn/simple-service-bus/pkg/message"
)

func main() {
    // Create message
    msg := message.NewMessage([]byte("Order created"))
    msg.ContentType = "application/json"
    
    // Wrap in envelope with routing info
    env := message.NewEnvelope(msg).
        WithSource("order-service").
        WithDestination("payment-service").
        WithTopic("orders.created").
        WithPriority(8).
        WithTTL(5 * time.Minute).
        WithReplyTo("order-service.responses").
        WithCorrelationID("req-123")
    
    fmt.Printf("Envelope ready for routing:\n")
    fmt.Printf("  Topic: %s\n", env.Topic)
    fmt.Printf("  From: %s\n", env.Source)
    fmt.Printf("  To: %s\n", env.Destination)
    fmt.Printf("  Priority: %d\n", env.Priority)
    fmt.Printf("  TTL: %v\n", env.TTL)
    
    // Check if expired
    if env.IsExpired() {
        fmt.Println("⚠️  Message expired!")
    } else {
        fmt.Println("✅ Message is valid")
    }
}
```

## Applying Middleware

Add cross-cutting concerns with middleware:

```go
import (
    "context"
    "fmt"
    "time"
    "github.com/htunn/simple-service-bus/pkg/message"
    "github.com/htunn/simple-service-bus/pkg/middleware"
)

func main() {
    // Define your business logic
    handler := func(ctx context.Context, msg *message.Message) error {
        fmt.Printf("Processing: %s\n", string(msg.Body))
        return nil
    }
    
    // Add logging middleware
    loggingMiddleware := func(next middleware.Handler) middleware.Handler {
        return func(ctx context.Context, msg *message.Message) error {
            fmt.Printf("[LOG] Starting - Message ID: %s\n", msg.ID)
            err := next(ctx, msg)
            if err != nil {
                fmt.Printf("[LOG] Failed - Error: %v\n", err)
            } else {
                fmt.Printf("[LOG] Completed successfully\n")
            }
            return err
        }
    }
    
    // Add metrics middleware
    metricsMiddleware := func(next middleware.Handler) middleware.Handler {
        return func(ctx context.Context, msg *message.Message) error {
            start := time.Now()
            err := next(ctx, msg)
            duration := time.Since(start)
            fmt.Printf("[METRICS] Duration: %v\n", duration)
            return err
        }
    }
    
    // Compose middleware
    wrappedHandler := middleware.Apply(
        handler,
        loggingMiddleware,
        metricsMiddleware,
    )
    
    // Process message
    msg := message.NewMessage([]byte("Hello, Middleware!"))
    wrappedHandler(context.Background(), msg)
}
```

## Complete Example

Here's a complete example that ties it all together:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/htunn/simple-service-bus/pkg/message"
    "github.com/htunn/simple-service-bus/pkg/middleware"
    "github.com/htunn/simple-service-bus/pkg/router"
)

func main() {
    ctx := context.Background()

    fmt.Println("Simple Service Bus - Complete Example")
    fmt.Println("======================================\n")

    // 1. Create an order message
    orderJSON := []byte(`{
        "orderId": "ORD-12345",
        "customer": "john@example.com",
        "amount": 149.99,
        "items": 3
    }`)

    msg := message.NewMessage(orderJSON)
    msg.ContentType = "application/json"
    msg.SetHeader("Priority", "high")
    msg.SetHeader("Type", "order")
    msg.SetHeader("X-Request-ID", "req-2024-001")
    msg.SetMetadata("source", "web-app")

    fmt.Println("📦 Created Order Message")
    fmt.Printf("   ID: %s\n", msg.ID)
    fmt.Printf("   Content-Type: %s\n", msg.ContentType)
    fmt.Printf("   Priority: %s\n", msg.Headers["Priority"])
    fmt.Println()

    // 2. Wrap in envelope
    env := message.NewEnvelope(msg).
        WithSource("order-service").
        WithTopic("orders.created").
        WithPriority(8).
        WithTTL(10 * time.Minute)

    fmt.Println("📧 Created Envelope")
    fmt.Printf("   Source: %s\n", env.Source)
    fmt.Printf("   Topic: %s\n", env.Topic)
    fmt.Printf("   Priority: %d\n", env.Priority)
    fmt.Printf("   TTL: %v\n", env.TTL)
    fmt.Println()

    // 3. Define routing
    highPriorityRoute := &router.Route{
        ID:   "high-priority-orders",
        Name: "High Priority Orders",
        Condition: &router.HeaderCondition{
            Key:      "Priority",
            Value:    "high",
            Operator: "equals",
        },
        Destinations: []string{
            "payment-service",
            "inventory-service",
            "notification-service",
        },
        Priority: 9,
        Enabled:  true,
    }

    // 4. Check routing
    matches, err := highPriorityRoute.Condition.Evaluate(ctx, msg)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("🔀 Routing Decision")
    fmt.Printf("   Route: %s\n", highPriorityRoute.Name)
    fmt.Printf("   Matches: %v\n", matches)
    if matches {
        fmt.Printf("   Destinations: %v\n", highPriorityRoute.Destinations)
    }
    fmt.Println()

    // 5. Process with middleware
    handler := func(ctx context.Context, msg *message.Message) error {
        fmt.Println("   ✅ Processing order in payment service")
        return nil
    }

    loggingMiddleware := func(next middleware.Handler) middleware.Handler {
        return func(ctx context.Context, msg *message.Message) error {
            fmt.Printf("   📝 [LOG] Processing message %s\n", msg.ID)
            return next(ctx, msg)
        }
    }

    metricsMiddleware := func(next middleware.Handler) middleware.Handler {
        return func(ctx context.Context, msg *message.Message) error {
            start := time.Now()
            err := next(ctx, msg)
            duration := time.Since(start)
            fmt.Printf("   ⏱️  [METRICS] Processed in %v\n", duration)
            return err
        }
    }

    fmt.Println("⚙️  Processing Message")
    wrappedHandler := middleware.Apply(
        handler,
        loggingMiddleware,
        metricsMiddleware,
    )

    if err := wrappedHandler(ctx, msg); err != nil {
        log.Fatal(err)
    }

    fmt.Println("\n✨ Example completed successfully!")
}
```

Run this example:

```bash
go run main.go
```

Expected output:

```
Simple Service Bus - Complete Example
======================================

📦 Created Order Message
   ID: <generated-uuid>
   Content-Type: application/json
   Priority: high

📧 Created Envelope
   Source: order-service
   Topic: orders.created
   Priority: 8
   TTL: 10m0s

 Routing Decision
   Route: High Priority Orders
   Matches: true
   Destinations: [payment-service inventory-service notification-service]

⚙️  Processing Message
   📝 [LOG] Processing message <uuid>
   ✅ Processing order in payment service
   ⏱️  [METRICS] Processed in 12.5µs

✨ Example completed successfully!
```

## Next Steps

Now that you understand the basics, explore:

1. [USAGE.md](USAGE.md) - Comprehensive usage examples
2. [README.md](README.md) - Full project documentation  
3. [CONTRIBUTING.md](CONTRIBUTING.md) - How to contribute
4. [docs/](docs/) - Detailed documentation

## Need Help?

- 💬 [GitHub Discussions](https://github.com/htunn/simple-service-bus/discussions)
- 🐛 [Report Issues](https://github.com/htunn/simple-service-bus/issues)
- 📧 Email: support@simple-service-bus.dev

Happy messaging! 🚀
