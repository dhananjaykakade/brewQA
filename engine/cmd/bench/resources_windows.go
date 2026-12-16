package main

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

func runnerCPU() (int64, error) {
	// The current-process pseudo-handle is borrowed and must not be closed.
	self, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, os.NewSyscallError("GetCurrentProcess", err)
	}
	var created, exited, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(self, &created, &exited, &kernel, &user); err != nil {
		return 0, os.NewSyscallError("GetProcessTimes", err)
	}
	// CPU times are durations in 100 ns units. Filetime.Nanoseconds converts dates.
	ticks := func(t syscall.Filetime) int64 {
		return int64(t.HighDateTime)<<32 | int64(t.LowDateTime)
	}
	return (ticks(kernel) + ticks(user)) * 100, nil
}

var getProcessMemoryInfo = kernel32.NewProc("K32GetProcessMemoryInfo")

func readResidentBytes(pid int) (n int64, err error) {
	if err := getProcessMemoryInfo.Find(); err != nil {
		return 0, err
	}
	const processQueryLimitedInformation = 0x1000
	handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil {
		return 0, os.NewSyscallError("OpenProcess", err)
	}
	defer func() { err = errors.Join(err, os.NewSyscallError("CloseHandle", syscall.CloseHandle(handle))) }()

	// PROCESS_MEMORY_COUNTERS uses two DWORDs followed by eight SIZE_T fields.
	var counters struct {
		size, faults               uint32
		peakWorkingSet, workingSet uintptr
		_                          [6]uintptr
	}
	counters.size = uint32(unsafe.Sizeof(counters))
	ok, _, callErr := getProcessMemoryInfo.Call(uintptr(handle), uintptr(unsafe.Pointer(&counters)), uintptr(counters.size))
	if ok == 0 {
		return 0, os.NewSyscallError("GetProcessMemoryInfo", callErr)
	}
	return int64(counters.workingSet), nil
}
