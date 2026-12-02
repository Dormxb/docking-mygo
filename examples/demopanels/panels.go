// Package demopanels is an example of panels supplied by another Go package.
package demopanels

import (
	"github.com/Dormxb/docking-mygo"

	"github.com/egoist/mygo/ui"
)

// Panels keeps the state of these views independently of the dock workspace.
type Panels struct {
	Visible bool
	Grid    bool
	Name    string
}

func New() *Panels { return &Panels{Visible: true, Grid: true, Name: "Workspace"} }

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

func (p *Panels) Explorer(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().MinHeight(240).Padding(18, 14).Gap(14).Children(func() {
		ui.Text(c, "WORKSPACE").FontSize(10).Bold().TextColor(t.TextMuted)
		ui.Column(c).Gap(8).Children(func() {
			ui.Text(c, "▾  Project").FontSize(13).Bold()
			ui.Text(c, "     ▾  Scenes").FontSize(13)
			ui.Text(c, "           main.scene").FontSize(13).TextColor(t.Accent)
			ui.Text(c, "     ▸  Assets").FontSize(13)
			ui.Text(c, "     ▸  Components").FontSize(13)
		})
	})
}

func (p *Panels) Inspector(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().MinHeight(240).Padding(18, 14).Gap(14).Children(func() {
		ui.Text(c, "PROPERTIES").FontSize(10).Bold().TextColor(t.TextMuted)
		ui.Text(c, "Scene").FontSize(16).Bold()
		ui.Text(c, "Name").FontSize(12).TextColor(t.TextMuted)
		ui.TextInput(c, &p.Name).FillWidth()
		ui.Checkbox(c, &p.Visible, "Visible")
		ui.Checkbox(c, &p.Grid, "Show grid")
	})
}

func (p *Panels) Output(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(15, 18).Gap(8).Children(func() {
		ui.Text(c, "READY").FontSize(10).Bold().TextColor(t.TextMuted)
		ui.Text(c, "Workspace initialized").FontSize(13)
		ui.Text(c, "Panels are registered by an independent Go package.").FontSize(12).TextColor(t.TextMuted)
	})
}
