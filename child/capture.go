package child

import (
	"bytes"
	"context"
	"strings"
	"time"
)

// CaptureLimit is how many bytes of the standard error [Command.Capture] keeps,
// and the usual limit for its standard output.
const CaptureLimit = 256 << 10

const captureWaitDelay = 2 * time.Second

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
// dropped, so the command never blocks on it. The output is returned with the
// error of [exec.Cmd.Run] when there is one.
func (c Command) Capture(ctx context.Context, input string, stdoutLimit int) (Output, error) {
	stdout := &cappedBuffer{limit: stdoutLimit}
	stderr := &cappedBuffer{limit: CaptureLimit}
	cmd := c.Cmd(ctx)
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.WaitDelay = captureWaitDelay
	err := cmd.Run()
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

// StripANSI removes the terminal escape sequences of text, such as the colours a
// CLI prints even when nobody reads them.
func StripANSI(text string) string {
	kept := make([]rune, 0, len(text))
	inEscape := false
	for _, char := range text {
		switch {
		case char == '\x1b':
			inEscape = true
		case inEscape && ((char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z')):
			inEscape = false
		case !inEscape:
			kept = append(kept, char)
		}
	}
	return string(kept)
}
