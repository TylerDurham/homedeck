# Name of the built binary
bin_name := "homedeck"

# Where the built binary is written
bin_dir := "bin"

# Where the SQL migrations live
migrations_dir := "sql/migrations"

# Database file the migrate-* recipes act on (same variable and default as the app)
db_path := env("DB_PATH", "./data/homedeck.db")

# List all available commands
default:
    @just --list

# Build the binary into bin/
build: generate
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "{{bin_dir}}"
    CGO_ENABLED=0 go build -trimpath -o "{{bin_dir}}/{{bin_name}}" .



# Start the server in development mode
dev: build
  just run-with-env air

# Start the server in docker
dev-docker: build
  docker compose up --force-recreate

# Install the dev tools used by `just dev`, `just generate` and `just migrate-*`
dev-tools:
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0
    go install github.com/a-h/templ/cmd/templ@v0.3.1118
    go install github.com/air-verse/air@latest
    go install github.com/pressly/goose/v3/cmd/goose@v3.30.2
    curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.16.0

# Install dependencies
deps:
    go mod download

# Format code
fmt:
    go fmt ./...

# Run linter (requires golangci-lint)
lint:
    golangci-lint run

# regenerate Go code from .sql and .templ files
generate:
    sqlc generate
    templ generate

# Generate version.go from the latest git tag
version:
    #!/usr/bin/env bash
    set -euo pipefail
    tag_name=$(git describe --tags --exact-match HEAD 2>/dev/null || echo "v0.0.0-dev")
    echo "Generating version.go for tag: $tag_name"
    mkdir -p internal/shared
    printf 'package shared\n\n// Version is the current release version, generated from git tags.\nconst Version = "%s"\n' "$tag_name" > internal/shared/version.go
    echo "Generated internal/shared/version.go"

# Show which migrations have been applied (requires goose: just dev-tools)
migrate-status:
    goose -dir "{{migrations_dir}}" sqlite3 "{{db_path}}" status

# Apply all pending migrations (`serve` also does this on startup)
migrate-up:
    mkdir -p "$(dirname "{{db_path}}")"
    goose -dir "{{migrations_dir}}" sqlite3 "{{db_path}}" up

# Roll back the most recent migration; this can delete data
[confirm("Roll back the latest migration? This can delete data. [y/N]")]
migrate-down:
    goose -dir "{{migrations_dir}}" sqlite3 "{{db_path}}" down

# Load .env if it exists, then run the given command.
# Usage: just run-with-env <command>
run-with-env *args:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -f .env ]; then
      set -a; source .env; set +a
    fi
    exec {{args}}
