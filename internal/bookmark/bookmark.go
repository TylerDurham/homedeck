// Package bookmark defines the bookmark domain model.
package bookmark

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"sort"
	"strings"
)

// allowedIconExts is the set of icon file formats the app is willing to serve.
var allowedIconExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".svg":  true,
	".ico":  true,
	".webp": true,
}

// staticIconPath is the URL prefix serving the icon directory.
const staticIconPath = "/static/icons/"

// defaultIcon is used when a bookmark has no usable icon.
const defaultIcon = staticIconPath + "globe.svg"

// DefaultCategory groups bookmarks that do not declare one.
const DefaultCategory = "Other"

// Bookmark is a single link with metadata.
type Bookmark struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	CategoryID  string `json:"category_id"`
}

// Category is a named grouping for bookmarks.
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Grouped is one category and the bookmarks that belong to it.
type Grouped struct {
	Category  string     `json:"category"`
	Bookmarks []Bookmark `json:"bookmarks"`
}

// Validate checks the bookmark and returns an error describing the first
// problem found.
func (b Bookmark) Validate() error {
	if strings.TrimSpace(b.URL) == "" {
		return errors.New("validation: url is required")
	}
	u, err := url.Parse(b.URL)
	if err != nil {
		return fmt.Errorf("validation: parse url: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return errors.New("validation: url must include a scheme and a host")
	}
	if !validURLSchemes[u.Scheme] {
		return fmt.Errorf("validation: url scheme %q is not allowed (http and https only)", u.Scheme)
	}

	if _, ok := safeIconName(b.Icon); !ok {
		return errors.New("validation: icon must be a supported image file (png, jpg, jpeg, gif, svg, ico, webp)")
	}

	return nil
}

// validURLSchemes restrict the URL schemes a bookmark may use.
var validURLSchemes = map[string]bool{
	"http":  true,
	"https": true,
}

// IconPath returns the public URL of the icon for this bookmark.
//
// The returned path is always rooted at the icons directory: a name containing a
// path separator or a ".." segment is rejected and the default icon is used
// instead, so a crafted value can never escape the directory or yield an
// invalid URL.
func (b Bookmark) IconPath() string {
	name, ok := safeIconName(b.Icon)
	if !ok {
		return defaultIcon
	}
	return staticIconPath + strings.ToLower(name)
}

// safeIconName cleans an icon name and reports whether it is safe to serve.
func safeIconName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}

	// Reject control characters and anything that is not a plain filename.
	if strings.ContainsAny(name, `/\`) {
		return "", false
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return "", false
		}
	}

	// A leading dot turns the file into a dotfile, which is not a valid icon.
	if strings.HasPrefix(name, ".") {
		return "", false
	}

	// Reject ".." anywhere, and percent-encoded traversal sequences such as
	// %2e%2e%2f, which a browser would decode into a path separator.
	if name == "." || name == ".." || strings.Contains(name, "..") {
		return "", false
	}
	if strings.Contains(strings.ToLower(name), "%") {
		return "", false
	}

	ext := strings.ToLower(path.Ext(name))
	if !allowedIconExts[ext] {
		return "", false
	}
	return name, true
}

// Sort orders bookmarks for display, keeping earlier entries first on ties.
func Sort(bookmarks []Bookmark) {
	sort.SliceStable(bookmarks, func(i, j int) bool {
		if bookmarks[i].Title == bookmarks[j].Title {
			return bookmarks[i].ID < bookmarks[j].ID
		}
		return bookmarks[i].Title < bookmarks[j].Title
	})
}

// CategoryOf returns the category a bookmark belongs to, falling back to
// DefaultCategory when none is set. The returned name is normalized, so
// "Media" and "media" are one group.
func CategoryOf(b Bookmark) string {
	if c := NormalizeCategory(b.CategoryID); c != "" {
		return c
	}
	return DefaultCategory
}

// NormalizeCategory canonicalizes a category name: it trims and collapses
// whitespace, and lowercases the result, so "Media", " media " and "MEDIA"
// are treated as one group.
//
// The returned name is the canonical form, so it is also what is displayed.
func NormalizeCategory(raw string) string {
	c := strings.Join(strings.Fields(raw), " ")
	if c == "" {
		return ""
	}
	return strings.ToLower(c)
}

// GroupByCategory sorts bookmarks and returns them grouped by category.
//
// Within a group, bookmarks keep the order produced by Sort. Groups are ordered
// alphabetically, except that DefaultCategory is always placed last, so an
// uncategorized bookmark never interrupts an otherwise named list.
//
// categoryMap maps category IDs to display names.
func GroupByCategory(bookmarks []Bookmark, categoryMap map[string]string) []Grouped {
	sorted := make([]Bookmark, len(bookmarks))
	copy(sorted, bookmarks)
	Sort(sorted)

	// Collect the distinct categories, then order them case-insensitively so
	// "Media" and "media" read as one list.
	set := make(map[string]bool)
	for _, b := range sorted {
		catID := b.CategoryID
		if catID == "" {
			catID = DefaultCategory
		}
		set[catID] = true
	}

	names := make([]string, 0, len(set))
	for catID := range set {
		displayName, ok := categoryMap[catID]
		if !ok {
			displayName = catID
		}
		names = append(names, displayName)
	}
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})

	// Move the default group to the end, so an uncategorized bookmark is
	// never the first heading on the page.
	if i := slices.Index(names, DefaultCategory); i >= 0 && i != len(names)-1 {
		names = append(slices.Delete(names, i, i+1), DefaultCategory)
	}

	groups := make([]Grouped, 0, len(names))
	for _, displayName := range names {
		groups = append(groups, Grouped{
			Category: displayName,
			Bookmarks: filters(sorted, func(b Bookmark) bool {
				catID := b.CategoryID
				if catID == "" {
					catID = DefaultCategory
				}
				name, ok := categoryMap[catID]
				if !ok {
					name = catID
				}
				return name == displayName
			}),
		})
	}
	return groups
}

// filters returns the elements of s for which keep returns true, preserving order.
func filters(s []Bookmark, keep func(Bookmark) bool) []Bookmark {
	out := make([]Bookmark, 0, len(s))
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}
