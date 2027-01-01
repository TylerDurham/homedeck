package server

import (
	"encoding/json"
	"os"
	"syscall"
)

// ServerInfo holds the data persisted to the pid file so that other processes
// (status, stop) can discover the running server's address and PID.
type ServerInfo struct {
	PID      int    `json:"pid"`
	HostName string `json:"hostname"`
	Port     int    `json:"port"`
}

// writeServerInfo serializes info as JSON and writes it to the pid file.
// Returns an error if the file cannot be written (e.g. permission denied or
// disk full).
func writeServerInfo(info ServerInfo) error {
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return os.WriteFile(pidFile, data, 0o644)
}

// readServerInfo reads the pid file and returns the server info and whether a
// live server is running. It returns (ServerInfo{}, false) if the pid file is
// missing, contains invalid JSON, or the recorded process no longer exists; in
// the stale-process case it also removes the pid file. No errors are returned.
func readServerInfo() (ServerInfo, bool) {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return ServerInfo{}, false
	}

	var info ServerInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return ServerInfo{}, false // stale/garbage file — treat as not running
	}

	// Check the process actually exists
	if err := syscall.Kill(info.PID, 0); err != nil {
		os.Remove(pidFile) // clean up stale file
		return ServerInfo{}, false
	}

	return info, true
}