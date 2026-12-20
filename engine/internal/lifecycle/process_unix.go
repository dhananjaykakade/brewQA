//go:build unix

package lifecycle

// On Unix, an app can start helpers. Putting them in a separate process group lets BrewQA stop
// that run together.

import (
	"errors"
	"os/exec"
	"syscall"
)

// configure starts a new group for this command so stopping the test leaves the user's terminal
// running.
func configure(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// own returns a cleanup function for the group. A server and its helpers can be stopped even if
// their parent has exited.
func own(cmd *exec.Cmd) (func() error, error) {
	group := -cmd.Process.Pid
	return func() error {
		err := syscall.Kill(group, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		return err
	}, nil
}
