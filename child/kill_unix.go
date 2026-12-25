//go:build unix

package child

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func groupChild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func killGroup(process *os.Process) error {
	groupErr := syscall.Kill(-process.Pid, syscall.SIGKILL)
	if errors.Is(groupErr, syscall.ESRCH) {
		groupErr = nil
	}
	leaderErr := process.Kill()
	if errors.Is(leaderErr, os.ErrProcessDone) {
		leaderErr = nil
	}
	return errors.Join(groupErr, leaderErr)
}

func killLeftovers(process *os.Process) error {
	return killGroup(process)
}

func isReaderGone(err error) bool {
	return errors.Is(err, syscall.EPIPE)
}
