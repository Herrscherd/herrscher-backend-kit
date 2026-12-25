package child

import (
	"errors"
	"os"
	"os/exec"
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
