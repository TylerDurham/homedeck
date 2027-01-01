package handlers

import (
	"io"
	"net/http"

	"github.com/TylerDurham/homedeck/internal/shared"
)

func (h *Handlers) GetHealthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := io.WriteString(w, "ok")
	if err != nil {
		h.App().Logger().Error("server may not be healthy", shared.FuncNameAttr, shared.FuncNameShort(1))
	}
}
