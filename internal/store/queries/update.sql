-- name: UpdateBookmark :exec
UPDATE bookmarks SET url = ?, title = ?, description = ?, icon = ?, category = ? WHERE id = ?;