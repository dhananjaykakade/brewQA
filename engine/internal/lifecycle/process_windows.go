package lifecycle

import (
	"errors"
	"os/exec"
	"syscall"
)

var (
	kernel    = syscall.NewLazyDLL("kernel32.dll")
	createJob = kernel.NewProc("CreateJobObjectW")
	assignJob = kernel.NewProc("AssignProcessToJobObject")
	endJob    = kernel.NewProc("TerminateJobObject")
)

func configure(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// The Node process waits for stdin until assignment succeeds. Descendants
// inherit this job. Never terminate a pre-existing process by name or port.
func own(cmd *exec.Cmd) (func() error, error) {
	job, _, err := createJob.Call(0, 0)
	if job == 0 {
		return nil, err
	}
	closeJob := func() error { return syscall.CloseHandle(syscall.Handle(job)) }
	const processSetQuota = 0x0100
	handle, err := syscall.OpenProcess(processSetQuota|syscall.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err != nil {
		return nil, errors.Join(err, closeJob())
	}
	assigned, _, err := assignJob.Call(job, uintptr(handle))
	closeErr := syscall.CloseHandle(handle)
	if assigned == 0 {
		return nil, errors.Join(err, closeErr, closeJob())
	}
	if closeErr != nil {
		return nil, errors.Join(closeErr, closeJob())
	}
	return func() error {
		stopped, _, err := endJob.Call(job, 1)
		if stopped == 0 {
			return errors.Join(err, closeJob())
		}
		return closeJob()
	}, nil
}
