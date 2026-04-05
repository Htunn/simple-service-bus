# Architecture

## Overview

Simple Service Bus (SSB) is a lightweight Enterprise Service Bus written in Go. It provides message routing, transformation, and delivery across multiple transport protocols and broker backends.

```
┌──────────────────────────────────────────────────────────────┐
│                     Management API                           │
│                   (pkg/api - REST)                            │
├──────────────────────────────────────────────────────────────┤
│                     Bus Engine                               │
│                  (pkg/bus - core)                             │
├──────┬──────┬──────┬──────┬──────┬──────┬───────────────────┤
│Broker│Router│Store │Trans │Middlw│Discov│   Pipeline/Saga   │
│      │      │      │ form │ are  │ ery  │                   │
├──────┴──────┴──────┴──────┴──────┴──────┴───────────────────┤
│                  Transport Layer                             │
│  HTTP │ gRPC │ GraphQL │ WebSocket │ AMQP │ MQTT │ Kafka    │
└──────────────────────────────────────────────────────────────┘
```

## Core Components

### Message (`pkg/message`)

The fundamental data unit. Each `Message` has:
- **ID** - UUID, auto-generated
- **Body** - Raw byte payload
- **Headers** - String key-value metadata for routing decisions
- **Metadata** - Arbitrary key-value data for internal use
- **ContentType** - MIME type of the body
- **Timestamp** - Creation time

`Envelope` wraps a message with routing metadata: source, destination, topic, priority, TTL, and retry tracking.

### Broker (`pkg/broker`)

Message publish/subscribe backends:
- **Memory** - In-process pub/sub with queue group support
- **Kafka** - Apache Kafka via segmentio/kafka-go
- **NATS** - NATS/JetStream via nats.go
- **RabbitMQ** - AMQP 0-9-1 via amqp091-go
- **Redis** - Redis Streams via go-redis/v9

### Router (`pkg/router`)

Content-based routing with conditions:
- **HeaderCondition** - Match on message headers (equals, contains, regex)
- **ContentCondition** - Match on body content
- **TopicCondition** - Match on topic patterns with `*`/`**` wildcards
- **AllCondition** / **AnyCondition** - Logical AND/OR composition
- **AlwaysCondition** - Catch-all

The **Engine** (`pkg/router/engine`) evaluates routes by priority, with optional exclusive (first-match) semantics.

The **YAML rule engine** (`pkg/router/yaml`) loads routing rules from YAML configuration files.

### Transform (`pkg/transform`)

Message transformation:
- **JSON** - Field mapping, filtering, pretty print/minify
- **XML** - XML↔JSON bidirectional conversion
- **Template** - Go `text/template` based transformation with helper functions

### Middleware (`pkg/middleware`)

Handler wrapping pattern: `func(Handler) Handler`

Available middleware:
- **Logger** - Structured logging via slog
- **Metrics** - Prometheus counters and histograms
- **Rate Limit** - Token bucket per-topic rate limiting
- **Circuit Breaker** - Fail-fast with open/half-open/closed states
- **Retry** - Exponential backoff with configurable max retries
- **Auth** - JWT, API key, and Basic authentication
- **DLQ** - Dead letter queue for failed messages
- **Tracing** - Distributed tracing with span propagation
- **Validator** - JSON Schema validation

### Store (`pkg/store`)

Key-value storage with TTL and watch support:
- **Memory** - In-process map-based store
- **BoltDB** - Persistent storage via bbolt

### Discovery (`pkg/discovery`)

Service registry and discovery:
- **Static** - Configuration-based registry
- **mDNS** - Multicast DNS discovery with TTL

### Pipeline (`pkg/pipeline`)

Composable message processing:
- **Pipeline** - Sequential stage execution
- **FanOut** - Parallel processing with result merging
- **Filter** - Predicate-based message filtering
- **Conditional** - Branch based on message content

### Saga (`pkg/saga`)

Distributed transaction orchestration:
- **Step** - Execute + Compensate function pair
- **Saga** - Ordered step execution with automatic rollback on failure
- **Orchestrator** - Named saga management

### Transport (`pkg/transport`)

Protocol adapters for receiving and sending messages:
- HTTP, gRPC, GraphQL, WebSocket, AMQP, MQTT, Kafka

## Data Flow

### Message Routing Flow

```mermaid
sequenceDiagram
    participant P as Producer
    participant T as Transport
    participant TF as Transformer
    participant R as Router Engine
    participant B as Broker
    participant C as Consumer

    P->>+T: Incoming message (HTTP/gRPC/MQTT/...)
    T->>+T: handleIncomingMessage()
    T->>TF: Check SupportsContentType()
    alt Content type supported
        TF->>TF: Transform(ctx, msg)
        TF-->>T: Transformed message
    end
    T->>+R: Route(ctx, envelope)
    R->>R: Evaluate routes by priority
    R->>R: HeaderCondition / ContentCondition / TopicCondition
    R-->>-T: []RoutingResult{Route, Destinations}
    loop Each matched destination
        T->>+B: Publish(ctx, destinationTopic, msg)
        B-->>-T: Ack
    end
    T-->>-P: Response message
    B-)C: Deliver to subscriber (async)
```

### Publish Path (with Middleware)

```mermaid
sequenceDiagram
    participant App as Application
    participant Bus as Bus.Publish()
    participant MW as Middleware Chain
    participant B as Broker

    App->>+Bus: Publish(ctx, topic, msg)
    Bus->>Bus: Build handler chain (innermost = broker.Publish)
    Bus->>+MW: Execute chain
    Note right of MW: middleware[n-1] wraps ... wraps middleware[0]
    MW->>MW: Auth → validate credentials
    MW->>MW: RateLimit → check token bucket
    MW->>MW: Logger → log request
    MW->>MW: Metrics → start timer
    MW->>MW: Retry → wrap with backoff
    MW->>+B: broker.Publish(ctx, topic, msg)
    B->>B: Deliver to topic subscribers
    B-->>-MW: nil (success)
    MW->>MW: Metrics → record latency
    MW->>MW: Logger → log completion
    MW-->>-Bus: nil
    Bus-->>-App: nil (published)
```

### Subscribe Path

```mermaid
sequenceDiagram
    participant App as Application
    participant Bus as Bus Engine
    participant B as Broker
    participant H as Message Handler

    App->>+Bus: Subscribe(ctx, "orders.new", handler)
    Bus->>Bus: Create cancellable context
    Bus->>+B: broker.Subscribe(ctx, topic, handler)
    B->>B: Register subscription
    B-->>-Bus: subscriptionID
    Bus-->>-App: nil (subscribed)

    Note over B,H: Later, when a message arrives...

    B->>+H: handler(ctx, msg)
    H->>H: Process message
    H-->>-B: nil (success) or error

    alt Handler returns error
        B->>B: DLQ middleware catches failure
        B->>B: Retry with exponential backoff
        alt Max retries exceeded
            B->>B: Send to dead letter queue
        end
    end
```

### Pipeline Composition

```mermaid
sequenceDiagram
    participant In as Input Message
    participant P as Pipeline
    participant S1 as Stage 1<br/>(Validate)
    participant S2 as Stage 2<br/>(Transform)
    participant S3 as Stage 3<br/>(Enrich)
    participant FO as Fan-Out
    participant D1 as Dest A
    participant D2 as Dest B

    In->>+P: Process(ctx, msg)
    P->>+S1: Execute validation
    S1->>S1: JSON Schema check
    S1-->>-P: Validated message
    P->>+S2: Execute transformation
    S2->>S2: JSON field mapping
    S2-->>-P: Transformed message
    P->>+S3: Execute enrichment
    S3->>S3: Add metadata headers
    S3-->>-P: Enriched message
    P->>+FO: Fan-Out (parallel)
    par Send to Dest A
        FO->>D1: Deliver
        D1-->>FO: Ack
    and Send to Dest B
        FO->>D2: Deliver
        D2-->>FO: Ack
    end
    FO-->>-P: All destinations delivered
    P-->>-In: Complete
```

### Saga Orchestration

```mermaid
sequenceDiagram
    participant C as Caller
    participant O as Saga Orchestrator
    participant S1 as Step 1 (Execute)
    participant S2 as Step 2 (Execute)
    participant S3 as Step 3 (Execute)
    participant S1C as Step 1 (Compensate)
    participant S2C as Step 2 (Compensate)

    C->>+O: Execute saga
    O->>+S1: step1.Execute(ctx)
    S1-->>-O: Success
    O->>+S2: step2.Execute(ctx)
    S2-->>-O: Success
    O->>+S3: step3.Execute(ctx)
    S3-->>O: ❌ Error!
    deactivate S3

    Note over O: Failure at step 3 — compensate in reverse

    O->>+S2C: step2.Compensate(ctx)
    S2C-->>-O: Compensated
    O->>+S1C: step1.Compensate(ctx)
    S1C-->>-O: Compensated
    O-->>-C: Error (saga rolled back)
```

### Service Discovery

```mermaid
sequenceDiagram
    participant S as New Service
    participant D as Discovery Registry<br/>(Static/mDNS)
    participant Bus as Service Bus
    participant C as Consumer

    S->>+D: Register(name, address, port)
    D->>D: Store instance
    D-->>-S: Registered

    C->>+Bus: Publish to "orders" topic
    Bus->>+D: Discover("order-service")
    D->>D: Look up instances
    D-->>-Bus: []Instance{addr, port, healthy}
    Bus->>Bus: Select instance (health-filtered)
    Bus->>S: Deliver message
    Bus-->>-C: Published
```

1. A message arrives via a **Transport** (HTTP POST, gRPC call, etc.)
2. The **Middleware Chain** processes it (auth, logging, validation, etc.)
3. The **Router** evaluates conditions and selects destination(s)
4. Optional **Transform** modifies the message body/headers
5. The **Broker** publishes the message to the destination topic(s)
6. Subscribers receive the message via their transport binding
