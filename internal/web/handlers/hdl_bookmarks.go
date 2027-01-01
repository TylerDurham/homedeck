// Package handlers
package handlers

import (
	"net/http"

	"github.com/TylerDurham/homedeck/internal/services"
)

func (h *Handlers) GetHTMX(w http.ResponseWriter, r *http.Request) {
	svc := services.NewBookmarkService(h.App().db)
	bkMarks, err := svc.List(r.Context())
	if err != nil {

	}

	_ = bkMarks

}
