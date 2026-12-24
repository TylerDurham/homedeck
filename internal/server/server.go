// Package server implements the HTTP server powering the homedeck web app.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/TylerDurham/homedeck/internal/bookmark"
	"github.com/TylerDurham/homedeck/internal/config"
	"github.com/TylerDurham/homedeck/internal/store"
)

// defaultTemplateDir returns the directory templates are loaded from.
//
// Templates are read from disk at startup, so edits show up on the next
// restart. The directory is resolved relative to the source file that
// declares this function, which keeps it working regardless of the process
// working directory.
func defaultTemplateDir() string {
	_, thisFile, _, ok := runtime.Caller(0)
	if ok && thisFile != "" {
		return filepath.Join(filepath.Dir(thisFile), "templates")
	}
	return "internal/server/templates"
}

// Server is the HTTP application server. It owns the lifecycle of the
// underlying *http.Server and exposes Start/Shutdown for the CLI to drive.
type Server struct {
	cfg    config.Config
	logger *slog.Logger
	srv    *http.Server
	tpl    *template.Template
	store  store.Store
}

// New constructs a Server from the supplied configuration without starting it.
func New(cfg config.Config, logger *slog.Logger) (*Server, error) {
	if logger == nil {
		return nil, errors.New("server: logger is required")
	}
	if strings.TrimSpace(cfg.Host) == "" {
		return nil, errors.New("server: host must not be empty")
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("server: config: %w", err)
	}

	tpl, err := loadTemplates(cfg.TemplateDir)
	if err != nil {
		return nil, fmt.Errorf("server: templates: %w", err)
	}

	st, err := store.New(cfg.StoreFile)
	if err != nil {
		return nil, fmt.Errorf("server: store: %w", err)
	}

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           nil, // assigned below
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      1 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}

	s := &Server{cfg: cfg, logger: logger, srv: srv, tpl: tpl, store: st}
	// Assign the router before returning so Start never serves an empty mux.
	s.srv.Handler = s.buildHandler()

	return s, nil
}

// buildHandler composes the application's routes with its middleware.
func (s *Server) buildHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /version", s.handleVersion)

	// Admin UI for managing bookmarks.
	mux.HandleFunc("GET /admin", s.handleAdmin)
	mux.HandleFunc("POST /admin/bookmarks", s.handleCreateBookmark)
	mux.HandleFunc("POST /admin/bookmarks/", s.handleAdminBookmark)

	// JSON API for bookmarks.
	mux.HandleFunc("GET /api/v1/bookmarks", s.handleListBookmarks)
	mux.HandleFunc("GET /api/v1/bookmarks/", s.handleGetBookmark)

	// Static assets, if the directory exists.
	if fi, err := os.Stat(s.cfg.StaticDir); err == nil && fi.IsDir() {
		sub, err := fs.Sub(os.DirFS(s.cfg.StaticDir), ".")
		if err != nil {
			s.logger.Error("static: build sub filesystem", "error", err)
		} else {
			mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(sub)))
		}
	} else {
		s.logger.Warn("static assets directory not found; disabling /static", "dir", s.cfg.StaticDir)
	}

	return chain(mux, s.withMiddleware)
}

// Router returns the fully wired HTTP handler, including middleware.
// Exposed mainly for tests.
func (s *Server) Router() http.Handler {
	return s.buildHandler()
}

// Start begins serving HTTP and blocks until the server exits or ctx is
// cancelled.
func (s *Server) Start(ctx context.Context) error {
	if s.srv == nil {
		return errors.New("server: nil http.Server")
	}

	s.logger.Info("server listening", "addr", s.cfg.Addr(), "version", s.cfg.Version)

	errCh := make(chan error, 1)
	go func() {
		if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("listen: %w", err)
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return <-errCh
	}
}

// Shutdown gracefully stops the server, waiting for in-flight requests to
// complete or the context to expire.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.srv == nil {
		return errors.New("server: nil http.Server")
	}
	if err := s.srv.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

// Addr returns the address the server is configured to listen on.
func (s *Server) Addr() string { return s.cfg.Addr() }

// withMiddleware wraps a handler with logging and panic recovery.
func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		defer func() {
			if p := recover(); p != nil {
				s.logger.Error("panic recovered", "error", fmt.Sprint(p))
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
		}()

		next.ServeHTTP(rec, r)

		s.logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).String(),
			"remote", r.RemoteAddr,
		)
	})
}

// statusRecorder captures the response status code for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// chain composes the given middlewares around a handler, outermost first.
func chain(h http.Handler, m ...func(http.Handler) http.Handler) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

// --- handlers ---

func (s *Server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	groups := bookmark.GroupByCategory(s.store.All())

	data := struct {
		Version    string
		GoVersion  string
		Groups     []bookmark.Grouped
		Categories []string
	}{
		Version:    s.cfg.Version,
		GoVersion:  runtime.Version(),
		Groups:     groups,
		Categories: categories(groups),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tpl.ExecuteTemplate(w, "index.html", data); err != nil {
		s.logger.Error("template render", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

// categories returns the category names of the groups, for the navigation.
func categories(groups []bookmark.Grouped) []string {
	out := make([]string, 0, len(groups))
	for _, g := range groups {
		out = append(out, g.Category)
	}
	return out
}

func (s *Server) handleListBookmarks(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"bookmarks": s.store.All()})
}

func (s *Server) handleGetBookmark(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/bookmarks/")
	if id == "" || id == r.URL.Path {
		http.NotFound(w, r)
		return
	}

	bk, ok := s.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "bookmark not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"bookmark": bk})
}

// adminData is the view model shared by the admin page renders.
type adminData struct {
	Version   string
	GoVersion string
	Bookmarks []bookmark.Bookmark
	// EditID is the ID of the bookmark whose inline edit form is expanded.
	EditID string
	Error  string
}

// renderAdmin renders the admin page.
func (s *Server) renderAdmin(w http.ResponseWriter, d adminData) {
	d.Version = s.cfg.Version
	d.GoVersion = runtime.Version()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tpl.ExecuteTemplate(w, "admin.html", d); err != nil {
		s.logger.Error("template render", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

// bookmarkForm is the shape of the admin forms, shared by create and update.
type bookmarkForm struct {
	URL         string
	Title       string
	Description string
	Icon        string
	Category    string
}

func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	all := s.store.All()
	bookmark.Sort(all)

	d := adminData{Bookmarks: all, EditID: r.URL.Query().Get("edit")}
	s.renderAdmin(w, d)
}

// handleCreateBookmark adds a new bookmark from the admin form.
func (s *Server) handleCreateBookmark(w http.ResponseWriter, r *http.Request) {
	f, ok := s.parseBookmarkForm(w, r)
	if !ok {
		return
	}

	if _, err := s.store.Upsert(f.toBookmark()); err != nil {
		s.logger.Warn("admin create bookmark", "error", err)
		s.renderAdminError(w, fmt.Sprintf("could not add bookmark: %v", err))
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// handleAdminBookmark dispatches the POST routes under /admin/bookmarks/,
// which are the update and delete routes for a single bookmark.
func (s *Server) handleAdminBookmark(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/admin/bookmarks/")
	if rest == "" || rest == r.URL.Path {
		http.NotFound(w, r)
		return
	}

	id, action, found := strings.Cut(rest, "/")
	if id == "" {
		http.NotFound(w, r)
		return
	}
	if !found {
		action = ""
	}

	switch action {
	case "":
		s.handleUpdateBookmark(w, r, id)
	case "delete":
		s.handleDeleteBookmark(w, r, id)
	default:
		http.NotFound(w, r)
	}
}

// handleUpdateBookmark applies the admin form to an existing bookmark.
func (s *Server) handleUpdateBookmark(w http.ResponseWriter, r *http.Request, id string) {
	f, ok := s.parseBookmarkForm(w, r)
	if !ok {
		return
	}

	bk := f.toBookmark()
	bk.ID = id

	if _, err := s.store.Upsert(bk); err != nil {
		s.logger.Warn("admin update bookmark", "error", err)
		s.renderAdminError(w, fmt.Sprintf("could not update bookmark: %v", err))
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// handleDeleteBookmark removes a bookmark.
func (s *Server) handleDeleteBookmark(w http.ResponseWriter, r *http.Request, id string) {
	deleted, err := s.store.Delete(id)
	if err != nil {
		s.logger.Warn("admin delete bookmark", "error", err)
		http.Error(w, "could not delete bookmark", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// parseBookmarkForm reads a submitted admin form, reporting whether the request
// was usable. A false return already writes a response to w.
func (s *Server) parseBookmarkForm(w http.ResponseWriter, r *http.Request) (bookmarkForm, bool) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "could not read the submitted form", http.StatusBadRequest)
		return bookmarkForm{}, false
	}

	return bookmarkForm{
		URL:         strings.TrimSpace(r.PostFormValue("url")),
		Title:       strings.TrimSpace(r.PostFormValue("title")),
		Description: strings.TrimSpace(r.PostFormValue("description")),
		Icon:        strings.TrimSpace(r.PostFormValue("icon")),
		Category:    r.PostFormValue("category"),
	}, true
}

// toBookmark converts the form into a bookmark ready to be stored.
func (f bookmarkForm) toBookmark() bookmark.Bookmark {
	return bookmark.Bookmark{
		URL:         f.URL,
		Title:       f.Title,
		Description: f.Description,
		Icon:        f.Icon,
		Category:    f.Category,
	}
}

// renderAdminError re-renders the admin page with an error banner.
func (s *Server) renderAdminError(w http.ResponseWriter, msg string) {
	s.renderAdmin(w, adminData{Bookmarks: s.store.All(), Error: msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version":    s.cfg.Version,
		"go":         runtime.Version(),
		"git_commit": s.cfg.GitCommit,
	})
}

// --- helpers ---

// loadTemplates parses the HTML templates from the given directory.
//
// Templates are read from disk at startup rather than being embedded in the
// binary, so updates to the templates are picked up on restart.
func loadTemplates(root string) (*template.Template, error) {
	if root == "" {
		root = defaultTemplateDir()
	}

	pattern := filepath.Join(root, "*.html")

	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob %s: %w", pattern, err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no templates matched %s", pattern)
	}

	tpl := template.New("").Funcs(template.FuncMap{
		"lower": strings.ToLower,
		"upper": strings.ToUpper,
	})

	disk := os.DirFS(root)
	for _, match := range matches {
		rel, err := filepath.Rel(root, match)
		if err != nil {
			return nil, fmt.Errorf("template path %s: %w", match, err)
		}
		if _, err := tpl.ParseFS(disk, rel); err != nil {
			return nil, fmt.Errorf("parse %s: %w", rel, err)
		}
	}
	return tpl, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode json", "error", err)
	}
}

// writeError sends a plain JSON error envelope with the given status code.
func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}
