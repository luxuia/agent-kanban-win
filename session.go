package main

// ── TaskSession: one task, one PTY, one terminal ────────────────────────────
// The session is the execution unit. The board writes prompts into it, the
// Terminal tab renders it, and perception watches both directions. There is
// no separate headless process behind it.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/lzhgus/agent-kanban/pty"
)

type TaskSession struct {
	TaskID    int
	Agent     string
	Dir       string
	SessionID string
	Spec      AgentSpec
	PTY       *pty.PTY
	Conn      *tapConn
	Term      *terminal.Terminal

	mu     sync.Mutex
	closed bool
}

// startTaskSession launches agent in a PTY in dir. When sessionID is set the
// CLI's own resume command is used, so the terminal shows the same
// conversation the board has been driving.
func startTaskSession(id int, agent, dir, sessionID, mcpURL string, tap byteTap, onExit func()) (*TaskSession, error) {
	spec := specFor(agent)
	if spec.Bin == "" {
		return nil, fmt.Errorf("unknown agent %q", agent)
	}
	args := spec.launchCommand()
	if sessionID != "" {
		if r := spec.resumeCommand(sessionID); len(r) > 0 {
			args = r
		}
	}
	if _, err := exec.LookPath(args[0]); err != nil {
		return nil, fmt.Errorf("%s not found on PATH: install the CLI or add it to PATH", args[0])
	}
	path, argv := resolveBin(args[0], args[1:])
	env := os.Environ()
	if mcpURL != "" {
		env = append(env, "AGENT_KANBAN_MCP_URL="+mcpURL)
	}
	p, err := pty.Start(pty.Options{
		Path: path, Args: argv, Dir: dir, Env: env,
		Cols: 120, Rows: 32,
	})
	if err != nil {
		return nil, err
	}
	s := &TaskSession{
		TaskID: id, Agent: agent, Dir: dir, SessionID: sessionID,
		Spec: spec, PTY: p, Conn: newTapConn(id, p, tap),
	}
	o := terminal.Options{Conn: s.Conn, Scrollback: 4 << 20}
	if onExit != nil {
		o.OnExit = func(int) { onExit() }
	}
	term, err := terminal.New(o)
	if err != nil {
		p.Close()
		return nil, err
	}
	s.Term = term
	s.autoConfirmStartup()
	return s, nil
}

// autoConfirmStartup answers the first-run "trust this folder" screen that
// several CLIs show. It is the screen fallback: no hook exists for it. One
// Enter, within a short window, and only on the exact prompt.
func (s *TaskSession) autoConfirmStartup() {
	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		deadline := time.Now().Add(20 * time.Second)
		done := false
		for time.Now().Before(deadline) {
			select {
			case <-ticker.C:
				if done {
					return
				}
				text := s.Term.Text()
				keys := ""
				switch {
				case strings.Contains(text, "Bypass Permissions mode") && strings.Contains(text, "Yes, I accept"):
					keys = "\x1b[B\r" // the default is "No, exit": move down first
				case strings.Contains(text, "Do you trust the files in this folder"),
					strings.Contains(text, "Trust folder only"):
					keys = "\r"
				}
				if keys != "" {
					s.mu.Lock()
					if strings.HasPrefix(keys, "\x1b[B") {
						_ = s.Conn.write([]byte("\x1b[B"))
						time.Sleep(120 * time.Millisecond)
						_ = s.Conn.write([]byte("\r"))
					} else {
						_ = s.Conn.write([]byte(keys))
					}
					s.mu.Unlock()
					done = true
				}
			case <-s.PTY.Exited():
				return
			}
		}
	}()
}

// resolveBin turns a PATH name into something CreateProcess can run. npm
// shims on Windows are .cmd files, which need cmd.exe /c; Unix keeps the
// resolved path.
func resolveBin(bin string, args []string) (string, []string) {
	path, err := exec.LookPath(bin)
	if err != nil {
		return bin, args
	}
	ext := strings.ToLower(filepath.Ext(path))
	if runtime.GOOS == "windows" && (ext == ".cmd" || ext == ".bat") {
		shell := os.Getenv("COMSPEC")
		if shell == "" {
			shell = `C:\Windows\System32\cmd.exe`
		}
		// pty.commandLine joins Options.Path with Args[1:]; Args[0] is
		// only the name the child sees, so it must be repeated here.
		all := append([]string{shell, "/c", path}, args...)
		return shell, all
	}
	return path, append([]string{path}, args...)
}

// Write sends one prompt (or answer) into the session, the way a person
// typing into the terminal would: chunked for ConPTY, then Enter.
func (s *TaskSession) Write(text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("session closed")
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	const chunk = 256
	for len(text) > 0 {
		n := min(len(text), chunk)
		if err := s.Conn.write([]byte(text[:n])); err != nil {
			return err
		}
		text = text[n:]
		if len(text) > 0 {
			time.Sleep(2 * time.Millisecond) // ConPTY drops lines on a burst
		}
	}
	time.Sleep(80 * time.Millisecond) // let the TUI draw the input before Enter
	return s.Conn.write([]byte("\r"))
}

// Close ends the process and frees the terminal. Safe to call twice.
func (s *TaskSession) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	_ = s.Conn.Close()
	_ = s.PTY.Kill()
}
