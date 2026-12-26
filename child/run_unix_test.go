//go:build unix

package child_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Herrscherd/herrscher-backend-kit/child"
)

const settleTime = 200 * time.Millisecond

const escapeAndPrint = "setsid sh -c 'echo $$ > %[1]s; exec sleep 30' &\nwhile [ ! -s %[1]s ]; do :; done\nprintf ok"

func shell(script string, args ...any) child.Command {
	return child.Command{Argv: []string{"sh", "-c", fmt.Sprintf(script, args...)}}
}

func isGone(pid int) bool {
	if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		return true
	}
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return false
	}
	_, state, _ := strings.Cut(string(stat), ") ")
	return strings.HasPrefix(state, "Z") || strings.HasPrefix(state, "X")
}

func assertGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !isGone(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("leftover %d still alive", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestTheExitKillsWhatTheCommandLeft(t *testing.T) {
	pidPath := leftoverPidFile(t)
	run := start(t, helper(helperSpawn, pidPath), "")
	if err := run.Drain(); err != nil {
		t.Fatal(err)
	}
	if err := run.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
	assertGone(t, readPid(t, pidPath))
}

func TestStopKillsTheWholeGroup(t *testing.T) {
	pidPath := leftoverPidFile(t)
	run := start(t, shell("sleep 30 &\necho $! > %s\necho ready\nsleep 30", pidPath), "")
	if _, err := child.Read(run, func(output io.Reader) (int, error) {
		return io.ReadFull(output, make([]byte, len("ready")))
	}); err != nil {
		t.Fatal(err)
	}
	run.Stop()
	if err := run.Wait(); err == nil {
		t.Fatal("Wait = nil, want the killed command reported")
	}
	assertGone(t, readPid(t, pidPath))
}

func TestStopKillsACommandThatLeftItsGroup(t *testing.T) {
	joinedPath, leftPath := leftoverPidFile(t), leftoverPidFile(t)
	started := time.Now()
	run := start(t, helper(helperLeave, joinedPath, leftPath), "")
	if _, err := child.Read(run, func(output io.Reader) (int, error) {
		return io.ReadFull(output, make([]byte, len("ready")))
	}); err != nil {
		t.Fatal(err)
	}
	run.Stop()
	if err := run.Wait(); err == nil {
		t.Fatal("Wait = nil, want the killed command reported")
	}
	assertBounded(t, started)
	assertGone(t, readPid(t, leftPath))
}

func TestAnEscapedLeftoverHoldingTheOutputIsCutAfterTheGrace(t *testing.T) {
	pidPath := leftoverPidFile(t)
	started := time.Now()
	run := start(t, shell(escapeAndPrint, pidPath), "")
	var cut error
	text, err := child.Read(run, func(output io.Reader) (string, error) {
		var kept []byte
		kept, cut = io.ReadAll(output)
		return string(kept), child.IgnoreCut(cut)
	})
	if err != nil || text != "ok" {
		t.Fatalf("Read = %q, %v, want ok", text, err)
	}
	if cut == nil {
		t.Fatal("the output ended by itself, the grace was not exercised")
	}
	if err := run.Drain(); err != nil {
		t.Fatalf("Drain = %v, want nil", err)
	}
	if err := run.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
	assertBounded(t, started)
}

func TestAnEscapedLeftoverHoldingTheErrorsDoesNotHoldTheCaller(t *testing.T) {
	pidPath := leftoverPidFile(t)
	started := time.Now()
	script := "setsid sh -c 'echo $$ > %[1]s; exec sleep 30' >/dev/null &\nwhile [ ! -s %[1]s ]; do :; done\nprintf oops >&2"
	var stderr strings.Builder
	run, err := shell(script, pidPath).Start(t.Context(), "", &stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer run.Stop()
	if err := run.Drain(); err != nil {
		t.Fatal(err)
	}
	if err := run.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
	if stderr.String() != "oops" {
		t.Fatalf("stderr = %q, want oops", stderr.String())
	}
	assertBounded(t, started)
}

func TestCmdKillsTheWholeGroupWhenItsContextIsDone(t *testing.T) {
	pidPath := leftoverPidFile(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cmd := shell("sleep 30 &\necho $! > %s\necho ready\nsleep 30", pidPath).Cmd(ctx)
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(output, make([]byte, len("ready"))); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := cmd.Wait(); err == nil {
		t.Fatal("Wait = nil, want the killed command reported")
	}
	assertGone(t, readPid(t, pidPath))
}

func TestCancelLeavesTheGroupOfACommandAlreadyWaitedFor(t *testing.T) {
	pidPath := leftoverPidFile(t)
	cmd := shell("sleep 30 &\necho $! > %s", pidPath).Cmd(t.Context())
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Cancel(); err != nil {
		t.Fatalf("Cancel = %v, want nil", err)
	}
	time.Sleep(settleTime)
	if isGone(readPid(t, pidPath)) {
		t.Fatal("Cancel killed a group whose number may belong to another command")
	}
}

func TestWaitKillsWhatTheCommandLeft(t *testing.T) {
	pidPath := leftoverPidFile(t)
	cmd := shell("sleep 30 &\necho $! > %s", pidPath).Cmd(t.Context())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(cmd); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
	assertGone(t, readPid(t, pidPath))
}

func TestAnEscapedLeftoverHoldingTheInputDoesNotHoldTheCaller(t *testing.T) {
	pidPath := leftoverPidFile(t)
	started := time.Now()
	script := "exec 3<&0\nsetsid sh -c 'echo $$ > %[1]s; exec sleep 30' <&3 >/dev/null &\nwhile [ ! -s %[1]s ]; do :; done\nprintf ok"
	run := start(t, shell(script, pidPath), strings.Repeat("x", moreThanAPipeHolds))
	text, err := readAll(run)
	if err != nil || text != "ok" {
		t.Fatalf("Read = %q, %v, want ok", text, err)
	}
	if err := run.Wait(); err != nil {
		t.Fatalf("Wait = %v, want the unread input ignored", err)
	}
	assertBounded(t, started)
}

func TestCaptureKillsTheWholeGroupAtTheDeadline(t *testing.T) {
	pidPath := leftoverPidFile(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if _, err := shell("sleep 30 &\necho $! > %s\nsleep 30", pidPath).Capture(ctx, "", child.CaptureLimit); err == nil {
		t.Fatal("Capture of a hanging command returned no error")
	}
	assertGone(t, readPid(t, pidPath))
}

func TestCaptureKillsWhatTheCommandLeft(t *testing.T) {
	pidPath := leftoverPidFile(t)
	got, err := shell("sleep 30 &\necho $! > %s\nprintf ok", pidPath).Capture(t.Context(), "", child.CaptureLimit)
	if err != nil || got.Stdout != "ok" {
		t.Fatalf("Capture = %q, %v, want ok", got.Stdout, err)
	}
	assertGone(t, readPid(t, pidPath))
}
