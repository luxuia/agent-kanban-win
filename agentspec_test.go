package main

import "testing"

// The board names this agent "workbuddy"; its CLI binary is "codebuddy".
// Both keys must resolve so PTY sessions and hook setup don't fail.
func TestWorkbuddySpecAlias(t *testing.T) {
	spec := specFor("workbuddy")
	if spec.Bin != "codebuddy" {
		t.Fatalf("workbuddy spec: bin %q, want codebuddy", spec.Bin)
	}
	if spec.Hook != hookNative || spec.Format != trJSONL {
		t.Fatalf("workbuddy spec: hook=%v format=%v", spec.Hook, spec.Format)
	}
	if got := spec.launchCommand(); len(got) == 0 || got[0] != "codebuddy" {
		t.Fatalf("workbuddy launch: %v", got)
	}
	if got := spec.resumeCommand("abc-123"); len(got) == 0 || got[0] != "codebuddy" {
		t.Fatalf("workbuddy resume: %v", got)
	}
}
