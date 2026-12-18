package main

// A very quick step can finish between ordinary Windows clock updates. The performance counter
// provides a finer measurement for that case.
// See https://learn.microsoft.com/en-us/windows/win32/api/profileapi/nf-profileapi-queryperformancecounter

import (
	"syscall"
	"unsafe"
)

// Go's Windows interrupt clock can return zero elapsed ticks for a complete
// discovery. Use the monotonic performance counter and its fixed frequency.
var (
	kernel32  = syscall.NewLazyDLL("kernel32.dll")
	counter   = kernel32.NewProc("QueryPerformanceCounter")
	frequency = readCounter(kernel32.NewProc("QueryPerformanceFrequency"))
)

// readCounter asks Windows for a tick count or the number of ticks per second. Zero signals
// that the reading failed.
func readCounter(proc *syscall.LazyProc) int64 {
	var value int64
	// Both APIs synchronously fill a single caller-owned LARGE_INTEGER.
	if ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&value))); ok == 0 {
		return 0
	}
	return value
}

// startTimer converts the change in ticks to nanoseconds. A missing or backwards reading
// produces zero so the benchmark can reject it.
func startTimer() func() int64 {
	start := readCounter(counter)
	return func() int64 {
		end := readCounter(counter)
		if frequency <= 0 || start <= 0 || end <= start {
			return 0 // Invalid readings fail the measured phase.
		}
		return int64(float64(end-start) * 1e9 / float64(frequency))
	}
}
