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
	err := syscall.Kill(-process.Pid, syscall.SIGKILL)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}

func killLeftovers(process *os.Process) error {
	return killGroup(process)
}

func isReaderGone(err error) bool {
	return errors.Is(err, syscall.EPIPE)
}
