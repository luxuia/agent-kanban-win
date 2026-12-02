package main

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestQodercli(t *testing.T) {
	calls := fakeCLIs(t)
	lines, log := collect()
	r, err := runQodercli(context.Background(), Task{Dir: t.TempDir(), Prompt: "hello", mcpURL: "http://127.0.0.1:1/mcp/x"}, log)
	if err != nil {
		t.Fatal(err)
	}
	if r.SessionRef != "s-1" || r.Text != "re: hello" || r.Usage != (Usage{Input: 3, Output: 1, CacheRead: 9}) {
		t.Errorf("%+v", r)
	}
	want := []string{"args --acp", "new mcp=kanban=http://127.0.0.1:1/mcp/x"}
	if got := readLog(t, calls); !slices.Equal(got, want) {
		t.Errorf("calls\n%q\nwant\n%q", got, want)
	}
	if got := strings.Join(*lines, "\n"); !strings.Contains(got, "re: hello") {
		t.Errorf("log %q", got)
	}
}

func TestQodercliSubcommandFallback(t *testing.T) {
	qoderSubcommand.Store(false)
	t.Cleanup(func() { qoderSubcommand.Store(false) })
	t.Setenv("FAKE_QODER_REJECT", "1")
	calls := fakeCLIs(t)
	_, log := collect()
	r, err := runQodercli(context.Background(), Task{Dir: t.TempDir(), Prompt: "hello", mcpURL: "http://127.0.0.1:1/mcp/x"}, log)
	if err != nil {
		t.Fatal(err)
	}
	if r.Text != "re: hello" {
		t.Errorf("%+v", r)
	}
	got := readLog(t, calls)
	if !slices.Equal(got, []string{"args --acp", "args acp", "new mcp=kanban=http://127.0.0.1:1/mcp/x"}) {
		t.Errorf("calls\n%q", got)
	}
}

func TestWorkbuddy(t *testing.T) {
	calls := fakeCLIs(t)
	lines, log := collect()
	r, err := runWorkbuddy(context.Background(), Task{Dir: t.TempDir(), Prompt: "hello", mcpURL: "http://127.0.0.1:1/mcp/x"}, log)
	if err != nil {
		t.Fatal(err)
	}
	if r.SessionRef != "s-1" || r.Text != "re: hello" || r.Usage != (Usage{Input: 3, Output: 1, CacheRead: 9}) {
		t.Errorf("%+v", r)
	}
	want := []string{"args --acp", "new mcp=kanban=http://127.0.0.1:1/mcp/x"}
	if got := readLog(t, calls); !slices.Equal(got, want) {
		t.Errorf("calls\n%q\nwant\n%q", got, want)
	}
	if got := strings.Join(*lines, "\n"); !strings.Contains(got, "re: hello") {
		t.Errorf("log %q", got)
	}
}
