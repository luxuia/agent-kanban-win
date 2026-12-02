package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// projectRow is one card in the sidebar's project list. Clicking it makes
// the project the default folder and context for new tasks.
func (b *board) projectRow(c *ui.Context, p palette, pr *Project) {
	active := b.ActiveProject == pr.ID
	row := ui.ButtonBase(c.Key(fmt.Sprint("project-", pr.ID))).Label(pr.Name).
		FillWidth().Padding(7, 8).Radius(controlRadius).Gap(2).Column().
		AlignItems(ui.Stretch).Justify(ui.Start)
	switch {
	case active:
		row.Background(p.pane.Alpha(0.75)).Shadow(0, 1, 2, 0, p.ink.Alpha(0.06))
	case row.Hovered():
		row.Background(p.ink.Alpha(0.05))
	}
	if row.Clicked() {
		b.ActiveProject = pr.ID
		b.contextChoice = pr.Name
		b.dir = pr.Dir
		b.save()
	}
	if row.DoubleClicked() { // double-click opens this project's settings
		b.ActiveProject = pr.ID
		b.contextChoice = pr.Name
		b.dir = pr.Dir
		b.projectEditing = true
	}
	row.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, iconFolder).Size(12, 12).TextColor(p.muted)
			ui.Text(c, pr.Name).FontSize(13).FontWeight(500).Grow(1).MaxLines(1)
			ui.Text(c, fmt.Sprint(b.projectTasks(pr.ID))).FontSize(11).TextColor(p.muted).FontFeatures("tnum")
		})
		ui.Text(c, pr.Dir).FontSize(10).Font("monospace").TextColor(p.muted).MaxLines(1)
		if pr.Context != "" {
			ui.Text(c, firstLine(pr.Context)).FontSize(10.5).TextColor(p.muted).MaxLines(1)
		}
	})
}

func (b *board) projectTasks(id int) int {
	n := 0
	for _, t := range b.Tasks {
		if t.Project == id {
			n++
		}
	}
	return n
}

// projectConfig edits the selected project's name, home directory and
// context. Changes are saved when Save is pressed or a folder is chosen.
func (b *board) projectConfig(c *ui.Context, p palette, pr *Project) {
	ui.Column(c.Key("project-config")).Gap(6).Padding(9).Radius(controlRadius).Background(p.column).Children(func() {
		ui.TextInput(c.Key("project-name"), &pr.Name).Label(T("Name")).Placeholder(T("Project name")).FontSize(12)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, pr.Dir).FontSize(10).Font("monospace").TextColor(p.muted).Shrink(1).MinWidth(0).MaxLines(1)
			if button(c, p, "project-dir", "", iconFolder, ghost).Label(T("Folder")).Tooltip(T("Choose this project's home directory")).Height(24).Padding(0, 7).Clicked() {
				if dir := pickFolder(pr.Dir); dir != "" {
					pr.Dir = dir
					if b.ActiveProject == pr.ID {
						b.dir = dir
					}
					b.save()
				}
			}
		})
		ui.TextArea(c.Key("project-context"), &pr.Context).Label(T("Context")).Placeholder(T("Instructions for this project")).
			Lines(2, 6).Height(64).Radius(controlRadius).Background(p.pane).FontSize(11.5)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if button(c, p, "project-save", T("Save"), nil, primary).Height(26).Padding(0, 10).Clicked() {
				b.save()
				b.projectEditing = false
			}
			if button(c, p, "project-remove", T("Delete project"), iconTrash, danger).Height(26).Padding(0, 8).Clicked() {
				b.projectEditing = false
				b.removeProject(pr.ID)
			}
		})
	})
}

// dropFolders turns dropped paths into projects. A dropped file adds its
// folder; a dropped folder adds itself.
func (b *board) dropFolders(paths []string) {
	for _, path := range paths {
		if _, err := b.addProject(path); err != nil {
			continue
		}
	}
}
