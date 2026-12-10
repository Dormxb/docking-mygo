package docking

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// View draws the workspace and the application's central content. Embed it in
// a MyGo view; it fills the space its parent gives it. Panel and central
// callbacks build their contents within the current parent.
func (w *Workspace) View(central func()) {
	w.init()
	w.context = ui.Current()
	w.root = ui.Box().Key(w).Style(s.Width(s.Fill), s.Height(s.Fill),
		s.Overflow(s.Clip), s.Background(s.Palette.Background)).
		ObserveInput(w.observeAutoHideInput)
	w.root.Children(func() {
		w.autoLayout(central)
		w.autoOverlay()
		w.preview()
	})
}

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
	ui.Show(func() bool { return len(edge.tabs.Get()) != 0 }, func() {
		first, second := func() { w.docked(edge) }, inner
		if at == Right || at == Bottom {
			first, second = second, first
		}
		split := ui.SplitPercent
		if at == Top || at == Bottom {
			split = ui.SplitVerticalPercent
		}
		split(edge.split, first, second).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, inner)
}

func (w *Workspace) docked(edge *dockEdge) {
	ui.Column().Key("dock-group").Style(s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background), s.Overflow(s.Clip)).Ref(&edge.area).Children(func() {
		ui.Row().Key("tabs").Style(s.Width(s.Fill), s.Height(38), s.NoShrink(true),
			s.Background(s.Palette.Surface), s.Align(s.Center)).Children(func() {
			ui.ScrollView().Key("dock-tabs").Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX),
				s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Height(s.Fill)).KeepScrollbars(true).
				Children(func() {
					ui.For(edge.tabs, panelID, func(p *panelState) {
						w.tab(p, func() bool { return edge.selected.Get() == p }, true)
					})
				})
			ui.DynamicOn(edge.selected.Get, func(p *panelState) {
				if p != nil {
					w.pinButton(p)
					w.closeButton(p)
				}
			})
		})
		ui.DynamicOn(edge.selected.Get, func(p *panelState) {
			if p != nil {
				w.dockedContent(p)
			}
		})
	})
}

func panelID(p *panelState) string { return p.panel.ID }

func (w *Workspace) dockedContent(p *panelState) {
	ui.ScrollView().Key("panel-content:"+p.panel.ID).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
		Children(func() {
			ui.Show(func() bool { return w.liveFloat.Get() != p }, p.panel.Content)
		})
}

func (w *Workspace) tab(p *panelState, selected func() bool, reveal bool) {
	tab := ui.Row().Key("panel-tab:"+p.panel.ID).
		Style(s.Height(38), s.NoShrink(true), s.Padding(0, 13), s.Align(s.Center),
			s.Cursor(s.CursorPointer), s.Background(func() s.Color {
				if selected() {
					return s.Palette.Background
				}
				return s.Transparent
			}), s.Opacity(func() float32 {
				if w.liveFloat.Get() == p {
					return 0.55
				}
				return 1
			})).
		Focusable().Role(ui.RoleButton).Label(p.panel.Title).Description(panelHelp).Tooltip(panelHelp).
		OnKey(func(ev ui.KeyEvent) bool { return w.panelKey(p, ev) }).
		OnPointer(func(ev ui.PointerEvent) { w.pointer(p, ev) })
	if reveal {
		ui.Watch(selected, func(active, _ bool) {
			if active {
				tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
	}
	tab.Children(func() {
		ui.Text(p.panel.Title).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted),
			s.Dynamic(func() s.Attr {
				if selected() {
					return s.Of(s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				}
				return s.Attr{}
			}))
	})
}

func (w *Workspace) floatingView(p *panelState) {
	c := ui.Current()
	if owner := w.context; owner != nil {
		ui.Watch(owner.Theme, func(theme, _ *ui.Theme) { c.SetTheme(theme) })
		ui.Watch(owner.Zoom, func(zoom, _ float32) { c.SetZoom(zoom) })
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).
		Children(func() {
			ui.Row().Key("titlebar").Style(s.Width(s.Fill), s.Height(38), s.NoShrink(true),
				s.Background(s.Palette.Surface), s.Align(s.Center)).Children(func() {
				ui.Row().Key("panel-tab:"+p.panel.ID).
					Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip), s.Height(38),
						s.Padding(0, 13), s.Align(s.Center), s.Cursor(s.CursorPointer)).
					Focusable().Role(ui.RoleButton).Label(p.panel.Title).Description(panelHelp).Tooltip(panelHelp).
					OnKey(func(ev ui.KeyEvent) bool { return w.panelKey(p, ev) }).
					OnPointer(func(ev ui.PointerEvent) { w.floatingPointer(c, p, ev) }).
					Children(func() {
						ui.Text(p.panel.Title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					})
				w.closeButton(p)
			})
			ui.ScrollView().Key("panel-content:"+p.panel.ID).
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(p.panel.Content)
		})
}

const panelHelp = "Drag to move. Ctrl/Command+Shift+arrow docks; Ctrl/Command+Shift+F floats."

func (w *Workspace) closeButton(p *panelState) {
	ui.ButtonBase().Key("close:"+p.panel.ID).Style(s.Width(34), s.Height(34), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center), s.Radius(4), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover))).
		Label("Close " + p.panel.Title).OnClick(func() { _ = w.Close(p.panel.ID) }).
		Children(func() { ui.Text("×").Style(s.FontSize(18), s.TextColor(s.Palette.TextMuted)) })
}

func (w *Workspace) pointer(p *panelState, ev ui.PointerEvent) {
	root := w.workspaceBounds()
	point := ui.Point{X: ev.Window.X - root.X, Y: ev.Window.Y - root.Y}
	if ev.Kind == ui.PointerPress {
		if ev.Button == 0 && w.drag == nil {
			w.drag = &dragState{id: p.panel.ID, start: point, point: point,
				grab: ui.Point{X: ev.X, Y: ev.Y}, previousBounds: p.bounds}
		}
		return
	}
	d := w.drag
	if d == nil || d.native || d.id != p.panel.ID {
		return
	}
	switch ev.Kind {
	case ui.PointerMove:
		d.point = point
		dx, dy := point.X-d.start.X, point.Y-d.start.Y
		if dx*dx+dy*dy >= 25 {
			d.moved = true
		}
		if d.moved {
			w.updatePreview(point, root)
			w.beginLiveFloat(p, d)
			w.moveLiveFloat(p, d)
		}
	case ui.PointerCancel:
		w.cancelDrag(p)
	case ui.PointerRelease:
		w.endDrag()
		if !d.moved {
			w.selectPanel(p)
			return
		}
		if edge := edgeAt(point, root.W, root.H); edge != 0 {
			_ = w.Dock(p.panel.ID, edge)
		} else if p.window != nil {
			d.point = point
			w.moveLiveFloat(p, d)
			p.bounds = p.window.Bounds()
			_ = w.Float(p.panel.ID)
		} else {
			_ = w.floatAt(p, point, d.grab)
		}
	}
}

func (w *Workspace) selectPanel(p *panelState) {
	if p.location != Floating && !p.autoHide {
		w.edges[p.location].selected.Set(p)
	}
}

func (w *Workspace) panelKey(p *panelState, ev ui.KeyEvent) bool {
	if ev.Key == ui.KeyEscape && w.drag != nil && w.drag.id == p.panel.ID {
		w.cancelDrag(p)
		return true
	}
	if ev.Mods == ui.Cmd|ui.Shift {
		var edge Location
		switch ev.Key {
		case ui.KeyLeft:
			edge = Left
		case ui.KeyRight:
			edge = Right
		case ui.KeyUp:
			edge = Top
		case ui.KeyDown:
			edge = Bottom
		case ui.KeyF:
			_ = w.Float(p.panel.ID)
			return true
		}
		if edge != 0 {
			_ = w.Dock(p.panel.ID, edge)
			return true
		}
	}
	if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
		w.selectPanel(p)
		return true
	}
	return false
}

func (w *Workspace) endDrag() {
	w.drag = nil
	w.previewing.Set(dragPreview{})
	w.liveFloat.Set(nil)
}

func (w *Workspace) cancelDrag(p *panelState) {
	d := w.drag
	if d == nil || d.id != p.panel.ID {
		return
	}
	w.endDrag()
	if d.native && p.window != nil {
		p.window.SetPosition(d.originalBounds.X, d.originalBounds.Y)
	} else if !d.native {
		w.closeFloat(p)
		p.bounds = d.previousBounds
	}
}

func (w *Workspace) floatingPointer(c *ui.Context, p *panelState, ev ui.PointerEvent) {
	if p.window == nil || w.host == nil {
		return
	}
	content := p.window.ContentBounds()
	z := c.Zoom()
	screen := ui.Point{X: float32(content.X) + ev.Window.X*z,
		Y: float32(content.Y) + ev.Window.Y*z}
	if ev.Kind == ui.PointerPress {
		if ev.Button == 0 && w.drag == nil {
			w.drag = &dragState{id: p.panel.ID, native: true, screenStart: screen,
				point: w.screenToWorkspace(screen), originalBounds: p.window.Bounds()}
		}
		return
	}
	d := w.drag
	if d == nil || !d.native || d.id != p.panel.ID {
		return
	}
	switch ev.Kind {
	case ui.PointerMove:
		dx, dy := screen.X-d.screenStart.X, screen.Y-d.screenStart.Y
		if dx*dx+dy*dy >= 25 {
			d.moved = true
		}
		if d.moved {
			p.window.SetPosition(d.originalBounds.X+int(math.Round(float64(dx))),
				d.originalBounds.Y+int(math.Round(float64(dy))))
			d.point = w.screenToWorkspace(screen)
			w.updatePreview(d.point, w.workspaceBounds())
		}
	case ui.PointerCancel:
		w.cancelDrag(p)
	case ui.PointerRelease:
		w.endDrag()
		if d.moved {
			p.bounds = p.window.Bounds()
			point := w.screenToWorkspace(screen)
			bounds := w.workspaceBounds()
			if edge := edgeAt(point, bounds.W, bounds.H); edge != 0 {
				_ = w.Dock(p.panel.ID, edge)
			}
		}
	}
}

func edgeAt(p ui.Point, width, height float32) Location {
	if width <= 0 || height <= 0 || p.X < 0 || p.Y < 0 || p.X > width || p.Y > height {
		return 0
	}
	threshold := min(float32(76), min(width, height)*0.2)
	type candidate struct {
		edge     Location
		distance float32
	}
	choices := [...]candidate{{Left, p.X}, {Right, width - p.X}, {Top, p.Y}, {Bottom, height - p.Y}}
	var best Location
	distance := float32(math.MaxFloat32)
	for _, choice := range choices {
		if choice.distance <= threshold && choice.distance < distance {
			best, distance = choice.edge, choice.distance
		}
	}
	return best
}

func (w *Workspace) updatePreview(point ui.Point, root ui.Rect) {
	w.previewing.Set(dragPreview{visible: true, edge: edgeAt(point, root.W, root.H)})
}

func (w *Workspace) preview() {
	size := w.root.Size()
	ui.Dynamic(func() {
		preview := w.previewing.Get()
		if !preview.visible {
			return
		}
		bounds := size.Get()
		root := ui.Rect{W: bounds.Width, H: bounds.Height}
		if preview.edge != 0 {
			r := w.previewArea(preview.edge, root)
			ui.Box().Key("dock-preview").Style(s.Position(s.Absolute), s.Left(r.X), s.Top(r.Y),
				s.Width(r.W), s.Height(r.H), s.Background(s.Palette.Accent.Alpha(0.27)),
				s.BorderWidth(2), s.BorderColor(s.Palette.Accent)).
				IgnoreInput(true).AccessHidden(true)
		}
		const size, inset = float32(44), float32(12)
		for _, target := range []struct {
			edge Location
			x, y float32
			icon string
		}{
			{Left, inset, (root.H - size) / 2, "←"},
			{Right, root.W - size - inset, (root.H - size) / 2, "→"},
			{Top, (root.W - size) / 2, inset, "↑"},
			{Bottom, (root.W - size) / 2, root.H - size - inset, "↓"},
		} {
			bg, ink := s.Palette.Surface, s.Palette.Accent
			if preview.edge == target.edge {
				bg, ink = s.Palette.Accent, s.Palette.AccentText
			}
			ui.Box().Key("dock-target:"+target.icon).
				Style(s.Position(s.Absolute), s.Left(max(0, target.x)), s.Top(max(0, target.y)),
					s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center), s.Radius(8),
					s.Background(bg), s.BorderWidth(2), s.BorderColor(s.Palette.Accent),
					s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.3)})).
				IgnoreInput(true).AccessHidden(true).Children(func() {
				ui.Text(target.icon).Style(s.FontSize(23), s.FontWeight(s.Bold), s.TextColor(ink))
			})
		}
	})
}

func (w *Workspace) dockAreaBounds(edge Location) ui.Rect {
	area, root := w.edges[edge].area.Bounds(), w.workspaceBounds()
	return ui.Rect{X: area.X - root.X, Y: area.Y - root.Y, W: area.W, H: area.H}
}

func (w *Workspace) previewArea(edge Location, root ui.Rect) ui.Rect {
	if r := w.dockAreaBounds(edge); len(w.edges[edge].tabs.Peek()) != 0 && r.W > 0 && r.H > 0 {
		return r
	}
	r := ui.Rect{W: root.W, H: root.H}
	if edge == Left || edge == Right {
		if top := w.dockAreaBounds(Top); top.H > 0 {
			r.Y = min(root.H, top.Y+top.H)
		}
		if bottom := w.dockAreaBounds(Bottom); bottom.H > 0 {
			r.H = max(0, bottom.Y-r.Y)
		} else {
			r.H = max(0, root.H-r.Y)
		}
		r.W = root.W * 0.25
		if edge == Right {
			r.X = root.W - r.W
		}
	} else {
		r.H = root.H * 0.25
		if edge == Bottom {
			r.Y = root.H - r.H
		}
	}
	return r
}
