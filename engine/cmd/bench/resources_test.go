package main

// These checks use the benchmark worker itself as a known running program. That avoids
// depending on a particular browser or a fixed memory size.

import (
	"errors"
	"math"
	"os"
	"runtime"
	"strconv"
	"testing"
)

// TestWorkerResources checks for usable readings on supported systems and an explicit
// unsupported result elsewhere.
func TestWorkerResources(t *testing.T) {
	before, cpuErr := runnerCPU()
	rss, rssErr := residentBytes(os.Getpid())
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		if !errors.Is(cpuErr, errors.ErrUnsupported) || !errors.Is(rssErr, errors.ErrUnsupported) {
			t.Fatalf("expected unsupported resource reads, got %v, %v", cpuErr, rssErr)
		}
		return
	}
	if cpuErr != nil || before < 0 || rssErr != nil || rss <= 0 {
		t.Fatalf("invalid CPU %d (%v) or memory %d (%v)", before, cpuErr, rss, rssErr)
	}
	if after, err := runnerCPU(); err != nil || after < before {
		t.Fatalf("CPU time regressed from %d to %d (%v)", before, after, err)
	}
}

// TestResidentBytesRejectsInvalidIDs tries process numbers such as zero and minus one. These
// must be rejected before the operating system is queried.
func TestResidentBytesRejectsInvalidIDs(t *testing.T) {
	invalid := []int{-1, 0}
	if strconv.IntSize == 64 {
		// Narrowing this value to a DWORD would select our own live process.
		invalid = append(invalid, int(int64(os.Getpid())+math.MaxUint32+1))
	}
	for _, pid := range invalid {
		if n, err := residentBytes(pid); err == nil || n != 0 {
			t.Fatalf("accepted invalid ID %d with %d bytes", pid, n)
		}
	}
}
