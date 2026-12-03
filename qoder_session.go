package main

// ── Qoder CLI session discovery ──────────────────────────────────────────────
// Current Qoder builds keep sessions under ~/.qoder/logs/sessions/<cwd-slug>/
// <uuid>/segments/*.jsonl rather than ~/.qoder/projects/<slug>/<uuid>.jsonl.
// The segment files are telemetry (hooks, phases), not a conversation
// transcript, but the uuid folder is the session id Qoder resumes with
// (-r / --session-id), and the config line carries the real working dir.

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var qoderSessionsRoot = func() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".qoder", "logs", "sessions")
}

// qoderSlug mirrors how Qoder encodes a path into a folder name: C:\... ->
// C--... and separators become dashes. A path with a colliding slug gets a
// numeric suffix, so a prefix match is the reliable test.
func qoderSlug(dir string) string {
	return strings.NewReplacer(":", "", "\\", "-", "/", "-").Replace(filepath.Clean(dir))
}

type qoderSessionDir struct {
	ID      string
	Slug    string
	Dir     string
	Updated time.Time
	File    string
}

func listQoderSessionDirs() []qoderSessionDir {
	root := qoderSessionsRoot()
	projects, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out []qoderSessionDir
	for _, project := range projects {
		if !project.IsDir() {
			continue
		}
		base := filepath.Join(root, project.Name())
		sessions, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, s := range sessions {
			if !s.IsDir() {
				continue
			}
			id := s.Name()
			if !sessionIDOK(id) {
				continue
			}
			sessionDir := filepath.Join(base, id)
			info, err := os.Stat(sessionDir)
			if err != nil {
				continue
			}
			out = append(out, qoderSessionDir{ID: id, Slug: project.Name(), Dir: qoderDirFromLog(sessionDir),
				Updated: info.ModTime(), File: newestSegment(sessionDir)})
		}
	}
	return out
}

// newestSegment finds the segment file with the latest activity in a session.
func newestSegment(dir string) string {
	segments := filepath.Join(dir, "segments")
	entries, err := os.ReadDir(segments)
	if err != nil {
		return ""
	}
	var best string
	var latest time.Time
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		if fi.ModTime().After(latest) {
			best, latest = filepath.Join(segments, e.Name()), fi.ModTime()
		}
	}
	return best
}

// qoderDirFromLog reads the config line Qoder writes at session start.
func qoderDirFromLog(sessionDir string) string {
	for _, file := range []string{newestSegment(sessionDir)} {
		if file == "" {
			continue
		}
		f, err := os.Open(file)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 2<<20)
		defer f.Close()
		for sc.Scan() {
			var rec struct {
				Type string `json:"type"`
				Data struct {
					TargetDir string `json:"target_dir"`
				} `json:"data"`
			}
			if json.Unmarshal(sc.Bytes(), &rec) != nil {
				continue
			}
			if rec.Data.TargetDir != "" {
				if fi, err := os.Stat(rec.Data.TargetDir); err == nil && fi.IsDir() {
					return rec.Data.TargetDir
				}
				return "" // a test temp folder that has since been deleted
			}
		}
	}
	return ""
}

// qoderSessionFor finds the session Qoder used for a folder. With since it
// returns one created by this turn; without one it recovers the newest.
func qoderSessionFor(dir string, since time.Time) string {
	slug := qoderSlug(dir)
	var best string
	var latest time.Time
	for _, s := range listQoderSessionDirs() {
		if !strings.HasPrefix(s.Slug, slug) && (s.Dir == "" || !sameDir(s.Dir, dir)) {
			continue
		}
		if !since.IsZero() && s.Updated.Before(since.Add(-2*time.Second)) {
			continue
		}
		if s.Updated.After(latest) {
			best, latest = s.ID, s.Updated
		}
	}
	return best
}

// qoderImportSessions exposes Qoder sessions to the new-task picker.
func qoderImportSessions() []ImportSession {
	var out []ImportSession
	for _, s := range listQoderSessionDirs() {
		dir := s.Dir
		if dir == "" {
			dir, _ = os.UserHomeDir()
		}
		out = append(out, ImportSession{Agent: "qodercli", ID: s.ID,
			Title: "Qoder " + s.ID[:min(8, len(s.ID))], Dir: dir, Updated: s.Updated})
	}
	return out
}
