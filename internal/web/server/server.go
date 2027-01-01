// Package server
package server

import (
	"net"
	"net/http"
	"strconv"

	"github.com/TylerDurham/homedeck/internal/web/handlers"
	"github.com/TylerDurham/homedeck/internal/web/middleware"
)

const (
	pidFile   = "/tmp/homedeckserver.pid"
	statusURL = "http://localhost:3030/healthz"
)

type HttpServer struct {
	http.Server

	Port int
	HostName string
}

func NewServer(app *handlers.App) (*HttpServer, error){

	hostName := app.Config().Web().HostName()
	port := app.Config().Web().Port()

	addr := net.JoinHostPort(hostName, strconv.Itoa(port))

	mux := http.NewServeMux()

	// handlers
	h := handlers.NewHandler(app)
	mux.HandleFunc("/healthz", h.GetHealthz)

	// Middleware
	handler := middleware.RequestID(
		middleware.Logging(app.Logger(), mux),
	)

	srv := &HttpServer{
		Addr:    addr,
		Handler: handler,
		HostName: hostName,
		Port: port,
	}

	return srv, nil
}
