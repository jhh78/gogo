//go:build unix

package main

import (
	"os"
	"syscall"
)

func shutdownSignal() os.Signal {
	return syscall.SIGTERM
}
