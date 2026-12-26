// Package health writes the reports of a Herrscher backend that checks its CLI.
//
// It owns the reports that several backends share: the CLI answered, it cannot be
// reached, its command failed. The command to run, the reading of its answer and
// the way to sign in belong to the backend. It is made for the cursor, grok,
// antigravity, codex and claude backends.
package health

import (
	"context"
	"errors"
	"io/fs"
	"os/exec"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	reasonTimeout         = "timeout"
	reasonCanceled        = "canceled"
	reasonCommandNotFound = "command not found"
	reasonCommandFailed   = "command failed"
)

// Connected reports a CLI that answered as expected.
func Connected() contracts.ProbeReport {
	return contracts.ProbeReport{State: contracts.HealthOK, Detail: contracts.Notice{Code: contracts.CodeHealthConnected}}
}

// Unreachable reports a CLI that gave no usable answer, with the reason shown to
// the user.
func Unreachable(state contracts.HealthState, reason string) contracts.ProbeReport {
	return contracts.ProbeReport{
		State:  state,
		Detail: contracts.Notice{Code: contracts.CodeHealthUnreachable, Args: []contracts.Arg{contracts.Text("Reason", reason)}},
	}
}

// CommandFailure reports the error err of a command run under ctx. A command cut
// short is degraded, one that is not installed is off, and one that ran and failed
// is down with its exit status.
func CommandFailure(ctx context.Context, err error) contracts.ProbeReport {
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return Unreachable(contracts.HealthDegraded, reasonTimeout)
	case ctx.Err() != nil:
		return Unreachable(contracts.HealthDegraded, reasonCanceled)
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		return Unreachable(contracts.HealthOff, reasonCommandNotFound)
	}
	if exited, isExit := errors.AsType[*exec.ExitError](err); isExit {
		return Unreachable(contracts.HealthDown, exited.String())
	}
	return Unreachable(contracts.HealthDown, reasonCommandFailed)
}
