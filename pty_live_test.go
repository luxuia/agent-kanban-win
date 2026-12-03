package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Opt-in: AGENT_KANBAN_LIVE=1 go test -run TestPTYTurnLive -v -timeout 3m
// Drives a real CLI through a PTY the way the board now does.
func TestPTYTurnLive(t *testing.T) {
	if os.Getenv("AGENT_KANBAN_LIVE") == "" {
		t.Skip("set AGENT_KANBAN_LIVE=1")
	}
	t.Setenv("AGENT_KANBAN_LEGACY_DRIVERS", "")
	agent := os.Getenv("PTY_LIVE_AGENT")
	if agent == "" {
		agent = "codebuddy"
	}
	dir := t.TempDir()
	b := newBoard(filepath.Join(dir, "board.json"))
	tid := 1
	task := Task{ID: tid, Agent: agent, Dir: dir, Prompt: "Reply with exactly OK", SessionRef: "", Runs: 1}
	key := sessionKey(tid, agent)
	sess, err := b.sessionFor(task, key)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	var lines []string
	r, err := b.drivePTY(ctx, task, func(line string) { lines = append(lines, line) }, sess)
	if err != nil {
		t.Fatalf("drivePTY: %v (lines=%q) term=%q", err, lines, sess.Term.Text())
	}
	if !strings.Contains(strings.ToUpper(r.Text), "OK") {
		t.Errorf("result=%q lines=%q", r.Text, lines)
	}
	t.Logf("result=%q usage=%+v session=%q lines=%q", r.Text, r.Usage, r.SessionRef, lines)
}
