//go:build !windows

package main

import "time"

func startTimer() func() int64 {
	start := time.Now()
	return func() int64 { return time.Since(start).Nanoseconds() }
}
