//go:build !windows

package main

import (
	"context"
	"os/exec"
	"syscall"
	"time"
)

// command starts bin in its own process group, so stopping a run also ends
// the tools the agent spawned.
func command(ctx context.Context, cwd, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 15 * time.Second
	return cmd
}
