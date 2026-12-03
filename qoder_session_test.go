package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestQoderSessionDiscovery(t *testing.T) {
	old := qoderSessionsRoot
	t.Cleanup(func() { qoderSessionsRoot = old })
	root := t.TempDir()
	qoderSessionsRoot = func() string { return root }

	dir := filepath.Join(t.TempDir(), "work")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	slug := qoderSlug(dir)
	sessionDir := filepath.Join(root, slug, "abc-123", "segments")
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"ts":"2026-12-02T23:23:37.428+08:00","type":"session.config.loaded","data":{"target_dir":` + jsonQuote(dir) + `}}` + "\n" +
		`{"ts":"2026-12-02T23:24:00.000+08:00","type":"hook.started","turn_id":"abc-123","data":{"hook_event_name":"Stop","display_text":"finished"}}` + "\n"
	if err := os.WriteFile(filepath.Join(sessionDir, "seg.jsonl"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if got := qoderSessionFor(dir, now.Add(-time.Hour)); got != "abc-123" {
		t.Fatalf("session for dir: %q", got)
	}
	imports := qoderImportSessions()
	if len(imports) != 1 || imports[0].ID != "abc-123" || !sameDir(imports[0].Dir, dir) {
		t.Fatalf("imports: %+v", imports)
	}
}

func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
