.PHONY: help build run dev test clean \
        migrate-up migrate-down migrate-create migrate-version migrate-force \
        docker-up docker-down docker-logs docker-build \
        deps lint

# Load .env file if it exists
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Default target
help:
	@echo "Hareta Backend - Available Commands"
	@echo ""
	@echo "Development:"
	@echo "  make dev              - Run server with hot reload (requires air)"
	@echo "  make run              - Run the server"
	@echo "  make build            - Build the binary"
	@echo "  make test             - Run tests"
	@echo "  make lint             - Run linter (requires golangci-lint)"
	@echo "  make deps             - Download dependencies"
	@echo "  make clean            - Remove build artifacts"
	@echo ""
	@echo "Database Migrations:"
	@echo "  make migrate-up       - Apply all pending migrations"
	@echo "  make migrate-down     - Rollback all migrations"
	@echo "  make migrate-up-one   - Apply one migration"
	@echo "  make migrate-down-one - Rollback one migration"
	@echo "  make migrate-version  - Show current migration version"
	@echo "  make migrate-force version=N - Force migration to version N"
	@echo "  make migrate-create name=xxx - Create new migration files"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-up        - Start all services (PostgreSQL, Redis)"
	@echo "  make docker-down      - Stop all services"
	@echo "  make docker-logs      - View service logs"
	@echo "  make docker-build     - Build Docker image"
	@echo ""
	@echo "Setup:"
	@echo "  make setup            - Full setup (deps + docker-up + migrate-up)"
	@echo ""

# ============================================================================
# Development
# ============================================================================

build:
	@echo "Building binary..."
	@go build -o hareta .

run:
	@go run .

dev:
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "air not installed. Install with: go install github.com/air-verse/air@latest"; \
		echo "Falling back to go run..."; \
		go run .; \
	fi

test:
	@go test -v ./...

lint:
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install from: https://golangci-lint.run/usage/install/"; \
	fi

deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

clean:
	@echo "Cleaning build artifacts..."
	@rm -f hareta
	@go clean

# ============================================================================
# Database Migrations
# ============================================================================

migrate-up:
	@go run ./cmd/migrations -cmd=up

migrate-down:
	@go run ./cmd/migrations -cmd=down

migrate-down-one:
	@go run ./cmd/migrations -cmd=down -steps=1

migrate-up-one:
	@go run ./cmd/migrations -cmd=up -steps=1

migrate-version:
	@go run ./cmd/migrations -cmd=version

migrate-force:
	@go run ./cmd/migrations -cmd=force -steps=$(version)

migrate-create:
	@go run ./cmd/migrations -cmd=create -name=$(name)

# ============================================================================
# Docker
# ============================================================================

docker-up:
	@docker compose -f docker-compose.dev.yaml up -d

docker-down:
	@docker compose -f docker-compose.dev.yaml down

docker-logs:
	@docker compose -f docker-compose.dev.yaml logs -f

docker-build:
	@docker build -t hareta-backend .

# ============================================================================
# Setup
# ============================================================================

setup: deps docker-up
	@echo "Waiting for PostgreSQL to be ready..."
	@sleep 5
	@$(MAKE) migrate-up
	@echo ""
	@echo "Setup complete! Run 'make run' to start the server."
