# ---- build stage ----
FROM golang:1.27-alpine AS build

# Install templ for code generation.
RUN go install github.com/a-h/templ/cmd/templ@v0.3.1118

WORKDIR /app

# Cache module downloads.
COPY go.mod go.sum ./
RUN go mod download

# Copy source.
COPY . .

# Generate templ code, then build.
RUN templ generate && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /homedeck .

# ---- runtime stage ----
FROM alpine:3.21

RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy binary.
COPY --from=build /homedeck /usr/local/bin/homedeck

# Copy static assets (CSS, JS, themes, default icons).
COPY --from=build /app/internal/web/static ./internal/web/static

# Data directory for SQLite database and user-uploaded icons.
RUN mkdir -p /app/data/icons
VOLUME /app/data

EXPOSE 8080

ENTRYPOINT ["homedeck"]
CMD ["service", "start"]
