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

func killAfterTreeFailure(process *os.Process, treeErr error) error {
	err := process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return errors.Join(fmt.Errorf("taskkill: %w", treeErr), err)
}

func hasEnded(process *os.Process) bool {
	err := process.Signal(syscall.Signal(0))
	return errors.Is(err, os.ErrProcessDone) || errors.Is(err, syscall.EINVAL)
}

func isReaderGone(err error) bool {
	return errors.Is(err, syscall.ERROR_BROKEN_PIPE) || errors.Is(err, errPipeIsClosed)
}
