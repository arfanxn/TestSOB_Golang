.PHONY: test integration-test test-coverage clean help

# Default target
help:
	@echo "Available commands:"
	@echo "  make test              - Run all tests"
	@echo "  make integration-test  - Run integration tests with dockertest"
	@echo "  make test-coverage     - Run tests with coverage report"
	@echo "  make clean            - Clean test artifacts"
	@echo "  make run              - Run the application with docker-compose"
	@echo "  make run-build        - Build and run the application"
	@echo "  make stop             - Stop docker-compose services"

# Run all tests
test:
	go test -v ./...

# Run integration tests with dockertest
integration-test:
	@echo "🐳 Running integration tests with dockertest..."
	@echo "⚠️  Make sure Docker is running!"
	go test -v ./tests/ -timeout 10m

# Run tests with coverage
test-coverage:
	@echo "📊 Running tests with coverage..."
	go test -v ./tests/ -cover -coverprofile=coverage.out -timeout 10m
	go tool cover -html=coverage.out -o coverage.html
	@echo "📈 Coverage report generated: coverage.html"

# Clean test artifacts
clean:
	rm -f coverage.out coverage.html

# Run the application with docker-compose
run:
	docker compose up

# Build and run the application
run-build:
	docker compose up --build

# Stop docker-compose services
stop:
	docker compose down

# Stop and clean volumes
stop-clean:
	docker compose down -v

# Run specific integration test
test-tenant-lifecycle:
	go test -v ./tests/ -run TestIntegrationTenantLifecycle -timeout 10m
