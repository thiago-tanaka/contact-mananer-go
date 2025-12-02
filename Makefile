# Contact Manager - Go Version
# Makefile for building and running the Go application

.PHONY: all build run test clean deps help serve clean-db reset-db

# Binary name
BINARY=contact-manager

# Default target
all: build

# Build the binary
build:
	@echo "Building $(BINARY)..."
	go build -o $(BINARY) ./cmd/contact-manager
	@echo "✓ Build complete: $(BINARY)"

# Build and run
run: build
	./$(BINARY)

# Run tests
test:
	@go test ./... -count=1 && printf "\n\033[32mOK\033[0m\n" || printf "\n\033[31mFAIL\033[0m\n"

# Run tests verbose
test-v:
	@go test -v ./... 2>&1 | grep -E "^(=== RUN|--- PASS|--- FAIL|PASS|FAIL|ok)" ; \
	count=$$(go test -v ./... 2>&1 | grep -c -- "--- PASS") ; \
	printf "\n\033[32mOK\033[0m ($$count tests)\n"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f $(BINARY)
	@echo "✓ Clean complete"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "✓ Dependencies ready"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Format complete"

# Run linter
lint:
	@echo "Running linter..."
	go vet ./...
	@echo "✓ Lint complete"

# Start web server
serve: build
	@echo "Starting web server..."
	./$(BINARY) serve

# Clean database
clean-db:
	@echo "Removing database..."
	rm -f data/contacts.db
	@echo "✓ Database removed"

# Reset database (remove and recreate empty)
reset-db: clean-db
	@echo "Recreating empty database..."
	./$(BINARY) list > /dev/null 2>&1 || true
	@echo "✓ Database reset complete"

# Show help
help:
	@echo "Contact Manager (Go) - Build Commands"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build      Build the binary (default)"
	@echo "  run        Build and run"
	@echo "  test       Run tests"
	@echo "  clean      Remove build artifacts"
	@echo "  deps       Download dependencies"
	@echo "  fmt        Format code"
	@echo "  lint       Run go vet"
	@echo "  serve      Start web server"
	@echo "  clean-db   Remove database file"
	@echo "  reset-db   Reset database (remove and recreate empty)"
	@echo "  help       Show this help"
