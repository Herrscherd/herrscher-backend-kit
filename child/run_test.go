package child_test

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/Herrscherd/herrscher-backend-kit/child"
)

const moreThanAPipeHolds = 1 << 20

func TestReadTakesTheOutputWhileTheInputIsWritten(t *testing.T) {
	input := strings.Repeat("0123456789abcdef", moreThanAPipeHolds/16)
	run := start(t, helper(helperEcho), input)
	text, err := readAll(run)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if text != input {
		t.Fatalf("read %d bytes, want the %d of the input", len(text), len(input))
	}
	if err := run.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
}

func TestWaitReportsTheExitFailure(t *testing.T) {
	var stderr strings.Builder
	run, err := helper(helperFail).Start(t.Context(), "", &stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer run.Stop()
	if err := run.Drain(); err != nil {
		t.Fatalf("Drain = %v, want nil", err)
	}
	failure, ok := errors.AsType[*exec.ExitError](run.Wait())
	if !ok || failure.ExitCode() != failCode {
		t.Fatalf("Wait = %v, want exit code %d", failure, failCode)
	}
	if !strings.Contains(stderr.String(), errHelper.Error()) {
		t.Fatalf("stderr = %q, want the message of the command", stderr.String())
	}
}

func TestStartReportsAMissingProgram(t *testing.T) {
	for _, argv := range [][]string{{"no-such-program-in-the-path"}, nil} {
		if _, err := (child.Command{Argv: argv}).Start(t.Context(), "hi", io.Discard); err == nil {
			t.Fatalf("Start of %v succeeded", argv)
		}
	}
}

func TestWaitReportsACommandThatNeverStarted(t *testing.T) {
	cmd := child.Command{Argv: []string{"no-such-program-in-the-path"}}.Cmd(t.Context())
	if err := child.Wait(cmd); err == nil {
		t.Fatal("Wait on a command that was never started returned no error")
	}
}

func TestTheEndOfTheContextKillsTheCommand(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	started := time.Now()
	run, err := helper(helperHang).Start(ctx, "", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer run.Stop()
	cancel()
	if _, err := readAll(run); err != nil {
		t.Fatalf("Read = %v, want the end of the output", err)
	}
	if err := run.Wait(); !errors.Is(err, context.Canceled) {
		if _, isExit := errors.AsType[*exec.ExitError](err); !isExit {
			t.Fatalf("Wait = %v, want the killed command reported", err)
		}
	}
	assertBounded(t, started)
}

func TestAReadErrorStopsTheCommand(t *testing.T) {
	refused := errors.New("refused")
	started := time.Now()
	run := start(t, helper(helperHang), "")
	_, err := child.Read(run, func(io.Reader) (string, error) { return "", refused })
	if !errors.Is(err, refused) {
		t.Fatalf("Read = %v, want the error of read", err)
	}
	if err := run.Wait(); err == nil {
		t.Fatal("Wait = nil, want the killed command reported")
	}
	assertBounded(t, started)
}

func TestALeftoverHoldingTheOutputDoesNotHoldTheCaller(t *testing.T) {
	pidPath := leftoverPidFile(t)
	started := time.Now()
	run := start(t, helper(helperSpawn, pidPath), "")
	text, err := readAll(run)
	if err != nil {
		t.Fatalf("Read = %v, want nil", err)
	}
	if text != "ok" {
		t.Fatalf("text = %q, want ok", text)
	}
	if err := run.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
	assertBounded(t, started)
}

func TestDrainLetsTheCommandFinish(t *testing.T) {
	run := start(t, helper(helperPrint, "1048576"), "")
	if _, err := child.Read(run, func(output io.Reader) (byte, error) {
		return bufio.NewReaderSize(output, 16).ReadByte()
	}); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if err := run.Drain(); err != nil {
		t.Fatalf("Drain = %v, want nil", err)
	}
	if err := run.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
}

func TestExitedClosesOnceTheCommandIsGone(t *testing.T) {
	run := start(t, helper(helperEcho), "hi")
	if _, err := readAll(run); err != nil {
		t.Fatal(err)
	}
	select {
	case <-run.Exited():
	case <-time.After(turnLimit):
		t.Fatal("Exited still open after the command ended")
	}
}

func TestInputTheCommandDoesNotReadIsNotAFailure(t *testing.T) {
	run := start(t, helper(helperSkip), strings.Repeat("x", moreThanAPipeHolds))
	if err := run.Drain(); err != nil {
		t.Fatal(err)
	}
	if err := run.Wait(); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
}

func TestCaptureOfACommandThatLeftAChildSucceeds(t *testing.T) {
	pidPath := leftoverPidFile(t)
	started := time.Now()
	got, err := helper(helperSpawn, pidPath).Capture(t.Context(), "", child.CaptureLimit)
	if err != nil || got.Stdout != "ok" {
		t.Fatalf("Capture = %q, %v, want ok", got.Stdout, err)
	}
	assertBounded(t, started)
}
