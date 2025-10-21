.PHONY: help run build test test-e2e clean deps kill-port

# Default target
help:
	@echo "Available targets:"
	@echo "  make run       - Run the application"
	@echo "  make build     - Build the application"
	@echo "  make test      - Run unit tests"
	@echo "  make test-e2e  - Run E2E integration tests"
	@echo "  make clean     - Clean build artifacts"
	@echo "  make deps      - Download dependencies"
	@echo "  make tidy      - Run go mod tidy"
	@echo "  make kill-port - Kill process using port 8080"

# Run the application
run:
	@echo "Starting Incident Commander..."
	@go run ./cmd

# Build the application
build:
	@echo "Building Incident Commander..."
	@go build -o bin/incident-commander ./cmd
	@echo "Build complete: bin/incident-commander"

# Run tests
test:
	@echo "Running unit tests..."
	@go test -v ./...

# Run E2E tests
test-e2e:
	@echo "Running E2E integration tests..."
	@./scripts/run-tests.sh

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f /tmp/incident-commander
	@echo "Clean complete"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download

# Run go mod tidy
tidy:
	@echo "Running go mod tidy..."
	@go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Vet code
vet:
	@echo "Vetting code..."
	@go vet ./...

# Lint code
lint: fmt vet
	@echo "Linting complete"

# Install development dependencies
install-dev:
	@echo "Installing development dependencies..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint:
	@echo "Running golangci-lint..."
	@golangci-lint run

# Kill process using port 8080
kill-port:
	@echo "Killing process on port 8080..."
	@lsof -ti:8080 | xargs kill -9 2>/dev/null || echo "No process found on port 8080"

