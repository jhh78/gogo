//go:build !unix

package main

import (
	"fmt"
	"syscall"
)

func processRunning(int) bool { return false }

func signalPID(int, syscall.Signal) error {
	return fmt.Errorf("stop is only supported on unix")
}
