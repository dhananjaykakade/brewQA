package main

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

func readCounter(proc *syscall.LazyProc) int64 {
	var value int64
	// Both APIs synchronously fill a single caller-owned LARGE_INTEGER.
	if ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&value))); ok == 0 {
		return 0
	}
	return value
}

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
