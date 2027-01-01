package handlers

import (
	"log/slog"
	"net/http"

	"github.com/TylerDurham/homedeck/internal/config"
	"github.com/TylerDurham/homedeck/internal/db"
	"github.com/a-h/templ"
)

type App struct {
	config *config.HomeDeckConfig
	logger *slog.Logger
	db     *db.Queries
}

func (a *App) Config() *config.HomeDeckConfig {
	return a.config
}

func (a *App) Logger() *slog.Logger {
	return a.logger
}

func NewApp(cfg *config.HomeDeckConfig, logger *slog.Logger, db *db.Queries) *App {
	return &App{
		config: cfg,
		logger: logger,
		db:     db,
	}
}

type Handlers struct {
	app *App
}

func (h *Handlers) App() *App {
	return h.app
}

func NewHandler(app *App) *Handlers {
	return &Handlers{
		app: app,
	}
}

// WriteTemplate renders a templ component as HTML to the response.
//
// Parameters:
//   - w: HTTP response writer
//   - r: HTTP request
//   - comp: templ component to render
func (h *Handlers) WriteTemplate(w http.ResponseWriter, r *http.Request, comp templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	comp.Render(r.Context(), w)
}
