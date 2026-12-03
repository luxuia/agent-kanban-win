package main

import (
	"testing"
	"time"
)

func TestMapEventToState(t *testing.T) {
	for event, want := range map[string]agentState{
		"SessionStart": stateWorking, "UserPromptSubmit": stateWorking,
		"PreToolUse": stateWorking, "PostToolUse": stateWorking,
		"Notification": stateWaiting, "PermissionRequest": stateWaiting,
		"Stop": stateDone, "SessionEnd": stateIdle, "unknown": "",
	} {
		if got := mapEventToState(event); got != want {
			t.Errorf("%s: %s, want %s", event, got, want)
		}
	}
}

func TestPerceptionPriorityAndCooldown(t *testing.T) {
	var seen []agentState
	p := newPerception(func(_ int, st agentState) { seen = append(seen, st) })
	p.observeOutput(1, []byte("working"))
	if got := p.resolve(1); got != stateWorking {
		t.Fatalf("screen: %s", got)
	}
	p.onHook(1, HookEvent{Event: "Stop"})
	if got := p.resolve(1); got != stateDone {
		t.Fatalf("hook must win: %s", got)
	}
	p.noteResize(1)
	p.observeOutput(1, []byte("redraw")) // inside cooldown
	p.mu.Lock()
	p.pane(1).lastOut = time.Now().Add(-5 * time.Second)
	p.mu.Unlock()
	if got := p.resolve(1); got != stateDone {
		t.Fatalf("hook must survive stale screen: %s", got)
	}
	if len(seen) == 0 || seen[len(seen)-1] != stateDone {
		t.Fatalf("emitted %v", seen)
	}
}

func TestPerceptionInterruptOnce(t *testing.T) {
	var seen []agentState
	p := newPerception(func(_ int, st agentState) { seen = append(seen, st) })
	p.observeOutput(1, []byte("thinking"))
	p.observeInput(1, []byte("\x1b"))
	p.observeInput(1, []byte("\x1b"))
	if got := p.resolve(1); got != stateIdle {
		t.Fatalf("interrupt: %s", got)
	}
	n := 0
	for _, st := range seen {
		if st == stateIdle {
			n++
		}
	}
	if n != 1 {
		t.Errorf("idle emitted %d times: %v", n, seen)
	}
}

func TestTranscriptShapes(t *testing.T) {
	// Claude: nested message, content array.
	claude := []byte(`{"type":"assistant","sessionId":"s-1","cwd":"/p","timestamp":"2026-12-03T00:00:00Z","message":{"role":"assistant","content":[{"type":"text","text":"hello"}],"stop_reason":"end_turn","usage":{"input_tokens":3,"output_tokens":1}}}`)
	ev, ok := parseTranscriptLine("s-1.jsonl", claude)
	if !ok || ev.Role != "assistant" || ev.Text != "hello" || ev.StopReason != "end_turn" || ev.Usage.Input != 3 {
		t.Fatalf("claude: %+v ok=%v", ev, ok)
	}
	// CodeBuddy: top-level role/content, type "message".
	cb := []byte(`{"type":"message","role":"user","sessionId":"s-2","cwd":"C:\\p","timestamp":"2026-12-03T00:00:01Z","content":[{"type":"text","text":"hi"}]}`)
	ev, ok = parseTranscriptLine("s-2.jsonl", cb)
	if !ok || ev.Role != "user" || ev.Text != "hi" {
		t.Fatalf("codebuddy: %+v ok=%v", ev, ok)
	}
	// Plain string content also works.
	plain := []byte(`{"type":"user","message":{"role":"user","content":"yo"}}`)
	ev, ok = parseTranscriptLine("s-3.jsonl", plain)
	if !ok || ev.Text != "yo" {
		t.Fatalf("plain: %+v ok=%v", ev, ok)
	}
}

func TestSessionIDOK(t *testing.T) {
	for _, id := range []string{"abc-123", "01a23766-e3f6-7704-9d9c-3c6407976820", "x_y"} {
		if !sessionIDOK(id) {
			t.Errorf("rejected %q", id)
		}
	}
	for _, id := range []string{"", "--dangerously-skip-permissions", "../x", "a b", "a'b"} {
		if sessionIDOK(id) {
			t.Errorf("accepted %q", id)
		}
	}
}
