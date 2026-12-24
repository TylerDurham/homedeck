// migrate reads bookmarks from a JSON file and writes them into a SQLite
// database, skipping any bookmarks whose URL already exists.
package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/TylerDurham/homedeck/internal/bookmark"
	"github.com/TylerDurham/homedeck/internal/store"
	_ "modernc.org/sqlite"
)

func main() {
	var fromPath, toPath string

	flag.StringVar(&fromPath, "from", "data/bookmarks.json", "path to the source JSON bookmarks file")
	flag.StringVar(&toPath, "to", "data/bookmarks.db", "path to the target SQLite database file")
	flag.Parse()

	bookmarks, err := readBookmarks(fromPath)
	if err != nil {
		log.Fatalf("read bookmarks: %v", err)
	}

	db, err := sql.Open("sqlite", toPath)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := store.Migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	migrated, skipped := migrate(db, bookmarks)

	fmt.Printf("Migration complete.\n")
	fmt.Printf("  Total in source:  %d\n", len(bookmarks))
	fmt.Printf("  Migrated:         %d\n", migrated)
	fmt.Printf("  Skipped (dup):    %d\n", skipped)
}

// readBookmarks reads and decodes a JSON bookmarks file.
func readBookmarks(path string) ([]bookmark.Bookmark, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var bookmarks []bookmark.Bookmark
	if err := json.NewDecoder(f).Decode(&bookmarks); err != nil {
		if err == io.EOF {
			return nil, nil
		}
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return bookmarks, nil
}

// migrate inserts bookmarks into the database, skipping duplicates by URL.
// It returns the number of bookmarks inserted and skipped.
func migrate(db *sql.DB, bookmarks []bookmark.Bookmark) (migrated, skipped int) {
	for _, bk := range bookmarks {
		if err := bk.Validate(); err != nil {
			fmt.Fprintf(os.Stderr, "skipping invalid bookmark %q: %v\n", bk.URL, err)
			skipped++
			continue
		}

		bk.CategoryID = bookmark.NormalizeCategory(bk.CategoryID)

		// Check if a bookmark with this URL already exists.
		var existingID string
		err := db.QueryRow("SELECT id FROM bookmarks WHERE url = ?", bk.URL).Scan(&existingID)
		if err == nil {
			// URL already exists — skip.
			skipped++
			continue
		}
		if err != sql.ErrNoRows {
			fmt.Fprintf(os.Stderr, "error checking %s: %v\n", bk.URL, err)
			skipped++
			continue
		}

		// Generate an ID if not provided.
		if strings.TrimSpace(bk.ID) == "" {
			bk.ID = newID()
		}

		_, err = db.Exec(
			"INSERT INTO bookmarks (id, url, title, description, icon, category_id) VALUES (?, ?, ?, ?, ?, ?)",
			bk.ID, bk.URL, bk.Title, bk.Description, bk.Icon, bk.CategoryID,
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error inserting %s: %v\n", bk.URL, err)
			skipped++
			continue
		}
		migrated++
	}
	return migrated, skipped
}

// newID returns a random, URL-safe identifier.
func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		log.Fatalf("generate ID: %v", err)
	}
	return hex.EncodeToString(b[:])
}
