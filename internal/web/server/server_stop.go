package server

import (
	"fmt"
	"syscall"
	"time"
)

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
