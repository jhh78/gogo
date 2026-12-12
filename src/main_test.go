package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestStartStopsWhenContextEnds(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "gogo.pid")
	if err := os.WriteFile(filepath.Join(dir, "gogo.json"), []byte(`{"addr":":18090"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var out, errOut bytes.Buffer
	if code := dispatchIn(ctx, []string{"start", filepath.Join(dir, "gogo.json")}, &out, &errOut, pidFile); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	got := out.String()
	for _, line := range []string{
		"gogo config addr=:18090",
		"gogo running",
		"gogo stopped",
	} {
		if !strings.Contains(got, line) {
			t.Fatalf("missing %q in:\n%s", line, got)
		}
	}
	if _, err := os.Stat(pidFile); !os.IsNotExist(err) {
		t.Fatalf("pid file still present: %v", err)
	}
}

func TestStartRejectsEmptyAddr(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "gogo.pid")
	if err := os.WriteFile(filepath.Join(dir, "gogo.json"), []byte(`{"addr":" "}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	var errOut bytes.Buffer
	code := dispatchIn(context.Background(), []string{"start", filepath.Join(dir, "gogo.json")}, ioDiscard{}, &errOut, pidFile)
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
}

func TestStatusAndStop(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "gogo.pid")
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	})
	if err := writePID(pidFile, cmd.Process.Pid); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if code := dispatchIn(context.Background(), []string{"status"}, &out, ioDiscard{}, pidFile); code != 0 {
		t.Fatalf("status exit %d", code)
	}
	if !strings.Contains(out.String(), "gogo running pid=") {
		t.Fatalf("status = %q", out.String())
	}

	out.Reset()
	if code := dispatchIn(context.Background(), []string{"stop"}, &out, ioDiscard{}, pidFile); code != 0 {
		t.Fatalf("stop exit %d: %s", code, out.String())
	}
	if strings.TrimSpace(out.String()) != "gogo stopped" {
		t.Fatalf("stop = %q", out.String())
	}

	out.Reset()
	if code := dispatchIn(context.Background(), []string{"status"}, &out, ioDiscard{}, pidFile); code != 0 {
		t.Fatalf("status exit %d", code)
	}
	if strings.TrimSpace(out.String()) != "gogo stopped" {
		t.Fatalf("status = %q", out.String())
	}
}

func TestStartRefusesALiveProcess(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "gogo.pid")
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	})
	if err := writePID(pidFile, cmd.Process.Pid); err != nil {
		t.Fatal(err)
	}

	var errOut bytes.Buffer
	code := dispatchIn(context.Background(), []string{"start", "gogo.json"}, ioDiscard{}, &errOut, pidFile)
	if code != 1 || !strings.Contains(errOut.String(), "already running") {
		t.Fatalf("exit %d err %q", code, errOut.String())
	}
}

func TestDispatchRejectsUnknownCommand(t *testing.T) {
	var errOut bytes.Buffer
	code := dispatch(context.Background(), nil, ioDiscard{}, &errOut)
	if code != 2 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(errOut.String(), "usage: gogo start <config.json>") {
		t.Fatalf("usage = %q", errOut.String())
	}
}

func dispatchIn(ctx context.Context, args []string, out, errOut interface {
	Write([]byte) (int, error)
}, pidFile string) int {
	var err error
	switch args[0] {
	case "start":
		err = start(ctx, out, pidFile, args[1])
	case "stop":
		err = stop(out, pidFile)
	case "status":
		err = status(out, pidFile)
	default:
		return 2
	}
	if err != nil && err != context.Canceled {
		_, _ = errOut.Write([]byte("gogo: " + err.Error() + "\n"))
		return 1
	}
	return 0
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }
