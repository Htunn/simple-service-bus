# Build stage
FROM golang:1.22-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make ca-certificates tzdata

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -ldflags='-w -s -extldflags "-static"' \
  -a -installsuffix cgo \
  -o ssb \
  ./cmd/ssb

# Final stage
FROM scratch

# Copy CA certificates for HTTPS
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy timezone data
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy binary
COPY --from=builder /build/ssb /usr/local/bin/ssb

# Expose ports
# 8080: HTTP API
# 8081: gRPC
# 8082: WebSocket
# 8083: GraphQL
# 1883: MQTT
# 5672: AMQP
# 9092: Kafka
# 9090: Metrics (Prometheus)
# 8088: Health check
EXPOSE 8080 8081 8082 8083 1883 5672 9092 9090 8088

# Run as non-root user
USER 65534:65534

# Set working directory
WORKDIR /app

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/usr/local/bin/ssb", "health"]

# Run the binary
ENTRYPOINT ["/usr/local/bin/ssb"]
CMD ["server", "start"]
