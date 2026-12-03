package main

// ── Tapped PTY connection ───────────────────────────────────────────────────
// MyGo's terminal takes an io.ReadWriteCloser as Options.Conn and tells it
// the size through Resize / ResizePixels. We hand it a PTY wrapped in a tap:
// input is observed *before* it reaches the process (so a focus cooldown
// exists before the TUI redraws), output after it comes back. The PTY layer
// knows nothing about agents; perception does the interpreting.

import (
	"io"
	"sync"

	"github.com/lzhgus/agent-kanban/pty"
)

// byteTap receives copies of both directions of a PTY.
type byteTap interface {
	observeInput(pane int, b []byte)
	observeOutput(pane int, b []byte)
	noteResize(pane int)
}

type tapConn struct {
	pane int
	pty  *pty.PTY
	tap  byteTap
	mu   sync.Mutex // pty.Write must not interleave board and keyboard input
}

var _ io.ReadWriteCloser = (*tapConn)(nil)

func newTapConn(pane int, p *pty.PTY, tap byteTap) *tapConn {
	return &tapConn{pane: pane, pty: p, tap: tap}
}

func (c *tapConn) Read(b []byte) (int, error) {
	n, err := c.pty.Read(b)
	if n > 0 && c.tap != nil {
		c.tap.observeOutput(c.pane, b[:n])
	}
	return n, err
}

func (c *tapConn) Write(b []byte) (int, error) {
	if c.tap != nil {
		c.tap.observeInput(c.pane, b)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pty.Write(b)
}

func (c *tapConn) Close() error { return c.pty.Close() }

// ResizePixels matches the optional interface MyGo's terminal looks for.
// It passes pixel sizes in the same shape the terminal uses for its own PTY.
func (c *tapConn) ResizePixels(cols, rows, cellW, cellH int) error {
	if c.tap != nil {
		c.tap.noteResize(c.pane)
	}
	return c.pty.Resize(cols, rows, cols*cellW, rows*cellH)
}

// Resize is the simpler optional interface MyGo falls back to.
func (c *tapConn) Resize(cols, rows int) error {
	if c.tap != nil {
		c.tap.noteResize(c.pane)
	}
	return c.pty.Resize(cols, rows, 0, 0)
}

// write is the board's way in: same path as keyboard input, so the tap and
// the cooldowns apply to replies as well as to what the user types.
func (c *tapConn) write(b []byte) error {
	_, err := c.Write(b)
	return err
}
