package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TylerDurham/homedeck/internal/bookmark"
)

// writeRaw writes a raw JSON document to the store file, simulating an
// external edit such as saving the file in an editor.
func writeRaw(t *testing.T, path, body string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write raw: %v", err)
	}
	// Force the mtime forward so the change is detected even on filesystems
	// with coarse timestamp granularity.
	now := time.Now()
	if err := os.Chtimes(path, now, now); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
}

func TestAllPicksUpExternalEdit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}
	if got := st.All(); len(got) != 0 {
		t.Fatalf("expected no bookmarks, got %d", len(got))
	}

	writeRaw(t, path, `[
		{"id":"a","url":"https://a.example","title":"Alpha","icon":"icon.png"}
	]`)

	got := st.All()
	if len(got) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(got))
	}
	if got[0].Title != "Alpha" {
		t.Errorf("Title = %q, want %q", got[0].Title, "Alpha")
	}
}

func TestAllPicksUpExternalDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}
	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Example", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// An externally removed document must be seen as an empty board.
	writeRaw(t, path, `[]`)

	if got := st.All(); len(got) != 0 {
		t.Fatalf("expected no bookmarks, got %d", len(got))
	}
}

func TestAllRecoversFromMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}
	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Example", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatalf("remove: %v", err)
	}

	// A deleted file is treated as an empty board, not an error.
	if got := st.All(); len(got) != 0 {
		t.Fatalf("expected no bookmarks, got %d", len(got))
	}
}

func TestAllIgnoresInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}
	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Example", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// A corrupt document must not clobber the in-memory state.
	writeRaw(t, path, `{not json`)

	got := st.All()
	if len(got) != 1 {
		t.Fatalf("expected the last good state, got %d bookmarks", len(got))
	}
	if got[0].Title != "Example" {
		t.Errorf("Title = %q, want %q", got[0].Title, "Example")
	}
}

func TestAllSortsAfterReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}

	// Written out of order on disk; the store must sort on read.
	writeRaw(t, path, `[
		{"id":"c","url":"https://c.example","title":"Charlie","icon":"icon.png"},
		{"id":"a","url":"https://a.example","title":"Alpha","icon":"icon.png"}
	]`)

	got := st.All()
	if len(got) != 2 {
		t.Fatalf("expected 2 bookmarks, got %d", len(got))
	}
	if got[0].Title != "Alpha" || got[1].Title != "Charlie" {
		t.Errorf("expected sorted titles, got %q then %q", got[0].Title, got[1].Title)
	}
}

func TestEmptyFileIsNotAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}

	// An empty file is a valid, empty board.
	writeRaw(t, path, ``)

	if got := st.All(); len(got) != 0 {
		t.Fatalf("expected no bookmarks, got %d", len(got))
	}
}

func TestGetSeesExternalEdit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}

	writeRaw(t, path, `[
		{"id":"a","url":"https://a.example","title":"Alpha","icon":"icon.png"}
	]`)

	got, ok := st.Get("a")
	if !ok {
		t.Fatal("expected the bookmark to be found")
	}
	if got.Title != "Alpha" {
		t.Errorf("Title = %q, want %q", got.Title, "Alpha")
	}
}

func TestWriteIsReflectedOnNextRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}

	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Example", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// A write through the store must not be mistaken for an external change
	// that needs reloading.
	got := st.All()
	if len(got) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(got))
	}
}

func TestExternalEditDoesNotDuplicate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}

	writeRaw(t, path, `[
		{"id":"a","url":"https://a.example","title":"Alpha","icon":"icon.png"}
	]`)
	writeRaw(t, path, `[
		{"id":"a","url":"https://a.example","title":"Alpha","icon":"icon.png"}
	]`)

	// The same document written twice is still one bookmark.
	if got := len(st.All()); got != 1 {
		t.Fatalf("expected 1 bookmark, got %d", got)
	}
}

func TestLegacyFileIsIgnored(t *testing.T) {
	dir := t.TempDir()
	primary := filepath.Join(dir, "bookmarks.json")
	legacy := filepath.Join(dir, "legacy.json")

	writeRaw(t, legacy, `[
		{"id":"legacy","url":"https://legacy.example","title":"Legacy","icon":"icon.png"}
	]`)

	st, err := NewJSON(primary, WithLegacyFile(legacy))
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}

	// The legacy file is only a fallback when the primary is missing.
	got := st.All()
	if len(got) != 0 {
		t.Fatalf("expected no bookmarks, got %d", len(got))
	}
}

func TestStoreDoesNotLeakTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}
	if _, err := st.Upsert(bookmark.Bookmark{URL: "https://example.com", Title: "Example", Icon: "icon.png"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	for _, e := range entries {
		if e.Name() != "bookmarks.json" {
			t.Errorf("unexpected leftover file in the store dir: %s", e.Name())
		}
	}
}

func TestRoundTripPreservesAllFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bookmarks.json")

	st, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}

	in := bookmark.Bookmark{
		URL:         "https://example.com",
		Title:       "Example",
		Description: "a description",
		Icon:        "icon.png",
	}

	out, err := st.Upsert(in)
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if out.ID == "" {
		t.Fatal("expected an ID to be assigned")
	}

	reloaded, err := NewJSON(path)
	if err != nil {
		t.Fatalf("NewJSON: %v", err)
	}

	got, ok := reloaded.Get(out.ID)
	if !ok {
		t.Fatal("expected the bookmark to be found")
	}

	if got.URL != in.URL {
		t.Errorf("URL = %q, want %q", got.URL, in.URL)
	}
	if got.Title != in.Title {
		t.Errorf("Title = %q, want %q", got.Title, in.Title)
	}
	if got.Description != in.Description {
		t.Errorf("Description = %q, want %q", got.Description, in.Description)
	}
	if got.Icon != in.Icon {
		t.Errorf("Icon = %q, want %q", got.Icon, in.Icon)
	}

	// The stored document must carry an ID.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	var docs []map[string]any
	if err := json.Unmarshal(raw, &docs); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(docs) != 1 {
		t.Fatalf("expected 1 stored document, got %d", len(docs))
	}
	if docs[0]["id"] != out.ID {
		t.Errorf("stored ID = %v, want %q", docs[0]["id"], out.ID)
	}
}
