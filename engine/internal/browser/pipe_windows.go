package browser

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// Chromium on Windows expects inherited read and write HANDLEs.
func configure(cmd *exec.Cmd, input, output *os.File) error {
	handles := []syscall.Handle{syscall.Handle(input.Fd()), syscall.Handle(output.Fd())}
	for _, h := range handles {
		if err := syscall.SetHandleInformation(h, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT); err != nil {
			return err
		}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, AdditionalInheritedHandles: handles}
	cmd.Args = append(cmd.Args, fmt.Sprintf("--remote-debugging-io-pipes=%d,%d", handles[0], handles[1]))
	return nil
}
