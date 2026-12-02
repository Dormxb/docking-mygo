package main

import (
	"log"

	"github.com/Dormxb/docking-mygo"
	"github.com/Dormxb/docking-mygo/examples/demopanels"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type app struct {
	dock   docking.Workspace
	panels *demopanels.Panels
	theme  *ui.Theme
}

func newApp() *app {
	a := &app{panels: demopanels.New(), theme: ui.DarkTheme()}
	a.theme.Background = ui.RGB(28, 30, 36)
	a.theme.Surface = ui.RGB(38, 41, 49)
	a.theme.SurfaceHover = ui.RGB(53, 57, 67)
	a.theme.Border = ui.RGB(57, 62, 73)
	a.theme.Accent = ui.RGB(111, 166, 245)
	if err := a.panels.Register(&a.dock); err != nil {
		log.Fatal(err)
	}
	return a
}

func (a *app) view(c *ui.Context) {
	c.SetTheme(a.theme)
	ui.Column(c).Fill().Background(a.theme.Background).Children(func() {
		ui.Row(c).FillWidth().Height(52).Padding(0, 18).Gap(8).
			AlignItems(ui.Center).Background(ui.RGB(34, 37, 44)).Children(func() {
			ui.Text(c, "DOCK").FontSize(14).Bold().TextColor(a.theme.Accent)
			ui.Text(c, " /  WORKSPACE").FontSize(12).Bold().TextColor(a.theme.TextMuted)
			ui.Box(c).Grow(1)
			for _, item := range []struct{ id, title string }{
				{"explorer", "Explorer"}, {"inspector", "Inspector"}, {"output", "Output"},
			} {
				button := ui.ButtonBase(c.Key("show:"+item.id)).Padding(7, 10).Radius(5).
					Label("Show " + item.title).Cursor(ui.CursorPointer)
				if button.Hovered() {
					button.Background(a.theme.SurfaceHover)
				}
				button.Children(func() { ui.Text(c, item.title).FontSize(12).TextColor(a.theme.Text) })
				button.OnClick(func() { _ = a.dock.Show(item.id) })
			}
		})
		ui.Box(c).FillWidth().Grow(1).Children(func() { a.dock.View(c, a.central) })
	})
}

func (a *app) central(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(12).Background(ui.RGB(23, 25, 30)).Children(func() {
		ui.Box(c).Size(42, 4).Radius(2).Background(t.Accent)
		ui.Text(c, "A place for your work.").FontSize(23).Bold().TextColor(t.Text)
		ui.Text(c, "Drag a panel to an edge or outside the window to float it.").FontSize(13).TextColor(t.TextMuted)
		ui.Text(c, "Drag a divider to resize a docked area.").FontSize(13).TextColor(t.TextMuted)
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title: "Docking for MyGo", Width: 1200, Height: 760,
			MinWidth: 640, MinHeight: 480, Content: ui.View(a.view),
		})
		if err := a.dock.AttachWindow(win); err != nil {
			log.Fatal(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
