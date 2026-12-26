package server

import (
	"net/http"
	"runtime"

	"github.com/TylerDurham/homedeck/internal/views"
)

// home renders the home page using the templ template.
func (s *server) home(w http.ResponseWriter, r *http.Request) {
	// Get version from build info (placeholder for now)
	version := "dev"
	goVersion := runtime.Version()

	// Render the templ template
	content := views.Index(version, goVersion)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	content.Render(r.Context(), w)
}
