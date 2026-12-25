// Package child runs the CLI of a Herrscher backend as a child process.
//
// It owns the life of that process: the input written while the output is read,
// the output bounded, and the whole process group killed when the turn ends or
// its context is done, so that nothing the CLI left in the background holds a
// turn open. The arguments, the output format and the errors shown to a user
// belong to the backend. The cursor, grok, antigravity and codex backends import
// it.
//
// A CLI that keeps a conversation open goes through [Command.Start]; a question
// with one short answer goes through [Command.Capture].
//
// On systems without process groups a tree that taskkill cannot kill is reported
// to the default [log/slog] logger.
package child

import (
	"context"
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
// Cancel function, run when ctx is done, kills the process and everything it
// started; a caller that stops the command by itself runs it too, once the
// command has started.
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
