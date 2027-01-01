package proc

import (
	"errors"
	"os/exec"
	"runtime"
	"testing"
)

func TestOSWaitExitErrorCode(t *testing.T) {
	var shell, flag string
	if runtime.GOOS == "windows" {
		shell, flag = "cmd", "/C"
	} else {
		shell, flag = "sh", "-c"
	}
	cmd := exec.Command(shell, flag, "exit 3")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	err := (OS{}).Wait(cmd)
	var ee *ExitError
	if !errors.As(err, &ee) {
		t.Fatalf("Wait error = %v (%T), want *ExitError", err, err)
	}
	if ee.Code != 3 {
		t.Errorf("ExitError.Code = %d, want 3", ee.Code)
	}
}

func TestOSWaitCleanExitIsNil(t *testing.T) {
	var shell, flag string
	if runtime.GOOS == "windows" {
		shell, flag = "cmd", "/C"
	} else {
		shell, flag = "sh", "-c"
	}
	cmd := exec.Command(shell, flag, "exit 0")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := (OS{}).Wait(cmd); err != nil {
		t.Fatalf("Wait = %v, want nil", err)
	}
}
