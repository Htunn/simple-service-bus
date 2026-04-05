# Simple Service Bus - Usage Examples

This document provides comprehensive examples of using the Simple Service Bus library.

## Table of Contents

1. [Working with Messages](#working-with-messages)
2. [Message Envelopes](#message-envelopes)
3. [Routing Messages](#routing-messages)
4. [Transformations](#transformations)
5. [Middleware](#middleware)
6. [Configuration](#configuration)

## Working with Messages

### Creating Messages

```go
import "github.com/htunn/simple-service-bus/pkg/message"

// Create a simple message
msg := message.NewMessage([]byte("Hello, World!"))

// Create a JSON message
jsonData := []byte(`{"orderId": "12345", "amount": 99.99}`)
msg := message.NewMessage(jsonData)
msg.ContentType = "application/json"

// Create message with custom ID
msg := message.NewMessageWithID("custom-id-123", []byte("data"))
```

### Working with Headers

```go
// Set headers
msg.SetHeader("Content-Type", "application/json")
msg.SetHeader("X-Request-ID", "req-001")
msg.SetHeader("X-Source", "order-service")

// Get headers
contentType, exists := msg.GetHeader("Content-Type")
if exists {
    fmt.Printf("Content-Type: %s\n", contentType)
}

// Iterate all headers
for key, value := range msg.Headers {
    fmt.Printf("%s: %s\n", key, value)
}
```

### Working with Metadata

```go
// Set metadata (for internal use, not transmitted)
msg.SetMetadata("priority", "high")
msg.SetMetadata("retries", 3)
msg.SetMetadata("source", "service-a")

// Get metadata
priority, exists := msg.GetMetadata("priority")
if exists {
    fmt.Printf("Priority: %v\n", priority)
}
```

### Cloning Messages

```go
original := message.NewMessage([]byte("original data"))
original.SetHeader("X-Custom", "value")

// Clone creates a deep copy
clone := original.Clone()
clone.SetHeader("X-Custom", "modified")

// Original is unchanged
fmt.Println(original.Headers["X-Custom"]) // "value"
fmt.Println(clone.Headers["X-Custom"])    // "modified"
```

## Message Envelopes

Envelopes wrap messages with routing and delivery information.

### Creating Envelopes

```go
import (
    "time"
    "github.com/htunn/simple-service-bus/pkg/message"
)

msg := message.NewMessage([]byte("Order data"))

// Create envelope with routing info
env := message.NewEnvelope(msg).
    WithSource("order-service").
    WithDestination("payment-service").
    WithTopic("orders.new").
    WithPriority(8).
    WithTTL(5 * time.Minute).
    WithReplyTo("order-service.responses").
    WithCorrelationID("correlation-123")
```

### Envelope Properties

```go
env := message.NewEnvelope(msg)

// Source and destination
env.WithSource("service-a")
env.WithDestination("service-b")

// Topic-based routing
env.WithTopic("events.user.created")

// Priority (0-9, higher is more important)
env.WithPriority(7)

// Time-to-live
env.WithTTL(10 * time.Minute)

// Check expiration
if env.IsExpired() {
    fmt.Println("Message has expired")
}

// Reply-to for request/response patterns
env.WithReplyTo("service-a.responses")

// Correlation ID for tracking
env.WithCorrelationID("request-id-123")

// Retry handling
count := env.IncrementRetry()
fmt.Printf("Retry count: %d\n", count)
```

## Routing Messages

### Header-Based Routing

```go
import (
    "context"
    "github.com/htunn/simple-service-bus/pkg/router"
)

ctx := context.Background()

// Create a header condition
condition := &router.HeaderCondition{
    Key:      "Priority",
    Value:    "high",
    Operator: "equals",
}

// Test message against condition
msg := message.NewMessage([]byte("data"))
msg.SetHeader("Priority", "high")

matches, err := condition.Evaluate(ctx, msg)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Matches: %v\n", matches) // true
```

### Content-Based Routing

```go
// Create content condition (checks message body)
condition := &router.ContentCondition{
    Path:     "$.orderId",
    Value:    "12345",
    Operator: "equals",
    Format:   "json",
}

msg := message.NewMessage([]byte(`{"orderId": "12345", "amount": 99.99}`))
msg.ContentType = "application/json"

matches, _ := condition.Evaluate(ctx, msg)
fmt.Printf("Matches: %v\n", matches)
```

### Topic-Based Routing

```go
// Create topic condition (wildcard matching)
condition := &router.TopicCondition{
    Pattern: "orders.*", // Matches orders.new, orders.updated, etc.
}

env := message.NewEnvelope(msg).WithTopic("orders.new")
matches, _ := condition.Evaluate(ctx, env.Message)
```

### Composite Conditions

```go
// All conditions must match (AND)
allCondition := &router.AllCondition{
    Conditions: []router.Condition{
        &router.HeaderCondition{
            Key:      "Priority",
            Value:    "high",
            Operator: "equals",
        },
        &router.HeaderCondition{
            Key:      "Type",
            Value:    "order",
            Operator: "equals",
        },
    },
}

// Any condition can match (OR)
anyCondition := &router.AnyCondition{
    Conditions: []router.Condition{
        &router.HeaderCondition{Key: "Priority", Value: "high", Operator: "equals"},
        &router.HeaderCondition{Key: "Priority", Value: "urgent", Operator: "equals"},
    },
}

// Always matches (catch-all)
alwaysCondition := &router.AlwaysCondition{}
```

### Creating Routes

```go
// Define a route
route := &router.Route{
    ID:          "high-priority-orders",
    Name:        "High Priority Orders",
    Description: "Route urgent orders to express queue",
    Condition: &router.HeaderCondition{
        Key:      "Priority",
        Value:    "high",
        Operator: "equals",
    },
    Destinations: []string{
        "queue://express-orders",
        "queue://notifications",
    },
    Transform: "enrich-order", // Optional transformation
    Priority:  9,               // Route priority (0-9)
    Enabled:   true,
    Metadata: map[string]interface{}{
        "team":        "orders",
        "environment": "production",
    },
}
```

## Transformations

### Creating Transformers

```go
import (
    "context"
    "github.com/htunn/simple-service-bus/pkg/transform"
)

// Function-based transformer
func jsonToXMLTransformer(ctx context.Context, msg *message.Message) (*message.Message, error) {
    // Transform JSON to XML
    xmlData := convertJSONToXML(msg.Body)
    
    transformed := message.NewMessage(xmlData)
    transformed.ContentType = "application/xml"
    
    return transformed, nil
}

// Chain multiple transformations
chain := &transform.TransformChain{
    Transformers: []transform.Transformer{
        jsonToXMLTransformer,
        enrichWithMetadata,
        validateSchema,
    },
}

result, err := chain.Transform(ctx, msg)
```

## Middleware

### Using Middleware

```go
import "github.com/htunn/simple-service-bus/pkg/middleware"

// Define a logging middleware
func loggingMiddleware(next middleware.Handler) middleware.Handler {
    return func(ctx context.Context, msg *message.Message) error {
        fmt.Printf("Processing message: %s\n", msg.ID)
        err := next(ctx, msg)
        if err != nil {
            fmt.Printf("Error processing message: %v\n", err)
        }
        return err
    }
}

// Define a metrics middleware
func metricsMiddleware(next middleware.Handler) middleware.Handler {
    return func(ctx context.Context, msg *message.Message) error {
        start := time.Now()
        err := next(ctx, msg)
        duration := time.Since(start)
        fmt.Printf("Message processed in %v\n", duration)
        return err
    }
}

// Chain middlewares
handler := func(ctx context.Context, msg *message.Message) error {
    fmt.Println("Business logic here")
    return nil
}

wrappedHandler := middleware.Apply(
    handler,
    loggingMiddleware,
    metricsMiddleware,
)

// Use the wrapped handler
msg := message.NewMessage([]byte("data"))
wrappedHandler(context.Background(), msg)
```

## Configuration

### Loading Configuration

```go
import "github.com/htunn/simple-service-bus/pkg/config"

// Define configuration
cfg := &config.Config{
    Server: config.ServerConfig{
        Name:                    "my-service-bus",
        Version:                 "1.0.0",
        Environment:             "production",
        GracefulShutdownTimeout: 30 * time.Second,
    },
    Broker: config.BrokerConfig{
        Type: "memory",
        URL:  "",
        Options: map[string]interface{}{
            "buffer_size": 1000,
        },
    },
    Transports: []config.TransportConfig{
        {
            Name:    "http",
            Enabled: true,
            Address: ":8080",
            TLS: config.TLSConfig{
                Enabled:  true,
                CertFile: "/path/to/cert.pem",
                KeyFile:  "/path/to/key.pem",
            },
        },
    },
    Routes: []config.RouteConfig{
        {
            ID:          "orders-route",
            Name:        "Orders Route",
            Description: "Route order messages",
            Condition: map[string]interface{}{
                "type": "header",
                "key":  "Type",
                "value": "order",
            },
            Destinations: []string{"queue://orders"},
            Priority:     5,
            Enabled:      true,
        },
    },
    Observability: config.ObservabilityConfig{
        Metrics: config.MetricsConfig{
            Enabled: true,
            Type:    "prometheus",
            Address: ":9090",
        },
        Logging: config.LoggingConfig{
            Level:  "info",
            Format: "json",
            Output: "stdout",
        },
        Tracing: config.TracingConfig{
            Enabled:      true,
            Type:         "jaeger",
            Endpoint:     "http://jaeger:14268/api/traces",
            SamplingRate: 0.1,
        },
    },
}
```

## Complete Example

Here's a complete example that ties everything together:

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

    // 1. Create a message
    orderData := []byte(`{"orderId": "12345", "amount": 99.99, "customer": "john@example.com"}`)
    msg := message.NewMessage(orderData)
    msg.ContentType = "application/json"
    msg.SetHeader("Priority", "high")
    msg.SetHeader("Type", "order")
    msg.SetHeader("X-Request-ID", "req-001")

    // 2. Wrap in envelope
    env := message.NewEnvelope(msg).
        WithSource("order-service").
        WithTopic("orders.new").
        WithPriority(8).
        WithTTL(5 * time.Minute)

    // 3. Define routing
    route := &router.Route{
        ID:   "high-priority-orders",
        Name: "High Priority Orders",
        Condition: &router.HeaderCondition{
            Key:      "Priority",
            Value:    "high",
            Operator: "equals",
        },
        Destinations: []string{
            "payment-service",
            "notification-service",
        },
        Priority: 9,
        Enabled:  true,
    }

    // 4. Check routing
    matches, err := route.Condition.Evaluate(ctx, msg)
    if err != nil {
        log.Fatal(err)
    }

    if matches {
        fmt.Printf("✅ Message matches route: %s\n", route.Name)
        fmt.Printf("   Routing to: %v\n", route.Destinations)
    }

    // 5. Apply middleware
    handler := func(ctx context.Context, msg *message.Message) error {
        fmt.Printf("📨 Processing order: %s\n", string(msg.Body))
        return nil
    }

    loggingMiddleware := func(next middleware.Handler) middleware.Handler {
        return func(ctx context.Context, msg *message.Message) error {
            fmt.Printf("📝 [LOG] Message ID: %s\n", msg.ID)
            return next(ctx, msg)
        }
    }

    wrappedHandler := middleware.Apply(handler, loggingMiddleware)
    wrappedHandler(ctx, msg)

    fmt.Println("\n✨ Example completed successfully!")
}
```

## Next Steps

- Explore the [examples/](../examples/) directory for more code samples
- Read the [Architecture Guide](../docs/architecture.md) for system design details
- Check the [API Reference](../docs/api-reference.md) for complete API documentation
- Review the [Configuration Reference](../docs/configuration.md) for all config options
