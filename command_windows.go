//go:build windows

package main

import (
	"context"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

// createNoWindow is the Win32 CREATE_NO_WINDOW flag. A GUI app has no console;
// spawning a console child without it flashes a black window on the desktop.
// This applies to headless CLI drivers and quota probes, never to a PTY session.
const createNoWindow = 0x08000000

func hiddenProcess() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
}

// command starts bin, and stopping a run ends the tools it spawned too.
// Windows has no process groups: taskkill /T walks the process tree instead.
// A Job Object would be tighter, but this needs no extra dependency.
func command(ctx context.Context, cwd, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	cmd.SysProcAttr = hiddenProcess()
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
		kill.SysProcAttr = hiddenProcess()
		return kill.Run()
	}
	cmd.WaitDelay = 15 * time.Second
	return cmd
}
