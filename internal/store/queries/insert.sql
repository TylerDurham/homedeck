-- name: InsertBookmark :exec
INSERT INTO bookmarks (id, url, title, description, icon, category) VALUES (?, ?, ?, ?, ?, ?);