package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TylerDurham/homedeck/internal/shared"
	"github.com/TylerDurham/homedeck/internal/web/handlers"
)

// Start creates the HTTP server from app's configuration, writes the server
// info (PID, hostname, port) to the pid file, and begins serving. It blocks
// until the process receives SIGINT or SIGTERM, then performs a graceful
// shutdown with a 10-second deadline.
//
// The app parameter supplies configuration (hostname, port) and the logger.
// Start returns an error if:
//   - a server is already running (detected via the pid file),
//   - the pid file cannot be written,
//   - or the graceful shutdown fails.
//
// Note: if NewServer fails, Start calls log.Fatalf and exits the process
// rather than returning the error.
func Start(app *handlers.App) error {

	if info, running := readServerInfo(); running {
		return fmt.Errorf("already running as pid %d", info.PID)
	}

	srv, err := NewServer(app)
	if err != nil {
		log.Fatalf("could not get new server: %v", err)
	}

	if err := writeServerInfo(ServerInfo{
		PID:      os.Getpid(),
		HostName: srv.HostName,
		Port:     srv.Port,
	}); err != nil {
		return err
	}

	defer os.Remove(pidFile)

	ctx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stopSignals()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "server error", err)
			os.Exit(1)
		}
	}()

	app.Logger().Info("server started", "exec", shared.FuncNameShort(1), "hostname", srv.HostName, "port", srv.Port, "pid", os.Getpid())

	<-ctx.Done()
	fmt.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
