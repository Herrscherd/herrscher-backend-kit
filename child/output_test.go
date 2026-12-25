package child_test

import (
	"bufio"
	"errors"
	"io"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/child"
)

func TestCaptureKeepsTheStartOfALongOutput(t *testing.T) {
	const limit = 100
	for _, tc := range []struct {
		printed string
		want    child.Output
	}{
		{"100", child.Output{Stdout: strings.Repeat("x", limit)}},
		{"1048576", child.Output{Stdout: strings.Repeat("x", limit), IsStdoutCut: true}},
	} {
		t.Run(tc.printed, func(t *testing.T) {
			got, err := helper(helperPrint, tc.printed).Capture(t.Context(), "", limit)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("Capture = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestCaptureWritesTheInput(t *testing.T) {
	got, err := helper(helperEcho).Capture(t.Context(), "hi", child.CaptureLimit)
	if err != nil {
		t.Fatal(err)
	}
	if got.Stdout != "hi" {
		t.Fatalf("stdout = %q, want hi", got.Stdout)
	}
}

func TestCaptureReturnsTheOutputOfAFailure(t *testing.T) {
	got, err := helper(helperFail).Capture(t.Context(), "", child.CaptureLimit)
	if _, isExit := errors.AsType[*exec.ExitError](err); !isExit {
		t.Fatalf("err = %v, want an exit error", err)
	}
	if !got.Mentions("HELPER FAILED") || got.Mentions("signed out") {
		t.Fatalf("Mentions misread stderr %q", got.Stderr)
	}
}

func TestReadLineReturnsLinesLongerThanTheBuffer(t *testing.T) {
	long := strings.Repeat("y", 100) + "\n"
	reader := bufio.NewReaderSize(strings.NewReader(long+"last"), 16)
	line, err := child.ReadLine(reader, len(long))
	if err != nil || string(line) != long {
		t.Fatalf("ReadLine = %q, %v, want the long line", line, err)
	}
	line, err = child.ReadLine(reader, len(long))
	if !errors.Is(err, io.EOF) || string(line) != "last" {
		t.Fatalf("ReadLine = %q, %v, want the last line with io.EOF", line, err)
	}
}

func TestReadLineRefusesALineOverTheLimit(t *testing.T) {
	reader := bufio.NewReaderSize(strings.NewReader(strings.Repeat("y", 100)), 16)
	if line, err := child.ReadLine(reader, 99); !errors.Is(err, child.ErrLineTooLong) || line != nil {
		t.Fatalf("ReadLine = %q, %v, want ErrLineTooLong alone", line, err)
	}
}

func TestReadLineHoldsNoMoreThanTheLimit(t *testing.T) {
	const limit = 100
	line, err := child.ReadLine(bufio.NewReaderSize(strings.NewReader(strings.Repeat("y", limit-1)+"\n"), 16), limit)
	if err != nil || len(line) != limit {
		t.Fatalf("ReadLine = %d bytes, %v, want a line of %d", len(line), err, limit)
	}
	if cap(line) > limit {
		t.Fatalf("cap = %d, want at most %d", cap(line), limit)
	}
}

func TestStripANSIRemovesEscapes(t *testing.T) {
	for name, text := range map[string]string{
		"colours":             "\x1b[1;32mauto\x1b[0m - Auto",
		"function key":        "\x1b[3~auto - Auto",
		"link ended by ST":    "\x1b]8;;https://example.com\x1b\\auto\x1b]8;;\x1b\\ - Auto",
		"title ended by BEL":  "\x1b]0;agent models\aauto - Auto",
		"character set":       "\x1b(Bauto - Auto",
		"cursor kept and set": "\x1b7auto\x1b8 - Auto",
		"cut at the end":      "auto - Auto\x1b[1;",
	} {
		t.Run(name, func(t *testing.T) {
			if got := child.StripANSI(text); got != "auto - Auto" {
				t.Fatalf("StripANSI = %q, want %q", got, "auto - Auto")
			}
		})
	}
}

func TestSplitCommandFallsBackOnABlankSetting(t *testing.T) {
	for setting, want := range map[string][]string{
		"":                  {"agent"},
		"  \t":              {"agent"},
		" ssh  host agent ": {"ssh", "host", "agent"},
	} {
		if got := child.SplitCommand(setting, "agent"); !slices.Equal(got, want) {
			t.Fatalf("SplitCommand(%q) = %q, want %q", setting, got, want)
		}
	}
}
