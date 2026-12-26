# Name of the built binary
bin_name := "homedeck"

# Where the built binary is written
bin_dir := "bin"


# regenerate Go code from .sql and .templ files
generate:
    sqlc generate
    templ generate

# Build the binary into bin/
build: generate
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "{{bin_dir}}"
    CGO_ENABLED=0 go build -trimpath -o "{{bin_dir}}/{{bin_name}}" .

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
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0
    go install github.com/a-h/templ/cmd/templ@v0.3.1118
    go install github.com/air-verse/air@latest

# Update dependencies
update-deps:
    go get -u ./...
    go mod tidy

