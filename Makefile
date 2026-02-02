.PHONY: build run clean install test help

# Binary name
BINARY_NAME=allowance-checker

# Build variables
BUILD_DIR=./build
GO_FILES=$(shell find . -name '*.go' -not -path "./vendor/*")

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

install: ## Download dependencies
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "Binary built: $(BUILD_DIR)/$(BINARY_NAME)"

run: ## Run the application
	@echo "Running application..."
	go run main.go

run-custom: ## Run with custom config and addresses files
	@echo "Running with custom files..."
	go run main.go -config $(CONFIG) -addresses $(ADDRESSES)

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f addresses_with_allowance.txt
	@echo "Clean complete"

test: ## Run tests (placeholder for future tests)
	@echo "Running tests..."
	go test -v ./...

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

lint: fmt vet ## Run all linting tools

# Example targets
example-mainnet: build ## Run example for Ethereum mainnet
	@echo "Running Ethereum mainnet example..."
	$(BUILD_DIR)/$(BINARY_NAME) -config config.yaml -addresses addresses.txt

example-polygon: build ## Run example for Polygon (requires polygon-config.yaml)
	@echo "Running Polygon example..."
	$(BUILD_DIR)/$(BINARY_NAME) -config polygon-config.yaml -addresses addresses.txt
