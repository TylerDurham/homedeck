package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/TylerDurham/homedeck/internal/bookmark"
	_ "modernc.org/sqlite"
)

// SQLiteStore provides a SQLite-backed implementation of bookmark storage.
type SQLiteStore struct {
	db    *sql.DB
	mutex sync.RWMutex
}

// NewSQLite opens a SQLite database file and runs migrations.
func NewSQLite(path string) (*SQLiteStore, error) {
	if path == "" {
		return nil, errors.New("store: file path is required")
	}

	// Ensure the directory exists.
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("store: create directory: %w", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("store: open sqlite: %w", err)
	}

	if err := Migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	return &SQLiteStore{db: db}, nil
}

// All returns all bookmarks, ordered for display.
func (s *SQLiteStore) All() []bookmark.Bookmark {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	rows, err := s.db.Query("SELECT id, url, title, description, icon, category FROM bookmarks ORDER BY title ASC, id ASC")
	if err != nil {
		return []bookmark.Bookmark{}
	}
	defer rows.Close()

	var bookmarks []bookmark.Bookmark
	for rows.Next() {
		var bk bookmark.Bookmark
		if err := rows.Scan(&bk.ID, &bk.URL, &bk.Title, &bk.Description, &bk.Icon, &bk.Category); err != nil {
			continue
		}
		bookmarks = append(bookmarks, bk)
	}

	return bookmarks
}

// Get returns a bookmark by ID, reporting whether it was found.
func (s *SQLiteStore) Get(id string) (bookmark.Bookmark, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var bk bookmark.Bookmark
	err := s.db.QueryRow(
		"SELECT id, url, title, description, icon, category FROM bookmarks WHERE id = ?",
		id,
	).Scan(&bk.ID, &bk.URL, &bk.Title, &bk.Description, &bk.Icon, &bk.Category)

	if err == sql.ErrNoRows {
		return bookmark.Bookmark{}, false
	}
	if err != nil {
		return bookmark.Bookmark{}, false
	}

	return bk, true
}

// Upsert adds or replaces a bookmark, matching on URL.
func (s *SQLiteStore) Upsert(bk bookmark.Bookmark) (bookmark.Bookmark, error) {
	if err := bk.Validate(); err != nil {
		return bookmark.Bookmark{}, fmt.Errorf("store: upsert: %w", err)
	}

	bk.Category = bookmark.NormalizeCategory(bk.Category)

	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Check if a bookmark with this URL already exists.
	var existingID string
	err := s.db.QueryRow("SELECT id FROM bookmarks WHERE url = ?", bk.URL).Scan(&existingID)

	if err == sql.ErrNoRows {
		// New bookmark - generate an ID if not provided.
		if strings.TrimSpace(bk.ID) == "" {
			bk.ID = newID()
		}
		_, err := s.db.Exec(
			"INSERT INTO bookmarks (id, url, title, description, icon, category) VALUES (?, ?, ?, ?, ?, ?)",
			bk.ID, bk.URL, bk.Title, bk.Description, bk.Icon, bk.Category,
		)
		if err != nil {
			return bookmark.Bookmark{}, fmt.Errorf("store: insert: %w", err)
		}
		return bk, nil
	}

	if err != nil {
		return bookmark.Bookmark{}, fmt.Errorf("store: check existing: %w", err)
	}

	// Existing bookmark - preserve the original ID.
	bk.ID = existingID

	_, err = s.db.Exec(
		"UPDATE bookmarks SET url = ?, title = ?, description = ?, icon = ?, category = ? WHERE id = ?",
		bk.URL, bk.Title, bk.Description, bk.Icon, bk.Category, bk.ID,
	)
	if err != nil {
		return bookmark.Bookmark{}, fmt.Errorf("store: update: %w", err)
	}

	return bk, nil
}

// Delete removes the bookmark with the given ID, reporting whether it was found.
func (s *SQLiteStore) Delete(id string) (bool, error) {
	if strings.TrimSpace(id) == "" {
		return false, nil
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	res, err := s.db.Exec("DELETE FROM bookmarks WHERE id = ?", id)
	if err != nil {
		return false, fmt.Errorf("store: delete: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("store: delete: %w", err)
	}
	return n > 0, nil
}
