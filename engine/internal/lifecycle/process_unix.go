//go:build unix

package lifecycle

import (
	"errors"
	"os/exec"
	"syscall"
)

func configure(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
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
