package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/TylerDurham/homedeck/internal/web/handlers"
	"github.com/TylerDurham/homedeck/internal/web/middleware"
)

func Start(app *handlers.App) error {
	if pid, running := readPID(); running {
		return fmt.Errorf("already running as pid %d", pid)
	}

	if err := writePID(os.Getpid()); err != nil {
		return err
	}

	defer os.Remove(pidFile)

	addr := net.JoinHostPort(app.Config().Web().HostName(), strconv.Itoa(app.Config().Web().Port()))

	mux := http.NewServeMux()

	// handlers
	h := handlers.NewHandler(app)
	mux.HandleFunc("/healthz", h.GetHealthz)

	// Middleware
	handler := middleware.RequestID(mux)

	srv := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	ctx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stopSignals()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "server error", err)
			os.Exit(1)
		}
	}()

	fmt.Println("serving on :3030, pid", os.Getpid())

	<-ctx.Done()
	fmt.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
