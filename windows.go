package docking

import (
	"errors"
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// floatingWindow and workspaceHost keep window lifecycle separate from layout.
// Both are used only on the MyGo main thread.
type floatingWindow interface {
	Bounds() mygo.Rectangle
	ContentBounds() mygo.Rectangle
	SetBounds(mygo.Rectangle)
	SetPosition(int, int)
	Show()
	ShowInactive()
	Focus()
	Close()
	Invalidate()
}

type workspaceHost interface {
	contentBounds() mygo.Rectangle
	invalidate()
	post(func())
	open(title string, view func(*ui.Context), closed func(floatingWindow, mygo.Rectangle)) floatingWindow
}

type mygoHost struct{ window *mygo.Window }

func (h *mygoHost) contentBounds() mygo.Rectangle { return h.window.ContentBounds() }
func (h *mygoHost) invalidate()                   { h.window.Invalidate() }
func (h *mygoHost) post(fn func()) {
	h.window.Update(func() {
		if !h.window.IsDestroyed() {
			fn()
		}
	})
}

func (h *mygoHost) open(title string, view func(*ui.Context), closed func(floatingWindow, mygo.Rectangle)) floatingWindow {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title: title, Parent: h.window, Hidden: true, SkipTaskbar: true,
		Width: 320, Height: 240, MinWidth: 220, MinHeight: 140,
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 38, HideWindowButtons: true,
		DisableMaximize: true, DisableFullScreen: true, Content: ui.View(view),
	})
	var last mygo.Rectangle
	win.OnClose(func(*mygo.CloseEvent) { last = win.Bounds() })
	win.OnClosed(func() { closed(win, last) })
	return win
}

// AttachWindow connects the workspace to its owning window. Call it on the
// main thread after creating the window and before floating a panel. Its
// independent child windows close with the owner.
func (w *Workspace) AttachWindow(window *mygo.Window) error {
	if window == nil || window.IsDestroyed() {
		return errors.New("docking: a live host window is required")
	}
	if w.host != nil {
		return errors.New("docking: workspace already has a host window")
	}
	host := &mygoHost{window: window}
	w.attach(host)
	window.OnClosed(func() {
		if w.host == host {
			w.host = nil
			w.drag = nil
			for _, p := range w.panels {
				p.window = nil
			}
		}
	})
	return nil
}

func (w *Workspace) attach(host workspaceHost) {
	w.init()
	w.host = host
	for _, p := range w.panels {
		if p.visible && p.location == Floating {
			w.scheduleFloat(p)
		}
	}
}

func (w *Workspace) invalidate() {
	if w.host != nil {
		w.host.invalidate()
	}
}

func (w *Workspace) scheduleFloat(p *panelState) {
	host := w.host
	if host == nil {
		return
	}
	if p.window != nil {
		host.post(func() {
			if p.window != nil && p.visible && p.location == Floating {
				p.window.Focus()
			}
		})
		return
	}
	host.post(func() {
		if w.host != host || p.window != nil || !p.visible || p.location != Floating {
			return
		}
		bounds := p.bounds
		if bounds.Width <= 0 || bounds.Height <= 0 {
			owner := host.contentBounds()
			bounds = mygo.Rectangle{X: owner.X + 120, Y: owner.Y + 95, Width: 320, Height: 240}
		}
		w.openFloat(host, p, bounds, false)
		w.invalidate()
	})
}

func (w *Workspace) openFloat(host workspaceHost, p *panelState, bounds mygo.Rectangle, inactive bool) {
	win := host.open(p.panel.Title, func(c *ui.Context) { w.floatingView(c, p) }, func(closed floatingWindow, bounds mygo.Rectangle) {
		if p.window != closed {
			return
		}
		p.window = nil
		if w.drag != nil && !w.drag.native && w.drag.id == p.panel.ID {
			// The temporary drag window closed before the gesture completed.
			p.bounds = w.drag.previousBounds
			w.drag = nil
		} else {
			if bounds.Width > 0 && bounds.Height > 0 {
				p.bounds = bounds
			}
			p.visible = false
			if w.drag != nil && w.drag.id == p.panel.ID {
				w.drag = nil
			}
		}
		w.invalidate()
	})
	p.window = win
	win.SetBounds(bounds)
	if inactive {
		win.ShowInactive()
	} else {
		win.Show()
	}
}

// beginLiveFloat keeps the source tab mounted and the owner's pointer capture
// intact while a non-activating child window follows the same gesture.
func (w *Workspace) beginLiveFloat(p *panelState, d *dragState) {
	host := w.host
	if host == nil || d.opening || p.window != nil {
		return
	}
	d.opening = true
	host.post(func() {
		if w.host != host || w.drag != d || !d.moved || !p.visible || p.location == Floating || p.window != nil {
			return
		}
		bounds := w.floatBounds(p, d.point, d.grab)
		w.openFloat(host, p, bounds, true)
		w.moveLiveFloat(p, d)
		w.invalidate()
	})
}

func (w *Workspace) moveLiveFloat(p *panelState, d *dragState) {
	if p.window == nil {
		return
	}
	bounds := w.floatBounds(p, d.point, d.grab)
	frame, content := p.window.Bounds(), p.window.ContentBounds()
	bounds.X -= content.X - frame.X
	bounds.Y -= content.Y - frame.Y
	p.window.SetPosition(bounds.X, bounds.Y)
}

func (w *Workspace) closeFloat(p *panelState) {
	win := p.window
	if win == nil {
		return
	}
	p.bounds = win.Bounds()
	p.window = nil
	if host := w.host; host != nil {
		// Closing the source from its own input callback destroys its UI.
		// Post the destruction until the input has returned.
		host.post(win.Close)
	}
}

func (w *Workspace) workspaceToScreen(point ui.Point) ui.Point {
	if w.host == nil {
		return point
	}
	owner := w.host.contentBounds()
	z := w.zoom
	if z <= 0 {
		z = 1
	}
	bounds := w.workspaceBounds()
	return ui.Point{X: float32(owner.X) + (bounds.X+point.X)*z,
		Y: float32(owner.Y) + (bounds.Y+point.Y)*z}
}

func (w *Workspace) screenToWorkspace(point ui.Point) ui.Point {
	if w.host == nil {
		return point
	}
	owner := w.host.contentBounds()
	z := w.zoom
	if z <= 0 {
		z = 1
	}
	bounds := w.workspaceBounds()
	return ui.Point{X: (point.X-float32(owner.X))/z - bounds.X,
		Y: (point.Y-float32(owner.Y))/z - bounds.Y}
}

func (w *Workspace) workspaceBounds() ui.Rect {
	return w.rootBounds
}

func (w *Workspace) floatAt(p *panelState, point, grab ui.Point) error {
	if w.host == nil {
		return errors.New("docking: attach the host window before floating a panel")
	}
	p.bounds = w.floatBounds(p, point, grab)
	return w.Float(p.panel.ID)
}

func (w *Workspace) floatBounds(p *panelState, point, grab ui.Point) mygo.Rectangle {
	screen := w.workspaceToScreen(point)
	z := w.zoom
	if z <= 0 {
		z = 1
	}
	width, height := p.bounds.Width, p.bounds.Height
	if width <= 0 || height <= 0 {
		width, height = 320, 240
	}
	return mygo.Rectangle{
		X:     int(math.Round(float64(screen.X - min(grab.X, float32(width)-24)*z))),
		Y:     int(math.Round(float64(screen.Y - min(grab.Y, 30)*z))),
		Width: width, Height: height,
	}
}
