package child

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
)

func TestTheProcessIsKilledWhenItsTreeCannotBe(t *testing.T) {
	refused := errors.New("taskkill refused")
	cmd := exec.CommandContext(t.Context(), os.Args[0], "hang")
	cmd.Env = append(os.Environ(), "CHILD_TEST_HELPER=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := killAfterTreeFailure(cmd.Process, refused); !errors.Is(err, refused) {
		t.Fatalf("killAfterTreeFailure = %v, want the tree that was left reported", err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("the process ended by itself, want it killed")
	}
}

func TestAnExitedProcessHasEndedBeforeAndAfterTheWait(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), os.Args[0], "hang")
	cmd.Env = append(os.Environ(), "CHILD_TEST_HELPER=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if hasEnded(cmd.Process) {
		t.Fatal("a running process is taken for one that ended")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	waitForExit(t, cmd.Process)
	assertNothingLeftToKill(t, cmd.Process)
	if err := cmd.Wait(); err == nil {
		t.Fatal("the process ended by itself, want it killed")
	}
	assertNothingLeftToKill(t, cmd.Process)
}

func waitForExit(t *testing.T, process *os.Process) {
	t.Helper()
	err := process.WithHandle(func(handle uintptr) {
		if _, err := syscall.WaitForSingleObject(syscall.Handle(handle), syscall.INFINITE); err != nil {
			t.Errorf("wait for the exit: %v", err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertNothingLeftToKill(t *testing.T, process *os.Process) {
	t.Helper()
	if !hasEnded(process) {
		t.Fatal("an exited process is taken for a running one")
	}
	if err := killGroup(process); err != nil {
		t.Fatalf("killGroup = %v, want nothing to kill", err)
	}
	if err := killAfterTreeFailure(process, errors.New("no such process")); err != nil {
		t.Fatalf("killAfterTreeFailure = %v, want an exited process not to be a failure", err)
	}
}
