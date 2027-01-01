package handlers

import (
	"log/slog"

	"github.com/TylerDurham/homedeck/internal/config"
)

type App struct {
	config *config.HomeDeckConfig
	logger *slog.Logger
}

func (a *App) Config() *config.HomeDeckConfig {
	return a.config
}

func (a *App) Logger() *slog.Logger {
	return a.logger
}

func NewApp(cfg *config.HomeDeckConfig, logger *slog.Logger) *App {
	return &App{
		config: cfg,
		logger: logger,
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
