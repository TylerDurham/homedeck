// Package store persists bookmarks to disk.
//
// Two backends are supported: a simple JSON file (the default) and SQLite.
// Both implement the Store interface, so the rest of the application can use
// either one interchangeably.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/TylerDurham/homedeck/internal/bookmark"
)

// JSONStore holds bookmarks and persists them to a JSON file.
//
// The file is the source of truth. A cached copy is kept in memory, but the
// cache is revalidated against the file on each read, so an external edit
// (for example saving data/bookmarks.json by hand) is picked up on the next
// request without a restart.
type JSONStore struct {
	mutex      sync.RWMutex
	bookmarks  []bookmark.Bookmark
	filePath   string
	legacyFile string
	backupFile string
	logger     *slog.Logger

	// modTime and size record the state of the file the last time it was
	// loaded, so a reload can be skipped when nothing changed.
	modTime time.Time
	size    int64
}

// Option customizes a JSONStore during construction.
type Option func(*JSONStore)

// WithFile sets the path of the JSON file.
func WithFile(filePath string) Option {
	return func(s *JSONStore) {
		if filePath != "" {
			s.filePath = filePath
		}
	}
}

// WithLegacyFile adds a legacy file path consulted on startup when the
// primary file does not exist yet.
func WithLegacyFile(legacyPath string) Option {
	return func(s *JSONStore) {
		if legacyPath != "" {
			s.legacyFile = legacyPath
		}
	}
}

// NewJSON constructs a JSONStore and loads any existing bookmarks.
func NewJSON(filePath string, opts ...Option) (*JSONStore, error) {
	if filePath == "" {
		return nil, errors.New("store: file path is required")
	}

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("store: absolute path: %w", err)
	}

	if err := makeDirs(filepath.Dir(absPath)); err != nil {
		return nil, fmt.Errorf("store: make dirs: %w", err)
	}

	s := &JSONStore{filePath: absPath, logger: slog.New(slog.NewJSONHandler(os.Stdout, nil))}

	for _, opt := range opts {
		opt(s)
	}

	// Populate the in-memory cache from the file at startup.
	bookmarks, err := readBookmarkFile(absPath)
	if err != nil {
		return nil, err
	}
	s.bookmarks = bookmarks
	bookmark.Sort(s.bookmarks)

	if fi, err := os.Stat(absPath); err == nil {
		s.modTime = fi.ModTime()
		s.size = fi.Size()
	}

	return s, nil
}

// All returns all bookmarks, ordered for display.
//
// The on-disk file is revalidated first, so an edit made outside the process
// is visible on the next read.
func (s *JSONStore) All() []bookmark.Bookmark {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if err := s.reloadIfChanged(); err != nil {
		s.logger.Error("store: reload", "error", err)
	}

	out := make([]bookmark.Bookmark, len(s.bookmarks))
	copy(out, s.bookmarks)
	bookmark.Sort(out)

	return out
}

// Get returns a bookmark by ID, reporting whether it was found.
func (s *JSONStore) Get(id string) (bookmark.Bookmark, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if err := s.reloadIfChanged(); err != nil {
		s.logger.Error("store: reload", "error", err)
	}

	for _, bk := range s.bookmarks {
		if bk.ID == id {
			return bk, true
		}
	}
	return bookmark.Bookmark{}, false
}

// Upsert adds or replaces a bookmark, matching on URL.
//
// A new bookmark is assigned a unique ID. When an existing bookmark matches by
// URL, its ID is preserved so links into the API stay stable.
//
// The category is canonicalized before it is stored, so "Media", "media" and
// " media " are one group rather than three.
func (s *JSONStore) Upsert(bk bookmark.Bookmark) (bookmark.Bookmark, error) {
	if err := bk.Validate(); err != nil {
		return bookmark.Bookmark{}, fmt.Errorf("store: upsert: %w", err)
	}

	bk.Category = bookmark.NormalizeCategory(bk.Category)

	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, existing := range s.bookmarks {
		if existing.URL == bk.URL {
			// Keep the existing ID so external references keep working.
			if strings.TrimSpace(bk.ID) == "" {
				bk.ID = existing.ID
			}
			s.bookmarks[i] = bk
			if err := s.flush(); err != nil {
				return bookmark.Bookmark{}, err
			}
			return bk, nil
		}
	}

	if strings.TrimSpace(bk.ID) == "" {
		bk.ID = newID()
	}
	s.bookmarks = append(s.bookmarks, bk)
	if err := s.flush(); err != nil {
		return bookmark.Bookmark{}, err
	}
	return bk, nil
}

// reloadIfChanged re-reads the file when it has changed on disk.
//
// The caller must hold the write lock. Callers that only read should use
// reloadIfChanged under the same lock, since the cached slice is mutated in
// place.
func (s *JSONStore) reloadIfChanged() error {
	fi, err := os.Stat(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// The file was removed; treat it as empty.
			if len(s.bookmarks) == 0 {
				return nil
			}
			s.bookmarks = []bookmark.Bookmark{}
			s.modTime = time.Time{}
			s.size = 0
			return nil
		}
		return fmt.Errorf("stat %s: %w", s.filePath, err)
	}

	// Nothing changed since the last read.
	if !fi.ModTime().After(s.modTime) && fi.Size() == s.size {
		return nil
	}

	bookmarks, err := readBookmarkFile(s.filePath)
	if err != nil {
		return err
	}

	s.bookmarks = bookmarks
	s.modTime = fi.ModTime()
	s.size = fi.Size()

	return nil
}

// readBookmarkFile decodes the bookmark document at the given path.
//
// A missing or empty file yields an empty slice rather than an error, so a
// fresh install starts with a clean board.
func readBookmarkFile(path string) ([]bookmark.Bookmark, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []bookmark.Bookmark{}, nil
		}
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var bookmarks []bookmark.Bookmark
	if err := json.NewDecoder(f).Decode(&bookmarks); err != nil {
		if errors.Is(err, io.EOF) {
			// An empty file is valid.
			return []bookmark.Bookmark{}, nil
		}
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return bookmarks, nil
}

// flush writes the bookmarks to disk atomically.
//
// The document is written to a uniquely named temp file and then renamed into
// place, so a crash mid-write can never leave a truncated file behind.
func (s *JSONStore) flush() error {
	if s.filePath == "" {
		return errors.New("store: no file path")
	}

	dir := filepath.Dir(s.filePath)
	tmp, err := os.CreateTemp(dir, ".bookmarks-*.tmp")
	if err != nil {
		return fmt.Errorf("flush: create temp: %w", err)
	}
	tmpName := tmp.Name()

	// Best-effort cleanup if anything below fails.
	defer func() {
		if tmp != nil {
			_ = tmp.Close()
		}
		_ = os.Remove(tmpName)
	}()

	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s.bookmarks); err != nil {
		return fmt.Errorf("flush: encode: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("flush: sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("flush: close: %w", err)
	}
	tmp = nil // signal that the fd is closed

	if err := os.Rename(tmpName, s.filePath); err != nil {
		return fmt.Errorf("flush: rename: %w", err)
	}

	// Record the state we just wrote, so the next reload does not treat our
	// own write as an external change.
	if fi, err := os.Stat(s.filePath); err == nil {
		s.modTime = fi.ModTime()
		s.size = fi.Size()
	} else {
		s.modTime = time.Time{}
		s.size = 0
	}
	return nil
}

// makeDirs creates a directory if it does not exist.
func makeDirs(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return nil
}
