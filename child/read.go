package child

import (
	"bufio"
	"errors"
	"io"
	"os"
	"time"
)

const (
	outputGrace      = time.Second
	lineGrowthFactor = 2
)

// ErrLineTooLong reports a line of output longer than the reader accepts.
var ErrLineTooLong = errors.New("output line is too long")

type readOutcome[Result any] struct {
	value Result
	err   error
}

// Read hands the output of run to read and returns what it makes of it. Once the
// command has exited, read has one second left: a process that escaped the kill
// and still holds the output open does not hold the caller. A read cut that way
// ends with an error [IgnoreCut] recognises. Any error of read stops the command.
func Read[Result any](run *Run, read func(output io.Reader) (Result, error)) (Result, error) {
	reads := make(chan readOutcome[Result], 1)
	go func() {
		value, err := read(run.stdout)
		reads <- readOutcome[Result]{value: value, err: err}
	}()
	var outcome readOutcome[Result]
	select {
	case outcome = <-reads:
	case <-run.exited:
		graced, err := awaitOutputGrace(run, reads)
		if err != nil {
			run.stop()
			var zero Result
			return zero, err
		}
		outcome = graced
	}
	if outcome.err != nil {
		run.stop()
	}
	return outcome.value, outcome.err
}

func awaitOutputGrace[Result any](run *Run, reads <-chan readOutcome[Result]) (readOutcome[Result], error) {
	err := run.stdout.SetReadDeadline(time.Now().Add(outputGrace))
	if err == nil {
		return <-reads, nil
	}
	if !errors.Is(err, os.ErrNoDeadline) {
		return readOutcome[Result]{}, err
	}
	timer := time.NewTimer(outputGrace)
	defer timer.Stop()
	select {
	case outcome := <-reads:
		return outcome, nil
	case <-timer.C:
	}
	if err := run.closeStdout(); err != nil {
		return readOutcome[Result]{}, err
	}
	return <-reads, nil
}

// Drain reads the rest of the output and drops it, so that the command is never
// blocked on a full pipe. An output cut short after the exit is not an error.
func (r *Run) Drain() error {
	_, err := Read(r, func(output io.Reader) (int64, error) {
		return io.Copy(io.Discard, output)
	})
	return IgnoreCut(err)
}

// IgnoreCut returns nil for the error a read ends with when [Read] cut it after
// the command exited, and any other error as it is.
func IgnoreCut(err error) error {
	if errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, os.ErrClosed) {
		return nil
	}
	return err
}

// ReadLine returns the next line of reader with its line feed, whatever the size
// of its buffer. The last line comes with the error that ended the output. A line
// longer than limit bytes ends with [ErrLineTooLong], and the reader is left in the
// middle of it. The line never holds more than limit bytes of memory.
func ReadLine(reader *bufio.Reader, limit int) ([]byte, error) {
	var line []byte
	for {
		chunk, err := reader.ReadSlice('\n')
		if len(line)+len(chunk) > limit {
			return nil, ErrLineTooLong
		}
		line = appendWithinLimit(line, chunk, limit)
		if !errors.Is(err, bufio.ErrBufferFull) {
			return line, err
		}
	}
}

func appendWithinLimit(line, chunk []byte, limit int) []byte {
	needed := len(line) + len(chunk)
	if needed > cap(line) {
		grown := make([]byte, len(line), min(max(lineGrowthFactor*cap(line), needed), limit))
		copy(grown, line)
		line = grown
	}
	return append(line, chunk...)
}
