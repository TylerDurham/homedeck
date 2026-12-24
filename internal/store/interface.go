package store

import (
	"path/filepath"
	"strings"

	"github.com/TylerDurham/homedeck/internal/bookmark"
)

// Store defines the interface for bookmark persistence.
//
// Implementations include JSONStore (JSON file) and SQLiteStore (SQLite database).
type Store interface {
	// All returns all bookmarks, ordered for display.
	All() []bookmark.Bookmark
	// Get returns a bookmark by ID, reporting whether it was found.
	Get(id string) (bookmark.Bookmark, bool)
	// Upsert adds or replaces a bookmark, matching on URL.
	Upsert(bk bookmark.Bookmark) (bookmark.Bookmark, error)
}

// DriverOption configures store creation.
type DriverOption func(*storeConfig)

type storeConfig struct {
	driver string
}

// WithDriver explicitly sets the store driver ("json" or "sqlite").
// When empty, the driver is inferred from the file extension.
func WithDriver(driver string) DriverOption {
	return func(c *storeConfig) {
		c.driver = driver
	}
}

// New creates a Store based on the file extension or explicit driver option.
//
// Supported extensions:
//   - .json → JSONStore
//   - .db or .sqlite → SQLiteStore
//
// If the driver option is set, it takes precedence over the file extension.
// If the file does not exist yet, the extension determines which backend is used.
func New(filePath string, opts ...DriverOption) (Store, error) {
	cfg := &storeConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	
	// Explicit driver takes precedence.
	if cfg.driver == "json" {
		return NewJSON(filePath)
	}
	if cfg.driver == "sqlite" {
		return NewSQLite(filePath)
	}

	// Infer from extension.
	switch ext {
	case ".json":
		return NewJSON(filePath)
	case ".db", ".sqlite":
		return NewSQLite(filePath)
	default:
		// Default to JSON for unknown extensions to maintain backward compatibility.
		return NewJSON(filePath)
	}
}

// Ensure compile-time interface checks.
var (
	_ Store = (*JSONStore)(nil)
	_ Store = (*SQLiteStore)(nil)
)