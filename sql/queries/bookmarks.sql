-- name: ListBookmarks :many
SELECT b.id, b.url, b.title, b.description, b.icon, b.category_id, bc.sort_order as sort_order, bc.name AS category_name
FROM bookmarks b
JOIN bookmark_categories bc ON b.category_id = bc.id
ORDER BY bc.sort_order ASC, b.title ASC, b.id ASC;

-- name: GetBookmark :one
SELECT b.id, b.url, b.title, b.description, b.icon, b.category_id, bc.name AS category_name
FROM bookmarks b
JOIN bookmark_categories bc ON b.category_id = bc.id
WHERE b.id = ?;

-- name: GetBookmarkByURL :one
SELECT b.id, b.url, b.title, b.description, b.icon, b.category_id, bc.name AS category_name
FROM bookmarks b
JOIN bookmark_categories bc ON b.category_id = bc.id
WHERE b.url = ?;

-- name: InsertBookmark :one
INSERT INTO bookmarks (url, title, description, icon, category_id) VALUES (?, ?, ?, ?, ?)
RETURNING id;

-- name: UpdateBookmark :exec
UPDATE bookmarks SET url = ?, title = ?, description = ?, icon = ?, category_id = ? WHERE id = ?;

-- name: DeleteBookmark :exec
DELETE FROM bookmarks WHERE id = ?;
