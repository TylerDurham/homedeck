package server

import (
	"fmt"
	"syscall"
	"time"
)

// Stop reads the pid file, sends SIGTERM to the running server, and polls for
// up to 15 seconds (150 × 100ms) until the process exits. If no server is
// running it returns nil immediately. Stop returns an error if the SIGTERM
// cannot be sent, or if the process does not exit within the timeout.
func Stop() error {
	info, running := readServerInfo()
	if !running {
		fmt.Println("not running")
		return nil
	}

	if err := syscall.Kill(info.PID, syscall.SIGTERM); err != nil {
		return err
	}

	// Wait up to 15s for it to exit
	for i := 0; i < 150; i++ {
		time.Sleep(100 * time.Millisecond)
		if _, running := readServerInfo(); !running {
			fmt.Println("stopped")
			return nil
		}
	}

	return fmt.Errorf("process %d did not exit in time", info.PID)
}
