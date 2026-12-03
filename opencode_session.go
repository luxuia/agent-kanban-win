package main

// ── OpenCode session adapter ─────────────────────────────────────────────────
// OpenCode keeps its sessions in SQLite (opencode.db). We avoid pulling in a
// SQLite driver: OpenCode's own CLI lists sessions and exports their full
// transcript as JSON. Both commands run hidden (see command_windows.go), so no
// console flashes and no new dependency is needed.

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type opencodeSession struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Directory string `json:"directory"`
	Created   int64  `json:"created"` // unix ms
	Updated   int64  `json:"updated"` // unix ms
}

// Stubs so tests can feed canned CLI output without installing OpenCode.
var opencodeListSessions = listOpencodeSessions
var opencodeExportSession = exportOpencodeSession

// How long the perception tick reuses a session listing. Short enough that a
// turn's new messages appear quickly, long enough not to spawn a CLI every
// 400ms. Tests set it to zero.
var opencodeListTTL = 1500 * time.Millisecond

func listOpencodeSessions(dir string) ([]opencodeSession, error) {
	if _, err := exec.LookPath("opencode"); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := command(ctx, dir, "opencode", "session", "list", "--format", "json").Output()
	if err != nil {
		return nil, err
	}
	var sessions []opencodeSession
	if err := json.Unmarshal(out, &sessions); err != nil {
		return nil, fmt.Errorf("opencode session list: %w", err)
	}
	return sessions, nil
}

type opencodeMessage struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Text   string `json:"text"`
	Finish string `json:"finish"`
	Time   struct {
		Created int64 `json:"created"`
	} `json:"time"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
		Name string `json:"name"`
	} `json:"content"`
	Tokens struct {
		Input     int `json:"input"`
		Output    int `json:"output"`
		Reasoning int `json:"reasoning"`
		Cache     struct {
			Read  int `json:"read"`
			Write int `json:"write"`
		} `json:"cache"`
	} `json:"tokens"`
}

func exportOpencodeSession(id, dir string) ([]transcriptEvent, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := command(ctx, dir, "opencode", "session", "export", id).Output()
	if err != nil {
		return nil, err
	}
	var doc struct {
		Info struct {
			ID       string `json:"id"`
			Outcome  string `json:"outcome"`
			Location struct {
				Directory string `json:"directory"`
			} `json:"location"`
		} `json:"info"`
		Messages []opencodeMessage `json:"messages"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, fmt.Errorf("opencode session export: %w", err)
	}
	cwd := doc.Info.Location.Directory
	var events []transcriptEvent
	for _, m := range doc.Messages {
		ev := transcriptEvent{
			ID:        m.ID,
			Path:      "opencode:" + doc.Info.ID,
			SessionID: doc.Info.ID,
			CWD:       cwd,
			Role:      m.Type,
			Time:      time.UnixMilli(m.Time.Created),
		}
		switch m.Type {
		case "user":
			ev.Text = m.Text
		case "assistant":
			var text []string
			for _, part := range m.Content {
				switch part.Type {
				case "text":
					if part.Text != "" {
						text = append(text, part.Text)
					}
				case "tool":
					if part.Name != "" {
						ev.Tools = append(ev.Tools, part.Name)
					}
				}
			}
			ev.Text = strings.Join(text, "\n")
			switch m.Finish {
			case "stop", "end_turn", "completed", "success":
				ev.StopReason = "end_turn"
			case "tool-calls", "tool_use":
				ev.StopReason = "tool_use"
			}
			ev.Usage = Usage{
				Input:      m.Tokens.Input,
				Output:     m.Tokens.Output + m.Tokens.Reasoning,
				CacheRead:  m.Tokens.Cache.Read,
				CacheWrite: m.Tokens.Cache.Write,
			}
		default:
			continue // idle, step-start, etc. carry no conversation
		}
		events = append(events, ev)
	}
	return events, nil
}

// opencodeSessionFor finds the session a task's Activity came from. With a
// since time it returns the session created by this turn; without one it
// recovers the newest session in the folder (for tasks made by older builds).
func opencodeSessionFor(dir string, since time.Time) string {
	sessions, err := opencodeListSessions(dir)
	if err != nil {
		return ""
	}
	var best string
	var newest int64
	for _, s := range sessions {
		if !sameDir(s.Directory, dir) {
			continue
		}
		if !since.IsZero() && s.Created < since.Add(-2*time.Second).UnixMilli() && s.Updated < since.UnixMilli() {
			continue
		}
		if s.Created > newest {
			best, newest = s.ID, s.Created
		}
	}
	return best
}
