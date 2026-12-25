# Build the application
build:
    go build -o bin/homedeck .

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

# Start the server
serve:
    go run . serve

# Install dependencies
deps:
    go mod download

# Run the server with hot reload via air (open http://localhost:8090 for auto browser refresh)
dev:
    #!/usr/bin/env bash
    set -euo pipefail
    for tool in air templ; do
      if ! command -v "$tool" >/dev/null; then
        echo "missing $tool — run: just dev-tools"
        exit 1
      fi
    done
    echo "app: http://localhost:8080  |  live reload: http://localhost:8090"
    air

# Install the dev tools used by `just dev`
dev-tools:
    go install github.com/air-verse/air@latest
    go install github.com/a-h/templ/cmd/templ@latest

# Update dependencies
update-deps:
    go get -u ./...
    go mod tidy

