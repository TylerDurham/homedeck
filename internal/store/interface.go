package store

import (
	"github.com/TylerDurham/homedeck/internal/bookmark"
)

// Store defines the interface for bookmark persistence.
type Store interface {
	// All returns all bookmarks, ordered for display.
	All() []bookmark.Bookmark
	// Get returns a bookmark by ID, reporting whether it was found.
	Get(id string) (bookmark.Bookmark, bool)
	// Upsert adds or replaces a bookmark, matching on URL.
	Upsert(bk bookmark.Bookmark) (bookmark.Bookmark, error)
	// Delete removes the bookmark with the given ID, reporting whether it was
	// found.
	Delete(id string) (bool, error)
	// Categories returns all bookmark categories.
	Categories() []bookmark.Category
}

// New creates a Store backed by a SQLite database.
func New(filePath string) (Store, error) {
	return NewSQLite(filePath)
}

// Ensure compile-time interface checks.
var (
	_ Store = (*SQLiteStore)(nil)
)
