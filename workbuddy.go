package main

// ── WorkBuddy ───────────────────────────────────────────────────────────────
// `codebuddy --acp`, over ACP (acp.go). WorkBuddy Code CLI speaks ACP over
// stdio and shares the user's sign-in in ~/.codebuddy; no home of the
// board's own is needed. Permission requests are answered yes by acp.go,
// the prompt's reply carries the turn's token counts, and it takes no
// message mid-turn.

import (
	"context"
	"os"
)

var workbuddy = &acpAgent{
	label: "WorkBuddy",
	bin:   "codebuddy",
	args:  func(string) []string { return []string{"--acp"} },
	env:   func(Task) ([]string, error) { return os.Environ(), nil },
	allow: true,
}

func runWorkbuddy(ctx context.Context, t Task, log emit) (result, error) {
	return workbuddy.run(ctx, t, log)
}
