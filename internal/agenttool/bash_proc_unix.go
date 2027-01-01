//go:build !windows

package agenttool

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// ConfigureProcessGroup puts cmd into its own process group so timeout or
// context cancellation kills the entire process tree rather than only the
// shell wrapper, and bounds pipe-close wait so orphaned descriptors cannot hang
// cmd.Run/cmd.Wait indefinitely.
func ConfigureProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = 2 * time.Second
}

// prepareBashCmd puts cmd into its own process group without installing
// os/exec's Cancel/WaitDelay watchers. The bash tool cancels the group itself
// via killBashCmd; the watchers would depend on cmd.Wait to drain os/exec's
// result channel, which a reaper-backed Proc never calls, leaking a goroutine
// per command.
func prepareBashCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killBashCmd kills cmd's whole process group, mirroring the Cancel closure
// ConfigureProcessGroup installs, so a timeout tears down the full tree.
func killBashCmd(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}
