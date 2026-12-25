package child

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

type failingStdin struct {
	err error
}

func (s failingStdin) Write([]byte) (int, error) { return 0, s.err }

func (s failingStdin) Close() error { return nil }

func TestWriteInputReportsWhatIsNotAnEarlyExit(t *testing.T) {
	broken := errors.New("disk on fire")
	for _, tc := range []struct {
		name string
		err  error
		want error
	}{
		{"broken write", broken, broken},
		{"reader gone", &os.PathError{Op: "write", Path: "stdin", Err: syscall.EPIPE}, nil},
		{"closed by the exit", os.ErrClosed, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := writeInput(failingStdin{err: tc.err}, "hello"); !errors.Is(err, tc.want) {
				t.Fatalf("writeInput = %v, want %v", err, tc.want)
			}
		})
	}
}
