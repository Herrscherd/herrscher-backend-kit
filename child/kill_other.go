//go:build !unix

package child

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"time"
)

const treeKillLimit = 10 * time.Second

func groupChild(*exec.Cmd) {}

func killGroup(process *os.Process) error {
	ctx, cancel := context.WithTimeout(context.Background(), treeKillLimit)
	defer cancel()
	treeErr := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(process.Pid)).Run()
	if treeErr == nil {
		return nil
	}
	return killAfterTreeFailure(process, treeErr)
}

func killAfterTreeFailure(process *os.Process, treeErr error) error {
	slog.Warn("taskkill failed, killing the child process only", "error", treeErr)
	err := process.Kill()
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	return nil
}

func killLeftovers(*os.Process) error {
	return nil
}
