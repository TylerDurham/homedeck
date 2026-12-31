// Package server
package server

import (
	"fmt"
	"net/http"
)

const (
	pidFile   = "/tmp/homedeckserver.pid"
	statusURL = "http://localhost:3030/healthz"
)

type ServerStatus struct {
	Description string
	Error       error
	PID         int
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
