package docking

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (w *Workspace) dockLayout(central func()) {
	w.splitDock(Top, func() {
		w.splitDock(Bottom, func() {
			w.splitDock(Left, func() {
				w.splitDock(Right, func() {
					ui.Box().Key("central").Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).
						Children(func() {
							if central != nil {
								central()
							}
						})
				})
			})
		})
	})
}

func (w *Workspace) splitDock(at Location, inner func()) {
	edge := &w.edges[at]
	open := func() bool { return len(edge.tabs.Get()) != 0 }
	initial := float32(0)
	if len(edge.tabs.Peek()) != 0 {
		initial = 1
	}
	progress := ui.NewAnimated(initial, ui.Animation{Duration: 160 * time.Millisecond})
	rendered := ui.NewSignal(initial * edge.split.Peek())
	ui.Watch(open, func(visible, _ bool) {
		target := float32(0)
		if visible {
			target = 1
		}
		if edge.motion {
			progress.Set(target)
		} else {
			progress.Jump(target)
		}
	})
	ui.Watch(func() float32 { return progress.Get() * edge.split.Get() }, func(size, _ float32) {
		rendered.Set(size)
	})

	first, second := func() { w.docked(edge) }, inner
	sizeSecond := at == Right || at == Bottom
	if sizeSecond {
		first, second = second, first
	}
	split := ui.SplitPercent
	if at == Top || at == Bottom {
		split = ui.SplitVerticalPercent
	}
	pane := split(rendered, first, second)
	if sizeSecond {
		pane.Second()
	}
	// Keep the inner pane mounted when an edge becomes empty so its local
	// state and scroll position survive the layout change.
	pane.Collapsed(func() bool { return progress.Get() == 0 && progress.Settled() }).
		Style(s.Width(s.Fill), s.Height(s.Fill)).OnChange(func() {
		// Split reports only user edits here. Finish any opening motion and
		// use the user's new size directly, including while dragging.
		if len(edge.tabs.Peek()) == 0 {
			rendered.Set(progress.Peek() * edge.split.Peek())
			return
		}
		edge.split.Set(rendered.Peek())
		progress.Jump(1)
	})
}

func (w *Workspace) dockAreaBounds(edge Location) ui.Rect {
	area, root := w.edges[edge].area.Bounds(), w.workspaceBounds()
	return ui.Rect{X: area.X - root.X, Y: area.Y - root.Y, W: area.W, H: area.H}
}
