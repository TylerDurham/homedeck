package server

import (
	"fmt"
	"net/http"
)

// ServerStatus describes the result of a Status check.
type ServerStatus struct {
	// Description is a human-readable summary of the server state.
	Description string
	// Error holds any error encountered during the health check, if any.
	Error error
	// PID is the process ID of the running server, or 0 if not running.
	PID int
}

// Status reads the pid file to discover the running server's address, checks
// that the process is alive, and then probes the /healthz endpoint to verify
// the server is responsive. It returns a ServerStatus describing the result
// and a nil error unless an unexpected failure occurs.
func Status() (ServerStatus, error) {

	info, running := readServerInfo()

	ss := ServerStatus{
		PID: info.PID,
	}

	if !running {
		ss.Description = "stopped"
		return ss, nil
	}

	url := fmt.Sprintf(statusURL, info.HostName, info.Port)

	resp, err := http.Get(url)
	if err != nil {
		ss.Description = fmt.Sprintf("running (pid %d) but not healthy: %v", info.PID, err)
		ss.Error = err
		return ss, nil
	}

	defer resp.Body.Close()

	ss.Description = fmt.Sprintf("running (pid %d) at %s:%d, healthy", info.PID, info.HostName, info.Port)

	return ss, nil
}