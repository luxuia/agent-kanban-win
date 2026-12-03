package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

func sessionKey(taskID int, agent string) string { return fmt.Sprintf("%d:%s", taskID, agent) }

// cliBin is the fallback for agents without an AgentSpec row.
var cliBin = map[string]string{
	"claude": "claude", "codex": "codex", "opencode": "opencode",
	"gemini": "gemini", "copilot": "copilot", "grok": "grok",
	"pi": "pi", "kimi": "kimi", "antigravity": "agy",
}

// terminalCommandFor is the command a fresh interactive session starts with.
// The board's own specs win; a task whose session id is known resumes it.
func terminalCommandFor(t *Task) []string {
	spec := specFor(t.Agent)
	if spec.Bin != "" {
		if r := spec.resumeCommand(t.SessionRef); len(r) > 0 {
			return r
		}
		return spec.launchCommand()
	}
	bin := cliBin[t.Agent]
	if bin == "" {
		bin = t.Agent
	}
	args := []string{}
	if looksLikeUUID(t.SessionRef) {
		switch t.Agent {
		case "claude":
			args = []string{"--resume", t.SessionRef}
		case "codex":
			args = []string{"resume", t.SessionRef}
		}
	}
	return append([]string{bin}, args...)
}

// taskSession returns the task's PTY session, starting it on first use. The
// Terminal tab and the board drive this same session: typing in one is seen
// by the other. A session id from a previous run resumes the conversation.
func (b *board) taskSession(t *Task) *TaskSession {
	key := sessionKey(t.ID, t.Agent)
	if s := b.ptys[key]; s != nil {
		return s
	}
	dir := t.Dir
	if t.WS != nil {
		dir = t.WS.Dir()
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		if b.termErr == nil {
			b.termErr = map[int]string{}
		}
		b.termErr[t.ID] = "working directory not found: " + dir
		return nil
	}
	sessionID := t.SessionRef
	if sessionID == "" {
		// Tasks made before the PTY switch have no stored id: recover the
		// newest session in this folder so the terminal resumes the
		// conversation the Activity was built from.
		switch t.Agent {
		case "opencode":
			sessionID = opencodeSessionFor(dir, time.Time{})
		case "qodercli":
			sessionID = qoderSessionFor(dir, time.Time{})
		}
	}
	s, err := startTaskSession(t.ID, t.Agent, dir, sessionID, t.mcpURL, b.perception, nil)
	if err != nil {
		if b.termErr == nil {
			b.termErr = map[int]string{}
		}
		b.termErr[t.ID] = err.Error()
		return nil
	}
	if b.ptys == nil {
		b.ptys = map[string]*TaskSession{}
	}
	if b.terms == nil {
		b.terms = map[int]*terminal.Terminal{}
	}
	b.ptys[key], b.terms[t.ID] = s, s.Term
	return s
}

func (b *board) taskTerminal(t *Task) *terminal.Terminal {
	s := b.taskSession(t)
	if s == nil {
		return nil
	}
	return s.Term
}

func (b *board) closeTerminal(id int) {
	prefix := fmt.Sprintf("%d:", id)
	for key, s := range b.ptys {
		if strings.HasPrefix(key, prefix) {
			s.Close()
			delete(b.ptys, key)
		}
	}
	if b.terms != nil {
		delete(b.terms, id)
	}
	b.perception.forget(id)
}

func looksLikeUUID(s string) bool {
	if len(s) != 36 || strings.Count(s, "-") != 4 {
		return false
	}
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

func (b *board) terminalView(c *ui.Context, p palette, t *Task) {
	term := b.taskTerminal(t)
	if term == nil {
		msg := b.termErr[t.ID]
		if msg == "" {
			msg = T("Terminal is unavailable")
		}
		ui.Text(c, msg).FontSize(12).TextColor(p.red).Wrap()
		return
	}
	ui.Column(c.Key("task-terminal")).Fill().MinHeight(240).Clip().Radius(controlRadius).
		Background(p.pane).Padding(2).Children(func() {
		terminal.View(c, term).Fill().AutoFocus()
	})
}
