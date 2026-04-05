.PHONY: help build test test-integration test-coverage lint fmt vet clean docker-build docker-push proto run install web-build web-embed

# Variables
BINARY_NAME=ssb
CLI_BINARY_NAME=ssbctl
VERSION?=$(shell git describe --tags --always --dirty)
COMMIT=$(shell git rev-parse --short HEAD)
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildTime=${BUILD_TIME}"

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet
GOINSTALL=$(GOCMD) install

# Docker parameters
DOCKER_IMAGE=simple-service-bus/ssb
DOCKER_TAG=$(VERSION)

# Directories
BIN_DIR=bin
PKG_DIR=pkg
CMD_DIR=cmd

help: ## Display this help message
	@echo "Simple Service Bus - Makefile commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: web-embed ## Build the binaries
	@echo "Building $(BINARY_NAME) and $(CLI_BINARY_NAME)..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME) $(CMD_DIR)/ssb/main.go
	$(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(CLI_BINARY_NAME) $(CMD_DIR)/ssbctl/main.go
	@echo "Build complete: $(BIN_DIR)/$(BINARY_NAME), $(BIN_DIR)/$(CLI_BINARY_NAME)"

build-all: ## Build binaries for all platforms
	@echo "Building for multiple platforms..."
	@mkdir -p $(BIN_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME)-linux-amd64 $(CMD_DIR)/ssb/main.go
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME)-linux-arm64 $(CMD_DIR)/ssb/main.go
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME)-darwin-amd64 $(CMD_DIR)/ssb/main.go
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME)-darwin-arm64 $(CMD_DIR)/ssb/main.go
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME)-windows-amd64.exe $(CMD_DIR)/ssb/main.go
	@echo "Multi-platform build complete"

install: ## Install binaries to $GOPATH/bin
	@echo "Installing $(BINARY_NAME) and $(CLI_BINARY_NAME)..."
	$(GOINSTALL) $(LDFLAGS) $(CMD_DIR)/ssb
	$(GOINSTALL) $(LDFLAGS) $(CMD_DIR)/ssbctl
	@echo "Installation complete"

test: ## Run unit tests
	@echo "Running unit tests..."
	$(GOTEST) -v -race -timeout 30s ./...

test-integration: ## Run integration tests (requires Docker)
	@echo "Running integration tests..."
	@docker-compose -f deploy/docker/docker-compose.yml up -d
	@sleep 5
	$(GOTEST) -v -race -timeout 2m -tags=integration ./...
	@docker-compose -f deploy/docker/docker-compose.yml down

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@mkdir -p coverage
	$(GOTEST) -v -race -coverprofile=coverage/coverage.out -covermode=atomic ./...
	$(GOCMD) tool cover -html=coverage/coverage.out -o coverage/coverage.html
	@echo "Coverage report: coverage/coverage.html"

bench: ## Run benchmarks
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

lint: ## Run linter
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not found, installing..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run --timeout 5m ./...

fmt: ## Format code
	@echo "Formatting code..."
	$(GOFMT) ./...
	@which goimports > /dev/null && goimports -w . || echo "goimports not found, skipping..."

vet: ## Run go vet
	@echo "Running go vet..."
	$(GOVET) ./...

security: ## Run security checks
	@echo "Running security checks..."
	@which gosec > /dev/null || (echo "gosec not found, installing..." && go install github.com/securego/gosec/v2/cmd/gosec@latest)
	gosec -fmt=json -out=security-report.json ./...
	@echo "Security report: security-report.json"

tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	$(GOMOD) tidy

download: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download

verify: ## Verify dependencies
	@echo "Verifying dependencies..."
	$(GOMOD) verify

proto: ## Generate protobuf code
	@echo "Generating protobuf code..."
	@which protoc > /dev/null || (echo "protoc not found, please install Protocol Buffers compiler" && exit 1)
	@which protoc-gen-go > /dev/null || go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@which protoc-gen-go-grpc > /dev/null || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       pkg/transport/grpc/proto/*.proto

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -rf coverage
	@rm -rf pkg/admin/dist
	@rm -f security-report.json
	@echo "Clean complete"

web-build: ## Build the admin web UI
	@echo "Building admin web UI..."
	cd web && npm install && npm run build
	@echo "Web UI built: web/dist"

web-embed: web-build ## Copy built web UI into pkg/admin for go:embed
	@echo "Embedding web UI into Go binary..."
	@rm -rf pkg/admin/dist
	@cp -r web/dist pkg/admin/dist
	@echo "Web UI embedded"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) -f deploy/docker/Dockerfile .
	docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(DOCKER_IMAGE):latest
	@echo "Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

docker-push: ## Push Docker image
	@echo "Pushing Docker image..."
	docker push $(DOCKER_IMAGE):$(DOCKER_TAG)
	docker push $(DOCKER_IMAGE):latest
	@echo "Docker image pushed"

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	docker run -p 8080:8080 -p 9090:9090 $(DOCKER_IMAGE):latest

docker-compose-up: ## Start docker-compose stack
	@echo "Starting docker-compose stack..."
	docker-compose -f deploy/docker/docker-compose.yml up -d
	@echo "Stack started. Access UI at http://localhost:8080"

docker-compose-down: ## Stop docker-compose stack
	@echo "Stopping docker-compose stack..."
	docker-compose -f deploy/docker/docker-compose.yml down

helm-lint: ## Lint Helm chart
	@echo "Linting Helm chart..."
	helm lint deploy/kubernetes/helm/simple-service-bus

helm-template: ## Generate Kubernetes manifests from Helm chart
	@echo "Generating manifests from Helm chart..."
	helm template ssb deploy/kubernetes/helm/simple-service-bus > deploy/kubernetes/manifests/generated.yaml
	@echo "Manifests generated: deploy/kubernetes/manifests/generated.yaml"

helm-install: ## Install Helm chart
	@echo "Installing Helm chart..."
	helm install ssb deploy/kubernetes/helm/simple-service-bus

helm-uninstall: ## Uninstall Helm chart
	@echo "Uninstalling Helm chart..."
	helm uninstall ssb

run: build ## Build and run the server
	@echo "Running $(BINARY_NAME)..."
	$(BIN_DIR)/$(BINARY_NAME) --config config.yaml

run-dev: ## Run in development mode with hot reload
	@echo "Running in development mode..."
	@which air > /dev/null || (echo "air not found, installing..." && go install github.com/cosmtrek/air@latest)
	air

deps-update: ## Update dependencies
	@echo "Updating dependencies..."
	$(GOGET) -u ./...
	$(GOMOD) tidy

deps-graph: ## Show dependency graph
	@echo "Generating dependency graph..."
	@which godepgraph > /dev/null || go install github.com/kisielk/godepgraph@latest
	godepgraph -s -o github.com/htunn/simple-service-bus ./... | dot -Tpng -o deps.png
	@echo "Dependency graph: deps.png"

check: fmt vet lint test ## Run all checks (fmt, vet, lint, test)
	@echo "All checks passed!"

ci: check test-coverage security ## Run CI pipeline
	@echo "CI pipeline complete!"

release: ## Create a new release (requires goreleaser)
	@echo "Creating release..."
	@which goreleaser > /dev/null || (echo "goreleaser not found, please install it" && exit 1)
	goreleaser release --clean

release-snapshot: ## Create a snapshot release
	@echo "Creating snapshot release..."
	@which goreleaser > /dev/null || (echo "goreleaser not found, please install it" && exit 1)
	goreleaser release --snapshot --clean

dev-setup: ## Set up development environment
	@echo "Setting up development environment..."
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@which gosec > /dev/null || go install github.com/securego/gosec/v2/cmd/gosec@latest
	@which air > /dev/null || go install github.com/cosmtrek/air@latest
	@which protoc-gen-go > /dev/null || go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@which protoc-gen-go-grpc > /dev/null || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	$(GOMOD) download
	@echo "Development environment ready!"

.DEFAULT_GOAL := help
