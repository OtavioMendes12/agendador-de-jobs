.PHONY: build run test lint migrate-up migrate-down clean docker-build docker-up docker-down

# Variáveis
BINARY_NAME=cron-service
MIGRATIONS_DIR=migrations
DB_PATH=./data/cron-service.db

# Build
build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o bin/$(BINARY_NAME) ./cmd/cron-service

# Run
run:
	@echo "Running $(BINARY_NAME)..."
	@go run ./cmd/cron-service

# Test
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...

# Test coverage
test-coverage: test
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Lint
lint:
	@echo "Running linter..."
	@golangci-lint run

# Migrations
migrate-up:
	@echo "Running migrations..."
	@go run ./cmd/migrate up

migrate-down:
	@echo "Rolling back migrations..."
	@go run ./cmd/migrate down

# Clean
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf coverage.out coverage.html
	@rm -rf data/

# Docker
docker-build:
	@echo "Building Docker image..."
	@docker-compose build

docker-up:
	@echo "Starting Docker containers..."
	@docker-compose up -d

docker-down:
	@echo "Stopping Docker containers..."
	@docker-compose down

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the binary"
	@echo "  run            - Run the application"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  lint           - Run linter"
	@echo "  migrate-up     - Run database migrations"
	@echo "  migrate-down   - Rollback database migrations"
	@echo "  clean          - Clean build artifacts"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-up      - Start Docker containers"
	@echo "  docker-down    - Stop Docker containers"
