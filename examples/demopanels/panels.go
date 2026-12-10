// Package demopanels is an example of panels supplied by another Go package.
package demopanels

import (
	"github.com/Dormxb/docking-mygo"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Panels keeps the state of these views independently of the dock workspace.
type Panels struct {
	Visible *ui.Signal[bool]
	Grid    *ui.Signal[bool]
	Name    *ui.Signal[string]
}

func New() *Panels {
	return &Panels{Visible: ui.NewSignal(true), Grid: ui.NewSignal(true), Name: ui.NewSignal("Workspace")}
}

func (p *Panels) Register(w *docking.Workspace) error {
	for _, item := range []struct {
		panel docking.Panel
		at    docking.Location
	}{
		{docking.Panel{ID: "explorer", Title: "Explorer", Content: p.Explorer}, docking.Left},
		{docking.Panel{ID: "inspector", Title: "Inspector", Content: p.Inspector}, docking.Right},
		{docking.Panel{ID: "output", Title: "Output", Content: p.Output}, docking.Bottom},
	} {
		if err := w.Register(item.panel, item.at); err != nil {
			return err
		}
	}
	return nil
}

func (p *Panels) Explorer() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(240), s.Padding(18, 14), s.Gap(14)).Children(func() {
		ui.Text("WORKSPACE").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Text("▾  Project").Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text("     ▾  Scenes").Style(s.FontSize(13))
			ui.Text("           main.scene").Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
			ui.Text("     ▸  Assets").Style(s.FontSize(13))
			ui.Text("     ▸  Components").Style(s.FontSize(13))
		})
	})
}

func (p *Panels) Inspector() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(240), s.Padding(18, 14), s.Gap(14)).Children(func() {
		ui.Text("PROPERTIES").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		ui.Text("Scene").Style(s.FontSize(16), s.FontWeight(s.Bold))
		ui.Text("Name").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(p.Name).Style(s.Width(s.Fill))
		ui.Checkbox(p.Visible, "Visible")
		ui.Checkbox(p.Grid, "Show grid")
	})
}

func (p *Panels) Output() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(15, 18), s.Gap(8)).Children(func() {
		ui.Text("READY").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		ui.Text("Workspace initialized").Style(s.FontSize(13))
		ui.Text("Panels are registered by an independent Go package.").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}
