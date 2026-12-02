package main

import (
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

var cliBin = map[string]string{
	"claude": "claude", "codex": "codex", "opencode": "opencode",
	"gemini": "gemini", "copilot": "copilot", "grok": "grok",
	"pi": "pi", "kimi": "kimi", "antigravity": "agy",
}

// terminalCommandFor runs the task's CLI in the embedded terminal. Where
// the board knows the conversation id, ask the CLI to resume it, so the
// terminal shows the same session the card has been driving.
func terminalCommandFor(t *Task) []string {
	bin := cliBin[t.Agent]
	if bin == "" {
		bin = t.Agent
	}
	args := []string{}
	switch t.Agent {
	case "claude":
		if looksLikeUUID(t.SessionRef) {
			args = []string{"--resume", t.SessionRef}
		}
	case "codex":
		if t.SessionRef != "" {
			args = []string{"resume", t.SessionRef}
		}
	}
	return append([]string{bin}, args...)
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

func (b *board) taskTerminal(t *Task) *terminal.Terminal {
	if b.terms == nil {
		b.terms = map[int]*terminal.Terminal{}
	}
	if term := b.terms[t.ID]; term != nil {
		return term
	}
	dir := t.Dir
	if t.WS != nil {
		dir = t.WS.Dir()
	}
	term, err := terminal.New(terminal.Options{Command: terminalCommandFor(t), Dir: dir})
	if err != nil {
		if b.termErr == nil {
			b.termErr = map[int]string{}
		}
		b.termErr[t.ID] = err.Error()
		return nil
	}
	b.terms[t.ID] = term
	return term
}

func (b *board) closeTerminal(id int) {
	if term := b.terms[id]; term != nil {
		term.Close()
		delete(b.terms, id)
	}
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
