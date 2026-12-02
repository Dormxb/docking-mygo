package docking

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// View draws the workspace and the application's central content. Embed it in
// a MyGo view; it fills the space its parent gives it. Panel and central
// callbacks should build their contents within the current parent.
func (w *Workspace) View(c *ui.Context, central func(*ui.Context)) {
	w.init()
	root := ui.Box(c.Key(w)).Fill().Clip().Background(c.Theme().Background).Bind(&w.root).
		ObserveInput(w.observeAutoHideInput)
	bounds := root.Bounds()
	if bounds.W > 0 && bounds.H > 0 {
		w.rootBounds = bounds
	}
	width, height := c.Size()
	viewSize := ui.Point{X: width, Y: height}
	if !w.measured || w.viewSize != viewSize || w.zoom != c.Zoom() {
		// Bounds are from the previous frame. After first layout or a resize,
		// build once more so a floating window sees the committed geometry.
		w.measured, w.viewSize = true, viewSize
		c.Invalidate()
	}
	w.zoom = c.Zoom()
	theme := *c.Theme()
	w.theme = &theme
	root.Children(func() {
		w.autoRailHot = false
		w.autoLayout(c, central, bounds)
		w.autoOverlay(c, bounds)
		w.preview(c, bounds)
	})
}

func (w *Workspace) topLayout(c *ui.Context, central func(*ui.Context), r ui.Rect) {
	if len(w.group(Top)) == 0 {
		w.shownTab[Top] = ""
		w.bottomLayout(c, central, r)
		return
	}
	ui.SplitVerticalPercent(c.Key("dock-top"), &w.top,
		func() { w.docked(c, Top, r) },
		func() { w.bottomLayout(c, central, r) }).Fill()
}

func (w *Workspace) bottomLayout(c *ui.Context, central func(*ui.Context), r ui.Rect) {
	if len(w.group(Bottom)) == 0 {
		w.shownTab[Bottom] = ""
		w.leftLayout(c, central, r)
		return
	}
	ui.SplitVerticalPercent(c.Key("dock-bottom"), &w.bottom,
		func() { w.leftLayout(c, central, r) },
		func() { w.docked(c, Bottom, r) }).Fill()
}

func (w *Workspace) leftLayout(c *ui.Context, central func(*ui.Context), r ui.Rect) {
	if len(w.group(Left)) == 0 {
		w.shownTab[Left] = ""
		w.rightLayout(c, central, r)
		return
	}
	ui.SplitPercent(c.Key("dock-left"), &w.left,
		func() { w.docked(c, Left, r) },
		func() { w.rightLayout(c, central, r) }).Fill()
}

func (w *Workspace) rightLayout(c *ui.Context, central func(*ui.Context), r ui.Rect) {
	if len(w.group(Right)) == 0 {
		w.shownTab[Right] = ""
		w.central(c, central)
		return
	}
	ui.SplitPercent(c.Key("dock-right"), &w.right,
		func() { w.central(c, central) },
		func() { w.docked(c, Right, r) }).Fill()
}

func (w *Workspace) central(c *ui.Context, central func(*ui.Context)) {
	ui.Box(c.Key("central")).Fill().Clip().Children(func() {
		if central != nil {
			central(c)
		}
	})
}

func (w *Workspace) docked(c *ui.Context, at Location, root ui.Rect) {
	group := w.group(at)
	selected := w.selected(at, group)
	if selected == nil {
		return
	}
	revealSelected := w.shownTab[at] != selected.panel.ID
	w.shownTab[at] = selected.panel.ID
	t := c.Theme()
	area := ui.Column(c.Key("dock-group")).Fill().Background(t.Background).Clip()
	if r := area.Bounds(); r.W > 0 && r.H > 0 {
		w.areaBounds[at] = ui.Rect{X: r.X - root.X, Y: r.Y - root.Y, W: r.W, H: r.H}
	}
	area.Children(func() {
		ui.Row(c.Key("tabs")).FillWidth().Height(38).Background(t.Surface).AlignItems(ui.Center).Children(func() {
			ui.ScrollHorizontal(c.Key("dock-tabs")).Grow(1).Shrink(1).MinWidth(0).FillHeight().KeepScrollbars(true).Children(func() {
				for _, p := range group {
					w.tab(c, p, root, p == selected, revealSelected && p == selected)
				}
			})
			w.pinButton(c, selected)
			w.closeButton(c, selected)
		})
		ui.Scroll(c.Key("panel-content:" + selected.panel.ID)).FillWidth().Grow(1).Children(func() {
			if w.drag == nil || w.drag.native || w.drag.id != selected.panel.ID || selected.window == nil {
				selected.panel.Content(c)
			}
		})
	})
}

func (w *Workspace) tab(c *ui.Context, p *panelState, root ui.Rect, selected, reveal bool) {
	t := c.Theme()
	tab := ui.Row(c.Key("panel-tab:"+p.panel.ID)).Height(38).Shrink(0).Padding(0, 13).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).Focusable().Role(ui.RoleButton).
		Label(p.panel.Title).Description(panelHelp).Tooltip(panelHelp)
	if selected {
		tab.Background(t.Background)
	}
	if reveal {
		tab.ScrollIntoView()
	}
	if w.drag != nil && !w.drag.native && w.drag.id == p.panel.ID && p.window != nil {
		tab.Opacity(0.55)
	}
	tab.Bind(&p.header).HandleInput(func(ev ui.InputEvent) bool {
		return w.pointer(p, w.root.Bounds(c), p.header.Bounds(c), ev)
	})
	tab.Children(func() {
		text := ui.Text(c, p.panel.Title).FontSize(13)
		if selected {
			text.TextColor(t.Text).Bold()
		} else {
			text.TextColor(t.TextMuted)
		}
	})
}

func (w *Workspace) floatingView(c *ui.Context, p *panelState) {
	if w.theme != nil {
		c.SetTheme(w.theme)
	}
	if w.zoom > 0 {
		c.SetZoom(w.zoom)
	}
	t := c.Theme()
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		ui.Row(c.Key("titlebar")).FillWidth().Height(38).Background(t.Surface).AlignItems(ui.Center).Children(func() {
			header := ui.Row(c.Key("panel-tab:"+p.panel.ID)).Grow(1).Height(38).Padding(0, 13).
				AlignItems(ui.Center).Cursor(ui.CursorPointer).Focusable().Role(ui.RoleButton).
				Label(p.panel.Title).Description(panelHelp).Tooltip(panelHelp)
			header.Bind(&p.header).HandleInput(func(ev ui.InputEvent) bool {
				return w.floatingPointer(c, p, ev)
			})
			header.Children(func() { ui.Text(c, p.panel.Title).FontSize(13).Bold().TextColor(t.Text) })
			w.closeButton(c, p)
		})
		ui.Scroll(c.Key("panel-content:" + p.panel.ID)).FillWidth().Grow(1).Children(func() { p.panel.Content(c) })
	})
}

const panelHelp = "Drag to move. Ctrl/Command+Shift+arrow docks; Ctrl/Command+Shift+F floats."

func (w *Workspace) closeButton(c *ui.Context, p *panelState) {
	t := c.Theme()
	b := ui.ButtonBase(c.Key("close:"+p.panel.ID)).Size(34, 34).Shrink(0).Center().Radius(4).
		Label("Close " + p.panel.Title).Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() { ui.Text(c, "×").FontSize(18).TextColor(t.TextMuted) })
	b.OnClick(func() { _ = w.Close(p.panel.ID) })
}

func (w *Workspace) pointer(p *panelState, root, header ui.Rect, ev ui.InputEvent) bool {
	if root.W > 0 && root.H > 0 {
		w.rootBounds = root
	}
	point := ui.Point{X: header.X - root.X + ev.X, Y: header.Y - root.Y + ev.Y}
	switch ev.Kind {
	case ui.InputKeyDown:
		return w.panelKey(p, ev)
	case ui.InputPointerDown:
		if ev.Button != 0 || w.drag != nil {
			return false
		}
		w.drag = &dragState{id: p.panel.ID, start: point, point: point,
			grab: ui.Point{X: ev.X, Y: ev.Y}, previousBounds: p.bounds}
		return true
	case ui.InputPointerMove:
		if w.drag == nil || w.drag.id != p.panel.ID {
			return false
		}
		d := w.drag
		d.point = point
		dx, dy := point.X-d.start.X, point.Y-d.start.Y
		if dx*dx+dy*dy >= 25 {
			d.moved = true
		}
		if d.moved {
			w.beginLiveFloat(p, d)
			w.moveLiveFloat(p, d)
		}
		return true
	case ui.InputPointerUp:
		if w.drag == nil || w.drag.id != p.panel.ID {
			return false
		}
		d := w.drag
		if ev.Canceled {
			w.cancelDrag(p)
			return true
		}
		w.drag = nil
		if !d.moved {
			w.active[p.location] = p.panel.ID
			return true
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
		return true
	}
	return false
}

func (w *Workspace) panelKey(p *panelState, ev ui.InputEvent) bool {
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
		if p.location != Floating {
			w.active[p.location] = p.panel.ID
		}
		return true
	}
	return false
}

func (w *Workspace) cancelDrag(p *panelState) {
	d := w.drag
	if d == nil || d.id != p.panel.ID {
		return
	}
	w.drag = nil
	if d.native && p.window != nil {
		p.window.SetPosition(d.originalBounds.X, d.originalBounds.Y)
	} else if !d.native {
		w.closeFloat(p)
		p.bounds = d.previousBounds
	}
	w.invalidate()
}

func (w *Workspace) floatingPointer(c *ui.Context, p *panelState, ev ui.InputEvent) bool {
	if p.window == nil || w.host == nil {
		return false
	}
	if ev.Kind == ui.InputKeyDown {
		return w.panelKey(p, ev)
	}
	content := p.window.ContentBounds()
	header := p.header.Bounds(c)
	z := c.Zoom()
	if z <= 0 {
		z = 1
	}
	screen := ui.Point{X: float32(content.X) + (header.X+ev.X)*z,
		Y: float32(content.Y) + (header.Y+ev.Y)*z}
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 || w.drag != nil {
			return false
		}
		w.drag = &dragState{id: p.panel.ID, native: true, screenStart: screen,
			point: w.screenToWorkspace(screen), originalBounds: p.window.Bounds()}
		// Refresh the owner's measured workspace if its surrounding layout
		// changed while this independent window was in front.
		w.invalidate()
		return true
	case ui.InputPointerMove:
		if w.drag == nil || !w.drag.native || w.drag.id != p.panel.ID {
			return false
		}
		d := w.drag
		dx, dy := screen.X-d.screenStart.X, screen.Y-d.screenStart.Y
		if dx*dx+dy*dy >= 25 {
			d.moved = true
		}
		if d.moved {
			p.window.SetPosition(d.originalBounds.X+int(math.Round(float64(dx))), d.originalBounds.Y+int(math.Round(float64(dy))))
			d.point = w.screenToWorkspace(screen)
			w.invalidate()
		}
		return true
	case ui.InputPointerUp:
		if w.drag == nil || !w.drag.native || w.drag.id != p.panel.ID {
			return false
		}
		d := w.drag
		if ev.Canceled {
			w.cancelDrag(p)
			return true
		}
		w.drag = nil
		if d.moved {
			p.bounds = p.window.Bounds()
			point := w.screenToWorkspace(screen)
			bounds := w.workspaceBounds()
			if edge := edgeAt(point, bounds.W, bounds.H); edge != 0 {
				_ = w.Dock(p.panel.ID, edge)
			}
		}
		w.invalidate()
		return true
	}
	return false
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

func (w *Workspace) preview(c *ui.Context, root ui.Rect) {
	if w.drag == nil || !w.drag.moved {
		return
	}
	edge := edgeAt(w.drag.point, root.W, root.H)
	t := c.Theme()
	if edge != 0 {
		r := w.previewArea(edge, root)
		ui.Box(c.Key("dock-preview")).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).
			Background(t.Accent.Alpha(0.27)).Border(2, t.Accent).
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
		active := edge == target.edge
		bg, ink := t.Surface, t.Accent
		if active {
			bg, ink = t.Accent, t.AccentText
		}
		ui.Box(c.Key("dock-target:"+target.icon)).Absolute().Left(max(0, target.x)).Top(max(0, target.y)).
			Size(size, size).Center().Radius(8).Background(bg).Border(2, t.Accent).
			Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.3)).IgnoreInput(true).AccessHidden(true).
			Children(func() { ui.Text(c, target.icon).FontSize(23).Bold().TextColor(ink) })
	}
}

func (w *Workspace) previewArea(edge Location, root ui.Rect) ui.Rect {
	if r := w.areaBounds[edge]; len(w.group(edge)) > 0 && r.W > 0 && r.H > 0 {
		return r
	}
	r := ui.Rect{W: root.W, H: root.H}
	if edge == Left || edge == Right {
		if top := w.areaBounds[Top]; len(w.group(Top)) > 0 && top.H > 0 {
			r.Y = min(root.H, top.Y+top.H)
		}
		if bottom := w.areaBounds[Bottom]; len(w.group(Bottom)) > 0 && bottom.H > 0 {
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
