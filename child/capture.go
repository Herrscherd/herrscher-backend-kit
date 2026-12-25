package child

import (
	"bytes"
	"context"
	"errors"
	"io"
	"regexp"
	"strings"
)

// CaptureLimit is how many bytes of the standard error [Command.Capture] keeps,
// and the usual limit for its standard output.
const CaptureLimit = 256 << 10

const (
	controlSequence = `\[[\x30-\x3f]*[\x20-\x2f]*[\x40-\x7e]?`
	controlString   = `[\]PX^_][^\x00-\x1f]*(?:\x07|\x1b\\)?`
	shortEscape     = `[\x20-\x2f]*[\x30-\x7e]?`
)

var escapeSequence = regexp.MustCompile(`\x1b(?:` + controlSequence + `|` + controlString + `|` + shortEscape + `)`)

// Output is what a captured command printed.
type Output struct {
	// Stdout is the start of the standard output, up to the limit.
	Stdout string
	// Stderr is the start of the standard error, up to [CaptureLimit].
	Stderr string
	// IsStdoutCut says the command printed more than Stdout holds.
	IsStdoutCut bool
}

// Capture runs the command to its end with input on its standard input, and
// keeps at most stdoutLimit bytes of its standard output. The rest is read and
// dropped, so the command never blocks on it. A command that left something
// running is not a failure, and on systems with process groups what it left is
// killed. The output is returned with the error of [Run.Wait] when there is one.
func (c Command) Capture(ctx context.Context, input string, stdoutLimit int) (Output, error) {
	stderr := &cappedBuffer{limit: CaptureLimit}
	run, err := c.Start(ctx, input, stderr)
	if err != nil {
		return Output{}, err
	}
	defer run.Stop()
	stdout := &cappedBuffer{limit: stdoutLimit}
	_, readErr := Read(run, func(output io.Reader) (int64, error) {
		return io.Copy(stdout, output)
	})
	err = errors.Join(IgnoreCut(readErr), run.Wait())
	return Output{Stdout: stdout.data.String(), Stderr: stderr.data.String(), IsStdoutCut: stdout.isCut}, err
}

// Mentions says whether either output contains text, whatever the case.
func (o Output) Mentions(text string) bool {
	lowerText := strings.ToLower(text)
	return strings.Contains(strings.ToLower(o.Stdout), lowerText) || strings.Contains(strings.ToLower(o.Stderr), lowerText)
}

type cappedBuffer struct {
	data  bytes.Buffer
	limit int
	isCut bool
}

func (b *cappedBuffer) Write(data []byte) (int, error) {
	accepted := min(len(data), max(b.limit-b.data.Len(), 0))
	if accepted < len(data) {
		b.isCut = true
	}
	if _, err := b.data.Write(data[:accepted]); err != nil {
		return 0, err
	}
	return len(data), nil
}

// StripANSI removes the terminal escape sequences of text, such as the colours,
// links and titles a CLI prints even when nobody reads them.
func StripANSI(text string) string {
	return escapeSequence.ReplaceAllString(text, "")
}
