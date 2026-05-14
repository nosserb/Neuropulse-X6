.PHONY: build test clean run help benchmark all cross-compile install lint fmt

# Variables
BINARY_NAME=neuropulse-x6
GO_CMD=go
GO_BUILD=$(GO_CMD) build
GO_CLEAN=$(GO_CMD) clean
GO_TEST=$(GO_CMD) test
LDFLAGS=-ldflags "-s -w"

# Targets
all: clean build test

help:
	@echo "Neuropulse X6-V1.0.0 - Makefile Commands"
	@echo "=========================================="
	@echo "  make build           - Build the binary"
	@echo "  make test            - Run tests"
	@echo "  make clean           - Remove binary and artifacts"
	@echo "  make run             - Run the program"
	@echo "  make benchmark       - Run performance benchmarks"
	@echo "  make install         - Install binary system-wide"
	@echo "  make cross-compile   - Build for multiple platforms"
	@echo "  make lint            - Run linter"
	@echo "  make fmt             - Format code"
	@echo "  make all             - Clean, build, and test"

build:
	@echo "Building $(BINARY_NAME)..."
	$(GO_BUILD) $(LDFLAGS) -o $(BINARY_NAME) main.go
	@echo "✅ Build complete: ./$(BINARY_NAME)"

build-debug:
	@echo "Building debug version..."
	$(GO_BUILD) -o $(BINARY_NAME)-debug main.go
	@echo "✅ Debug build complete"

test:
	@echo "Running tests..."
	@echo "Creating test file..."
	@echo "Artificial Intelligence has revolutionized technology. Machine learning enables systems to learn from data. Deep learning networks process vast amounts of information." > test.txt
	@echo "Test 1: Basic functionality"
	./$(BINARY_NAME) -input test.txt -compression 0.5
	@echo ""
	@echo "Test 2: Compression variations"
	./$(BINARY_NAME) -input test.txt -compression 0.2
	./$(BINARY_NAME) -input test.txt -compression 0.8
	@echo ""
	@echo "Test 3: JSON output"
	./$(BINARY_NAME) -input test.txt -json | head -20
	@echo ""
	@echo "✅ Tests complete"
	@rm -f test.txt

clean:
	@echo "Cleaning..."
	$(GO_CLEAN)
	rm -f $(BINARY_NAME) $(BINARY_NAME)-linux $(BINARY_NAME)-macos $(BINARY_NAME).exe $(BINARY_NAME)-debug
	@echo "✅ Clean complete"

run: build
	@echo "Running $(BINARY_NAME)..."
	@echo "Creating sample file..."
	@echo "Artificial Intelligence is transforming the world. Machine learning enables unprecedented capabilities. Deep learning networks achieve remarkable performance." > sample.txt
	./$(BINARY_NAME) -input sample.txt -compression 0.5
	@rm -f sample.txt

benchmark: build
	@echo "Performance Benchmark"
	@echo "====================="
	@echo "Test 1: Small document (750 chars)"
	@echo "AI is revolutionizing technology. Machine learning enables systems to learn. Deep learning networks process information." > bench_small.txt
	@time ./$(BINARY_NAME) -input bench_small.txt -compression 0.5 > /dev/null
	@echo ""
	@echo "Test 2: Medium document (5000 chars)"
	@python3 -c "print('Test content. ' * 300)" > bench_medium.txt
	@time ./$(BINARY_NAME) -input bench_medium.txt -compression 0.5 > /dev/null
	@echo ""
	@rm -f bench_small.txt bench_medium.txt
	@echo "✅ Benchmark complete"

install: build
	@echo "Installing $(BINARY_NAME)..."
	@mkdir -p /usr/local/bin
	@cp $(BINARY_NAME) /usr/local/bin/
	@chmod +x /usr/local/bin/$(BINARY_NAME)
	@echo "✅ Installed to /usr/local/bin/$(BINARY_NAME)"

uninstall:
	@echo "Uninstalling $(BINARY_NAME)..."
	@rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "✅ Uninstalled"

cross-compile:
	@echo "Cross-compiling for multiple platforms..."
	@echo "Building for Linux (amd64)..."
	@GOOS=linux GOARCH=amd64 $(GO_BUILD) $(LDFLAGS) -o $(BINARY_NAME)-linux main.go
	@echo "Building for macOS (amd64)..."
	@GOOS=darwin GOARCH=amd64 $(GO_BUILD) $(LDFLAGS) -o $(BINARY_NAME)-macos main.go
	@echo "Building for Windows (amd64)..."
	@GOOS=windows GOARCH=amd64 $(GO_BUILD) $(LDFLAGS) -o $(BINARY_NAME).exe main.go
	@echo "✅ Cross-compile complete"
	@ls -lh $(BINARY_NAME)*

lint:
	@echo "Running linter..."
	@if ! command -v golangci-lint &> /dev/null; then \
		echo "golangci-lint not found. Installing..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin; \
	fi
	@$(go env GOPATH)/bin/golangci-lint run

fmt:
	@echo "Formatting code..."
	@gofmt -w main.go
	@echo "✅ Format complete"

version:
	@echo "Neuropulse X6-V1.0.0"
	@echo "Build: May 14, 2026"
	@echo "Go: $(shell go version)"

deps:
	@echo "Checking dependencies..."
	$(GO_CMD) mod tidy
	@echo "✅ Dependencies OK"

.DEFAULT_GOAL := help
