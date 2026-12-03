package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSessionFromTranscript(t *testing.T) {
	file := filepath.Join(t.TempDir(), "abc.jsonl")
	data := `{"type":"user","sessionId":"ses_1","cwd":"/work","timestamp":"2026-12-02T10:00:00Z","message":{"role":"user","content":"build a thing"}}` + "\n" +
		`{"type":"assistant","sessionId":"ses_1","cwd":"/work","timestamp":"2026-12-02T10:01:00Z","message":{"role":"assistant","content":[{"type":"text","text":"done"}]}}` + "\n"
	if err := os.WriteFile(file, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	s, ok := sessionFromTranscript("claude", file)
	if !ok || s.ID != "ses_1" || s.Title != "build a thing" || s.Dir != "/work" {
		t.Fatalf("session: %+v", s)
	}
	if s.Updated.IsZero() || !s.Updated.Equal(time.Date(2026, 12, 2, 10, 1, 0, 0, time.UTC)) {
		t.Fatalf("updated: %v", s.Updated)
	}
}

// CodeBuddy writes epoch-millisecond timestamps and input_text blocks; both
// previously made the whole line fail to parse, so no sessions showed up.
func TestCodebuddyTranscriptParsing(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ses.jsonl")
	data := `{"type":"message","role":"user","content":[{"type":"input_text","text":"codebuddy task"}],"sessionId":"ses_cb","cwd":"g:\\work","timestamp":1795701922019}` + "\n"
	if err := os.WriteFile(file, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	s, ok := sessionFromTranscript("workbuddy", file)
	if !ok || s.ID != "ses_cb" || s.Title != "codebuddy task" || s.Dir != `g:\work` {
		t.Fatalf("codebuddy session: %+v", s)
	}
	if !s.Updated.Equal(time.UnixMilli(1795701922019)) {
		t.Fatalf("updated: %v", s.Updated)
	}
}

func TestImportSessionsMatching(t *testing.T) {
	list := []ImportSession{
		{Agent: "claude", ID: "a", Title: "Stream top games", Dir: "G:/work"},
		{Agent: "opencode", ID: "b", Title: "Fix login", Dir: "G:/other"},
	}
	got := importSessionsMatching(list, "stream")
	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("filtered: %+v", got)
	}
	got = importSessionsMatching(list, "OTHER")
	if len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("dir match: %+v", got)
	}
	if s := importByLabel(list, list[1].label()); s == nil || s.ID != "b" {
		t.Fatalf("by label: %+v", s)
	}
}

func TestTakeOverFallsBackWhenFolderIsGone(t *testing.T) {
	b := newBoard(filepath.Join(t.TempDir(), "board.json"))
	missing := filepath.Join(t.TempDir(), "deleted")
	got := b.takeOver(&Session{Agent: "claude", ID: "ses_gone", Title: "old", Dir: missing})
	if got == nil {
		t.Fatal("no task created")
	}
	if fi, err := os.Stat(got.Dir); err != nil || !fi.IsDir() {
		t.Fatalf("task dir %q is not usable: %v", got.Dir, err)
	}
}

func TestImportSelectedCreatesReviewTask(t *testing.T) {
	b := newBoard(filepath.Join(t.TempDir(), "board.json"))
	b.importLoaded = true
	b.importCache = []ImportSession{{
		Agent: "claude", ID: "ses_old", Title: "old conversation", Dir: t.TempDir(),
	}}
	b.sessionChoice = b.importCache[0].label()
	b.importSelected()
	if b.composing {
		t.Fatal("composer still open")
	}
	if len(b.Tasks) != 1 {
		t.Fatalf("tasks = %d", len(b.Tasks))
	}
	got := b.Tasks[0]
	if got.SessionRef != "ses_old" || got.Agent != "claude" || got.Status != Review || !got.InPlace {
		t.Fatalf("imported task: %+v", got)
	}
	if !strings.Contains(strings.Join(got.Log, "\n"), "ses_old") {
		t.Fatalf("log: %v", got.Log)
	}
}
