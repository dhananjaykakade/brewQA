package main

// Linux supplies two different measurements here. Processor time counts work done while
// resident memory describes a single moment.
// See https://www.kernel.org/doc/html/latest/filesystems/proc.html

import (
	"bytes"
	"errors"
	"io"
	"math"
	"os"
	"strconv"
	"syscall"
)

// runnerCPU adds the processor time spent by this worker and by the system on its behalf.
// Waiting for a page need not use much processor time.
func runnerCPU() (int64, error) {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return 0, os.NewSyscallError("getrusage", err)
	}
	return usage.Utime.Nano() + usage.Stime.Nano(), nil
}

// readResidentBytes reads the resident page count from Linux process statistics and converts it
// to bytes using the system's page size.
func readResidentBytes(pid int) (int64, error) {
	f, err := os.Open("/proc/" + strconv.Itoa(pid) + "/statm")
	if err != nil {
		return 0, err
	}
	// statm contains seven integers. The second is the approximate RSS in pages.
	const limit = 256
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err := errors.Join(err, f.Close()); err != nil {
		return 0, err
	}
	fields := bytes.Fields(data)
	if len(data) == limit || len(fields) < 2 {
		return 0, errors.New("invalid statm record")
	}
	pages, err := strconv.ParseUint(string(fields[1]), 10, 63)
	size := int64(os.Getpagesize())
	if err != nil || int64(pages) > math.MaxInt64/size {
		return 0, errors.New("invalid resident page count")
	}
	return int64(pages) * size, nil
}
