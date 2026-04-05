# Contributing to Simple Service Bus

Thank you for your interest in contributing to Simple Service Bus! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Coding Standards](#coding-standards)
- [Testing Guidelines](#testing-guidelines)
- [Pull Request Process](#pull-request-process)
- [Community](#community)

## Code of Conduct

### Our Pledge

We are committed to providing a welcoming and inclusive environment for all contributors. We pledge to:

- Use welcoming and inclusive language
- Be respectful of differing viewpoints and experiences
- Gracefully accept constructive criticism
- Focus on what is best for the community
- Show empathy towards other community members

### Unacceptable Behavior

- Harassment, discrimination, or offensive comments
- Trolling or insulting/derogatory remarks
- Public or private harassment
- Publishing others' private information without permission
- Other conduct that would be inappropriate in a professional setting

## Getting Started

### Prerequisites

- Go 1.22 or higher
- Docker and Docker Compose
- Make
- Git

### Setting Up Development Environment

```bash
# Fork the repository on GitHub
# Clone your fork
git clone https://github.com/YOUR_USERNAME/simple-service-bus.git
cd simple-service-bus

# Add upstream remote
git remote add upstream https://github.com/htunn/simple-service-bus.git

# Install dependencies
go mod download

# Verify setup
make build
make test
```

## Development Workflow

### 1. Create a Branch

```bash
# Sync with upstream
git fetch upstream
git checkout main
git merge upstream/main

# Create a feature branch
git checkout -b feature/your-feature-name
# Or for bug fixes
git checkout -b fix/issue-number-description
```

### 2. Make Changes

- Write clear, concise commit messages
- Keep commits focused and atomic
- Add tests for new functionality
- Update documentation as needed

### 3. Commit Guidelines

Follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

**Examples:**

```
feat(broker): add Redis Streams adapter

Implement Redis Streams broker adapter with pub/sub support.
Includes connection pooling and automatic reconnection.

Closes #123

fix(router): correct header-based routing regex matching

The regex pattern was not properly escaping special characters.

Fixes #456
```

## Coding Standards

### Go Style Guide

We follow the official [Effective Go](https://go.dev/doc/effective_go) guidelines and [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments).

### Key Principles

1. **Interfaces**: Keep interfaces small and focused
   ```go
   // Good: Single responsibility
   type Publisher interface {
       Publish(ctx context.Context, topic string, msg *Message) error
   }
   
   // Avoid: Too many responsibilities
   type Broker interface {
       Publish(...) error
       Subscribe(...) error
       Connect() error
       Disconnect() error
       GetMetrics() Metrics
       // ... many more methods
   }
   ```

2. **Error Handling**: Always check and wrap errors with context
   ```go
   if err != nil {
       return fmt.Errorf("failed to publish message to topic %s: %w", topic, err)
   }
   ```

3. **Context**: Always accept `context.Context` as first parameter
   ```go
   func (b *Broker) Publish(ctx context.Context, topic string, msg *Message) error
   ```

4. **Naming Conventions**:
   - Use camelCase for internal functions
   - Use PascalCase for exported functions
   - Avoid stuttering: `broker.New()` not `broker.NewBroker()`
   - Use descriptive names: `userID` not `uid`

5. **Package Organization**:
   - One package per directory
   - Keep package names short and descriptive
   - Avoid `utils` or `common` packages

### Code Formatting

```bash
# Format code
go fmt ./...

# Run linter
make lint

# Fix common issues
golangci-lint run --fix
```

### Documentation

- Add godoc comments for all exported functions, types, and packages
- Use examples in documentation
- Keep README.md up to date

```go
// Publisher publishes messages to topics.
//
// Example:
//
//	pub := broker.NewPublisher()
//	err := pub.Publish(ctx, "orders.new", msg)
//	if err != nil {
//	    log.Fatal(err)
//	}
type Publisher interface {
    Publish(ctx context.Context, topic string, msg *Message) error
}
```

## Testing Guidelines

### Unit Tests

- Write tests for all new code
- Aim for >80% coverage on core packages
- Use table-driven tests where appropriate

```go
func TestBroker_Publish(t *testing.T) {
    tests := []struct {
        name    string
        topic   string
        msg     *Message
        wantErr bool
    }{
        {
            name:    "valid message",
            topic:   "test.topic",
            msg:     &Message{Body: []byte("test")},
            wantErr: false,
        },
        {
            name:    "empty topic",
            topic:   "",
            msg:     &Message{Body: []byte("test")},
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            b := NewMemoryBroker()
            err := b.Publish(context.Background(), tt.topic, tt.msg)
            if (err != nil) != tt.wantErr {
                t.Errorf("Publish() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Integration Tests

- Use Docker Compose for external dependencies
- Tag integration tests: `//go:build integration`
- Run with: `make test-integration`

```go
//go:build integration

package kafka_test

func TestKafkaBroker_Integration(t *testing.T) {
    // Setup Kafka container
    // Run integration test
    // Cleanup
}
```

### Running Tests

```bash
# Unit tests
make test

# With coverage
make test-coverage

# Integration tests
make test-integration

# Specific package
go test ./pkg/broker/...

# Verbose output
go test -v ./...
```

## Pull Request Process

### Before Submitting

1. ✅ Run tests: `make test`
2. ✅ Run linter: `make lint`
3. ✅ Update documentation
4. ✅ Add/update tests
5. ✅ Rebase on latest main
6. ✅ Write clear commit messages

### PR Template

When you create a PR, fill out the template:

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
How have you tested this?

## Checklist
- [ ] Tests pass locally
- [ ] Added/updated tests
- [ ] Updated documentation
- [ ] Followed coding standards
- [ ] No new warnings from linter
```

### Review Process

1. Automated checks must pass (CI, linting, tests)
2. At least one maintainer approval required
3. All review comments must be addressed
4. No merge conflicts with main branch

### After Merge

- Your branch will be deleted automatically
- Changes will appear in the next release

## Common Tasks

### Adding a New Broker Adapter

1. Create package: `pkg/broker/yourbroker/`
2. Implement `broker.Broker` interface
3. Add tests
4. Update documentation
5. Add example in `examples/`

### Adding a New Transport

1. Create package: `pkg/transport/yourtransport/`
2. Implement `transport.Transport` interface
3. Add integration tests
4. Update configuration schema
5. Add documentation

### Adding Middleware

1. Create package: `pkg/middleware/yourmiddleware/`
2. Follow middleware pattern: `func(Handler) Handler`
3. Add unit tests
4. Update middleware documentation

## Community

### Communication Channels

- 💬 **GitHub Discussions**: For questions and discussions
- 🐛 **GitHub Issues**: For bug reports and feature requests
- 📧 **Mailing List**: dev@simple-service-bus.dev
- 💼 **Slack**: [Join our workspace](https://simple-service-bus.slack.com)

### Getting Help

- Check existing issues and discussions
- Read the documentation
- Ask in GitHub Discussions
- Join our Slack community

### Recognition

Contributors will be:
- Listed in release notes
- Added to CONTRIBUTORS.md
- Invited to contributor calls
- Given credit in blog posts

## License

By contributing to Simple Service Bus, you agree that your contributions will be licensed under the Apache License 2.0.

---

Thank you for contributing to Simple Service Bus! 🎉
