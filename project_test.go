package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddProjectAndContext(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "note.txt"), []byte("x"), 0o644)
	b := newBoard("")
	p, err := b.addProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != filepath.Base(dir) || p.Dir != dir {
		t.Fatalf("project: %+v", p)
	}
	p.Context = "always write tests"
	b.contextChoice = p.Name
	b.dir = ""
	b.prompt = "add a feature"
	b.agent = "claude"
	b.add(false)
	task := b.Tasks[len(b.Tasks)-1]
	if task.Project != p.ID || task.Dir != dir {
		t.Fatalf("task project/dir: %+v", task)
	}
	if task.Context != p.Context || task.Prompt != "always write tests\n\nadd a feature" {
		t.Fatalf("task context/prompt: %q / %q", task.Context, task.Prompt)
	}
	if len(b.projectChoices()) != 2 {
		t.Fatalf("choices: %v", b.projectChoices())
	}
	b.removeProject(p.ID)
	if len(b.Projects) != 0 || b.ActiveProject != 0 {
		t.Fatalf("remove: %+v", b)
	}
}
