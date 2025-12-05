# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=go-boilerplate
BINARY_UNIX=$(BINARY_NAME)_unix

# Build
all: clean test build

build: 
	$(GOBUILD) -o bin/$(BINARY_NAME) -v cmd/server/main.go

test:
	$(GOTEST) -v ./test/unit/...

test-integration:
	$(GOTEST) -v ./test/integration/...

test-all: test test-integration

coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./test/unit/...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

clean: 
	$(GOCLEAN)
	rm -f bin/$(BINARY_NAME)
	rm -f bin/$(BINARY_UNIX)
	rm -f coverage.out coverage.html

deps:
	$(GOMOD) download
	$(GOMOD) tidy

run:
	$(GOBUILD) -o bin/$(BINARY_NAME) -v cmd/server/main.go
	./bin/$(BINARY_NAME)

# Cross compilation
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o bin/$(BINARY_UNIX) -v cmd/server/main.go

# Docker
docker-build:
	docker build -t $(BINARY_NAME):latest .

docker-run:
	docker run -p 8080:8080 $(BINARY_NAME):latest

docker-stop:
	docker stop $$(docker ps -q --filter ancestor=$(BINARY_NAME):latest) || true

docker-rm:
	docker rm $$(docker ps -aq --filter ancestor=$(BINARY_NAME):latest) || true

# Development
dev:
	$(GOCMD) run cmd/server/main.go

# Linting and formatting
fmt:
	$(GOCMD) fmt ./...

lint:
	golangci-lint run

vet:
	$(GOCMD) vet ./...

# Database
db-migrate:
	$(GOCMD) run scripts/migrate/main.go up

db-rollback:
	$(GOCMD) run scripts/migrate/main.go down

db-reset:
	$(GOCMD) run scripts/migrate/main.go drop
	$(GOCMD) run scripts/migrate/main.go up

# Install tools
install-tools:
	$(GOGET) -u github.com/golangci/golangci-lint/cmd/golangci-lint

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the binary"
	@echo "  test           - Run unit tests"
	@echo "  test-integration - Run integration tests"
	@echo "  test-all       - Run all tests"
	@echo "  coverage       - Generate test coverage report"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download dependencies"
	@echo "  run            - Build and run the application"
	@echo "  build-linux    - Cross compile for Linux"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  docker-stop    - Stop Docker containers"
	@echo "  docker-rm      - Remove Docker containers"
	@echo "  dev            - Run in development mode"
	@echo "  fmt            - Format code"
	@echo "  lint           - Run linter"
	@echo "  vet            - Run go vet"
	@echo "  db-migrate     - Run database migrations"
	@echo "  db-rollback    - Rollback database migrations"
	@echo "  db-reset       - Reset database"
	@echo "  install-tools  - Install development tools"
	@echo "  help           - Show this help message"

.PHONY: all build test test-integration test-all coverage clean deps run build-linux docker-build docker-run docker-stop docker-rm dev fmt lint vet db-migrate db-rollback db-reset install-tools help