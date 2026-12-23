package bookmark

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		icon    string
		wantErr bool
	}{
		{"valid", "https://example.com", "icon.png", false},
		{"valid scheme", "http://example.com", "icon.jpg", false},
		{"missing scheme", "example.com", "icon.png", true},
		{"missing path", "https://example.com", "icon.png", false},
		{"uppercase scheme", "HTTPS://EXAMPLE.COM", "icon.png", false},
		{"empty url", "", "icon.png", true},
		{"missing icon", "https://example.com", "", true},
		{"2-letter icon", "https://example.com", "ab", true},
		{"command-in-icon", "https://example.com", "icon.png;rm -rf /", true},
		{"double extension", "https://example.com", "icon.png.exe", true},
		{"missing extension", "https://example.com", "icon", true},
		{"embedded tab", "https://ex\nample.com", "icon.png", true},
		{"embedded newline", "https://example.com\n", "icon.png", true},
		{"cr in icon", "https://example.com", "icon\r.png", true},
		{"empty icon", "https://example.com", " ", true},
		{"traversal icon", "https://example.com", "../static/icon.png", true},
		{"absolute icon", "https://example.com", "/etc/passwd", true},
		{"windows path", "https://example.com", `C:\icon.png`, true},
		{"dotfile", "https://example.com", ".hidden.png", true},
		{"non-icon extension", "https://example.com", "icon.php", true},
		{"icon without dot", "https://example.com", "icon", true},
		{"leading dot", "https://example.com", ".png", true},
		{"spaces in name", "https://example.com", "my icon.png", false},
		{"mixed case", "https://example.com", "ICON.PNG", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := Bookmark{URL: tt.url, Icon: tt.icon}
			err := b.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateScheme(t *testing.T) {
	b := Bookmark{URL: "ftp://example.com", Icon: "icon.png"}
	if err := b.Validate(); err != nil {
		want := "ftp://example.com"
		if b.URL != want {
			t.Errorf("got URL %q, want %q", b.URL, want)
		}
	}
}

func TestIconPath(t *testing.T) {
	tests := []struct {
		name     string
		icon     string
		expected string
	}{
		{"plain", "icon.png", "/static/icons/icon.png"},
		{"mixed case", "Icon.PNG", "/static/icons/icon.png"},
		{"extension", "icon.ICO", "/static/icons/icon.ico"},
		{"traversal", "../secret.png", "/static/icons/globe.svg"},
		{"absolute", "/etc/passwd", "/static/icons/globe.svg"},
		{"backslash", `sub\icon.svg`, "/static/icons/globe.svg"},
		{"dotdot", "..icon.png", "/static/icons/globe.svg"},
		{"dot prefix", ".png", "/static/icons/globe.svg"},
		{"empty", "", "/static/icons/globe.svg"},
		{"bad extension", "icon.php", "/static/icons/globe.svg"},
		{"double extension", "icon.png.exe", "/static/icons/globe.svg"},
		{"nested path", "sub/dir/icon.png", "/static/icons/globe.svg"},
		{"windows path", `C:\icon.png`, "/static/icons/globe.svg"},
		{"url traversal", "../static/icon.png", "/static/icons/globe.svg"},
		{"encoded traversal", "%2e%2e%2ficon.png", "/static/icons/globe.svg"},
		{"double-encoded", "..%252ficon.png", "/static/icons/globe.svg"},
		{"nul byte", "icon\x00.png", "/static/icons/globe.svg"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := Bookmark{Icon: tt.icon}
			got := b.IconPath()
			if got != tt.expected {
				t.Errorf("IconPath() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestIconPathNeverEscapesRoot(t *testing.T) {
	malicious := []string{
		"../../../../etc/passwd",
		"..\\..\\..\\etc\\passwd",
		"....//....//etc/passwd",
		"/absolute/path.png",
		"icon.exe",
		"icon.svg.exe",
	}

	for _, name := range malicious {
		b := Bookmark{Icon: name}
		got := b.IconPath()

		if got != defaultIcon {
			t.Errorf("icon %q should fall back to default, got %q", name, got)
		}
		if !strings.HasPrefix(got, "/static/icons/") {
			t.Errorf("icon %q escapes root: %q", name, got)
		}
	}
}

func TestSort(t *testing.T) {
	bookmarks := []Bookmark{
		{ID: "b", Title: "beta"},
		{ID: "a", Title: "alpha"},
		{ID: "c", Title: "alpha"},
	}

	Sort(bookmarks)

	if bookmarks[0].ID != "a" || bookmarks[1].ID != "c" {
		t.Fatalf("expected alpha entries first, got %v %v", bookmarks[0].ID, bookmarks[1].ID)
	}
	if bookmarks[2].ID != "b" {
		t.Errorf("expected beta last, got %q", bookmarks[2].ID)
	}
}
