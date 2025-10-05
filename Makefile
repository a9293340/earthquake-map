# Makefile for earthquake visualization project

.PHONY: help dev build test clean docker-up docker-down deps

# Default target
help:
	@echo "Available commands:"
	@echo "  dev         - Run development server with hot reload"
	@echo "  build       - Build the application"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker-up   - Start Docker services"
	@echo "  docker-down - Stop Docker services"
	@echo "  deps        - Download dependencies"

# Install dependencies
deps:
	go mod download
	go mod tidy

# Run development server
dev:
	go run cmd/api/main.go

# Build the application
build:
	go build -o bin/api cmd/api/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf tmp/

# Start Docker services
docker-up:
	docker-compose up -d

# Stop Docker services
docker-down:
	docker-compose down

# Start Docker services with logs
docker-logs:
	docker-compose up

# Restart Docker services
docker-restart:
	docker-compose restart

# Complete setup (一鍵設定開發環境)
setup: docker-up deps
	@echo "🎉 Development environment is ready!"
	@echo "Run 'make dev' to start the server"

# Complete development workflow
dev-full: setup dev

# Install Go development tools
install-tools:
	@echo "🚀 Installing Go development tools..."
	@./scripts/install-go-tools.sh

# Format Go code
fmt:
	go fmt ./...
	goimports -w .

# Lint Go code
lint:
	golangci-lint run