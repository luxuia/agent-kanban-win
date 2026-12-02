package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Project is a folder on disk with its own context and home directory.
// A project is persisted in board.json; a task can carry a copy of its
// context so the work stands on its own even if the project changes later.
type Project struct {
	ID      int
	Name    string
	Dir     string
	Context string
}

func newProject(dir string) (*Project, error) {
	abs, err := filepath.Abs(expandHome(strings.TrimSpace(dir)))
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		abs = filepath.Dir(abs)
	}
	return &Project{Name: filepath.Base(abs), Dir: abs}, nil
}

func (b *board) project(id int) *Project {
	for _, p := range b.Projects {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (b *board) projectNamed(name string) *Project {
	if name == "" || name == "None" || name == "无" {
		return nil
	}
	for _, p := range b.Projects {
		if p.Name == name {
			return p
		}
	}
	return nil
}

func (b *board) addProject(dir string) (*Project, error) {
	p, err := newProject(dir)
	if err != nil {
		return nil, err
	}
	for _, old := range b.Projects {
		if strings.EqualFold(old.Dir, p.Dir) {
			b.ActiveProject = old.ID
			return old, nil
		}
	}
	b.NextProjectID++
	p.ID = b.NextProjectID
	b.Projects = append(b.Projects, p)
	b.ActiveProject = p.ID
	b.contextChoice = p.Name
	b.dir = p.Dir
	b.save()
	return p, nil
}

func (b *board) projectID(name string) int {
	if p := b.projectNamed(name); p != nil {
		return p.ID
	}
	return 0
}

func (b *board) contextOf(name string) string {
	if p := b.projectNamed(name); p != nil {
		return p.Context
	}
	return ""
}

func (b *board) removeProject(id int) {
	kept := b.Projects[:0]
	for _, p := range b.Projects {
		if p.ID != id {
			kept = append(kept, p)
		}
	}
	b.Projects = kept
	if b.ActiveProject == id {
		b.ActiveProject = 0
		b.contextChoice = "None"
		if len(b.Projects) > 0 {
			p := b.Projects[0]
			b.ActiveProject = p.ID
			b.contextChoice = p.Name
			b.dir = p.Dir
		}
	}
	b.save()
}

// projectChoices is the list for the composer's context picker.
// effectiveDir is the folder a new task will use: the selected project's
// home directory, or the board's remembered folder when no project is set.
func (b *board) effectiveDir() string {
	if p := b.projectNamed(b.contextChoice); p != nil {
		return p.Dir
	}
	return b.dir
}

func (b *board) projectChoices() []string {
	out := []string{"None"}
	for _, p := range b.Projects {
		out = append(out, p.Name)
	}
	return out
}
