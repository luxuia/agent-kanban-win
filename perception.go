package main

// ── Perception ──────────────────────────────────────────────────────────────
// The PTY layer knows nothing about agents. This layer watches both byte
// directions, hook events and transcripts, then resolves one state per pane:
// hook first, transcript's turn boundary next, terminal output last. A
// conclusion is emitted once; focus and resize open short cooldowns so a
// TUI redraw is not mistaken for fresh work.

import (
	"strings"
	"sync"
	"time"
)

type agentState string

const (
	stateIdle    agentState = "idle"
	stateWorking agentState = "working"
	stateWaiting agentState = "waiting" // needs the user
	stateDone    agentState = "done"
	stateFailed  agentState = "failed"
)

type paneState struct {
	hook        agentState
	transcript  agentState
	screen      agentState
	lastOut     time.Time
	cooldown    time.Time
	attention   bool
	lastEmitted agentState
	events      []transcriptEvent // transcript lines not yet taken by a turn
}

type perception struct {
	mu       sync.Mutex
	panes    map[int]*paneState
	onStatus func(int, agentState)
	onEvents func(int, []transcriptEvent) // mirror a session's new lines into the board
	reader   *transcriptReader
}

var _ byteTap = (*perception)(nil)

func newPerception(onStatus func(int, agentState)) *perception {
	return &perception{panes: map[int]*paneState{}, onStatus: onStatus, reader: newTranscriptReader()}
}

// setEventSink installs the mirror used by both turn-driven and manual
// terminal activity, so typing in the Terminal tab updates the card too.
func (p *perception) setEventSink(fn func(int, []transcriptEvent)) {
	p.mu.Lock()
	p.onEvents = fn
	p.mu.Unlock()
}

func (p *perception) pane(id int) *paneState {
	s := p.panes[id]
	if s == nil {
		s = &paneState{}
		p.panes[id] = s
	}
	return s
}

// observeInput runs before the bytes reach the PTY: the focus cooldown must
// exist before a TUI's redraw response arrives (mini-term's rule).
func (p *perception) observeInput(pane int, b []byte) {
	data := string(b)
	p.mu.Lock()
	s := p.pane(pane)
	s.cooldown = time.Now().Add(150 * time.Millisecond)
	if data == "\x1b" || data == "\x03" { // bare Esc / Ctrl+C cancels a turn
		s.hook, s.screen = stateIdle, stateIdle
	}
	p.mu.Unlock()
	p.emit(pane)
}

func (p *perception) observeOutput(pane int, b []byte) {
	if len(b) == 0 {
		return
	}
	p.mu.Lock()
	s := p.pane(pane)
	if time.Now().After(s.cooldown) {
		s.lastOut = time.Now()
		s.screen = stateWorking
	}
	p.mu.Unlock()
	p.emit(pane)
}

func (p *perception) noteResize(pane int) {
	p.mu.Lock()
	p.pane(pane).cooldown = time.Now().Add(250 * time.Millisecond)
	p.mu.Unlock()
}

// onHook maps a CLI hook event to a state. Attention events are remembered
// so the stale-screen fallback cannot erase "needs you".
func (p *perception) onHook(pane int, ev HookEvent) {
	st := mapEventToState(ev.Event)
	p.mu.Lock()
	s := p.pane(pane)
	if st != "" {
		s.hook = st
	}
	if ev.Event == "Notification" || ev.Event == "PermissionRequest" {
		s.attention = true
		s.hook = stateWaiting
	}
	if ev.Event == "PostToolUse" || ev.Event == "Stop" {
		s.attention = false
	}
	p.mu.Unlock()
	p.emit(pane)
}

func mapEventToState(event string) agentState {
	switch event {
	case "SessionStart", "UserPromptSubmit", "PreToolUse", "PostToolUse":
		return stateWorking
	case "Notification", "PermissionRequest":
		return stateWaiting
	case "Stop":
		return stateDone
	case "SessionEnd":
		return stateIdle
	}
	return ""
}

// syncTranscript advances the reader for a pane's CLI and updates the
// transcript-derived state. Called by the board on a timer, not by the PTY.
func (p *perception) syncTranscript(pane int, spec AgentSpec, cwd string, since time.Time) {
	all := p.reader.read(spec, cwd)
	var events []transcriptEvent
	for _, ev := range all {
		if cwd != "" && ev.CWD != "" && !sameDir(ev.CWD, cwd) {
			continue
		}
		if !since.IsZero() && !ev.Time.IsZero() && ev.Time.Before(since) {
			continue
		}
		events = append(events, ev)
	}
	if len(events) == 0 {
		return
	}
	p.mu.Lock()
	sink := p.onEvents
	p.mu.Unlock()
	if sink != nil {
		sink(pane, events) // Activity mirrors the session even with no turn running
	}
	var last transcriptEvent
	for _, ev := range events {
		if ev.SessionID != "" && (last.SessionID == "" || ev.SessionID == last.SessionID) {
			last = ev
		}
	}
	st := stateWorking
	switch {
	case last.Role == "assistant" && last.StopReason != "" && last.StopReason != "tool_use":
		st = stateDone
	case last.Role == "assistant" && time.Since(p.pane(pane).lastOut) > 2*time.Second:
		// CLIs without stop_reason (CodeBuddy/Qoder): an assistant message
		// followed by a quiet terminal is the turn boundary.
		st = stateDone
	case last.Role == "user":
		st = stateWorking
	}
	p.mu.Lock()
	s := p.pane(pane)
	s.transcript = st
	s.events = append(s.events, events...)
	p.mu.Unlock()
	p.emit(pane)
}

// drainEvents hands the turn the transcript lines it produced, once.
func (p *perception) drainEvents(pane int) []transcriptEvent {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.pane(pane)
	out := s.events
	s.events = nil
	return out
}

// reset clears the previous turn's conclusions before a new prompt.
func (p *perception) reset(pane int) {
	p.mu.Lock()
	delete(p.panes, pane)
	p.mu.Unlock()
}

// resolve applies the priority: hook > transcript > screen (with a 3s
// activity window). An attention state survives the screen fallback.
func (p *perception) resolve(pane int) agentState {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.pane(pane)
	if s.hook != "" {
		return s.hook
	}
	if s.transcript != "" {
		return s.transcript
	}
	if s.screen == stateWorking && time.Since(s.lastOut) > 3*time.Second {
		return stateIdle
	}
	return s.screen
}

func (p *perception) emit(pane int) {
	st := p.resolve(pane)
	p.mu.Lock()
	s := p.pane(pane)
	if s.lastEmitted == st {
		p.mu.Unlock()
		return
	}
	s.lastEmitted = st
	fn := p.onStatus
	p.mu.Unlock()
	if fn != nil {
		fn(pane, st)
	}
}

func (p *perception) forget(pane int) {
	p.mu.Lock()
	delete(p.panes, pane)
	p.mu.Unlock()
}

// interruptKeys lists the writes that mean "stop this turn" rather than
// input. Kept as a function so tests can assert the exact set.
func interruptKeys(data string) bool {
	return data == "\x1b" || data == "\x03" || strings.HasPrefix(data, "\x1b[27;")
}
