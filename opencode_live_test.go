package main

// Opt-in end-to-end check against the OpenCode CLI installed on this machine.
// Set AGENT_KANBAN_LIVE_OPENCODE=1 to run it; it is skipped by default so
// `go test ./...` never spends tokens or needs a sign-in.

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestLiveOpencode(t *testing.T) {
	if os.Getenv("AGENT_KANBAN_LIVE_OPENCODE") == "" {
		t.Skip("set AGENT_KANBAN_LIVE_OPENCODE=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	r, err := runOpencode(ctx, Task{Dir: t.TempDir(), Prompt: "Reply with exactly: OK"}, func(s string) { t.Log(s) })
	if err != nil {
		t.Fatalf("runOpencode: %v", err)
	}
	t.Logf("session=%q text=%q usage=%+v", r.SessionRef, r.Text, r.Usage)
	if r.Text == "" {
		t.Fatal("empty reply from OpenCode")
	}
}
