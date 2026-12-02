package main

// ── Qoder CLI ───────────────────────────────────────────────────────────────
// `qodercli --acp`, over ACP (acp.go). It uses the user's sign-in, or
// QODER_PERSONAL_ACCESS_TOKEN when one is set, and gets the board's MCP
// server with the session. Permission requests are answered yes by acp.go.
// Some builds take `acp` as a subcommand instead of the --acp flag; a flag
// error flips to that form and retries the same turn.

import (
	"context"
	"os"
	"strings"
	"sync/atomic"
)

var qoderSubcommand atomic.Bool

var qodercli = &acpAgent{
	label: "Qoder CLI",
	bin:   "qodercli",
	args: func(string) []string {
		if qoderSubcommand.Load() {
			return []string{"acp"}
		}
		return []string{"--acp"}
	},
	env:   func(Task) ([]string, error) { return os.Environ(), nil },
	allow: true,
}

func runQodercli(ctx context.Context, t Task, log emit) (result, error) {
	r, err := qodercli.run(ctx, t, log)
	if err != nil && (strings.Contains(err.Error(), "Unrecognized flag") ||
		strings.Contains(err.Error(), "unknown flag") ||
		strings.Contains(err.Error(), "unknown option")) {
		qoderSubcommand.Store(true)
		log("Qoder CLI: retrying with the `acp` subcommand")
		return qodercli.run(ctx, t, log)
	}
	return r, err
}
