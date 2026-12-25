# Build the application
build:
    go build -o bin/homedeck ./cmd/homedeck

# Run tests
test:
    go test ./...

# Run tests with coverage
test-coverage:
    go test -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html

# Run tests in verbose mode
test-verbose:
    go test -v ./...

# Clean build artifacts
clean:
    rm -rf bin/ coverage.out coverage.html

# Format code
fmt:
    go fmt ./...

# Run linter (requires golangci-lint)
lint:
    golangci-lint run

# Run the application
run: build
    ./bin/homedeck

# Install dependencies
deps:
    go mod download

# Update dependencies
update-deps:
    go get -u ./...
    go mod tidy