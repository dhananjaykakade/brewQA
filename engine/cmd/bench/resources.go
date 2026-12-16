package main

import (
	"errors"
	"math"
)

// Only the worker and processes reported by its private browser are eligible.
// Reject invalid IDs before a platform-specific conversion or lookup.
func residentBytes(pid int) (int64, error) {
	if pid <= 0 || pid > math.MaxInt32 {
		return 0, errors.New("invalid benchmark process ID")
	}
	n, err := readResidentBytes(pid)
	if err != nil {
		return 0, err
	}
	if n <= 0 {
		return 0, errors.New("empty resident memory sample")
	}
	return n, nil
}
