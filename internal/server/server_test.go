package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TylerDurham/homedeck/internal/bookmark"
	"github.com/TylerDurham/homedeck/internal/config"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()

	dir := t.TempDir()
	staticDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(staticDir, "icons"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	cfg := config.Config{
		Host:      "127.0.0.1",
		Port:      0,
		LogLevel:  "error",
		StaticDir: staticDir,
		StoreFile: filepath.Join(dir, "bookmarks.json"),
	}

	srv, err := New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv
}

// seed inserts a bookmark through the server's own store, so the in-memory
// state and the on-disk file stay in sync.
func seed(t *testing.T, srv *Server, bk bookmark.Bookmark) bookmark.Bookmark {
	t.Helper()

	st, err := srv.store.Upsert(bk)
	if err != nil {
		t.Fatalf("seed upsert: %v", err)
	}
	return st
}

func TestRouterHealth(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", body["status"])
	}
}

func TestRouterMethodNotAllowed(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	rec := httptest.NewRecorder()

	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestRouterUnknownRoute(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/nope", nil)
	rec := httptest.NewRecorder()

	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestRouterListBookmarks(t *testing.T) {
	srv := newTestServer(t)

	seed(t, srv, bookmark.Bookmark{
		URL:         "https://example.com",
		Title:       "Example",
		Description: "A test bookmark",
		Icon:        "icon.png",
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/bookmarks", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body struct {
		Bookmarks []bookmark.Bookmark `json:"bookmarks"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body.Bookmarks) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(body.Bookmarks))
	}
	if body.Bookmarks[0].URL != "https://example.com" {
		t.Errorf("URL = %q", body.Bookmarks[0].URL)
	}
}

func TestRouterGetBookmark(t *testing.T) {
	srv := newTestServer(t)

	bk := seed(t, srv, bookmark.Bookmark{
		URL:   "https://example.com",
		Title: "Example",
		Icon:  "icon.png",
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/bookmarks/"+bk.ID, nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body struct {
		Bookmark bookmark.Bookmark `json:"bookmark"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Bookmark.ID != bk.ID {
		t.Errorf("ID = %q, want %q", body.Bookmark.ID, bk.ID)
	}
}

func TestRouterGetBookmarkMissing(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/bookmarks/does-not-exist", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["error"] == "" {
		t.Fatal("expected an error message")
	}
}

func TestRouterGetBookmarkTrailing(t *testing.T) {
	srv := newTestServer(t)

	// "/api/v1/bookmarks/" with no ID should not be a valid route.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/bookmarks/", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 404 or 405, got %d", rec.Code)
	}
}

func TestRouterIndex(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "homedeck") {
		t.Error("expected the page to mention homedeck")
	}
}

func TestRouterIndexRendersBookmarks(t *testing.T) {
	srv := newTestServer(t)

	seed(t, srv, bookmark.Bookmark{
		URL:   "https://example.com",
		Title: "Example Site",
		Icon:  "icon.png",
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "Example Site") {
		t.Error("expected the bookmark title in the page")
	}
	if !strings.Contains(body, "/static/icons/icon.png") {
		t.Error("expected the icon path in the page")
	}
}

func TestRouterAdminPage(t *testing.T) {
	srv := newTestServer(t)

	seed(t, srv, bookmark.Bookmark{
		URL:        "https://example.com",
		Title:      "Example Site",
		Icon:       "icon.png",
		CategoryID: "Reference",
	})

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "Example Site") {
		t.Error("expected the bookmark title in the page")
	}
	// The page must offer the add form, plus the update and delete routes.
	for _, want := range []string{
		`action="/admin/bookmarks"`,
		`action="/admin/bookmarks/`,
		"/delete",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("expected the page to contain %q", want)
		}
	}
}

func TestRouterAdminEditForm(t *testing.T) {
	srv := newTestServer(t)

	bk := seed(t, srv, bookmark.Bookmark{
		URL:   "https://example.com",
		Title: "Example Site",
		Icon:  "icon.png",
	})

	req := httptest.NewRequest(http.MethodGet, "/admin?edit="+bk.ID, nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `action="/admin/bookmarks/`+bk.ID+`"`) {
		t.Error("expected an edit form posting to the bookmark's update route")
	}
	if !strings.Contains(body, `value="https://example.com"`) {
		t.Error("expected the edit form to be prefilled with the URL")
	}
}

func TestRouterAdminCreateBookmark(t *testing.T) {
	srv := newTestServer(t)

	form := url.Values{
		"url":         {"https://example.com"},
		"title":       {"Example"},
		"description": {"A test bookmark"},
		"icon":        {"icon.png"},
		"category":    {"Reference"},
	}

	req := httptest.NewRequest(http.MethodPost, "/admin/bookmarks", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303, got %d (body %q)", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/admin" {
		t.Errorf("Location = %q, want /admin", loc)
	}

	got := srv.store.All()
	if len(got) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(got))
	}
	if got[0].URL != "https://example.com" || got[0].CategoryID != "reference" {
		t.Errorf("stored bookmark = %+v", got[0])
	}
}

func TestRouterAdminCreateInvalid(t *testing.T) {
	srv := newTestServer(t)

	form := url.Values{"url": {"ftp://example.com"}, "title": {"Bad"}, "icon": {"icon.png"}}

	req := httptest.NewRequest(http.MethodPost, "/admin/bookmarks", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "could not add bookmark") {
		t.Error("expected the error to be shown on the page")
	}
	if got := len(srv.store.All()); got != 0 {
		t.Errorf("expected nothing stored, got %d", got)
	}
}

func TestRouterAdminUpdateBookmark(t *testing.T) {
	srv := newTestServer(t)

	bk := seed(t, srv, bookmark.Bookmark{
		URL:   "https://example.com",
		Title: "Old Title",
		Icon:  "icon.png",
	})

	form := url.Values{
		"url":      {"https://example.com"},
		"title":    {"New Title"},
		"icon":     {"icon.png"},
		"category": {"Docs"},
	}

	req := httptest.NewRequest(http.MethodPost, "/admin/bookmarks/"+bk.ID, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303, got %d (body %q)", rec.Code, rec.Body.String())
	}

	got, ok := srv.store.Get(bk.ID)
	if !ok {
		t.Fatal("expected the bookmark to still exist")
	}
	if got.Title != "New Title" {
		t.Errorf("Title = %q, want %q", got.Title, "New Title")
	}
	if got.CategoryID != "docs" {
		t.Errorf("CategoryID = %q, want %q", got.CategoryID, "docs")
	}
}

func TestRouterAdminDeleteBookmark(t *testing.T) {
	srv := newTestServer(t)

	bk := seed(t, srv, bookmark.Bookmark{
		URL:   "https://example.com",
		Title: "Example",
		Icon:  "icon.png",
	})

	req := httptest.NewRequest(http.MethodPost, "/admin/bookmarks/"+bk.ID+"/delete", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303, got %d (body %q)", rec.Code, rec.Body.String())
	}
	if got := len(srv.store.All()); got != 0 {
		t.Fatalf("expected the bookmark to be deleted, %d left", got)
	}
}

func TestRouterAdminDeleteMissing(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/admin/bookmarks/nope/delete", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestRouterAdminUnknownAction(t *testing.T) {
	srv := newTestServer(t)

	bk := seed(t, srv, bookmark.Bookmark{URL: "https://example.com", Title: "Example", Icon: "icon.png"})

	req := httptest.NewRequest(http.MethodPost, "/admin/bookmarks/"+bk.ID+"/frobnicate", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestRouterAdminRequiresPOST(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/admin/bookmarks", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestRouterIndexLinksToAdmin(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), `href="/admin"`) {
		t.Error("expected the index page to link to /admin")
	}
}

func TestRouterVersion(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	rec := httptest.NewRecorder()
	srv.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if _, ok := body["version"]; !ok {
		t.Error("expected the response to include a version field")
	}
	if _, ok := body["go"]; !ok {
		t.Error("expected the response to include a go field")
	}
}
