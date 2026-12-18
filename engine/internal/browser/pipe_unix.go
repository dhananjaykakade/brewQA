//go:build !windows

package browser

// Connect Chromium outside Windows using two private channels, one in each direction.

import (
	"os"
	"os/exec"
)

// configure passes the two ends to the new browser. A command can reach that process without
// opening a public debugging port.
func configure(cmd *exec.Cmd, input, output *os.File) error {
	// Chromium uses file descriptors 3 and 4 for the private protocol.
	cmd.ExtraFiles = []*os.File{input, output}
	return nil
}
