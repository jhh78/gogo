//go:build !unix

package main

import "os"

func shutdownSignal() os.Signal {
	return os.Interrupt
}
