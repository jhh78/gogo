// Command gogo is the Goprow process.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gogo/src/internal/config"
)

const pidFileName = ".gogo.pid"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, shutdownSignal())
	code := dispatch(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func dispatch(ctx context.Context, args []string, out, errOut io.Writer) int {
	usage := "usage: gogo start <config.json> | gogo stop | gogo status"
	var err error
	switch {
	case len(args) == 2 && args[0] == "start":
		err = start(ctx, out, pidFileName, args[1])
	case len(args) == 1 && args[0] == "stop":
		err = stop(out, pidFileName)
	case len(args) == 1 && args[0] == "status":
		err = status(out, pidFileName)
	default:
		fmt.Fprintln(errOut, usage)
		return 2
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintf(errOut, "gogo: %v\n", err)
		return 1
	}
	return 0
}

// start loads configuration, records the process id, and blocks until ctx is cancelled.
// HTTP and the database are later items.
func start(ctx context.Context, out io.Writer, pidFile, configPath string) error {
	if pid, ok := livePID(pidFile); ok {
		return fmt.Errorf("already running pid=%d", pid)
	}
	if err := writePID(pidFile, os.Getpid()); err != nil {
		return err
	}
	defer os.Remove(pidFile)

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "gogo config addr=%s\n", cfg.Addr)
	fmt.Fprintln(out, "gogo running")

	<-ctx.Done()
	fmt.Fprintln(out, "gogo stopped")
	return nil
}

func stop(out io.Writer, pidFile string) error {
	pid, ok, err := readPID(pidFile)
	if err != nil {
		return err
	}
	if !ok || !processRunning(pid) {
		os.Remove(pidFile)
		fmt.Fprintln(out, "gogo stopped")
		return nil
	}
	if err := signalPID(pid, syscall.SIGTERM); err != nil {
		return err
	}
	deadline := time.Now().Add(5 * time.Second)
	for processRunning(pid) {
		if time.Now().After(deadline) {
			return fmt.Errorf("pid %d did not stop", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
	os.Remove(pidFile)
	fmt.Fprintln(out, "gogo stopped")
	return nil
}

func status(out io.Writer, pidFile string) error {
	if pid, ok := livePID(pidFile); ok {
		fmt.Fprintf(out, "gogo running pid=%d\n", pid)
		return nil
	}
	os.Remove(pidFile)
	fmt.Fprintln(out, "gogo stopped")
	return nil
}

func livePID(pidFile string) (int, bool) {
	pid, ok, err := readPID(pidFile)
	if err != nil || !ok || !processRunning(pid) {
		return 0, false
	}
	return pid, true
}

func writePID(pidFile string, pid int) error {
	return os.WriteFile(pidFile, []byte(strconv.Itoa(pid)+"\n"), 0o644)
}

func readPID(pidFile string) (int, bool, error) {
	data, err := os.ReadFile(pidFile)
	if errors.Is(err, os.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, false, fmt.Errorf("pid file %s: %w", pidFile, err)
	}
	return pid, true, nil
}
