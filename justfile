# justfile — https://github.com/casey/just
#
# Run `just` to list all available recipes.

default:
    @just --list

# Name of the built binary
bin_name := "homedeck"

# Where the built binary is written
bin_dir := "bin"

# Docker image name
image := "homedeck"

# Module path, used for -ldflags -X when stamping version info
module := "github.com/TylerDurham/homedeck"

# Where the bookmark store lives
store_file := "data/bookmarks.json"

# Where backups are written
backup_dir := "data/backups"

# Where the SQLite database lives
sqlite_db := "data/bookmarks.db"

# Name of the migration binary
migrate_bin := "migrate"

# --- building ---

# Build the binary into bin/
build:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "{{bin_dir}}"
    CGO_ENABLED=0 go build -trimpath -o "{{bin_dir}}/{{bin_name}}" ./cmd/homedeck

# Build with the version and git commit stamped in via ldflags
release:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "{{bin_dir}}"
    version=$(git describe --tags --always --dirty 2>/dev/null || echo "v0.0.0")
    commit=$(git rev-parse --short HEAD 2>/dev/null || echo "none")
    CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X '{{module}}/internal/cli.version=$version' -X '{{module}}/internal/cli.commit=$commit'" \
      -o "{{bin_dir}}/{{bin_name}}" ./cmd/homedeck

# Build a static binary for use in the Docker image
build-static:
    #!/usr/bin/env bash
    set -euo pipefail
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
      -o "{{bin_dir}}/{{bin_name}}-linux" ./cmd/homedeck

# --- running ---

# Run the server directly with `go run`
run:
    go run ./cmd/homedeck serve --log-level debug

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

# Build and run the JSON-to-SQLite migration
migrate:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "{{bin_dir}}"
    go build -trimpath -o "{{bin_dir}}/{{migrate_bin}}" ./cmd/migrate
    "{{bin_dir}}/{{migrate_bin}}" --from "{{store_file}}" --to "{{sqlite_db}}"

# --- quality ---

# Format code
fmt:
    go fmt ./...
    goimports -w . 2>/dev/null || true

# Run go vet
vet:
    go vet ./...

# Run tests
test:
    go test ./...

# Run tests with coverage
cover:
    go test -cover ./...

# Run tests with the race detector
test-race:
    go test -race ./...

# --- docker ---

# Build the docker image
docker-build:
    docker build -t "{{image}}" .

# Run the docker image
docker-run:
    docker run --rm -p 8080:8080 "{{image}}"

# --- cleanup ---

# Remove build artifacts and leave data/ untouched
clean:
    rm -rf "{{bin_dir}}" tmp

# Delete only throwaway files: build output and temp files.
#
# This never touches data/, which holds the bookmark store.
clean-all:
    rm -rf "{{bin_dir}}" tmp data/*.db

# --- data safety ---

# Snapshot the bookmark store into a timestamped backup.
backup:
    #!/usr/bin/env bash
    set -euo pipefail
    src="{{store_file}}"
    if [ ! -f "$src" ]; then
      echo "no store at $src, nothing to back up"
      exit 0
    fi
    mkdir -p "{{backup_dir}}"
    dest="{{backup_dir}}/bookmarks-$(date +%Y%m%d-%H%M%S).json"
    cp "$src" "$dest"
    echo "wrote $dest"

# Restore the bookmark store from the most recent backup.
restore:
    #!/usr/bin/env bash
    set -euo pipefail
    latest=$(ls -t "{{backup_dir}}"/bookmarks-*.json 2>/dev/null | head -1)
    if [ -z "$latest" ]; then
      echo "no backups in {{backup_dir}}"
      exit 1
    fi
    cp "$latest" "{{store_file}}"
    echo "restored from $latest"
