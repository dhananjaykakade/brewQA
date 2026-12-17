//go:build !linux && !windows

package main

import "errors"

func runnerCPU() (int64, error) { return 0, errors.ErrUnsupported }

func readResidentBytes(int) (int64, error) { return 0, errors.ErrUnsupported }
