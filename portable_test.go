package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMergeWindowsPath(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows only")
	}
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".qoder", "bin", "qodercli")
	if _, err := os.Stat(dir); err != nil {
		t.Skip("qodercli not installed here")
	}
	mergeWindowsPath()
	p, err := exec.LookPath("qodercli")
	if err != nil {
		t.Fatalf("qodercli still not found after PATH merge: %v", err)
	}
	t.Logf("qodercli -> %s", p)
}
