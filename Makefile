.PHONY: all build run test clean deps help

# Variables
BINARY_NAME=itinerary-api
GO=go
GOFLAGS=-v

all: deps build

# Install dependencies
deps:
	@echo "📦 Installing dependencies..."
	$(GO) mod download
	$(GO) mod tidy

# Build the application
build:
	@echo "🔨 Building application..."
	$(GO) build $(GOFLAGS) -o $(BINARY_NAME) .

# Run the application
run:
	@echo "🚀 Starting server..."
	$(GO) run main.go

# Run with custom port
run-port:
	@echo "🚀 Starting server on port $(PORT)..."
	PORT=$(PORT) $(GO) run main.go

# Run tests
test:
	@echo "🧪 Running tests..."
	$(GO) test -v ./...

# Run tests with coverage
test-coverage:
	@echo "🧪 Running tests with coverage..."
	$(GO) test -v -cover ./...
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# Create output directory
setup:
	@echo "📁 Creating directories..."
	mkdir -p output
	mkdir -p examples

# Clean build artifacts
clean:
	@echo "🧹 Cleaning up..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -rf output/*.pdf

# Format code
fmt:
	@echo "✨ Formatting code..."
	$(GO) fmt ./...

# Run linter
lint:
	@echo "🔍 Running linter..."
	golangci-lint run

# Create sample itinerary
create-sample:
	@echo "📝 Creating sample itinerary..."
	curl -X POST http://localhost:8080/api/itineraries \
		-H "Content-Type: application/json" \
		-d @examples/sample_request.json

# Get all itineraries
get-all:
	@echo "📋 Fetching all itineraries..."
	curl http://localhost:8080/api/itineraries

# Health check
health:
	@echo "💚 Checking health..."
	curl http://localhost:8080/health

# Generate PDF for itinerary
gen-pdf:
	@echo "📄 Generating PDF for itinerary $(ID)..."
	curl -X POST http://localhost:8080/api/itineraries/$(ID)/pdf

# Install air for hot reload
install-air:
	@echo "🔥 Installing air for hot reload..."
	go install github.com/cosmtrek/air@latest

# Run with hot reload
dev:
	@echo "🔥 Starting with hot reload..."
	air

# Help command
help:
	@echo "Available commands:"
	@echo "  make deps           - Install dependencies"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make run-port PORT=3000 - Run on custom port"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make setup          - Create necessary directories"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Run linter"
	@echo "  make create-sample  - Create sample itinerary"
	@echo "  make get-all        - Get all itineraries"
	@echo "  make health         - Check API health"
	@echo "  make gen-pdf ID=xxx - Generate PDF for itinerary"
	@echo "  make install-air    - Install air for hot reload"
	@echo "  make dev            - Run with hot reload"
	@echo "  make help           - Show this help message"