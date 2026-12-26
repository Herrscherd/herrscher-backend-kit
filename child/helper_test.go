package child_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Herrscherd/herrscher-backend-kit/child"
)

const (
	helperVariable = "CHILD_TEST_HELPER"
	helperEcho     = "echo"
	helperSkip     = "skip-input"
	helperPrint    = "print"
	helperFail     = "fail"
	helperHang     = "hang"
	helperSpawn    = "spawn"
	helperLeave    = "leave-group"
	hangTime       = 30 * time.Second
	turnLimit      = 5 * time.Second
	failCode       = 3
)

func TestMain(m *testing.M) {
	if os.Getenv(helperVariable) == "" {
		os.Exit(m.Run())
	}
	if err := runHelper(os.Args[1], os.Args[2:]); err != nil {
		slog.Error("helper", "err", err)
		os.Exit(failCode)
	}
	os.Exit(0)
}

var errHelper = errors.New("helper failed")

func runHelper(name string, args []string) error {
	switch name {
	case helperEcho:
		_, err := io.Copy(os.Stdout, os.Stdin)
		return err
	case helperSkip:
		return nil
	case helperPrint:
		size, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}
		_, err = os.Stdout.WriteString(strings.Repeat("x", size))
		return err
	case helperHang:
		time.Sleep(hangTime)
		return nil
	case helperSpawn:
		return spawnHelper(args[0])
	case helperLeave:
		return leaveGroup(args[0], args[1])
	}
	return errHelper
}

func spawnHelper(pidPath string) error {
	cmd := exec.CommandContext(context.Background(), os.Args[0], helperHang)
	cmd.Stdout = os.Stdout
	if err := cmd.Start(); err != nil {
		return err
	}
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(cmd.Process.Pid)), 0o600); err != nil {
		return err
	}
	_, err := os.Stdout.WriteString("ok")
	return err
}

func helper(name string, args ...string) child.Command {
	return child.Command{
		Argv: append([]string{os.Args[0], name}, args...),
		Env:  append(os.Environ(), helperVariable+"=1"),
	}
}

func start(t *testing.T, command child.Command, input string) *child.Run {
	t.Helper()
	run, err := command.Start(t.Context(), input, io.Discard)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(run.Stop)
	return run
}

func readAll(run *child.Run) (string, error) {
	return child.Read(run, func(output io.Reader) (string, error) {
		text, err := io.ReadAll(output)
		return string(text), child.IgnoreCut(err)
	})
}

func leftoverPidFile(t *testing.T) string {
	t.Helper()
	pidPath := filepath.Join(t.TempDir(), "pid")
	t.Cleanup(func() {
		process, err := os.FindProcess(readPid(t, pidPath))
		if err != nil {
			return
		}
		if killErr := process.Kill(); killErr != nil && !errors.Is(killErr, os.ErrProcessDone) {
			t.Errorf("kill leftover: %v", killErr)
		}
	})
	return pidPath
}

func readPid(t *testing.T, pidPath string) int {
	t.Helper()
	raw, err := os.ReadFile(pidPath)
	if err != nil {
		t.Fatalf("leftover pid not written: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

func assertBounded(t *testing.T, started time.Time) {
	t.Helper()
	if elapsed := time.Since(started); elapsed > turnLimit {
		t.Fatalf("took %v, want at most %v", elapsed, turnLimit)
	}
}
