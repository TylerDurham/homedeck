-- name: ListBookmarkCategories :many
SELECT id, name FROM bookmark_categories ORDER BY name ASC;

-- name: GetBookmarkCategory :one
SELECT id, name FROM bookmark_categories WHERE id = ?;

-- name: GetBookmarkCategoryByName :one
SELECT id, name FROM bookmark_categories WHERE name = ?;

-- name: UpsertBookmarkCategory :exec
INSERT INTO bookmark_categories (id, name) VALUES (?, ?)
ON CONFLICT(id) DO UPDATE SET name = excluded.name;

-- name: DeleteBookmarkCategory :exec
DELETE FROM bookmark_categories WHERE id = ?;