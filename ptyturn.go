package main

// ── Driving a turn through a PTY ────────────────────────────────────────────
// The board writes its prompt into the session like a person typing, then
// waits for the perception layer to report the turn ended. Transcript lines
// become the activity log and the result; the terminal tab shows the very
// same PTY the whole time.

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func (b *board) sessionFor(t Task, key string) (*TaskSession, error) {
	if s := b.ptys[key]; s != nil {
		return s, nil
	}
	dir := t.Dir
	if t.WS != nil {
		dir = t.WS.Dir()
	}
	s, err := startTaskSession(t.ID, t.Agent, dir, t.SessionRef, t.mcpURL, b.perception, nil)
	if err != nil {
		return nil, err
	}
	if b.ptys == nil {
		b.ptys = map[string]*TaskSession{}
	}
	b.ptys[key] = s
	return s, nil
}

func (b *board) drivePTY(ctx context.Context, task Task, log emit, sess *TaskSession) (result, error) {
	p := b.perception
	if p == nil {
		return result{}, fmt.Errorf("no perception layer")
	}
	p.reset(task.ID)

	prev := p.onStatus
	done := make(chan struct{}, 1)
	p.onStatus = func(pane int, st agentState) {
		if pane == task.ID && (st == stateDone || st == stateFailed || st == stateWaiting) {
			select {
			case done <- struct{}{}:
			default:
			}
		}
		if prev != nil {
			prev(pane, st)
		}
	}
	defer func() { p.onStatus = prev }()

	spec := specFor(task.Agent)
	started := time.Now()
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	stopPolling := make(chan struct{})
	defer close(stopPolling)
	go func() {
		for {
			select {
			case <-ticker.C:
				p.syncTranscript(task.ID, spec, task.Dir, started)
			case <-stopPolling:
				return
			}
		}
	}()
	go func() {
		select {
		case <-sess.PTY.Exited():
			select {
			case done <- struct{}{}:
			default:
			}
		case <-stopPolling:
		}
	}()

	// The CLI may still be on a first-run screen. Wait for its input prompt
	// before typing, or the first prompt is swallowed by onboarding.
	if err := waitForPrompt(sess, 20*time.Second); err != nil {
		return result{}, err
	}
	if err := sess.Write(task.Prompt); err != nil {
		return result{}, err
	}

	timer := time.NewTimer(10 * time.Minute)
	defer timer.Stop()
	select {
	case <-done:
	case <-ctx.Done():
		return result{}, ctx.Err()
	case <-timer.C:
		return result{}, fmt.Errorf("%s did not finish the turn", spec.Label)
	}

	var r result
	var texts []string
	for _, ev := range p.drainEvents(task.ID) {
		if ev.CWD != "" && !sameDir(ev.CWD, task.Dir) {
			continue
		}
		if !ev.Time.IsZero() && ev.Time.Before(started) {
			continue
		}
		if ev.Text != "" && ev.Role == "assistant" {
			texts = append(texts, ev.Text)
		}
		r.Usage.add(ev.Usage)
		if ev.SessionID != "" {
			r.SessionRef = ev.SessionID
		}
	}
	if n := len(texts); n > 0 {
		r.Text = texts[n-1]
	}
	if r.SessionRef == "" {
		switch spec.Key {
		case "opencode": // SQLite; ask the CLI which session this turn created
			r.SessionRef = opencodeSessionFor(task.Dir, started)
		case "qodercli": // session logs live under ~/.qoder/logs/sessions
			r.SessionRef = qoderSessionFor(task.Dir, started)
		}
	}
	return r, nil
}

// promptNorm maps the box-drawing characters some TUIs use instead of spaces
// back to spaces so composer text can be matched.
var promptNorm = strings.NewReplacer(
	"─", " ", "━", " ", "_", " ", "\u00a0", " ", "·", " ",
)

// waitForPrompt watches the rendered screen for an input prompt. This is the
// screen fallback the plan allows: no CLI emits a hook for "ready".
func waitForPrompt(sess *TaskSession, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case <-sess.PTY.Exited():
			return fmt.Errorf("CLI exited before its input prompt appeared")
		default:
		}
		if promptSeen(sess.Term.Text()) {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("input prompt did not appear")
}

// promptSeen recognizes a ready composer across the CLIs we drive. Some TUIs
// use a sentence instead of a bare ">", and draw its spaces as box lines.
func promptSeen(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(promptNorm.Replace(line))
		low := strings.ToLower(line)
		switch line {
		case ">", "❯", "›", "$", "%":
			return true
		}
		if strings.Contains(low, "type your message") ||
			strings.Contains(low, "ask anything") ||
			strings.Contains(low, "your message or") ||
			strings.Contains(low, "输入") {
			return true
		}
	}
	return false
}

func sameDir(a, b string) bool {
	if a == "" || b == "" {
		return true
	}
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
