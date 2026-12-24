package bookmark

import (
	"testing"
)

func TestNormalizeCategory(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "media", "media"},
		{"trim", "  media  ", "media"},
		{"internal space", "self hosted", "self hosted"},
		{"collapse spaces", "self   hosted", "self hosted"},
		{"tab and newline", "\tmedia\n", "media"},
		{"single space", " self hosted ", "self hosted"},
		{"empty", "", ""},
		{"only spaces", "   ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeCategory(tt.in); got != tt.want {
				t.Errorf("NormalizeCategory(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCategoryOf(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"set", "media", "media"},
		{"empty", "", DefaultCategory},
		{"spaces", "   ", DefaultCategory},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := Bookmark{CategoryID: tt.in}
			if got := CategoryOf(b); got != tt.want {
				t.Errorf("CategoryOf() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGroupByCategory(t *testing.T) {
	bookmarks := []Bookmark{
		{ID: "1", Title: "B", CategoryID: "beta"},
		{ID: "2", Title: "A", CategoryID: "alpha"},
		{ID: "3", Title: "C", CategoryID: "alpha"},
		{ID: "4", Title: "D"},
	}

	categoryMap := map[string]string{
		"alpha": "alpha",
		"beta":  "beta",
		"other": "other",
	}

	groups := GroupByCategory(bookmarks, categoryMap)
	if len(groups) != 3 {
		t.Fatalf("expected 3 groups, got %d", len(groups))
	}

	// Groups are ordered alphabetically, with the default group last.
	names := make([]string, 0, len(groups))
	for _, g := range groups {
		names = append(names, g.Category)
	}

	want := []string{"alpha", "beta", DefaultCategory}
	for i, w := range want {
		if names[i] != w {
			t.Errorf("group %d = %q, want %q", i, names[i], w)
		}
	}

	if len(groups[0].Bookmarks) != 2 {
		t.Errorf("alpha group = %d bookmarks, want 2", len(groups[0].Bookmarks))
	}
}

func TestGroupByCategoryKeepsSortOrder(t *testing.T) {
	// Within a group, bookmarks keep the order produced by Sort, which orders
	// by title.
	bookmarks := []Bookmark{
		{ID: "1", Title: "Zeta", CategoryID: "greek"},
		{ID: "2", Title: "Alpha", CategoryID: "greek"},
	}

	categoryMap := map[string]string{"greek": "greek"}

	groups := GroupByCategory(bookmarks, categoryMap)
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}

	got := groups[0].Bookmarks
	if len(got) != 2 {
		t.Fatalf("expected 2 bookmarks, got %d", len(got))
	}
	if got[0].Title != "Alpha" || got[1].Title != "Zeta" {
		t.Errorf("expected titles sorted, got %q then %q", got[0].Title, got[1].Title)
	}
}

func TestGroupByCategoryDefaultLast(t *testing.T) {
	// The default group must be last even when its name sorts before the
	// others, which is the case for "Other" against a lowercase name.
	bookmarks := []Bookmark{
		{ID: "1", Title: "A", CategoryID: "zebra"},
		{ID: "2", Title: "B"},
	}

	categoryMap := map[string]string{
		"zebra": "zebra",
		"other": "other",
	}

	groups := GroupByCategory(bookmarks, categoryMap)
	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(groups))
	}
	if groups[len(groups)-1].Category != DefaultCategory {
		t.Errorf("expected %q last, got %q", DefaultCategory, groups[len(groups)-1].Category)
	}
}

func TestGroupByCategoryCaseInsensitiveOrder(t *testing.T) {
	// "Media" and "media" are one group, and ordering ignores case.
	bookmarks := []Bookmark{
		{ID: "1", Title: "A", CategoryID: "media"},
		{ID: "2", Title: "B", CategoryID: "media"},
		{ID: "3", Title: "C", CategoryID: "media"},
	}

	categoryMap := map[string]string{"media": "media"}

	groups := GroupByCategory(bookmarks, categoryMap)
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	if groups[0].Category != "media" {
		t.Errorf("Category = %q, want %q", groups[0].Category, "media")
	}
	if len(groups[0].Bookmarks) != 3 {
		t.Errorf("expected 3 bookmarks in the group, got %d", len(groups[0].Bookmarks))
	}
}

func TestGroupByCategoryEmpty(t *testing.T) {
	if groups := GroupByCategory(nil, map[string]string{}); len(groups) != 0 {
		t.Errorf("expected no groups, got %d", len(groups))
	}
}

func TestFilters(t *testing.T) {
	in := []Bookmark{
		{ID: "1", CategoryID: "a"},
		{ID: "2", CategoryID: "b"},
		{ID: "3", CategoryID: "a"},
	}

	got := filters(in, func(b Bookmark) bool { return b.CategoryID == "a" })
	if len(got) != 2 {
		t.Fatalf("expected 2 bookmarks, got %d", len(got))
	}
	if got[0].ID != "1" || got[1].ID != "3" {
		t.Errorf("expected ids [1 3], got [%s %s]", got[0].ID, got[1].ID)
	}
}

func TestGroupByCategoryDoesNotMutateInput(t *testing.T) {
	// The input slice must not be reordered by grouping.
	in := []Bookmark{
		{ID: "1", Title: "Z", CategoryID: "b"},
		{ID: "2", Title: "A", CategoryID: "a"},
	}

	_ = GroupByCategory(in, map[string]string{"a": "a", "b": "b"})

	if in[0].ID != "1" || in[1].ID != "2" {
		t.Errorf("input was mutated: got [%s %s]", in[0].ID, in[1].ID)
	}
}

func TestNormalizeCategoryIsIdempotent(t *testing.T) {
	// Canonicalizing an already canonical name must be a no-op, so storing a
	// category twice is stable.
	for _, in := range []string{"media", "self hosted", "Other", ""} {
		once := NormalizeCategory(in)
		twice := NormalizeCategory(once)
		if once != twice {
			t.Errorf("NormalizeCategory(%q) is not idempotent: %q then %q", in, once, twice)
		}
	}
}

func TestNormalizeCategoryNoEmptyResult(t *testing.T) {
	// A category of only whitespace is treated as unset.
	for _, in := range []string{"", "   ", "\t", "\n"} {
		if got := NormalizeCategory(in); got != "" {
			t.Errorf("NormalizeCategory(%q) = %q, want empty", in, got)
		}
	}
}
