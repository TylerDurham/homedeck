-- name: GetBookmark :one
SELECT id, url, title, description, icon, category FROM bookmarks WHERE id = ?;

-- name: GetBookmarkByURL :one
SELECT id, url, title, description, icon, category FROM bookmarks WHERE url = ?;