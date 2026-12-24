package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/TylerDurham/homedeck/internal/bookmark"
	"github.com/TylerDurham/homedeck/internal/db"
	_ "modernc.org/sqlite"
)

// SQLiteStore provides a SQLite-backed implementation of bookmark storage.
type SQLiteStore struct {
	db     *sql.DB
	queries *db.Queries
	mutex  sync.RWMutex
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

	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("store: open sqlite: %w", err)
	}

	if err := Migrate(sqlDB); err != nil {
		sqlDB.Close()
		return nil, err
	}

	queries := db.New(sqlDB)
	return &SQLiteStore{db: sqlDB, queries: queries}, nil
}

// All returns all bookmarks, ordered for display.
func (s *SQLiteStore) All() []bookmark.Bookmark {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	ctx := context.Background()
	dbBookmarks, err := s.queries.ListBookmarks(ctx)
	if err != nil {
		return []bookmark.Bookmark{}
	}

	bookmarks := make([]bookmark.Bookmark, 0, len(dbBookmarks))
	for _, dbBk := range dbBookmarks {
		bookmarks = append(bookmarks, bookmark.Bookmark{
			ID:          dbBk.ID,
			URL:         dbBk.Url,
			Title:       dbBk.Title,
			Description: dbBk.Description,
			Icon:        dbBk.Icon,
			CategoryID:  dbBk.CategoryID,
		})
	}

	return bookmarks
}

// Get returns a bookmark by ID, reporting whether it was found.
func (s *SQLiteStore) Get(id string) (bookmark.Bookmark, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	ctx := context.Background()
	dbBk, err := s.queries.GetBookmark(ctx, id)

	if err == sql.ErrNoRows {
		return bookmark.Bookmark{}, false
	}
	if err != nil {
		return bookmark.Bookmark{}, false
	}

	return bookmark.Bookmark{
		ID:          dbBk.ID,
		URL:         dbBk.Url,
		Title:       dbBk.Title,
		Description: dbBk.Description,
		Icon:        dbBk.Icon,
		CategoryID:  dbBk.CategoryID,
	}, true
}

// Upsert adds or replaces a bookmark, matching on URL.
func (s *SQLiteStore) Upsert(bk bookmark.Bookmark) (bookmark.Bookmark, error) {
	if err := bk.Validate(); err != nil {
		return bookmark.Bookmark{}, fmt.Errorf("store: upsert: %w", err)
	}

	// Ensure the category exists. If CategoryID is empty, use the default.
	categoryID := strings.TrimSpace(bk.CategoryID)
	if categoryID == "" {
		categoryID = bookmark.DefaultCategory
	} else {
		categoryID = bookmark.NormalizeCategory(categoryID)
	}
	bk.CategoryID = categoryID

	s.mutex.Lock()
	defer s.mutex.Unlock()

	ctx := context.Background()

	// Ensure the category exists in the lookup table.
	if _, err := s.queries.GetBookmarkCategory(ctx, categoryID); err == sql.ErrNoRows {
		if err := s.queries.UpsertBookmarkCategory(ctx, db.UpsertBookmarkCategoryParams{
			ID:   categoryID,
			Name: categoryID,
		}); err != nil {
			return bookmark.Bookmark{}, fmt.Errorf("store: create category: %w", err)
		}
	} else if err != nil {
		return bookmark.Bookmark{}, fmt.Errorf("store: check category: %w", err)
	}

	// Check if a bookmark with this URL already exists.
	existing, err := s.queries.GetBookmarkByURL(ctx, bk.URL)

	if err == sql.ErrNoRows {
		// New bookmark - generate an ID if not provided.
		if strings.TrimSpace(bk.ID) == "" {
			bk.ID = newID()
		}
		err := s.queries.InsertBookmark(ctx, db.InsertBookmarkParams{
			ID:          bk.ID,
			Url:         bk.URL,
			Title:       bk.Title,
			Description: bk.Description,
			Icon:        bk.Icon,
			CategoryID:  bk.CategoryID,
		})
		if err != nil {
			return bookmark.Bookmark{}, fmt.Errorf("store: insert: %w", err)
		}
		return bk, nil
	}

	if err != nil {
		return bookmark.Bookmark{}, fmt.Errorf("store: check existing: %w", err)
	}

	// Existing bookmark - preserve the original ID.
	bk.ID = existing.ID

	err = s.queries.UpdateBookmark(ctx, db.UpdateBookmarkParams{
		Url:         bk.URL,
		Title:       bk.Title,
		Description: bk.Description,
		Icon:        bk.Icon,
		CategoryID:  bk.CategoryID,
		ID:          bk.ID,
	})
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

	ctx := context.Background()
	
	// Check if the bookmark exists before deleting.
	_, err := s.queries.GetBookmark(ctx, id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: check existence: %w", err)
	}

	// Delete the bookmark.
	err = s.queries.DeleteBookmark(ctx, id)
	if err != nil {
		return false, fmt.Errorf("store: delete: %w", err)
	}

	return true, nil
}

// Categories returns all bookmark categories.
func (s *SQLiteStore) Categories() []bookmark.Category {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	ctx := context.Background()
	dbCategories, err := s.queries.ListBookmarkCategories(ctx)
	if err != nil {
		return []bookmark.Category{}
	}

	categories := make([]bookmark.Category, 0, len(dbCategories))
	for _, c := range dbCategories {
		categories = append(categories, bookmark.Category{
			ID:   c.ID,
			Name: c.Name,
		})
	}

	return categories
}
