.PHONY: build clean install test run help

# Binary name
BINARY_NAME=orbit

# Build flags
LDFLAGS=-ldflags "-X 'github.com/rmjx1/orbit/internal/ui.version=$(shell cat version.txt)' -X 'github.com/rmjx1/orbit/cmd.version=$(shell cat version.txt)'"

# Default target
all: build

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) .

# Build for multiple platforms
build-all: clean
	@echo "Building for multiple platforms..."
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 .
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-windows-amd64.exe .

# Install the application
install: build
	@echo "Installing $(BINARY_NAME)..."
	cp bin/$(BINARY_NAME) /usr/local/bin/

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/

# Run the application
run: build
	@echo "Running $(BINARY_NAME)..."
	./bin/$(BINARY_NAME)

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Show help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  build-all     - Build for multiple platforms"
	@echo "  install       - Install the application"
	@echo "  clean         - Clean build artifacts"
	@echo "  run           - Run the application"
	@echo "  deps          - Download dependencies"
	@echo "  help          - Show this help" 