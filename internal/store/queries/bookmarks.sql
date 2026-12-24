-- name: ListBookmarks :many
SELECT id, url, title, description, icon, category FROM bookmarks ORDER BY title ASC, id ASC;

-- name: GetBookmark :one
SELECT id, url, title, description, icon, category FROM bookmarks WHERE id = ?;

-- name: GetBookmarkByURL :one
SELECT id, url, title, description, icon, category FROM bookmarks WHERE url = ?;

-- name: InsertBookmark :exec
INSERT INTO bookmarks (id, url, title, description, icon, category) VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateBookmark :exec
UPDATE bookmarks SET url = ?, title = ?, description = ?, icon = ?, category = ? WHERE id = ?;

-- name: DeleteBookmark :exec
DELETE FROM bookmarks WHERE id = ?;