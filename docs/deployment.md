# Deployment Guide

## Deployment Overview

```mermaid
sequenceDiagram
    participant Dev as Developer
    participant CI as CI/CD Pipeline
    participant Reg as Container Registry
    participant K8s as Kubernetes Cluster
    participant SSB as SSB Pods

    Dev->>+CI: git push (main branch)
    CI->>CI: make test (run all tests)
    CI->>CI: make web-embed (build UI + embed)
    CI->>CI: make build (compile Go binaries)
    CI->>CI: docker build
    CI->>+Reg: docker push ssb:v1.0.0
    Reg-->>-CI: Image pushed
    CI->>+K8s: helm upgrade ssb --set image.tag=v1.0.0
    K8s->>K8s: Rolling update deployment
    K8s->>+SSB: Start new pods
    SSB->>SSB: Health check: GET /api/v1/health
    SSB-->>-K8s: Healthy
    K8s->>K8s: Terminate old pods
    K8s-->>-CI: Rollout complete
    CI-->>-Dev: Deployment successful
```

## Docker

### Build the image

```bash
docker build -t simple-service-bus .
```

### Run standalone

```bash
docker run -d \
  --name ssb \
  -p 8080:8080 \
  -p 9090:9090 \
  -p 8088:8088 \
  -e SSB_LOG_LEVEL=info \
  -e SSB_BROKER_TYPE=memory \
  simple-service-bus
```

### Run with docker-compose

The included `docker-compose.yml` starts SSB with all external broker dependencies:

```bash
docker-compose up -d
```

This brings up:
- SSB server (ports 8080-8088, 9090)
- Kafka + Zookeeper
- NATS
- RabbitMQ
- Redis
- Mosquitto (MQTT)
- Prometheus

### Docker Compose Startup Sequence

```mermaid
sequenceDiagram
    participant U as User
    participant DC as docker-compose
    participant ZK as Zookeeper
    participant K as Kafka
    participant N as NATS
    participant RMQ as RabbitMQ
    participant R as Redis
    participant MQ as Mosquitto
    participant SSB as SSB Server
    participant P as Prometheus

    U->>DC: docker-compose up -d
    DC->>ZK: Start Zookeeper
    DC->>N: Start NATS
    DC->>RMQ: Start RabbitMQ
    DC->>R: Start Redis
    DC->>MQ: Start Mosquitto
    ZK-->>DC: Ready
    DC->>K: Start Kafka (depends_on: zookeeper)
    K-->>DC: Ready
    DC->>SSB: Start SSB (depends_on: brokers)
    SSB->>SSB: Connect to configured broker
    SSB->>SSB: Start HTTP :8080
    SSB->>SSB: Start Admin API :8081
    SSB->>SSB: Start Metrics :9090
    SSB-->>DC: Ready
    DC->>P: Start Prometheus
    P->>SSB: Scrape /metrics
    DC-->>U: All services running
```

## Kubernetes

### Using Helm

```bash
cd deploy/kubernetes/helm

# Install with defaults
helm install ssb .

# Install with custom values
helm install ssb . \
  --set image.repository=myregistry/simple-service-bus \
  --set image.tag=v1.0.0 \
  --set replicaCount=3 \
  --set env.SSB_BROKER_TYPE=nats

# Upgrade
helm upgrade ssb .
```

Key values to configure:
- `replicaCount` - Number of replicas
- `image.repository` / `image.tag` - Container image
- `env.*` - Environment variables passed to the container
- `resources.limits` / `resources.requests` - CPU/memory
- `autoscaling.enabled` - Enable HPA

### Kubernetes Scaling with HPA

```mermaid
sequenceDiagram
    participant HPA as Horizontal Pod Autoscaler
    participant Met as Metrics Server
    participant D as Deployment
    participant P1 as Pod 1
    participant P2 as Pod 2
    participant P3 as Pod 3 (new)

    Note over P1,P2: Current: 2 replicas, CPU 80%
    HPA->>+Met: Query CPU metrics
    Met-->>-HPA: avg CPU = 80% (target: 70%)
    HPA->>+D: Scale replicas: 2 → 3
    D->>+P3: Create new pod
    P3->>P3: Pull image
    P3->>P3: Start SSB server
    P3->>P3: readinessProbe: GET /api/v1/health
    P3-->>-D: Ready
    D-->>-HPA: Scaled to 3 replicas
    Note over P1,P3: Load distributed across 3 pods
```

### Using raw manifests

```bash
kubectl apply -f deploy/kubernetes/manifests/
```

This creates a Deployment, Service, and ConfigMap in the current namespace.

### Exposing the service

For external access, change the Service type or add an Ingress:

```yaml
# values.yaml override
service:
  type: LoadBalancer
```

Or create an Ingress resource:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: ssb
spec:
  rules:
    - host: ssb.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: ssb
                port:
                  name: http
```

## systemd

### Install

```bash
# Copy binary
sudo cp bin/ssb /usr/local/bin/ssb

# Create system user
sudo useradd --system --no-create-home --shell /usr/sbin/nologin ssb

# Create data directory
sudo mkdir -p /var/lib/ssb
sudo chown ssb:ssb /var/lib/ssb

# Install unit file
sudo cp deploy/systemd/ssb.service /etc/systemd/system/

# Optional: create environment file
sudo tee /etc/ssb/environment <<EOF
SSB_LOG_LEVEL=info
SSB_BROKER_TYPE=memory
EOF

# Enable and start
sudo systemctl daemon-reload
sudo systemctl enable ssb
sudo systemctl start ssb
```

### Management

```bash
sudo systemctl status ssb
sudo systemctl restart ssb
sudo journalctl -u ssb -f
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| SSB_LOG_LEVEL | info | Log level (debug, info, warn, error) |
| SSB_SERVER_ADDRESS | 0.0.0.0 | Bind address |
| SSB_BROKER_TYPE | memory | Broker backend (memory, kafka, nats, rabbitmq, redis) |
| SSB_STORE_TYPE | memory | Store backend (memory, bolt) |
| SSB_DISCOVERY_ENABLED | true | Enable service discovery |
| SSB_METRICS_ENABLED | true | Enable Prometheus metrics |
| SSB_TRACING_ENABLED | false | Enable distributed tracing |

## Health Checks

The health endpoint is available at:
- `GET http://localhost:8088/health` (main server)
- `GET http://localhost:8081/api/v1/health` (management API)

Use this for Kubernetes liveness/readiness probes, load balancer checks, and monitoring.
