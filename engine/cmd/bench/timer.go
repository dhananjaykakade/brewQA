//go:build !windows

package main

// A timer measures elapsed time for one phase, such as writing a report. Calling it again
// measures from the same start.

import "time"

// startTimer remembers the current time and returns a function that reports how many
// nanoseconds have passed.
func startTimer() func() int64 {
	start := time.Now()
	return func() int64 { return time.Since(start).Nanoseconds() }
}
