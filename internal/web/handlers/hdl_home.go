package handlers

import (
	"net/http"

	"github.com/TylerDurham/homedeck/internal/services"
	"github.com/TylerDurham/homedeck/internal/web/templates/pages"
)

func (h *Handlers) GetHomePage(w http.ResponseWriter, r *http.Request) {

	svc := services.NewBookmarkService(h.App().db)
	bkMarks, err := svc.List(r.Context())
	if err != nil {

	}

	cfg := h.App().Config()
	view := pages.NewHomePageView(cfg, bkMarks)
	h.WriteTemplate(w, r, pages.HomePage(view))
}
