package server

import (
	"os"
	"strconv"
	"syscall"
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
