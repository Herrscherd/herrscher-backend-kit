//go:build unix

package child_test

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

func leaveGroup(joinedPath, leftPath string) error {
	joined, err := startHanging(joinedPath, &syscall.SysProcAttr{Setpgid: true})
	if err != nil {
		return err
	}
	if _, err := startHanging(leftPath, nil); err != nil {
		return err
	}
	if err := syscall.Setpgid(0, joined); err != nil {
		return err
	}
	if _, err := os.Stdout.WriteString("ready"); err != nil {
		return err
	}
	time.Sleep(hangTime)
	return nil
}

func startHanging(pidPath string, attributes *syscall.SysProcAttr) (int, error) {
	cmd := exec.CommandContext(context.Background(), os.Args[0], helperHang)
	cmd.SysProcAttr = attributes
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	return pid, os.WriteFile(pidPath, []byte(strconv.Itoa(pid)), 0o600)
}
