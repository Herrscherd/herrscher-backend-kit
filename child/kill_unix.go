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
	if isReaped(process) {
		return nil
	}
	groupErr := killRestOfGroup(process)
	leaderErr := process.Kill()
	if errors.Is(leaderErr, os.ErrProcessDone) {
		leaderErr = nil
	}
	return errors.Join(groupErr, leaderErr)
}

func isReaped(process *os.Process) bool {
	return errors.Is(process.Signal(syscall.Signal(0)), os.ErrProcessDone)
}

func killRestOfGroup(process *os.Process) error {
	err := syscall.Kill(-process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}

func isReaderGone(err error) bool {
	return errors.Is(err, syscall.EPIPE)
}
