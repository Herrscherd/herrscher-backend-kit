package child

import (
	"errors"
	"io"
	"os"
	"testing"
)

func TestWaitReportsATreeThatStopCouldNotKill(t *testing.T) {
	refused := errors.New("taskkill refused")
	command := Command{
		Argv: []string{os.Args[0], "hang"},
		Env:  append(os.Environ(), "CHILD_TEST_HELPER=1"),
	}
	run, err := command.Start(t.Context(), "", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	run.killTree = func() error {
		return errors.Join(refused, run.cmd.Process.Kill())
	}
	run.Stop()
	if err := run.Wait(); !errors.Is(err, refused) {
		t.Fatalf("Wait = %v, want the tree that was left reported", err)
	}
}
