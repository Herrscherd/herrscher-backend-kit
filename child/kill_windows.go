package child

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

const (
	treeKillLimit   = 10 * time.Second
	errPipeIsClosed = syscall.Errno(232)
)

func groupChild(*exec.Cmd) {}

func killGroup(process *os.Process) error {
	if hasEnded(process) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), treeKillLimit)
	defer cancel()
	treeErr := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(process.Pid)).Run()
	if treeErr == nil {
		return nil
	}
	return killAfterTreeFailure(process, treeErr)
}

func killRestOfGroup(*os.Process) error {
	return nil
}

func killAfterTreeFailure(process *os.Process, treeErr error) error {
	err := process.Kill()
	if err != nil && hasEnded(process) {
		return nil
	}
	return errors.Join(fmt.Errorf("taskkill: %w", treeErr), err)
}

func hasEnded(process *os.Process) bool {
	hasExited := false
	releasedErr := process.WithHandle(func(handle uintptr) {
		event, err := syscall.WaitForSingleObject(syscall.Handle(handle), 0)
		hasExited = err == nil && event == syscall.WAIT_OBJECT_0
	})
	return hasExited || releasedErr != nil
}

func isReaderGone(err error) bool {
	return errors.Is(err, syscall.ERROR_BROKEN_PIPE) || errors.Is(err, errPipeIsClosed)
}
