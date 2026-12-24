# homedeck

A self-hosted bookmark dashboard with a clean, categorized interface and built-in theming. Bookmarks are stored in SQLite and served as both an HTML dashboard and a JSON API.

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

## Routes

| Route                          | Method | Description                  |
| ------------------------------ | ------ | ---------------------------- |
| `/`                            | GET    | Bookmark dashboard (HTML)    |
| `/admin`                       | GET    | Admin panel (HTML)           |
| `/admin/bookmarks`             | POST   | Create a bookmark            |
| `/admin/bookmarks/{id}`        | POST   | Update a bookmark            |
| `/admin/bookmarks/{id}/delete` | POST   | Delete a bookmark            |
| `/api/v1/bookmarks`            | GET    | List all bookmarks (JSON)    |
| `/api/v1/bookmarks/{id}`       | GET    | Fetch a single bookmark      |
| `/healthz`                     | GET    | Liveness check               |
| `/readyz`                      | GET    | Readiness check              |
| `/version`                     | GET    | Build info                   |

## Admin

`/admin` is a form-driven page for managing bookmarks: it lists every stored bookmark with inline edit and delete controls, plus a form for adding new ones. Submitting a form redirects back to `/admin` (303), so a refresh never resubmits it.

Clicking **Edit** re-renders the page with that row's form expanded (`?edit=<id>`). A bookmark that fails validation is reported on the page instead of being stored.

## Bookmarks

A bookmark has a URL, title, description, icon and category.

### Storage

Bookmarks are persisted in a SQLite database at `data/bookmarks.db` by default. Override the location with `HOMEDECK_STORE_FILE`.

The database is auto-migrated on startup — the schema is embedded in the binary and applied via `CREATE TABLE IF NOT EXISTS`.

### Schema

```sql
CREATE TABLE IF NOT EXISTS bookmark_categories (
    id    INTEGER PRIMARY KEY,
    name  TEXT NOT NULL UNIQUE
);

-- Seed the default category.
INSERT OR IGNORE INTO bookmark_categories (name) VALUES ('other');

CREATE TABLE IF NOT EXISTS bookmarks (
    id          TEXT PRIMARY KEY,
    url         TEXT NOT NULL UNIQUE,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    icon        TEXT NOT NULL DEFAULT '',
    category_id INTEGER NOT NULL REFERENCES bookmark_categories(id)
);

CREATE INDEX IF NOT EXISTS idx_bookmarks_category_id ON bookmarks(category_id);
```

### Icons

An icon is a filename, resolved against `static/icons/`. Only these extensions are served, and the name is always treated as a bare filename, so a crafted value can't escape the directory:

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

### Categories

Bookmarks are grouped by category. A category is a plain string, and is canonicalized on write: surrounding and repeated whitespace is removed, and the result is lowercased, so `Media`, `media` and `" media "` are one group.

The dashboard renders one section per category, ordered alphabetically, with the `Other` group always last. A bookmark with no category belongs to `Other`.

## Themes

The UI ships with 10 built-in color themes. Switch themes using the dropdown in the top bar — your preference is saved to `localStorage` and restored on return visits.

| Theme              | Type   | Description                          |
| ------------------ | ------ | ------------------------------------ |
| **Latte**          | Light  | Catppuccin light variant             |
| **Frappe**         | Light  | Catppuccin medium-light variant       |
| **Macchiato**      | Light  | Catppuccin medium-dark variant        |
| **Mocha**          | Dark   | Catppuccin dark variant (default)    |
| **Tokyo Night**    | Dark   | Tokyo Night color palette            |
| **Dracula**        | Dark   | Official Dracula theme colors        |
| **Nord**           | Light  | Arctic, north-oriented color palette |
| **Gruvbox**        | Dark   | Retro groove with warm tones         |
| **Material Design**| Dark   | Material Design dark palette         |
| **Ayu Dark**       | Dark   | Ayu's dark color theme               |

Themes are implemented as CSS custom properties scoped by the `[data-theme]` attribute on `<html>`. Each theme file lives in `static/themes/`.

## Configuration

Settings resolve from environment variables, then defaults:

| Flag           | Environment variable        | Default                    |
| -------------- | --------------------------- | -------------------------- |
| `--host`       | `HOMEDECK_HOST`             | `0.0.0.0`                  |
| `--port`       | `HOMEDECK_PORT`             | `8080`                     |
| `--log-level`  | `HOMEDECK_LOG_LEVEL`        | `info`                     |
| `--store-file` | `HOMEDECK_STORE_FILE`       | `./data/bookmarks.db`      |

See `.env.example` for a full list.

## Commands

`just` lists every recipe:

```bash
just        # list recipes
just build  # build into bin/
just test   # run tests
just dev    # run with hot reload
```

### Development loop

`just dev` (or `air`) rebuilds and restarts the server on file changes. Templates are generated by [templ](https://templ.guide) — run `templ generate` (or use `just dev`) to recompile after editing `.templ` files.

## Docker

```bash
just docker-build
just docker-run
```

The image is a two-stage build: the builder stage compiles a static binary (`CGO_ENABLED=0`), and the runtime stage copies it onto a minimal alpine base running as a non-root user. Templates and static assets are copied into the image, so the container stays self-contained.

## Project structure

```
cmd/homedeck/        main package, thin wrapper over the CLI
internal/
  cli/              cobra command tree
  config/           configuration type and defaults
  bookmark/         bookmark model, validation, icon rules, category grouping
  store/            SQLite persistence (schema.sql, sqlc-generated queries)
  db/               sqlc-generated Go types and query functions
  log/              slog setup
  server/           HTTP server, handlers, routes, templ templates
    templates/      HTML templates (compiled to _templ.go)
static/
  css/              application styles
  themes/           per-theme CSS files
  js/               client-side scripts (theme switcher)
  icons/            bookmark icon assets
data/               SQLite database (local state, gitignored)
```

## Testing

```bash
just test        # run tests
just test-race  # run with the race detector
just cover      # coverage output
```