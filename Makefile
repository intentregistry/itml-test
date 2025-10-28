.PHONY: build test lint clean wasm-deps examples

# Build the itml-test binary
build:
	go build -o bin/itml-test ./cmd/itml-test

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Run linter
lint:
	golangci-lint run

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf __snapshots__/
	rm -rf reports/
	rm -f coverage.out coverage.html

# Build WASM dependencies (placeholder)
wasm-deps:
	@echo "Building itml-parser.wasm and itml-engine.wasm..."
	@echo "Note: This would typically build WASM files from other repos"
	@mkdir -p wasm/
	@touch wasm/itml-parser.wasm wasm/itml-engine.wasm

# Run examples
examples: build
	./bin/itml-test run examples/ --verbose

# Run examples with snapshots
examples-snapshots: build
	./bin/itml-test run examples/ --snapshots --update-snapshots --verbose

# Run examples with JUnit report
examples-junit: build
	./bin/itml-test run examples/ --report junit --out reports/ --verbose

# Run examples with trace
examples-trace: build
	./bin/itml-test run examples/ --trace --verbose

# Run all example variations
examples-all: examples examples-snapshots examples-junit examples-trace

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...

# Check for security vulnerabilities
security:
	gosec ./...

# Run all checks
check: fmt vet lint test

# Build for different platforms
build-linux:
	GOOS=linux GOARCH=amd64 go build -o bin/itml-test-linux ./cmd/itml-test

build-windows:
	GOOS=windows GOARCH=amd64 go build -o bin/itml-test.exe ./cmd/itml-test

build-darwin:
	GOOS=darwin GOARCH=amd64 go build -o bin/itml-test-darwin ./cmd/itml-test

# Build all platforms
build-all: build build-linux build-windows build-darwin

# Development setup
dev-setup: deps wasm-deps
	@echo "Development environment ready!"
	@echo "Run 'make examples' to test the runner"

# CI pipeline
ci: deps lint test build examples

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the itml-test binary"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  lint           - Run linter"
	@echo "  clean          - Clean build artifacts"
	@echo "  wasm-deps      - Build WASM dependencies"
	@echo "  examples       - Run example tests"
	@echo "  examples-snapshots - Run examples with snapshots"
	@echo "  examples-junit - Run examples with JUnit report"
	@echo "  examples-trace - Run examples with trace"
	@echo "  examples-all   - Run all example variations"
	@echo "  deps           - Install dependencies"
	@echo "  fmt            - Format code"
	@echo "  vet            - Vet code"
	@echo "  security       - Check for security vulnerabilities"
	@echo "  check          - Run all checks (fmt, vet, lint, test)"
	@echo "  build-all      - Build for all platforms"
	@echo "  dev-setup      - Setup development environment"
	@echo "  ci             - Run CI pipeline"
	@echo "  help           - Show this help"
