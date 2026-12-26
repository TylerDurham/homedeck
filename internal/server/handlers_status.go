package server

import "net/http"

func (s *server) health(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{ "message": "healthy" }`))
}

func renderJSON(w http.ResponseWriter) {

}
