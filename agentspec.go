package main

// ── AgentSpec: one row per CLI ──────────────────────────────────────────────
// mini-term keeps every vendor-specific fact in one table (crates/mt-ai/src/
// agent.rs). We do the same: no agent name is matched outside this file.
// A PTY session reads its launch command, resume template, hook style and
// transcript location from here.

import (
	"os"
	"path/filepath"
	"strings"
)

type hookStyle int

const (
	hookNone      hookStyle = iota // no hook integration; screen/transcript only
	hookNative                     // settings.json / hooks.json in the user's home
	hookExtension                  // TS extension loaded inside the CLI process
	hookOSC                        // status over OSC 7501, no hook file
)

type transcriptFormat int

const (
	trNone transcriptFormat = iota
	trJSONL
	trSQLite
	trWire
	trQoder // ~/.qoder/logs/sessions/<slug>/<id>/segments/*.jsonl (hook logs)
)

type AgentSpec struct {
	Key, Label, Bin string
	// Launch is appended to Bin when a new interactive session starts. The
	// board runs unattended, so CLI permission prompts are pre-approved where
	// the CLI supports it.
	Launch []string
	// Resume is a command template with {id}; empty means no known resume.
	Resume string
	Hook   hookStyle
	// Transcript is a glob under the user's home; {h} is home.
	Transcript string
	Format     transcriptFormat
	// UsageFrom says where per-turn token counts come from.
	UsageFrom string
	// PrintFlags / Subcommands tell whether a command entered the TUI at all.
	PrintFlags  []string
	Subcommands []string
}

var agentSpecs = map[string]AgentSpec{
	"claude": {
		Key: "claude", Label: "Claude Code", Bin: "claude",
		Launch: []string{"--dangerously-skip-permissions"},
		Resume: "claude --resume {id}", Hook: hookNative,
		Transcript: filepath.Join("{h}", ".claude", "projects", "*", "*.jsonl"), Format: trJSONL,
		UsageFrom: "transcript", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
	"codebuddy": {
		Key: "codebuddy", Label: "WorkBuddy", Bin: "codebuddy",
		Launch: []string{"-y"}, Resume: "codebuddy -r {id}", Hook: hookNative,
		Transcript: filepath.Join("{h}", ".codebuddy", "projects", "*", "*.jsonl"), Format: trJSONL,
		UsageFrom: "transcript", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
	"qodercli": {
		Key: "qodercli", Label: "Qoder CLI", Bin: "qodercli",
		Launch: []string{"--yolo"}, Resume: "qodercli -r {id}", Hook: hookNative,
		Transcript: filepath.Join("{h}", ".qoder", "logs", "sessions"), Format: trQoder,
		UsageFrom: "hooks", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
	"opencode": {
		Key: "opencode", Label: "OpenCode", Bin: "opencode",
		Resume: "opencode --session {id}", Hook: hookExtension,
		Transcript: filepath.Join("{h}", ".local", "share", "opencode", "opencode.db"), Format: trSQLite,
		UsageFrom: "none", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
	"pi": {
		Key: "pi", Label: "Pi", Bin: "pi",
		Resume: "pi --session {id}", Hook: hookExtension,
		Transcript: filepath.Join("{h}", ".pi", "agent", "sessions", "*", "*.jsonl"), Format: trJSONL,
		UsageFrom: "transcript", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
	"kimi": {
		Key: "kimi", Label: "Kimi Code", Bin: "kimi",
		Resume: "", Hook: hookNone,
		Transcript: filepath.Join("{h}", ".kimi-code", "sessions", "*", "*", "agents", "main", "wire.jsonl"), Format: trWire,
		UsageFrom: "transcript", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
	"grok": {
		Key: "grok", Label: "Grok Build", Bin: "grok",
		Resume: "grok --resume {id}", Hook: hookNative,
		Transcript: filepath.Join("{h}", ".grok", "sessions", "*", "*", "updates.jsonl"), Format: trJSONL,
		UsageFrom: "transcript", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
	"antigravity": {
		Key: "antigravity", Label: "Antigravity", Bin: "agy",
		Resume: "agy --conversation {id}", Hook: hookOSC,
		Transcript: filepath.Join("{h}", ".gemini", "antigravity-cli", "brain", "*", "*", "transcript_full.jsonl"), Format: trJSONL,
		UsageFrom: "none", PrintFlags: []string{"-p", "--print", "--prompt", "-h", "--help", "-v", "--version"},
		Subcommands: []string{"acp", "agent", "agents", "mcp", "models", "plugins", "update"},
	},
	"copilot": {
		Key: "copilot", Label: "GitHub Copilot CLI", Bin: "copilot",
		Resume: "", Hook: hookNative, Transcript: "", Format: trNone,
		UsageFrom: "none", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
	"codex": {
		Key: "codex", Label: "Codex", Bin: "codex",
		Resume: "codex resume {id}", Hook: hookNative,
		Transcript: filepath.Join("{h}", ".codex", "state_5.sqlite"), Format: trSQLite,
		UsageFrom: "transcript", PrintFlags: []string{"-p", "--print", "-h", "--help", "-v", "--version"},
	},
}

// The board calls this agent "workbuddy" (see agentNames) while its CLI
// binary is "codebuddy". Keep both keys so specs resolve from tasks, hooks
// and the fake-CLI tests alike.
func init() {
	spec := agentSpecs["codebuddy"]
	spec.Key = "workbuddy"
	agentSpecs["workbuddy"] = spec
}

func specFor(key string) AgentSpec { return agentSpecs[key] }

// launchCommand is the command that starts a fresh interactive session.
func (s AgentSpec) launchCommand() []string {
	return append([]string{s.Bin}, s.Launch...)
}

// resumeCommand fills {id} in the template. A suspicious id is refused:
// the PTY is a shell's stdin, so a crafted id must never become a flag.
func (s AgentSpec) resumeCommand(id string) []string {
	if s.Resume == "" || !sessionIDOK(id) {
		return nil
	}
	return strings.Fields(strings.ReplaceAll(s.Resume, "{id}", id))
}

// sessionIDOK is mini-term's "宁可不续也不敲错" rule: no shell metacharacters,
// no paths, no option-looking ids.
func sessionIDOK(id string) bool {
	if id == "" || len(id) > 128 || strings.HasPrefix(id, "-") {
		return false
	}
	for _, r := range id {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

// transcriptGlob expands {h}, the user's home.
func (s AgentSpec) transcriptGlob() string {
	h, _ := os.UserHomeDir()
	return strings.ReplaceAll(s.Transcript, "{h}", filepath.ToSlash(h))
}
