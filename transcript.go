package main

// ── Transcript reader ───────────────────────────────────────────────────────
// Conversation content comes from the CLI's own session record, not from the
// terminal screen. The screen is only a fallback. One reader per app keeps
// a byte offset per file so a turn only consumes what was appended.

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type transcriptEvent struct {
	ID         string // CLI's message id; used to dedupe API/export sources
	Path       string
	SessionID  string
	CWD        string
	Role       string // "user" or "assistant"
	Text       string
	Tools      []string
	StopReason string
	Usage      Usage
	Time       time.Time
}

type transcriptReader struct {
	mu      sync.Mutex
	offsets map[string]int64

	// OpenCode stores sessions in SQLite; we ask its CLI instead. Cache the
	// listing briefly and each session's exported messages so the 400ms
	// perception tick doesn't spawn a CLI process every time.
	ocListAt   time.Time
	ocSessions []opencodeSession
	ocUpdated  map[string]int64
	ocSeen     map[string]map[string]bool
}

func newTranscriptReader() *transcriptReader {
	return &transcriptReader{offsets: map[string]int64{},
		ocUpdated: map[string]int64{}, ocSeen: map[string]map[string]bool{}}
}

// read returns the events appended since the previous call. A truncated
// file (rotation, crash) starts again from zero; an unterminated last line
// is left for the next call.
func (r *transcriptReader) read(spec AgentSpec, cwd string) []transcriptEvent {
	if spec.Format == trSQLite && spec.Key == "opencode" {
		return r.readOpencode(cwd)
	}
	if spec.Format == trQoder {
		return r.readQoder(cwd)
	}
	if spec.Format != trJSONL || spec.Transcript == "" {
		return nil
	}
	files, _ := filepath.Glob(spec.transcriptGlob())
	sort.Strings(files)
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []transcriptEvent
	for _, file := range files {
		fi, err := os.Stat(file)
		if err != nil {
			continue
		}
		from := r.offsets[file]
		if from > fi.Size() {
			from = 0
		}
		if from == fi.Size() {
			continue
		}
		f, err := os.Open(file)
		if err != nil {
			continue
		}
		f.Seek(from, 0)
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4<<20)
		end := from
		for sc.Scan() {
			line := sc.Bytes()
			end += int64(len(line)) + 1 // Scanner strips \n; account for it
			ev, ok := parseTranscriptLine(file, line)
			if !ok {
				continue // an unknown type, or a half-written line
			}
			out = append(out, ev)
		}
		f.Close()
		// Do not advance past a trailing partial line: keep the last newline
		// as the boundary so the next call rereads it once complete.
		if end > fi.Size() {
			end = from
		}
		r.offsets[file] = end
	}
	return out
}

// readQoder reads Qoder's hook logs. They carry no conversation text, but the
// UserPromptSubmit / Stop / tool hooks are enough to drive a turn's state and
// give Activity a tool-line view of the session.
func (r *transcriptReader) readQoder(cwd string) []transcriptEvent {
	var files []string
	for _, s := range listQoderSessionDirs() {
		if s.File != "" && (s.Dir == "" || sameDir(s.Dir, cwd)) {
			files = append(files, s.File)
		}
	}
	sort.Strings(files)
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []transcriptEvent
	for _, file := range files {
		fi, err := os.Stat(file)
		if err != nil {
			continue
		}
		from := r.offsets[file]
		if from > fi.Size() {
			from = 0
		}
		if from == fi.Size() {
			continue
		}
		f, err := os.Open(file)
		if err != nil {
			continue
		}
		f.Seek(from, 0)
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4<<20)
		end := from
		for sc.Scan() {
			line := sc.Bytes()
			end += int64(len(line)) + 1
			if ev, ok := parseQoderLine(file, line); ok {
				out = append(out, ev)
			}
		}
		f.Close()
		if end <= fi.Size() {
			r.offsets[file] = end
		}
	}
	return out
}

func parseQoderLine(path string, line []byte) (transcriptEvent, bool) {
	var rec struct {
		Type   string          `json:"type"`
		TS     json.RawMessage `json:"ts"`
		TurnID string          `json:"turn_id"`
		Data   struct {
			HookEventName string `json:"hook_event_name"`
			HookName      string `json:"hook_name"`
			DisplayText   string `json:"display_text"`
		} `json:"data"`
	}
	if json.Unmarshal(line, &rec) != nil || rec.Type != "hook.started" || rec.Data.HookEventName == "" {
		return transcriptEvent{}, false
	}
	ev := transcriptEvent{Path: path, SessionID: rec.TurnID, Time: parseTimeField(rec.TS)}
	switch rec.Data.HookEventName {
	case "UserPromptSubmit":
		ev.Role, ev.Text = "user", rec.Data.DisplayText
	case "Stop", "SessionEnd":
		ev.Role, ev.StopReason = "assistant", "end_turn"
		ev.Text = rec.Data.DisplayText
	case "PreToolUse", "PostToolUse":
		ev.Role = "assistant"
		ev.StopReason = "tool_use"
		if name := strings.SplitN(rec.Data.HookName, ":", 2)[0]; name != "" {
			ev.Tools = append(ev.Tools, name)
		}
	default:
		return transcriptEvent{}, false
	}
	if ev.SessionID == "" {
		ev.SessionID = filepath.Base(filepath.Dir(filepath.Dir(path)))
	}
	return ev, true
}

// readOpencode returns messages added to OpenCode sessions in cwd since the
// last read. The session list is cached briefly; an export only happens when
// a session's updated timestamp changes.
func (r *transcriptReader) readOpencode(cwd string) []transcriptEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	if now.Sub(r.ocListAt) >= opencodeListTTL || len(r.ocSessions) == 0 {
		if sessions, err := opencodeListSessions(cwd); err == nil {
			r.ocSessions, r.ocListAt = sessions, now
		}
	}
	var out []transcriptEvent
	for _, s := range r.ocSessions {
		if !sameDir(s.Directory, cwd) || r.ocUpdated[s.ID] == s.Updated {
			continue
		}
		events, err := opencodeExportSession(s.ID, s.Directory)
		if err != nil {
			continue
		}
		r.ocUpdated[s.ID] = s.Updated
		seen := r.ocSeen[s.ID]
		if seen == nil {
			seen = map[string]bool{}
			r.ocSeen[s.ID] = seen
		}
		for _, ev := range events {
			key := ev.ID
			if key == "" {
				key = ev.Text + ev.Time.String()
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, ev)
		}
	}
	return out
}

// flexContent handles the Claude-family trap: content is sometimes a plain
// string, sometimes an array of blocks.
type flexContent struct {
	Text  string
	Tools []string
}

func (c *flexContent) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		c.Text = s
		return nil
	}
	var blocks []struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		Name     string `json:"name"`
		Thinking string `json:"thinking"`
	}
	if err := json.Unmarshal(b, &blocks); err != nil {
		return err
	}
	var text []string
	for _, block := range blocks {
		switch block.Type {
		case "text", "input_text", "output_text":
			if block.Text != "" {
				text = append(text, block.Text)
			}
		case "tool_use", "tool_call":
			if block.Name != "" {
				c.Tools = append(c.Tools, block.Name)
			}
		}
	}
	c.Text = strings.Join(text, "\n")
	return nil
}

// parseTimeField accepts both RFC3339 strings (Claude) and epoch numbers in
// milliseconds or seconds (CodeBuddy / Qoder).
func parseTimeField(raw json.RawMessage) time.Time {
	if len(raw) == 0 {
		return time.Time{}
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		t, _ := time.Parse(time.RFC3339Nano, s)
		return t
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		if v, err := n.Int64(); err == nil {
			if v > 1e12 {
				return time.UnixMilli(v)
			}
			return time.Unix(v, 0)
		}
		if v, err := n.Float64(); err == nil {
			if v > 1e12 {
				return time.UnixMilli(int64(v))
			}
			return time.Unix(int64(v), 0)
		}
	}
	return time.Time{}
}

func parseTranscriptLine(path string, line []byte) (transcriptEvent, bool) {
	var rec struct {
		Type      string          `json:"type"`
		Role      string          `json:"role"`
		Timestamp json.RawMessage `json:"timestamp"`
		CWD       string          `json:"cwd"`
		SessionID string          `json:"sessionId"`
		Content   flexContent     `json:"content"`
		Message   struct {
			Role       string      `json:"role"`
			Content    flexContent `json:"content"`
			StopReason string      `json:"stop_reason"`
			Usage      struct {
				Input      int `json:"input_tokens"`
				Output     int `json:"output_tokens"`
				CacheRead  int `json:"cache_read_input_tokens"`
				CacheWrite int `json:"cache_creation_input_tokens"`
			} `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &rec) != nil {
		return transcriptEvent{}, false
	}
	role, content, stop := rec.Message.Role, rec.Message.Content, rec.Message.StopReason
	usage := Usage{Input: rec.Message.Usage.Input, Output: rec.Message.Usage.Output,
		CacheRead: rec.Message.Usage.CacheRead, CacheWrite: rec.Message.Usage.CacheWrite}
	switch rec.Type {
	case "user", "assistant": // Claude family: nested message
	case "message": // CodeBuddy / Qoder: role and content at the top level
		role, content = rec.Role, rec.Content
	default:
		return transcriptEvent{}, false
	}
	if role == "" {
		role = rec.Type
	}
	ev := transcriptEvent{
		Path: path, SessionID: rec.SessionID, CWD: rec.CWD,
		Role: role, Text: content.Text, Tools: content.Tools, StopReason: stop, Usage: usage,
	}
	ev.Time = parseTimeField(rec.Timestamp)
	if ev.SessionID == "" {
		ev.SessionID = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return ev, true
}
