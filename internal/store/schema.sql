CREATE TABLE IF NOT EXISTS bookmark_categories (
    id    TEXT PRIMARY KEY,
    name  TEXT NOT NULL UNIQUE
);

-- Seed the default category.
INSERT OR IGNORE INTO bookmark_categories (id, name) VALUES ('other', 'other');

CREATE TABLE IF NOT EXISTS bookmarks (
    id          TEXT PRIMARY KEY,
    url         TEXT NOT NULL UNIQUE,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    icon        TEXT NOT NULL DEFAULT '',
    category_id TEXT NOT NULL DEFAULT 'other' REFERENCES bookmark_categories(id)
);

CREATE INDEX IF NOT EXISTS idx_bookmarks_category_id ON bookmarks(category_id);