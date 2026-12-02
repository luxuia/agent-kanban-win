package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Opt-in smoke check against the real CLIs: AGENT_KANBAN_LIVE=1 go test -run TestLiveACP -v
// Only initialize and session/new: no model call, no quota spent.
func TestLiveACP(t *testing.T) {
	if os.Getenv("AGENT_KANBAN_LIVE") == "" {
		t.Skip("set AGENT_KANBAN_LIVE=1 to run real CLI handshakes")
	}
	for _, a := range []*acpAgent{qodercli, workbuddy} {
		t.Run(a.label, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			env, err := a.env(Task{})
			if err != nil {
				t.Fatal(err)
			}
			c, stop, stderr, err := a.start(ctx, t.TempDir(), "", env, func(string, json.RawMessage) {})
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			var init struct {
				ProtocolVersion int `json:"protocolVersion"`
			}
			if err := c.call(ctx, "initialize", acpInitialize, &init); err != nil {
				t.Fatalf("initialize: %v (stderr: %s)", err, stderr.String())
			}
			var created struct {
				SessionID string `json:"sessionId"`
			}
			if err := c.call(ctx, "session/new", map[string]any{"cwd": t.TempDir(), "mcpServers": []any{}}, &created); err != nil {
				t.Fatalf("session/new: %v (stderr: %s)", err, stderr.String())
			}
			t.Logf("protocol=%d session=%q", init.ProtocolVersion, created.SessionID)
		})
	}
}
