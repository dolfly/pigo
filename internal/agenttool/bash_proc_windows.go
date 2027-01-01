//go:build windows

package agenttool

import (
	"os/exec"
	"time"
)

func ConfigureProcessGroup(cmd *exec.Cmd) {
	cmd.WaitDelay = 2 * time.Second
}

// prepareBashCmd is a no-op on Windows: there is no process group to set, and
// the bash tool cancels the process directly via killBashCmd.
func prepareBashCmd(cmd *exec.Cmd) {}

// killBashCmd kills the command's process directly (Windows has no process
// groups), mirroring the Cancel closure semantics on Unix.
func killBashCmd(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}
