package main

// ── OpenCode ────────────────────────────────────────────────────────────────
// `opencode acp`, over ACP (acp.go), with a config of the board's own on top
// of the user's: every tool allowed, its own question tool off (it asks
// through the board's ask_user), no sharing, snapshots or updates, and their
// MCP servers off. Their providers and default model still apply. The
// prompt's reply carries the turn's token counts. It takes no message mid-turn.
//
// OpenCode 1.x needs `--pure` to leave the user's plugins out; OpenCode 2
// removed that flag. A first failure naming --pure flips opencodeV2, and the
// turn is retried with the 2.x command line. No version probe, no extra
// process on the hot path, and the choice is remembered for the session.

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

var opencodeV2 atomic.Bool

var opencode = &acpAgent{
	label: "OpenCode",
	bin:   "opencode",
	args: func(string) []string {
		if opencodeV2.Load() {
			return []string{"acp"}
		}
		return []string{"acp", "--pure"}
	},
	env: func(Task) ([]string, error) { return opencodeEnv() },
}

func runOpencode(ctx context.Context, t Task, log emit) (result, error) {
	r, err := opencode.run(ctx, t, log)
	if err != nil && strings.Contains(err.Error(), "--pure") {
		opencodeV2.Store(true)
		log("OpenCode 2: retrying without --pure")
		return opencode.run(ctx, t, log)
	}
	return r, err
}

// opencodeUserDir is where OpenCode keeps the user's config, or data.
func opencodeUserDir(xdg, fallback string) string {
	if dir := os.Getenv(xdg); dir != "" {
		return filepath.Join(dir, "opencode")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, fallback, "opencode")
}

func opencodeEnv() ([]string, error) {
	home, err := agentHome("opencode-home")
	if err != nil {
		return nil, err
	}
	config := map[string]any{
		"$schema": "https://opencode.ai/config.json", "autoupdate": false, "share": "disabled", "snapshot": false,
		"permission": map[string]string{"*": "allow", "question": "deny"},
	}
	off := map[string]any{}
	for _, name := range []string{"opencode.json", "opencode.jsonc"} {
		data, err := os.ReadFile(filepath.Join(opencodeUserDir("XDG_CONFIG_HOME", ".config"), name))
		if err != nil {
			continue
		}
		var theirs struct {
			MCP map[string]any `json:"mcp"`
		}
		// ponytail: JSON only; a .jsonc with comments keeps its servers on.
		if json.Unmarshal(data, &theirs) == nil {
			for server := range theirs.MCP {
				off[server] = map[string]bool{"enabled": false}
			}
		}
	}
	if len(off) > 0 {
		config["mcp"] = off
	}
	data, _ := json.MarshalIndent(config, "", "  ")
	file := filepath.Join(home, "opencode.json")
	if old, _ := os.ReadFile(file); !bytes.Equal(old, data) {
		if err := os.WriteFile(file, data, 0o600); err != nil {
			return nil, err
		}
	}
	env := []string{}
	for _, kv := range os.Environ() { // a config of the user's own would come before ours
		if !strings.HasPrefix(kv, "OPENCODE_CONFIG=") && !strings.HasPrefix(kv, "OPENCODE_CONFIG_CONTENT=") {
			env = append(env, kv)
		}
	}
	env = append(env, "OPENCODE_CONFIG_DIR="+home, "OPENCODE_DISABLE_AUTOUPDATE=1")
	// 1.x keeps its sign-in in auth.json: link it into the board's data
	// folder. OpenCode 2 keeps sign-ins in its database, so redirecting
	// XDG_DATA_HOME there would log it out — it runs in the user's folder.
	if !opencodeV2.Load() {
		if auth := filepath.Join(opencodeUserDir("XDG_DATA_HOME", filepath.Join(".local", "share")), "auth.json"); fileExists(auth) {
			data := filepath.Join(home, "data")
			if err := os.MkdirAll(filepath.Join(data, "opencode"), 0o700); err != nil {
				return nil, err
			}
			share(auth, filepath.Join(data, "opencode"))
			env = append(env, "XDG_DATA_HOME="+data)
		}
	}
	return env, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
