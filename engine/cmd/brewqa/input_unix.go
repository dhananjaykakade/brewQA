//go:build unix

package main

import (
	"errors"
	"os"
	"syscall"
)

// A host can leave stdin open while asking the server to stop. An inherited
// blocking pipe cannot be interrupted by File.Close. Register a nonblocking
// descriptor with Go's poller so that cancellation wakes an idle scanner.
func mcpInput() (*os.File, error) {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&(os.ModeNamedPipe|os.ModeSocket) == 0 {
		return os.Stdin, err
	}
	fd, err := syscall.Dup(int(os.Stdin.Fd()))
	if err != nil {
		return nil, err
	}
	syscall.CloseOnExec(fd)
	if err := syscall.SetNonblock(fd, true); err != nil {
		return nil, errors.Join(err, syscall.Close(fd))
	}
	return os.NewFile(uintptr(fd), "mcp-stdin"), nil
}
