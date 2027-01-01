// Package proc is the seam through which pigo's command-running tools launch
// child processes. By default it drives os/exec directly. An embedder that
// reaps every child process itself (for example a SIGCHLD wait4(-1) loop) can
// inject a reaper-backed Proc at startup; without it, its reaper can reap a
// child before os/exec's Wait runs, surfacing as an intermittent
// "waitid: no child processes" failure under load.
package proc

import (
	"errors"
	"fmt"
	"os/exec"
)

// Proc starts and waits on a child process, mirroring os/exec's split of
// Start + Wait so callers can drain stdout/stderr between the two.
type Proc interface {
	// Start starts cmd without waiting for it, like (*exec.Cmd).Start.
	Start(cmd *exec.Cmd) error
	// Wait waits for a previously started cmd to exit. It returns nil for a
	// clean exit (status 0), *ExitError for a non-zero status or a signal
	// death, or the underlying error otherwise.
	Wait(cmd *exec.Cmd) error
}

// ExitError reports a child's exit status across a Proc boundary. Both the
// default os/exec Proc and an injected reaper Proc return this type, so tools
// read the exit code without depending on os/exec's concrete *exec.ExitError.
type ExitError struct {
	// Code is the process exit status, or -1 when the process was killed by a
	// signal rather than exiting normally.
	Code int
}

func (e *ExitError) Error() string { return fmt.Sprintf("exit status %d", e.Code) }

// OS drives child processes with os/exec directly and is the default Proc.
type OS struct{}

func (OS) Start(cmd *exec.Cmd) error { return cmd.Start() }

func (OS) Wait(cmd *exec.Cmd) error { return mapExitError(cmd.Wait()) }

// Default is the Proc used by tools that do not set their own. Embedders with
// their own child reaper replace it before starting any session; a tool with
// an explicit Proc field ignores Default.
var Default Proc = OS{}

// mapExitError normalizes a nil exit, non-zero exit, or signal death to the
// stable *ExitError type.
func mapExitError(err error) error {
	if err == nil {
		return nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return &ExitError{Code: ee.ExitCode()}
	}
	return err
}
