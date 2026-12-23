# syntax=docker/dockerfile:1

########
# Build
########
FROM golang:1.27-alpine AS builder

# CA certificates for outbound HTTPS (e.g. calling external APIs).
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /src

# Cache dependencies first, so that a source-only change does not re-download.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

# Stamp the version and commit from git tags when building a release.
ARG VERSION=dev
ARG COMMIT=none
ARG TARGETOS=linux
ARG TARGETARCH

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath \
      -ldflags "-s -w \
        -X 'github.com/TylerDurham/homedeck/internal/cli.version=${VERSION}' \
        -X 'github.com/TylerDurham/homedeck/internal/cli.commit=${COMMIT}'" \
      -o /out/homedeck ./cmd/homedeck

########
# Run
########
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
  && adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/homedeck /usr/local/bin/homedeck

# Templates, static assets and the icon directory are read from disk at
# startup, so they are copied into the image.
COPY --from=builder /src/internal/server/templates /app/internal/server/templates
COPY --from=builder /src/static /app/static

# The bookmark store lives here. Mount a volume here to keep bookmarks across
# container restarts.
RUN mkdir -p /app/data \
  && chown -R appuser:appuser /app/data

# Static assets live under /app, so point the defaults there.
ENV HOMEDECK_HOST=0.0.0.0 \
    HOMEDECK_PORT=8080 \
    HOMEDECK_LOG_LEVEL=info \
    HOMEDECK_STATIC_DIR=/app/static \
    HOMEDECK_STORE_FILE=/app/data/bookmarks.json

VOLUME ["/app/data"]

EXPOSE 8080

USER appuser

ENTRYPOINT ["homedeck"]
CMD ["serve", "--host", "0.0.0.0", "--port", "8080"]
