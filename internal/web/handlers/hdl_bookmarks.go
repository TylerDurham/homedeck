// Package handlers
package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type BookmarkRoutes struct {

}

func (rs *BookmarkRoutes) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/bookmarks", rs.GetHTMX)

	return r
}

func (rs *BookmarkRoutes) GetHTMX(w http.ResponseWriter, r *http.Request) {

}
