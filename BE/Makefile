.PHONY: help build run test clean docker-up docker-down

# Default target
help:
	@echo "Available commands:"
	@echo "  build      - Build the application"
	@echo "  run        - Run the application"
	@echo "  test       - Run tests"
	@echo "  test-race  - Run tests with race detection"
	@echo "  clean      - Clean build artifacts"
	@echo "  docker-up  - Start PostgreSQL database"
	@echo "  docker-down- Stop PostgreSQL database"
	@echo "  deps       - Install dependencies"

# Build the application
build:
	go build -o bin/indico-test main.go

# Run the application
run:
	go run main.go

# Run tests
test:
	go test -v ./...

# Run tests with race detection
test-race:
	go test -race -v ./...

# Run specific test
test-concurrent:
	go test -v -run TestConcurrentOrdering

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Start PostgreSQL database
docker-up:
	docker-compose up -d

# Stop PostgreSQL database
docker-down:
	docker-compose down

# Install dependencies
deps:
	go mod tidy
	go mod download

# Run with specific worker count
run-workers:
	WORKERS=8 go run main.go

# Database migrations (auto-migrate)
migrate:
	go run main.go --migrate-only

# Performance test
perf-test:
	go test -v -run TestConcurrentOrdering -count=1
