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
	statusURL = "http://%s:%d/healthz"
)

// HTTPServer wraps http.Server with the configured hostname and port so that
// callers can inspect the bind address without parsing Addr.
type HTTPServer struct {
	http.Server

	// Port is the TCP port the server listens on.
	Port int
	// HostName is the hostname or IP address the server binds to.
	HostName string
}

// NewServer builds an HTTPServer from the application's configuration. It
// reads the hostname and port from app.Config().Web(), registers the /healthz
// handler, and wraps the mux with RequestID and Logging middleware.
//
// The app parameter supplies configuration and the logger. NewServer always
// returns a nil error today; the error return is reserved for future
// validation or construction failures.
func NewServer(app *handlers.App) (*HTTPServer, error){

	hostName := app.Config().Web().HostName()
	port := app.Config().Web().Port()

	addr := net.JoinHostPort(hostName, strconv.Itoa(port))

	mux := http.NewServeMux()
	

	// Seed default icons into the data directory if it doesn't exist yet
	icoSrc := "./internal/web/static/icons" 
	if err := SeedIcons(app, icoSrc); err != nil {
		app.Logger().Warn("warning: could not seed icons", "error", err)
	}
	// handlers
// Serve icons from the user-data icons directory (backed up with the DB).
	iconsFS := http.FileServer(http.Dir(app.Config().Icons().Path()))
	mux.Handle("/static/icons/", http.StripPrefix("/static/icons/", iconsFS))
	// Serve static files from the static directory (CSS, JS, etc.)
	fs := http.FileServer(http.Dir("./internal/web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	h := handlers.NewHandler(app)
	mux.HandleFunc("/healthz", h.GetHealthz)

	mux.HandleFunc("/", h.GetHomePage)

	// Middleware
	handler := middleware.RequestID(
		middleware.Logging(app.Logger(), mux),
	)

	srv := &HTTPServer{
		Addr:    addr,
		Handler: handler,
		HostName: hostName,
		Port: port,
	}

	return srv, nil
}
