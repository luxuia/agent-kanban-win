package main

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

// ImportSession is a conversation the CLI wrote outside the board. Importing
// one creates a Review task whose SessionRef resumes that same conversation.
type ImportSession struct {
	Agent   string
	ID      string
	Title   string
	Dir     string
	Model   string
	Recent  []string
	Updated time.Time
}

// cliAvailable filters out sessions whose CLI is not installed here: they
// could be listed but never resumed, which is worse than not showing them.
func cliAvailable(agent string) bool {
	bin := specFor(agent).Bin
	if bin == "" {
		return false
	}
	_, err := exec.LookPath(bin)
	return err == nil
}

func (s ImportSession) label() string {
	title := s.Title
	if title == "" {
		title = s.ID
	}
	if len(title) > 48 {
		title = title[:48] + "…"
	}
	return specFor(s.Agent).Label + " · " + title
}

func (s ImportSession) detail() string {
	return s.Agent + ":" + s.ID + "\n" + s.Dir + "\n" + s.Updated.Format("2006-01-02 15:04")
}

// collectImportSessions gathers sessions from every source we can read:
// the outside-session watcher, each CLI's JSONL transcript files, and
// OpenCode's own session listing. Everything is deduped by agent + id.
func collectImportSessions(watched []*Session, dirs []string) []ImportSession {
	seen := map[string]bool{}
	var out []ImportSession
	add := func(s ImportSession) {
		if s.ID == "" || s.Agent == "" || !cliAvailable(s.Agent) {
			return // a session you can't resume is not an import choice
		}
		key := s.Agent + ":" + s.ID
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, s)
	}

	for _, s := range watched {
		if s == nil {
			continue
		}
		add(ImportSession{Agent: s.Agent, ID: s.ID, Title: s.Title, Dir: s.Dir,
			Model: s.Model, Recent: s.Recent, Updated: s.Updated})
	}

	// AgentSpec is the single source of truth for transcript locations.
	for key, spec := range agentSpecs {
		if spec.Key != key || spec.Transcript == "" || spec.Format == trNone {
			continue
		}
		if key == "codebuddy" {
			continue // same CLI as "workbuddy"; avoid duplicate choices
		}
		if spec.Format == trSQLite {
			continue // handled below through the CLI
		}
		files, _ := filepath.Glob(spec.transcriptGlob())
		for _, file := range files {
			if s, ok := sessionFromTranscript(key, file); ok {
				add(s)
			}
		}
	}

	// OpenCode: one listing per directory we know about; its CLI scopes
	// sessions by project folder.
	for _, dir := range dirs {
		sessions, err := opencodeListSessions(dir)
		if err != nil {
			continue
		}
		for _, sess := range sessions {
			add(ImportSession{Agent: "opencode", ID: sess.ID, Title: sess.Title,
				Dir: sess.Directory, Updated: time.UnixMilli(sess.Updated)})
		}
	}

	out = append(out, qoderImportSessions()...)

	sort.Slice(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out
}

// sessionFromTranscript turns one CLI's session file into an import choice.
// The first user line is the title; the last timestamp is its activity time.
func sessionFromTranscript(agent, file string) (ImportSession, bool) {
	f, err := os.Open(file)
	if err != nil {
		return ImportSession{}, false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 8<<20)
	var id, dir, title string
	var updated time.Time
	var recent []string
	for sc.Scan() {
		line := sc.Bytes()
		ev, ok := parseTranscriptLine(file, line)
		if !ok {
			ev, ok = genericTranscriptLine(file, line)
		}
		if !ok || ev.SessionID == "" {
			continue
		}
		if id == "" {
			id = ev.SessionID
		}
		if dir == "" && ev.CWD != "" {
			dir = ev.CWD
		}
		if title == "" && ev.Role == "user" && strings.TrimSpace(ev.Text) != "" {
			title = firstLine(ev.Text)
		}
		if !ev.Time.IsZero() {
			updated = ev.Time
		}
		if len(recent) < 12 && strings.TrimSpace(ev.Text) != "" {
			recent = append(recent, firstLine(ev.Text))
		}
	}
	if id == "" {
		return ImportSession{}, false
	}
	if dir == "" {
		dir = filepath.Dir(file)
	}
	return ImportSession{Agent: agent, ID: id, Title: title, Dir: dir,
		Recent: recent, Updated: updated}, true
}

// genericTranscriptLine is the fallback for wire formats Kimi/AgY use:
// common field names only, no vendor-specific nesting.
func genericTranscriptLine(path string, line []byte) (transcriptEvent, bool) {
	var rec struct {
		SessionID string          `json:"sessionId"`
		CWD       string          `json:"cwd"`
		Role      string          `json:"role"`
		Text      string          `json:"text"`
		Content   flexContent     `json:"content"`
		Timestamp json.RawMessage `json:"timestamp"`
		Time      json.RawMessage `json:"time"`
	}
	if json.Unmarshal(line, &rec) != nil {
		return transcriptEvent{}, false
	}
	text := rec.Text
	if text == "" {
		text = rec.Content.Text
	}
	when := parseTimeField(rec.Timestamp)
	if when.IsZero() {
		when = parseTimeField(rec.Time)
	}
	return transcriptEvent{Path: path, SessionID: rec.SessionID, CWD: rec.CWD,
		Role: rec.Role, Text: text, Time: when}, true
}

// openComposer opens the new-task form and starts loading CLI history in the
// background so the UI doesn't block on transcript files or the OpenCode CLI.
func (b *board) openComposer() {
	b.composing = true
	b.importLoaded = false
	b.sessionChoice, b.sessionSearch = "", ""
	watched := append([]*Session(nil), b.sessions...)
	home, _ := os.UserHomeDir()
	dirs := []string{home}
	seenDir := map[string]bool{home: true}
	addDir := func(d string) {
		if d != "" && !seenDir[d] {
			seenDir[d] = true
			dirs = append(dirs, d)
		}
	}
	for _, pr := range b.Projects {
		if pr != nil {
			addDir(pr.Dir)
		}
	}
	for _, t := range b.Tasks {
		if t != nil {
			addDir(t.Dir)
		}
	}
	for _, s := range watched {
		if s != nil {
			addDir(s.Dir)
		}
	}
	go func() {
		list := collectImportSessions(watched, dirs)
		if b.update != nil {
			b.update(func() {
				b.importCache, b.importLoaded = list, true
				b.sessionChoice = ""
			})
		}
	}()
}

// importChoices is the Select's option list, narrowed by the search box.
func (b *board) importChoices() []string {
	choices := []string{T("None")}
	if b.importLoaded {
		for _, s := range importSessionsMatching(b.importCache, b.sessionSearch) {
			choices = append(choices, s.label())
		}
	}
	if !slices.Contains(choices, b.sessionChoice) {
		b.sessionChoice = choices[0]
	}
	return choices
}

// importSelected turns the chosen CLI conversation into a task. Its replies
// resume the same session instead of starting a new one.
func (b *board) importSelected() {
	s := importByLabel(b.importCache, b.sessionChoice)
	if s == nil {
		return
	}
	b.takeOver(&Session{Agent: s.Agent, ID: s.ID, Title: s.Title, Dir: s.Dir,
		Model: s.Model, Recent: s.Recent, Updated: s.Updated})
	b.composing = false
}

// importByLabel resolves a Select choice back to a session.
func importByLabel(list []ImportSession, label string) *ImportSession {
	for i := range list {
		if list[i].label() == label {
			return &list[i]
		}
	}
	return nil
}

// importSessionsMatching filters cached choices by the search box.
func importSessionsMatching(list []ImportSession, query string) []ImportSession {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return list
	}
	var out []ImportSession
	for _, s := range list {
		hay := strings.ToLower(s.label() + " " + s.Dir + " " + s.ID)
		if s.Agent == "workbuddy" {
			hay += " codebuddy" // the CLI binary's name
		}
		if strings.Contains(hay, q) {
			out = append(out, s)
		}
	}
	return out
}
