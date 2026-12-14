//go:build !windows

package browser

import (
	"os"
	"os/exec"
)

func configure(cmd *exec.Cmd, input, output *os.File) error {
	// Chromium uses file descriptors 3 and 4 for the private protocol.
	cmd.ExtraFiles = []*os.File{input, output}
	return nil
}
