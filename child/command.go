// Package child runs the CLI of a Herrscher backend as a child process.
//
// It owns the life of that process: the input written while the output is read,
// the output bounded, and the whole process group killed when the turn ends or
// its context is done, so that nothing the CLI left in the background holds a
// turn open. The arguments, the output format and the errors shown to a user
// belong to the backend. It is made for the cursor, grok, antigravity, codex and
// claude backends.
//
// A CLI that keeps a conversation open goes through [Command.Start]; a question
// with one short answer goes through [Command.Capture].
package child

import (
	"context"
	"errors"
	"os/exec"
	"strings"
)

// Command names a program to run and where to run it.
type Command struct {
	// Argv is the program followed by its arguments.
	Argv []string
	// Dir is the working directory, the one of the caller when empty.
	Dir string
	// Env is the environment, the one of the caller when nil.
	Env []string
}

// SplitCommand cuts a command setting on spaces, and returns fallback alone when
// the setting is blank.
func SplitCommand(setting, fallback string) []string {
	fields := strings.Fields(setting)
	if len(fields) == 0 {
		return []string{fallback}
	}
	return fields
}

// Cmd returns the command ready to be wired and started by the caller. Its
// Cancel function runs when ctx is done and kills the process, even when it left
// its group, and the group it started. A caller may also run Cancel itself once
// the command has started. It returns an error when something may still run, and
// does nothing once the command was waited for. [exec.Cmd.Wait] reports that error
// only when the command then exits with success, and its exit status otherwise.
func (c Command) Cmd(ctx context.Context) *exec.Cmd {
	var program string
	var args []string
	if len(c.Argv) > 0 {
		program, args = c.Argv[0], c.Argv[1:]
	}
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = c.Dir
	cmd.Env = c.Env
	groupChild(cmd)
	cmd.Cancel = func() error {
		return killGroup(cmd.Process)
	}
	return cmd
}

// Wait waits for cmd, started from [Command.Cmd], and kills what it left running
// on systems with process groups. It does so at once, because the group keeps its
// number only while one of its processes lives. A command that left something
// holding its output is not a failure. A command that was never started is one.
func Wait(cmd *exec.Cmd) error {
	waitErr := cmd.Wait()
	if errors.Is(waitErr, exec.ErrWaitDelay) {
		waitErr = nil
	}
	if cmd.Process == nil {
		return waitErr
	}
	return errors.Join(waitErr, killRestOfGroup(cmd.Process))
}
