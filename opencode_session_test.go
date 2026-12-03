package main

import (
	"testing"
	"time"
)

func TestReadOpencodeTranscript(t *testing.T) {
	oldList, oldExport, oldTTL := opencodeListSessions, opencodeExportSession, opencodeListTTL
	opencodeListTTL = 0 // don't wait for the cache window in a test
	t.Cleanup(func() {
		opencodeListSessions, opencodeExportSession, opencodeListTTL = oldList, oldExport, oldTTL
	})

	dir := t.TempDir()
	updated := int64(1000)
	listCalls, exportCalls := 0, 0
	opencodeListSessions = func(got string) ([]opencodeSession, error) {
		listCalls++
		if got != dir {
			t.Fatalf("list dir %q, want %q", got, dir)
		}
		return []opencodeSession{{ID: "ses_1", Directory: dir, Created: 900, Updated: updated}}, nil
	}
	opencodeExportSession = func(id, gotDir string) ([]transcriptEvent, error) {
		exportCalls++
		base := []transcriptEvent{
			{ID: "m1", SessionID: id, CWD: dir, Role: "user", Text: "hello", Time: time.UnixMilli(900)},
			{ID: "m2", SessionID: id, CWD: dir, Role: "assistant", Text: "hi", StopReason: "end_turn",
				Usage: Usage{Input: 10, Output: 3}, Time: time.UnixMilli(950)},
		}
		if exportCalls > 1 {
			base = append(base, transcriptEvent{ID: "m3", SessionID: id, CWD: dir,
				Role: "assistant", Text: "more", Time: time.UnixMilli(1100)})
		}
		return base, nil
	}

	r := newTranscriptReader()
	evs := r.read(specFor("opencode"), dir)
	if len(evs) != 2 || evs[0].Text != "hello" || evs[1].SessionID != "ses_1" {
		t.Fatalf("first read: %+v", evs)
	}

	// Same updated timestamp: no new export, no duplicate messages.
	if evs := r.read(specFor("opencode"), dir); len(evs) != 0 {
		t.Fatalf("unchanged session emitted %d events", len(evs))
	}
	if exportCalls != 1 {
		t.Fatalf("export calls = %d, want 1", exportCalls)
	}

	// A new turn in the same session: export again, emit only the new message.
	updated = 1100
	evs = r.read(specFor("opencode"), dir)
	if len(evs) != 1 || evs[0].ID != "m3" {
		t.Fatalf("updated read: %+v", evs)
	}
	if listCalls == 0 || exportCalls != 2 {
		t.Fatalf("list=%d export=%d", listCalls, exportCalls)
	}
}

// Typing in the Terminal tab runs no turn: the background session watcher
// must still mirror the session's new lines through the event sink.
func TestEventSinkMirrorsManualTerminalInput(t *testing.T) {
	oldList, oldExport, oldTTL := opencodeListSessions, opencodeExportSession, opencodeListTTL
	opencodeListTTL = 0
	t.Cleanup(func() {
		opencodeListSessions, opencodeExportSession, opencodeListTTL = oldList, oldExport, oldTTL
	})
	dir := t.TempDir()
	opencodeListSessions = func(got string) ([]opencodeSession, error) {
		return []opencodeSession{{ID: "ses_9", Directory: dir, Created: 900, Updated: 1100}}, nil
	}
	opencodeExportSession = func(id, _ string) ([]transcriptEvent, error) {
		return []transcriptEvent{
			{ID: "m1", SessionID: id, CWD: dir, Role: "user", Text: "manual input"},
			{ID: "m2", SessionID: id, CWD: dir, Role: "assistant", Text: "reply", StopReason: "end_turn"},
		}, nil
	}
	p := newPerception(nil)
	var got []string
	p.setEventSink(func(pane int, evs []transcriptEvent) {
		if pane != 7 {
			t.Errorf("pane %d, want 7", pane)
		}
		for _, ev := range evs {
			got = append(got, ev.Text)
		}
	})
	p.syncTranscript(7, specFor("opencode"), dir, time.Time{})
	if len(got) != 2 || got[0] != "manual input" || got[1] != "reply" {
		t.Fatalf("mirrored %q", got)
	}
}

func TestOpencodeSessionFor(t *testing.T) {
	old := opencodeListSessions
	t.Cleanup(func() { opencodeListSessions = old })

	dir := t.TempDir()
	other := t.TempDir()
	now := time.Now()
	opencodeListSessions = func(string) ([]opencodeSession, error) {
		return []opencodeSession{
			{ID: "old", Directory: dir, Created: 100, Updated: 100},
			{ID: "fresh", Directory: dir, Created: now.Add(-time.Minute).UnixMilli(), Updated: now.UnixMilli()},
			{ID: "elsewhere", Directory: other, Created: now.UnixMilli(), Updated: now.UnixMilli()},
		}, nil
	}
	if got := opencodeSessionFor(dir, now.Add(-5*time.Minute)); got != "fresh" {
		t.Fatalf("since: got %q, want fresh", got)
	}
	if got := opencodeSessionFor(dir, time.Time{}); got != "fresh" {
		t.Fatalf("recover: got %q, want fresh", got)
	}
}
