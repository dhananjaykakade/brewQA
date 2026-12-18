//go:build !linux && !windows

package main

// The current resource collector only supports Linux and Windows. Reporting missing data keeps
// an unsupported platform from looking unusually efficient.

import "errors"

// runnerCPU signals that no processor time measurement is available for this system.
func runnerCPU() (int64, error) { return 0, errors.ErrUnsupported }

// readResidentBytes signals that no memory reading is available, even for an otherwise valid
// process.
func readResidentBytes(int) (int64, error) { return 0, errors.ErrUnsupported }
