-- +goose Up
CREATE TABLE IF NOT EXISTS bookmark_categories (
    id    INTEGER PRIMARY KEY AUTOINCREMENT,
    sort_order INTEGER NOT NULL DEFAULT 0,
    name  TEXT NOT NULL UNIQUE
);

-- Seed the default categories.
INSERT OR IGNORE INTO bookmark_categories (name, sort_order) VALUES ('Development', 1);
INSERT OR IGNORE INTO bookmark_categories (name, sort_order) VALUES ('Homelab', 2);
INSERT OR IGNORE INTO bookmark_categories (name, sort_order) VALUES ('Entertainment', 3);
INSERT OR IGNORE INTO bookmark_categories (name, sort_order) VALUES ('Other', 4);

CREATE TABLE IF NOT EXISTS bookmarks (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    url         TEXT NOT NULL UNIQUE,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    icon        TEXT NOT NULL DEFAULT '',
    category_id INTEGER NOT NULL REFERENCES bookmark_categories(id)
);

CREATE INDEX IF NOT EXISTS idx_bookmarks_category_id ON bookmarks(category_id);

-- Seed the default bookmarks.
INSERT OR IGNORE INTO bookmarks (url, title, description, icon, category_id) VALUES
  ('https://github.com', 'GitHub', 'Host and collaborate on code.', 'github-light.png', 1),
  ('https://claude.ai', 'Claude', 'AI assistant from Anthropic.', 'claude.png', 1),
  ('https://grok.com', 'Grok', 'AI assistant from xAI.', 'grok-dark.png', 1),
  ('https://abacus.ai', 'Abacus.AI', 'AI assistant and agent platform.', 'abacus_ai.png', 1),
  ('https://immich.app', 'Immich', 'Self-hosted photo and video management.', 'immich.png', 2),
  ('https://nginxproxymanager.com', 'Nginx Proxy Manager', 'Manage reverse proxy hosts and SSL certificates.', 'nginx-proxy-manager.png', 2),
  ('https://openwebui.com', 'Open WebUI', 'Self-hosted web interface for AI models.', 'open-webui.png', 2),
  ('https://www.proxmox.com', 'Proxmox', 'Virtual machine and container host.', 'proxmox.png', 2),
  ('https://www.truenas.com', 'TrueNAS SCALE', 'Network storage and apps.', 'truenas-scale.png', 2),
  ('https://unifi.ui.com', 'UniFi', 'Manage Ubiquiti network devices.', 'ubiquiti-unifi.png', 2),
  ('https://www.netflix.com', 'Netflix', 'Streaming service for TV shows and movies.', 'netflix.png', 3),
  ('https://app.plex.tv', 'Plex', 'Stream your personal media library.', 'plex.png', 3),
  ('https://www.dropbox.com', 'Dropbox', 'Cloud file storage and sharing.', 'dropbox.png', 4),
  ('https://example.com', 'Example', 'Placeholder bookmark with the generic icon.', 'default.png', 4);

-- +goose Down
DROP TABLE IF EXISTS bookmarks;
DROP TABLE IF EXISTS bookmark_categories;
