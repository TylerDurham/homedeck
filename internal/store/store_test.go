package store

import (
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/TylerDurham/homedeck/internal/bookmark"
)

func tempSQLiteStore(t *testing.T) *SQLiteStore {
	t.Helper()

	path := filepath.Join(t.TempDir(), "bookmarks.db")

	st, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	return st
}

func TestNewMissingPath(t *testing.T) {
	if _, err := NewSQLite(""); err == nil {
		t.Fatal("expected an error for an empty path")
	}
}

func TestLoadMissingFile(t *testing.T) {
	st := tempSQLiteStore(t)

	if got := st.All(); len(got) != 0 {
		t.Fatalf("expected no bookmarks, got %d", len(got))
	}
}

func TestUpsertAndGet(t *testing.T) {
	st := tempSQLiteStore(t)

	bk, err := st.Upsert(bookmark.Bookmark{
		URL:   "https://example.com",
		Title: "Example",
		Icon:  "icon.png",
	})
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if bk.ID == "" {
		t.Fatal("expected an ID to be assigned")
	}

	got, ok := st.Get(bk.ID)
	if !ok {
		t.Fatal("expected the bookmark to be found")
	}
	if got.URL != "https://example.com" {
		t.Errorf("URL = %q, want %q", got.URL, "https://example.com")
	}
}

func TestUpsertReplacesOnURL(t *testing.T) {
	st := tempSQLiteStore(t)

	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "First", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	updated, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Second", Icon: "icon.png"})
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	if updated.Title != "Second" {
		t.Errorf("Title = %q, want %q", updated.Title, "Second")
	}

	got := st.All()
	if len(got) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(got))
	}
	if got[0].Title != "Second" {
		t.Errorf("Title = %q, want %q", got[0].Title, "Second")
	}
}

func TestUpsertRejectsInvalid(t *testing.T) {
	st := tempSQLiteStore(t)

	tests := []struct {
		name string
		bk   bookmark.Bookmark
	}{
		{"missing url", bookmark.Bookmark{Title: "no url", Icon: "icon.png"}},
		{"missing icon", bookmark.Bookmark{URL: "https://example.com"}},
		{"bad scheme", bookmark.Bookmark{URL: "ftp://example.com", Icon: "icon.png"}},
		{"traversal icon", bookmark.Bookmark{URL: "https://example.com", Icon: "../evil.png"}},
		{"bad icon", bookmark.Bookmark{URL: "https://example.com", Icon: "icon.php"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := st.Upsert(tt.bk); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.db")

	st, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Persisted", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// A second store over the same file must see the written data.
	reloaded, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}

	got := reloaded.All()
	if len(got) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(got))
	}
	if got[0].Title != "Persisted" {
		t.Errorf("Title = %q, want %q", got[0].Title, "Persisted")
	}
}

func TestWriteCreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "bookmarks.db")

	st, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Test", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected file to exist: %v", err)
	}

	// The intermediate directory must have been created.
	if fi, err := os.Stat(filepath.Dir(path)); err != nil {
		t.Fatalf("expected directory to exist: %v", err)
	} else if !fi.IsDir() {
		t.Fatal("expected a directory")
	}
}

func TestStoreIsExclusive(t *testing.T) {
	st := tempSQLiteStore(t)

	const n = 50
	var wg sync.WaitGroup
	wg.Add(n)

	for i := range n {
		go func(i int) {
			defer wg.Done()
			// A distinct URL per goroutine, so the writes do not dedupe.
			if _, err := st.Upsert(bookmark.Bookmark{
				URL:   "https://example.com/" + strconv.Itoa(i),
				Title: "Concurrent",
				Icon:  "icon.png",
			}); err != nil {
				t.Errorf("Upsert: %v", err)
			}
		}(i)
	}

	wg.Wait()

	if got := len(st.All()); got != n {
		t.Fatalf("expected %d bookmarks, got %d", n, got)
	}
}

func TestGetMissing(t *testing.T) {
	st := tempSQLiteStore(t)

	if _, ok := st.Get("nonexistent"); ok {
		t.Fatal("expected false for a missing bookmark")
	}
}

func TestDelete(t *testing.T) {
	st := tempSQLiteStore(t)

	bk, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Example", Icon: "icon.png"})
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	deleted, err := st.Delete(bk.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !deleted {
		t.Fatal("expected the bookmark to be deleted")
	}

	if got := st.All(); len(got) != 0 {
		t.Fatalf("expected no bookmarks left, got %d", len(got))
	}
}

func TestDeleteMissing(t *testing.T) {
	st := tempSQLiteStore(t)

	deleted, err := st.Delete("nonexistent")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if deleted {
		t.Fatal("expected false for a missing bookmark")
	}
}

func TestDeleteEmptyID(t *testing.T) {
	st := tempSQLiteStore(t)

	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Example", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	deleted, err := st.Delete("")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if deleted {
		t.Fatal("expected false for an empty ID")
	}
	if got := len(st.All()); got != 1 {
		t.Fatalf("expected the bookmark to be kept, got %d", got)
	}
}

func TestAllReturnsACopy(t *testing.T) {
	st := tempSQLiteStore(t)

	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Original", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	got := st.All()
	if len(got) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(got))
	}

	// Mutating the returned slice must not affect the store.
	got[0].Title = "Mutated"

	again := st.All()
	if again[0].Title != "Original" {
		t.Errorf("Title = %q, want %q", again[0].Title, "Original")
	}
}
