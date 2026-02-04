.PHONY: help install-tools generate test test-coverage lint clean build-examples

help: ## Display this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

install-tools: ## Install required tools for development
	@echo "Installing protoc-gen-go and protoc-gen-go-grpc..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Installing golangci-lint..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Tools installed successfully!"

generate: ## Generate Go code from proto files
	@echo "Generating Go code from proto files..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/user/v1/*.proto
	@echo "Code generation complete!"

test: ## Run all tests
	@echo "Running tests..."
	go test -v -race ./...

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linter
	@echo "Running linter..."
	golangci-lint run ./...

clean: ## Clean generated files and build artifacts
	@echo "Cleaning generated files..."
	find . -name "*.pb.go" -type f -delete
	rm -f coverage.out coverage.html
	@echo "Clean complete!"

build-examples: ## Build all examples
	@echo "Building examples..."
	go build -o bin/basic ./examples/basic
	go build -o bin/advanced ./examples/advanced
	go build -o bin/with-interceptors ./examples/with-interceptors
	@echo "Examples built successfully in bin/"

tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	go mod tidy

download: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download

all: install-tools generate test lint ## Run all commands (install-tools, generate, test, lint)
