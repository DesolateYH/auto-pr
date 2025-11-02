# Auto-PR Makefile

.PHONY: build clean install test run deps

# Variables
BINARY_NAME=auto-pr
BINARY_NAME_WIN=$(BINARY_NAME).exe
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

# Default target
all: deps build

# Install dependencies
deps:
	go mod tidy
	go mod download

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	go build $(LDFLAGS) -o $(BINARY_NAME) main.go

# Build for Windows
build-windows:
	@echo "Building $(BINARY_NAME_WIN)..."
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME_WIN) main.go

# Build for Linux
build-linux:
	@echo "Building $(BINARY_NAME) for Linux..."
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME) main.go

# Build for macOS
build-macos:
	@echo "Building $(BINARY_NAME) for macOS..."
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME) main.go

# Build all platforms
build-all: build-windows build-linux build-macos

# Install to local bin directory
install: build
	@echo "Installing $(BINARY_NAME) to ~/bin/..."
	mkdir -p ~/bin
	cp $(BINARY_NAME) ~/bin/

# Clean build artifacts
clean:
	@echo "Cleaning up..."
	rm -f $(BINARY_NAME) $(BINARY_NAME_WIN)

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Run with example repository (dry run)
run-example: build
	./$(BINARY_NAME) -repo https://github.com/octocat/Hello-World -dry-run -verbose

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run

# Create release
release: clean build-all
	@echo "Creating release..."
	mkdir -p release
	cp $(BINARY_NAME_WIN) release/
	cp $(BINARY_NAME) release/$(BINARY_NAME)-linux
	cp $(BINARY_NAME) release/$(BINARY_NAME)-macos
	tar -czf release/$(BINARY_NAME)-$(VERSION)-windows.tar.gz $(BINARY_NAME_WIN)
	tar -czf release/$(BINARY_NAME)-$(VERSION)-linux.tar.gz $(BINARY_NAME)-linux
	tar -czf release/$(BINARY_NAME)-$(VERSION)-macos.tar.gz $(BINARY_NAME)-macos

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the binary for current platform"
	@echo "  build-windows - Build for Windows"
	@echo "  build-linux   - Build for Linux"
	@echo "  build-macos   - Build for macOS"
	@echo "  build-all     - Build for all platforms"
	@echo "  install       - Install to ~/bin/"
	@echo "  clean         - Clean build artifacts"
	@echo "  test          - Run tests"
	@echo "  run-example   - Run with example repository (dry run)"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
	@echo "  release       - Create release packages"
	@echo "  deps          - Install dependencies"
	@echo "  help          - Show this help"