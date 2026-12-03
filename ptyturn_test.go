package main

import "testing"

func TestPromptSeen(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"hello\n❯ ", true},
		{"Qoder CLI\n* Type─your─message─or─@path/to/file\nAuto Model", true},
		{"opencode\nAsk anything...  Hy4 flash Free", true},
		{"loading...\n", false},
	}
	for _, c := range cases {
		if got := promptSeen(c.text); got != c.want {
			t.Errorf("promptSeen(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}
