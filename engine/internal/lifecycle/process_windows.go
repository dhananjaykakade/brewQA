package lifecycle

// On Windows a job object groups the program and its children. This keeps cleanup tied to the
// particular test that started them.
// See https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects

import (
	"errors"
	"os/exec"
	"syscall"
)

var (
	// kernel provides the Windows functions used to manage a group of processes.
	kernel = syscall.NewLazyDLL("kernel32.dll")
	// createJob asks Windows for a new group dedicated to this test.
	createJob = kernel.NewProc("CreateJobObjectW")
	// assignJob places the test process under the group's control before startup.
	assignJob = kernel.NewProc("AssignProcessToJobObject")
	// endJob stops the processes in the group during cleanup.
	endJob = kernel.NewProc("TerminateJobObject")
)

// configure keeps a background test from opening a new console window.
func configure(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// own attaches the waiting process to a job and returns a cleanup function. If that fails, the
// app must never receive its script.
// The Node process waits for stdin until assignment succeeds. Descendants
// inherit this job. Never terminate a pre-existing process by name or port.
func own(cmd *exec.Cmd) (func() error, error) {
	job, _, err := createJob.Call(0, 0)
	if job == 0 {
		return nil, err
	}
	// Release the Windows handle on both startup failure and normal cleanup.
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
