package handlers

import (
	"io"
	"net/http"
)

func (h *Handlers) GetHealthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := io.WriteString(w, "ok")
	if err != nil {
		h.App().Logger().Error("GetHealthz: could not write 'ok'")
	}
}
