// Package server
package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

const (
	pidFile   = "/tmp/homedeckserver.pid"
	statusURL = "http://localhost:3030/healthz"
)

func writePID(pid int) error {
	return os.WriteFile(pidFile, []byte(strconv.Itoa(pid)), 0o644)
}

func readPID() (int, bool) {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil {
		return 0, false // stale/garbage file — treat as not running
	}
	// Check the process actually exists
	if err := syscall.Kill(pid, 0); err != nil {
		os.Remove(pidFile) // clean up stale file
		return 0, false
	}
	return pid, true
}

func Start() error {
	if pid, running := readPID(); running {
		return fmt.Errorf("already running as pid %d", pid)
	}

	if err := writePID(os.Getpid()); err != nil {
		return err
	}

	defer os.Remove(pidFile)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "ok")
	})

	srv := &http.Server{
		Addr:    ":3030",
		Handler: mux,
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

func Stop() error {
	pid, running := readPID()
	if !running {
		fmt.Println("not running")
		return nil
	}

	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		return err
	}

	// Wait up to 15s for it to exit
	for i := 0; i < 150; i++ {
		time.Sleep(100 * time.Millisecond)
		if _, running := readPID(); !running {
			fmt.Println("stopped")
			return nil
		}
	}

	return fmt.Errorf("process %d did not exit in time", pid)
}

type ServerStatus struct {
	Description string
	Error error
	PID int
}

func Status() (ServerStatus, error) {

	pid, running := readPID()

	ss := ServerStatus{
		PID: pid,
	}

	if !running {
		ss.Description = "stopped"
		return ss, nil
	}

	resp, err := http.Get(statusURL)
	if err != nil {
		ss.Description = "running (pid %d) but not healthy: %v"
		ss.Error = err
		return ss, nil
	}

	defer resp.Body.Close()

	ss.Description = fmt.Sprintf("running (pid %d), healthy", pid)

	return ss, nil
}
