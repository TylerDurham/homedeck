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

func Start(app *handlers.App) error {

	if pid, running := readPID(); running {
		return fmt.Errorf("already running as pid %d", pid)
	}

	if err := writePID(os.Getpid()); err != nil {
		return err
	}

	defer os.Remove(pidFile)

	srv, err := NewServer(app)
	if err != nil {
		log.Fatalf("could not get new server: %v", err)
	}

	ctx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stopSignals()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "server error", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("%s: serving on %s:%d, PID %d", shared.FuncNameShort(2), srv.HostName, srv.Port, os.Getpid())

	<-ctx.Done()
	fmt.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
