package main

import (
	"strings"
	"testing"
	"time"
)

// Temporary: verify a PTY session can be started, written to and read from
// on Windows before wiring the rest of the board to it.
func TestPTYSmoke(t *testing.T) {
	spec := AgentSpec{Key: "smoke", Bin: "cmd", Launch: []string{"/c", "echo hello-from-pty"}}
	old, had := agentSpecs["smoke"]
	agentSpecs["smoke"] = spec
	t.Cleanup(func() {
		if had {
			agentSpecs["smoke"] = old
		} else {
			delete(agentSpecs, "smoke")
		}
	})
	s, err := startTaskSession(999, "smoke", t.TempDir(), "", "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	deadline := time.Now().Add(5 * time.Second)
	var got string
	// Read the terminal's screen, not s.PTY: the tap connection already reads
	// the PTY and a second reader can block forever waiting for bytes.
	for time.Now().Before(deadline) && !strings.Contains(got, "hello-from-pty") {
		got = s.Term.Text()
		time.Sleep(50 * time.Millisecond)
	}
	if !strings.Contains(got, "hello-from-pty") {
		t.Fatalf("PTY output = %q", got)
	}
	t.Logf("PTY output ok: %q", got)
}
