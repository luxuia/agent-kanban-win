//go:build windows

package main

import (
	"context"
	"os/exec"
	"strconv"
	"time"
)

// command starts bin, and stopping a run ends the tools it spawned too.
// Windows has no process groups: taskkill /T walks the process tree instead.
// A Job Object would be tighter, but this needs no extra dependency.
func command(ctx context.Context, cwd, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	}
	cmd.WaitDelay = 15 * time.Second
	return cmd
}
