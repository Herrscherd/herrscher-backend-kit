package health_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"slices"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"

	"github.com/Herrscherd/herrscher-backend-kit/health"
)

func TestCommandFailureTellsWhyTheCommandGaveNothing(t *testing.T) {
	broken := errors.New("broken pipe")
	for name, tc := range map[string]struct {
		err    error
		state  contracts.HealthState
		reason string
	}{
		"not in PATH":   {fmt.Errorf("start: %w", exec.ErrNotFound), contracts.HealthOff, "command not found"},
		"missing path":  {&fs.PathError{Op: "fork/exec", Path: "/x", Err: fs.ErrNotExist}, contracts.HealthOff, "command not found"},
		"another error": {broken, contracts.HealthDown, "command failed"},
	} {
		t.Run(name, func(t *testing.T) {
			assertUnreachable(t, health.CommandFailure(t.Context(), tc.err), tc.state, tc.reason)
		})
	}
}

func TestCommandFailureOfACommandCutShortIsDegraded(t *testing.T) {
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	late, cancelLate := context.WithTimeout(t.Context(), -time.Second)
	defer cancelLate()
	assertUnreachable(t, health.CommandFailure(canceled, exec.ErrNotFound), contracts.HealthDegraded, "canceled")
	assertUnreachable(t, health.CommandFailure(late, exec.ErrNotFound), contracts.HealthDegraded, "timeout")
}

func TestCommandFailureGivesTheExitStatus(t *testing.T) {
	err := exec.CommandContext(t.Context(), "go", "no-such-command").Run()
	exited, isExit := errors.AsType[*exec.ExitError](err)
	if !isExit {
		t.Fatalf("err = %v, want an exit error", err)
	}
	assertUnreachable(t, health.CommandFailure(t.Context(), err), contracts.HealthDown, exited.String())
}

func assertUnreachable(t *testing.T, got contracts.ProbeReport, state contracts.HealthState, reason string) {
	t.Helper()
	wantArgs := []contracts.Arg{contracts.Text("Reason", reason)}
	if got.State != state || got.Detail.Code != contracts.CodeHealthUnreachable || !slices.Equal(got.Detail.Args, wantArgs) {
		t.Fatalf("report = %+v, want %v unreachable for %q", got, state, reason)
	}
}
