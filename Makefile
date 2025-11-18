# GoMac - Mac M2 Silicon Optimized Productivity Tool
# Build for Apple Silicon (arm64)

BINARY_NAME=gomac
MAIN_PATH=cmd/gomac/main.go
BUILD_DIR=build
INSTALL_PATH=/usr/local/bin

# Mac M2 Silicon specific flags
GOARCH=arm64
GOOS=darwin
CGO_ENABLED=1

# Optimization flags for M2
LDFLAGS=-ldflags "-s -w"

.PHONY: all build clean install test run help

all: clean build

## build: Build the application for Mac M2 Silicon
build:
	@echo "Building for Mac M2 Silicon (arm64)..."
	@mkdir -p $(BUILD_DIR)
	GOARCH=$(GOARCH) GOOS=$(GOOS) CGO_ENABLED=$(CGO_ENABLED) go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean
	@echo "Clean complete"

## install: Install the binary to system path
install: build
	@echo "Installing to $(INSTALL_PATH)..."
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_PATH)/
	@echo "Installation complete"

## test: Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

## run: Run the application
run:
	@go run $(MAIN_PATH)

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated"

## help: Show this help message
help:
	@echo "GoMac - Mac M2 Silicon Productivity Tool"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'
