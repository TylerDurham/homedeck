// Package server
package server

import (
	"net/http"
)

//	type Server struct {
//		logger *slog.Logger
//		cfg    config.HomeDeckConfig
//		ctx    context.Context
//	}
//
//	func (s *Server) Start() {
//		web := s.cfg.Web()
//
//		// Serve static files from the static directory
//		fs := http.FileServer(http.Dir("./internal/static"))
//		http.Handle("/static/", http.StripPrefix("/static/", fs))
//
//		http.HandleFunc("/", handleHome)
//		http.HandleFunc("/api/health", handleHealth)
//		fmt.Printf("Server listening on port %d", web.Port())
//
//		if err := http.ListenAndServe(fmt.Sprintf(":%d", web.Port()), nil); err != nil {
//			log.Fatalf("server failed: %v", err)
//		}
//	}
//
// func (s *Server) Shutdown() {
//
// }
//
//	func New(cfg config.HomeDeckConfig, logger *slog.Logger) (*Server, error) {
//		s := &Server{
//			logger: logger,
//			cfg:    cfg,
//		}
//		return s, nil
//	}
type server struct {
}

func NewHandler() http.Handler {
	s := &server{}

	mux := http.NewServeMux()

	// Serve static files from the static directory
	fs := http.FileServer(http.Dir("./internal/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Homepage
	mux.HandleFunc("GET /{$}", s.home)

	// TODO: Admin->Bookmarks
	// TODO: Admin->Icons

	// API
	mux.HandleFunc("/api/v1/health", s.health)

	// Rejects state-changing requests sent by other sites (CSRF).
	return http.NewCrossOriginProtection().Handler(mux)
}
