package handlers

import (
	"github.com/TylerDurham/homedeck/internal/config"
)

type App struct {
	config *config.HomeDeckConfig
}

func (a *App) Config() *config.HomeDeckConfig {
	return a.config
}

func NewApp(cfg *config.HomeDeckConfig) *App {
	return &App{
		config: cfg,
	}
}

type Handlers struct {
	app *App
}

func NewHandler(app *App) *Handlers {
	return &Handlers{
		app: app,
	}
}
