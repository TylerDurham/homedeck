package handlers

import (
	"net/http"

	"github.com/TylerDurham/homedeck/internal/web/templates/pages"
)

func (h *Handlers) GetHomePage(w http.ResponseWriter, r *http.Request) {
	view := pages.NewHomePageView(*h.App().Config())
	h.WriteTemplate(w, r, pages.HomePage(view))
}
