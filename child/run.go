package child

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Run is a started command whose output is read by [Read]. Its owner calls Wait
// once the output is read, and Stop in every case.
type Run struct {
	cmd      *exec.Cmd
	stop     context.CancelFunc
	killTree func() error
	stdin    *os.File
	stdout   *os.File
	written  chan struct{}
	exited   chan struct{}
	inputErr error
	stopErr  error
	exitErr  error
}

// Start runs the command with input on its standard input, and returns while it
// works. What it prints on its standard error goes to stderr, until one second
// after its exit at most. The command is killed with everything it started when
// ctx is done or [Run.Stop] is called.
func (c Command) Start(ctx context.Context, input string, stderr io.Writer) (*Run, error) {
	stdinReader, stdinWriter, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	stdoutReader, stdoutWriter, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, stdinReader.Close(), stdinWriter.Close())
	}
	runCtx, stop := context.WithCancel(ctx)
	cmd := c.Cmd(runCtx)
	cmd.Stdin = stdinReader
	cmd.Stdout = stdoutWriter
	cmd.Stderr = stderr
	cmd.WaitDelay = outputGrace
	run := &Run{
		cmd:      cmd,
		stop:     stop,
		killTree: cmd.Cancel,
		stdin:    stdinWriter,
		stdout:   stdoutReader,
		written:  make(chan struct{}),
		exited:   make(chan struct{}),
	}
	cmd.Cancel = run.killAndKeepError
	startErr := cmd.Start()
	childEnds := errors.Join(stdinReader.Close(), stdoutWriter.Close())
	if startErr != nil {
		stop()
		return nil, errors.Join(startErr, childEnds, stdinWriter.Close(), stdoutReader.Close())
	}
	go run.write(input)
	go run.reap()
	if childEnds != nil {
		stop()
		return nil, errors.Join(childEnds, run.Wait())
	}
	return run, nil
}

// Stop kills the command and everything it started. It does nothing once the
// command has exited.
func (r *Run) Stop() {
	r.stop()
}

// Exited is closed once the command has exited and, on systems with process
// groups, its leftovers are killed.
func (r *Run) Exited() <-chan struct{} {
	return r.exited
}

// Wait waits for the command to exit and releases its output. A command blocked
// on an output nobody reads does not exit: [Run.Drain] or [Run.Stop] comes
// first. The error is the one of [exec.Cmd.Wait], joined with a failure to kill
// what the command started and a failure to write the input. A command that exits
// without reading all of its input is not a failure.
func (r *Run) Wait() error {
	<-r.exited
	return errors.Join(r.exitErr, r.closeStdout())
}

func (r *Run) killAndKeepError() error {
	r.stopErr = r.killTree()
	return nil
}

func (r *Run) write(input string) {
	defer close(r.written)
	r.inputErr = writeInput(r.stdin, input)
}

func writeInput(stdin io.WriteCloser, input string) error {
	_, err := io.Copy(stdin, strings.NewReader(input))
	err = errors.Join(err, closeOnce(stdin))
	if isReaderGone(err) || errors.Is(err, os.ErrClosed) {
		return nil
	}
	return err
}

func (r *Run) reap() {
	defer close(r.exited)
	waitErr := r.cmd.Wait()
	if errors.Is(waitErr, exec.ErrWaitDelay) {
		waitErr = nil
	}
	killErr := killLeftovers(r.cmd.Process)
	closeErr := closeOnce(r.stdin)
	<-r.written
	r.exitErr = errors.Join(waitErr, r.stopErr, killErr, closeErr, r.inputErr)
}

func (r *Run) closeStdout() error {
	return closeOnce(r.stdout)
}

func closeOnce(closer io.Closer) error {
	if err := closer.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
		return err
	}
	return nil
}
