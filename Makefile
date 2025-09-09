.PHONY: help build run test clean docker-build docker-up docker-down migrate-up migrate-down

# Default target
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  run            - Run the application locally"
	@echo "  test           - Run tests"
	@echo "  clean          - Clean build artifacts"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-up      - Start services with Docker Compose"
	@echo "  docker-down    - Stop services with Docker Compose"
	@echo "  migrate-up     - Run database migrations up"
	@echo "  migrate-down   - Run database migrations down"
	@echo "  dev-setup      - Setup development environment"

# Build the application
build:
	@echo "Building application..."
	go build -o trades-service ./cmd/server

# Run the application locally
run:
	@echo "Running application..."
	go run ./cmd/server

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f trades-service
	go clean

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t trades-service .

# Start services with Docker Compose
docker-up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# Stop services with Docker Compose
docker-down:
	@echo "Stopping services with Docker Compose..."
	docker-compose down

# Run database migrations up
migrate-up:
	@echo "Running database migrations up..."
	migrate -path ./migrations -database "postgres://trades_user:trades_password@localhost:5432/trades_db?sslmode=disable" up

# Run database migrations down
migrate-down:
	@echo "Running database migrations down..."
	migrate -path ./migrations -database "postgres://trades_user:trades_password@localhost:5432/trades_db?sslmode=disable" down


# Setup development environment
dev-setup:
	@echo "Setting up development environment..."
	@echo "Installing dependencies..."
	go mod download
	@echo "Installing migrate tool..."
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "Development environment setup complete!"

# Run with hot reload (requires air)
dev:
	@echo "Running with hot reload..."
	air

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run


# Full development setup
setup: dev-setup
	@echo "Full development setup complete!"
	@echo "Run 'make docker-up' to start the services"
	@echo "Run 'make run' to start the application"
