-- name: ListBookmarkCategories :many
SELECT id, sort_order, name FROM bookmark_categories ORDER BY sort_order ASC;

-- name: GetBookmarkCategory :one
SELECT id, name FROM bookmark_categories WHERE id = ?;

-- name: GetBookmarkCategoryByName :one
SELECT id, name FROM bookmark_categories WHERE name = ?;

-- name: UpsertBookmarkCategory :exec
INSERT INTO bookmark_categories (id, name, sort_order) VALUES (?, ?, ?)
ON CONFLICT(id) DO UPDATE SET name = excluded.name, sort_order = excluded.sort_order;

-- name: CreateBookmarkCategory :one
INSERT INTO bookmark_categories (name, sort_order) VALUES (?, 0)
RETURNING id, name;

-- name: DeleteBookmarkCategory :exec
DELETE FROM bookmark_categories WHERE id = ?;
