.PHONY: build test clean install run-example

# Build the binary
build:
	go build -o klicker ./cmd/klicker

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -cover ./...

# Clean build artifacts
clean:
	rm -f klicker
	go clean

# Install dependencies
deps:
	go mod download
	go mod tidy

# Install the binary
install:
	go install ./cmd/klicker

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Run example (requires test fixtures)
run-example:
	@echo "To run example, ensure you have:"
	@echo "  1. A rules.yml file"
	@echo "  2. PNG fixture files referenced in the rules"
	@echo ""
	@echo "Example command:"
	@echo "  ./klicker run --frame fixture1.png --frame fixture2.png --rules rules.yml"

# Build for multiple platforms
build-all:
	GOOS=darwin GOARCH=amd64 go build -o bin/klicker-darwin-amd64 ./cmd/klicker
	GOOS=darwin GOARCH=arm64 go build -o bin/klicker-darwin-arm64 ./cmd/klicker
	GOOS=linux GOARCH=amd64 go build -o bin/klicker-linux-amd64 ./cmd/klicker
	GOOS=windows GOARCH=amd64 go build -o bin/klicker-windows-amd64.exe ./cmd/klicker
