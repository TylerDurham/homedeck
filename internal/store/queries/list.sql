-- name: ListBookmarks :many
SELECT id, url, title, description, icon, category FROM bookmarks ORDER BY title ASC, id ASC;