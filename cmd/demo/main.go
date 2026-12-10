package main

import (
	"log"

	"github.com/Dormxb/docking-mygo"
	"github.com/Dormxb/docking-mygo/examples/demopanels"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type app struct {
	dock   docking.Workspace
	panels *demopanels.Panels
	theme  *ui.Theme
}

func newApp() *app {
	a := &app{panels: demopanels.New(), theme: ui.DarkTheme()}
	a.theme.Background = s.RGB(28, 30, 36)
	a.theme.Surface = s.RGB(38, 41, 49)
	a.theme.SurfaceHover = s.RGB(53, 57, 67)
	a.theme.Border = s.RGB(57, 62, 73)
	a.theme.Accent = s.RGB(111, 166, 245)
	if err := a.panels.Register(&a.dock); err != nil {
		log.Fatal(err)
	}
	return a
}

func (a *app) view() {
	c := ui.Current()
	c.SetTheme(a.theme)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(52), s.NoShrink(true), s.Padding(0, 18),
			s.Gap(8), s.Align(s.Center), s.Background(s.RGB(34, 37, 44))).Children(func() {
			ui.Text("DOCK").Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			ui.Text(" /  WORKSPACE").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
			ui.Box().Style(s.Grow(1))
			for _, item := range []struct{ id, title string }{
				{"explorer", "Explorer"}, {"inspector", "Inspector"}, {"output", "Output"},
			} {
				ui.ButtonBase().Key("show:"+item.id).Style(s.Padding(7, 10), s.Radius(5),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
					Label("Show " + item.title).OnClick(func() { _ = a.dock.Show(item.id) }).
					Children(func() {
						ui.Text(item.title).Style(s.FontSize(12), s.TextColor(s.Palette.Text))
					})
			}
		})
		ui.Box().Style(s.Width(s.Fill), s.Grow(1)).Children(func() { a.dock.View(a.central) })
	})
}

func (a *app) central() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Background(s.RGB(23, 25, 30))).Children(func() {
		ui.Box().Style(s.Width(42), s.Height(4), s.Radius(2), s.Background(s.Palette.Accent))
		ui.Text("A place for your work.").Style(s.FontSize(23), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
		ui.Text("Drag a panel to an edge or outside the window to float it.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Text("Drag a divider to resize a docked area.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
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
