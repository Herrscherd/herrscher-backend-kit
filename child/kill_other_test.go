//go:build !unix

package child

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

func TestTheProcessIsKilledWhenItsTreeCannotBe(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), os.Args[0], "hang")
	cmd.Env = append(os.Environ(), "CHILD_TEST_HELPER=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := killAfterTreeFailure(cmd.Process, errors.New("taskkill refused")); err != nil {
		t.Fatalf("killAfterTreeFailure = %v, want nil", err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("the process ended by itself, want it killed")
	}
	if err := killAfterTreeFailure(cmd.Process, errors.New("taskkill refused")); err != nil {
		t.Fatalf("kill of an exited process = %v, want nil", err)
	}
}
