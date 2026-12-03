package main

// ── Local hook receiver ─────────────────────────────────────────────────────
// mini-term registers a small hook in each CLI's settings that POSTs JSON to
// a loopback server. We do the same, but registration is opt-in: this file
// never writes a user's CLI settings until installHooks is called explicitly.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// HookEvent is the common shape of the CLIs' hook payloads. Unknown fields
// are ignored: each vendor adds its own.
type HookEvent struct {
	Event          string `json:"hook_event_name"`
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	CWD            string `json:"cwd"`
	ToolName       string `json:"tool_name"`
	Agent          string `json:"-"`
}

type hookServer struct {
	port    int
	ln      net.Listener
	srv     *http.Server
	mu      sync.Mutex
	handler func(HookEvent)
}

var hookEvents = []string{
	"SessionStart", "SessionEnd", "UserPromptSubmit",
	"PreToolUse", "PostToolUse", "Notification", "Stop", "SubagentStop",
}

func hookPortFile() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "agent-kanban", "hook.port")
}

// startHookServer listens on loopback, trying a few ports as mini-term does
// so an older instance does not steal the events. It writes the chosen port
// where the hook CLI can find it.
func startHookServer(handler func(HookEvent)) (*hookServer, error) {
	for port := 23456; port < 23466; port++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			continue
		}
		h := &hookServer{port: port, ln: ln, handler: handler}
		mux := http.NewServeMux()
		mux.HandleFunc("/hook", h.serveHook)
		h.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second}
		go http.Serve(ln, mux)
		os.MkdirAll(filepath.Dir(hookPortFile()), 0o700)
		os.WriteFile(hookPortFile(), []byte(strconv.Itoa(port)), 0o600)
		return h, nil
	}
	return nil, fmt.Errorf("no free hook port in 23456-23465")
}

func (h *hookServer) serveHook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var ev HookEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	h.mu.Lock()
	fn := h.handler
	h.mu.Unlock()
	if fn != nil {
		fn(ev)
	}
	w.WriteHeader(http.StatusOK)
}

func (h *hookServer) Close() {
	if h.srv != nil {
		h.srv.Close()
	}
	os.Remove(hookPortFile())
}

// runHookCLI is the app's --hook mode: a hook registered in a CLI calls the
// same exe with --hook, and this forwards stdin JSON to the local server.
// It always exits zero: a broken receiver must never block the agent.
func runHookCLI() int {
	data, _ := io.ReadAll(os.Stdin)
	portData, err := os.ReadFile(hookPortFile())
	if err != nil {
		return 0
	}
	port, err := strconv.Atoi(strings.TrimSpace(string(portData)))
	if err != nil {
		return 0
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Post(fmt.Sprintf("http://127.0.0.1:%d/hook", port), "application/json", bytes.NewReader(data))
	if err == nil {
		resp.Body.Close()
	}
	return 0
}

// installHooks registers our --hook command in a CLI's user settings. Only
// the settings file for the named agent is touched, after a backup, and the
// existing hooks are kept. Callers must ask the user first.
func installHooks(agent string) error {
	spec := specFor(agent)
	if spec.Hook != hookNative {
		return fmt.Errorf("%s has no native hooks: rely on transcript and screen", spec.Label)
	}
	home, _ := os.UserHomeDir()
	var file string
	switch agent {
	case "claude":
		file = filepath.Join(home, ".claude", "settings.json")
	case "workbuddy", "codebuddy":
		file = filepath.Join(home, ".codebuddy", "settings.json")
	case "qodercli":
		file = filepath.Join(home, ".qoder", "settings.json")
	default:
		return fmt.Errorf("hook installation for %s is not implemented", agent)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	command := strconv.Quote(exe) + " --hook"
	settings := map[string]any{}
	if data, err := os.ReadFile(file); err == nil {
		json.Unmarshal(data, &settings)
	}
	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	for _, event := range hookEvents {
		groups, _ := hooks[event].([]any)
		ours := map[string]any{"hooks": []any{map[string]string{"type": "command", "command": command}}}
		found := false
		for _, g := range groups {
			if m, ok := g.(map[string]any); ok {
				if hs, ok := m["hooks"].([]any); ok {
					for _, h := range hs {
						if hm, ok := h.(map[string]any); ok && hm["command"] == command {
							found = true
						}
					}
				}
			}
		}
		if !found {
			groups = append(groups, ours)
			hooks[event] = groups
		}
	}
	settings["hooks"] = hooks
	data, _ := json.MarshalIndent(settings, "", "  ")
	if old, err := os.ReadFile(file); err == nil && bytes.Equal(old, data) {
		return nil
	}
	os.MkdirAll(filepath.Dir(file), 0o700)
	if _, err := os.Stat(file); err == nil {
		os.WriteFile(file+".agent-kanban.bak", mustRead(file), 0o600)
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

func mustRead(path string) []byte {
	b, _ := os.ReadFile(path)
	return b
}
