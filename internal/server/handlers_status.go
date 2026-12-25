package server

import "net/http"

func handleHealth(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{ "message": "healthy" }`))
}

