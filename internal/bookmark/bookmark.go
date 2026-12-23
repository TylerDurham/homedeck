// Package bookmark defines the bookmark domain model.
package bookmark

import (
	"errors"
	"fmt"
	"net/url"
	"path"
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

// Bookmark is a single link with metadata.
type Bookmark struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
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
