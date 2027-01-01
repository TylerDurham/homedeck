// Package services provides a service layer for bookmark operations.
package services

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/TylerDurham/homedeck/internal/db"
)

// Bookmark represents a bookmark entity.
type Bookmark struct {
	ID           int64
	URL          string
	Title        string
	Description  string
	Icon         string
	CategoryID   int64
	CategoryName string
}

// CategoryGroup represents a category and its bookmarks in a deterministic order.
type CategoryGroup struct {
	CategoryID   int64
	CategoryName string
	SortOrder    int64
	Bookmarks    []Bookmark
}

// BookmarkGroup is an ordered slice of category groups.
type BookmarkGroup []CategoryGroup

// BookmarkService handles bookmark operations.
type BookmarkService struct {
	queries *db.Queries
}

// NewBookmarkService creates a new bookmark service.
func NewBookmarkService(queries *db.Queries) *BookmarkService {
	return &BookmarkService{queries: queries}
}

// List returns all bookmarks.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
func (s *BookmarkService) List(ctx context.Context) ([]Bookmark, error) {
	rows, err := s.queries.ListBookmarks(ctx)
	if err != nil {
		return nil, err
	}

	bookmarks := make([]Bookmark, len(rows))
	for i, row := range rows {
		bookmarks[i] = Bookmark{
			ID:           row.ID,
			URL:          row.Url,
			Title:        row.Title,
			Description:  row.Description,
			Icon:         row.Icon,
			CategoryID:   row.CategoryID,
			CategoryName: row.CategoryName,
		}
	}

	// bookmarks = make([]Bookmark, 0)

	return bookmarks, nil
}

// ListBookmarkCategories returns all bookmark categories in sort order.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
func (s *BookmarkService) ListBookmarkCategories(ctx context.Context) ([]db.BookmarkCategory, error) {
	return s.queries.ListBookmarkCategories(ctx)
}

// GroupBy groups bookmarks by category, returning them in sort order.
// The category list provides the ordering; bookmarks are already sorted by title.
//
// Parameters:
//   - categoryList: categories in desired sort order
//   - bookmarks: bookmarks to group (will be distributed into groups by CategoryID)
func (s *BookmarkService) GroupBy(categoryList []db.BookmarkCategory, bookmarks []Bookmark) BookmarkGroup {
	// Build a map from category ID to index in our result slice
	catIndex := make(map[int64]int)
	groups := make(BookmarkGroup, 0, len(categoryList))

	// Initialize groups in category sort order
	for _, cat := range categoryList {
		catIndex[cat.ID] = len(groups)
		groups = append(groups, CategoryGroup{
			CategoryID:   cat.ID,
			CategoryName: cat.Name,
			SortOrder:    cat.SortOrder,
			Bookmarks:    []Bookmark{},
		})
	}

	// Append bookmarks to their respective groups
	for _, b := range bookmarks {
		if idx, ok := catIndex[b.CategoryID]; ok {
			groups[idx].Bookmarks = append(groups[idx].Bookmarks, b)
		}
	}

	return groups
}

// Get returns a single bookmark by ID.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - id: bookmark ID to retrieve
func (s *BookmarkService) Get(ctx context.Context, id int64) (Bookmark, error) {
	row, err := s.queries.GetBookmark(ctx, id)
	if err != nil {
		return Bookmark{}, err
	}

	return Bookmark{
		ID:           row.ID,
		URL:          row.Url,
		Title:        row.Title,
		Description:  row.Description,
		Icon:         row.Icon,
		CategoryID:   row.CategoryID,
		CategoryName: row.CategoryName,
	}, nil
}

// GetByURL returns a bookmark by its URL.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - url: bookmark URL to search for
func (s *BookmarkService) GetByURL(ctx context.Context, url string) (Bookmark, error) {
	row, err := s.queries.GetBookmarkByURL(ctx, url)
	if err != nil {
		return Bookmark{}, err
	}

	return Bookmark{
		ID:           row.ID,
		URL:          row.Url,
		Title:        row.Title,
		Description:  row.Description,
		Icon:         row.Icon,
		CategoryID:   row.CategoryID,
		CategoryName: row.CategoryName,
	}, nil
}

// Create inserts a new bookmark and returns its generated ID. Any ID already
// set on bookmark is ignored.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - bookmark: bookmark data to insert (ID field is ignored)
func (s *BookmarkService) Create(ctx context.Context, bookmark Bookmark) (int64, error) {
	params := db.InsertBookmarkParams{
		Url:         bookmark.URL,
		Title:       bookmark.Title,
		Description: bookmark.Description,
		Icon:        bookmark.Icon,
		CategoryID:  bookmark.CategoryID,
	}

	return s.queries.InsertBookmark(ctx, params)
}

// Update updates an existing bookmark.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - bookmark: bookmark with updated fields (ID must be set)
func (s *BookmarkService) Update(ctx context.Context, bookmark Bookmark) error {
	params := db.UpdateBookmarkParams{
		ID:          bookmark.ID,
		Url:         bookmark.URL,
		Title:       bookmark.Title,
		Description: bookmark.Description,
		Icon:        bookmark.Icon,
		CategoryID:  bookmark.CategoryID,
	}

	return s.queries.UpdateBookmark(ctx, params)
}

// Delete removes a bookmark by ID.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - id: bookmark ID to delete
func (s *BookmarkService) Delete(ctx context.Context, id int64) error {
	return s.queries.DeleteBookmark(ctx, id)
}

// ImportResult holds the counts from an import operation.
type ImportResult struct {
	Imported int
	Skipped  int
}

// Import reads bookmarks from r in the given format ("json" or "csv"),
// resolves category names to IDs (creating categories as needed), and skips
// any bookmark whose URL already exists. Returns counts of imported and skipped.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - format: "json" or "csv"
//   - r: reader containing bookmark data
func (s *BookmarkService) ImportBookmarks(ctx context.Context, format string, r io.Reader) (ImportResult, error) {
	var bookmarks []Bookmark
	var err error

	switch format {
	case "json":
		bookmarks, err = importJSON(r)
	case "csv":
		bookmarks, err = importCSV(r)
	default:
		return ImportResult{}, fmt.Errorf("unknown import format: %s", format)
	}

	if err != nil {
		return ImportResult{}, err
	}

	return s.insertBookmarks(ctx, bookmarks)
}

// insertBookmarks inserts bookmarks, resolving category names and skipping duplicates.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - bookmarks: bookmarks to insert (CategoryName must be set, CategoryID will be resolved)
func (s *BookmarkService) insertBookmarks(ctx context.Context, bookmarks []Bookmark) (ImportResult, error) {
	var result ImportResult

	// Cache category lookups to avoid repeated queries
	catCache := make(map[string]int64)

	for _, b := range bookmarks {
		// Skip if URL already exists
		_, err := s.GetByURL(ctx, b.URL)
		if err == nil {
			result.Skipped++
			continue
		}

		// Resolve category name to ID
		catID, err := s.resolveCategory(ctx, b.CategoryName, catCache)
		if err != nil {
			return ImportResult{}, fmt.Errorf("resolving category %q: %w", b.CategoryName, err)
		}

		b.CategoryID = catID
		_, err = s.Create(ctx, b)
		if err != nil {
			return ImportResult{}, fmt.Errorf("creating bookmark %q: %w", b.URL, err)
		}
		result.Imported++
	}

	return result, nil
}

// resolveCategory finds or creates a category by name, caching results.
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - name: category name to find or create
//   - cache: map to cache category name->ID lookups
func (s *BookmarkService) resolveCategory(ctx context.Context, name string, cache map[string]int64) (int64, error) {
	if id, ok := cache[name]; ok {
		return id, nil
	}

	// Try to find existing category
	cat, err := s.queries.GetBookmarkCategoryByName(ctx, name)
	if err == nil {
		cache[name] = cat.ID
		return cat.ID, nil
	}

	// Create new category
	newCat, err := s.queries.CreateBookmarkCategory(ctx, name)
	if err != nil {
		return 0, err
	}

	cache[name] = newCat.ID
	return newCat.ID, nil
}

// importJSON parses a JSON array of bookmarks from the reader.
//
// Parameters:
//   - r: reader containing JSON bookmark array
func importJSON(r io.Reader) ([]Bookmark, error) {
	var bookmarks []Bookmark
	dec := json.NewDecoder(r)
	if err := dec.Decode(&bookmarks); err != nil {
		return nil, err
	}
	return bookmarks, nil
}

// importCSV parses CSV data with headers. Required columns: url, title, category_name.
// Optional columns: description, icon.
// Parameters:
//   - r: reader containing CSV data with header row
func importCSV(r io.Reader) ([]Bookmark, error) {
	reader := csv.NewReader(r)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV must have header and at least one data row")
	}

	// Find column indices
	header := records[0]
	colIdx := make(map[string]int)
	for i, col := range header {
		colIdx[strings.ToLower(col)] = i
	}

	required := []string{"url", "title", "category_name"}
	for _, req := range required {
		if _, ok := colIdx[req]; !ok {
			return nil, fmt.Errorf("CSV missing required column: %s", req)
		}
	}

	var bookmarks []Bookmark
	for _, record := range records[1:] {
		b := Bookmark{
			URL:          record[colIdx["url"]],
			Title:        record[colIdx["title"]],
			CategoryName: record[colIdx["category_name"]],
		}

		if idx, ok := colIdx["description"]; ok {
			b.Description = record[idx]
		}
		if idx, ok := colIdx["icon"]; ok {
			b.Icon = record[idx]
		}

		bookmarks = append(bookmarks, b)
	}

	return bookmarks, nil
}

// Export writes all bookmarks to w in the specified format ("json" or "csv").
//
// Parameters:
//   - ctx: context for cancellation and deadlines
//   - format: "json" or "csv"
//   - w: writer to receive the formatted output
func (s *BookmarkService) Export(ctx context.Context, format string, w io.Writer) error {
	bookmarks, err := s.List(ctx)
	if err != nil {
		return err
	}

	switch format {
	case "json":
		return exportJSON(bookmarks, w)
	case "csv":
		return exportCSV(bookmarks, w)
	default:
		return fmt.Errorf("unknown export format: %s", format)
	}
}

// exportJSON encodes bookmarks as a formatted JSON array.
//
// Parameters:
//   - bookmarks: bookmarks to encode
//   - w: writer to receive JSON output
func exportJSON(bookmarks []Bookmark, w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(bookmarks)
}

// exportCSV writes bookmarks as CSV with headers. Columns: id, url, title, description, icon, category_id, category_name.
//
// Parameters:
//   - bookmarks: bookmarks to export
//   - w: writer to receive CSV output
func exportCSV(bookmarks []Bookmark, w io.Writer) error {
	cw := csv.NewWriter(w)
	defer cw.Flush()

	header := []string{"id", "url", "title", "description", "icon", "category_id", "category_name"}
	if err := cw.Write(header); err != nil {
		return err
	}

	for _, b := range bookmarks {
		row := []string{
			strconv.FormatInt(b.ID, 10),
			b.URL,
			b.Title,
			b.Description,
			b.Icon,
			strconv.FormatInt(b.CategoryID, 10),
			b.CategoryName,
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}

	return nil
}
