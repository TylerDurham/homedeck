# homedeck

A Go web application, served by a `net/http` server and wired up with a
[cobra](https://github.com/spf13/cobra) CLI.

## Requirements

- Go 1.27+
- [just](https://github.com/casey/just) — task runner
- [air](https://github.com/air-verse/air) — hot reload (optional, for development)
- Docker — to build the container image (optional)

## Getting started

```bash
# install dependencies
go mod tidy

# run the server on :8080
just run
```

The server exposes:

| Route     | Description             |
| --------- | ----------------------- |
| `GET /`   | HTML index page          |
| `GET /admin` | HTML admin page        |
| `POST /admin/bookmarks` | Add a bookmark |
| `POST /admin/bookmarks/{id}` | Update a bookmark |
| `POST /admin/bookmarks/{id}/delete` | Delete a bookmark |
| `GET /api/v1/bookmarks`      | List bookmarks  |
| `GET /api/v1/bookmarks/{id}` | Fetch one      |
| `GET /healthz`  | Liveness check    |
| `GET /readyz`   | Readiness check   |
| `GET /version`  | Build info        |

## Admin

`/admin` is a form-driven page for managing bookmarks: it lists every stored
bookmark with an edit and a delete control, plus a form for adding a new one.
Submitting a form redirects back to `/admin` (303), so a refresh never resubmits
it.

Clicking **Edit** re-renders the page with that row's form expanded
(`?edit=<id>`). A bookmark that fails validation is reported on the page
instead of being stored.

## Bookmarks

A bookmark has a URL, title, description, icon and category.

Bookmarks are stored as a JSON document on disk, at `data/bookmarks.json` by
default. Override the location with `--store-file` or `HOMEDECK_STORE_FILE`.

The file is written atomically: the new document is written to a temp file and
then renamed into place, so a crash mid-write can't leave a truncated file.

### Icons

An icon is a filename, resolved against `static/icons/`. Only these extensions
are served, and the name is always treated as a bare filename, so a crafted
value can't escape the directory:

| Extension |
| --------- |
| `.png`    |
| `.jpg`    |
| `.jpeg`   |
| `.gif`    |
| `.svg`    |
| `.ico`    |
| `.webp`   |

A missing or unsupported icon falls back to `/static/icons/globe.svg`.

### Example

```json
[
  {
    "id": "go-docs",
    "url": "https://go.dev/docs/",
    "title": "Go Docs",
    "description": "Official documentation and tutorials",
    "icon": "globe.svg",
    "category": "reference"
  }
]
```

### Categories

Bookmarks are grouped by category. A category is a plain string, and is
canonicalized on write: surrounding and repeated whitespace is removed, and
the result is lowercased, so `Media`, `media` and `" media "` are one group.

The page renders one section per category, ordered alphabetically, with the
`Other` group always last. A bookmark with no category belongs to `Other`.

## Commands

`just` lists every recipe:

```bash
just        # list recipes
just build  # build into bin/
just test   # run tests
just dev    # run with hot reload
```

### Development loop

`just dev` (or `air`) rebuilds and restarts the server on file changes.

Templates and static assets are read from disk at startup, so editing them
shows up on the next rebuild.

## Configuration

Settings resolve from flags, then environment variables, then defaults:

| Flag          | Environment variable       | Default                 |
| ------------- | ------------------------- | ----------------------- |
| `--host`     | `HOMEDECK_HOST`            | `0.0.0.0`               |
| `--port`     | `HOMEDECK_PORT`            | `8080`                  |
| `--log-level` | `HOMEDECK_LOG_LEVEL`       | `info`                  |
| `--store-file` | `HOMEDECK_STORE_FILE`     | `./data/bookmarks.json`  |

See `.env.example` for a full list.

## Docker

```bash
just docker-build
just docker-run
```

The image is a two-stage build: the builder stage compiles a static binary
(`CGO_ENABLED=0`), and the runtime stage copies it onto a minimal alpine
base running as a non-root user.

Templates and static assets are copied into the image, so the container stays
self-contained.

## Project structure

```
cmd/homedeck/        main package, thin wrapper over the CLI
internal/
  cli/              cobra command tree
  config/           configuration type and defaults
  bookmark/         bookmark model, validation and icon rules
  store/           JSON persistence for bookmarks
  log/            slog setup
  server/         HTTP server, handlers, routes
    templates/     HTML templates
static/           static assets served under /static, including icons/
data/            bookmark store (local state, gitignored)
```

## Testing

```bash
just test        # run tests
just test-race  # run with the race detector
just cover     # coverage output
```
