package docking

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

const autoRailSize = float32(34)
const autoHideDelay = 350 * time.Millisecond

// The rails occupy layout space; the temporarily expanded panel overlays it.
func (w *Workspace) autoLayout(c *ui.Context, central func(*ui.Context), root ui.Rect) {
	if len(w.autoGroup(Left))+len(w.autoGroup(Right))+len(w.autoGroup(Top))+len(w.autoGroup(Bottom)) == 0 {
		w.topLayout(c, central, root)
		return
	}
	ui.Column(c.Key("auto-shell")).Fill().Children(func() {
		w.autoRail(c, Top, root)
		ui.Row(c.Key("auto-body")).FillWidth().Grow(1).Children(func() {
			w.autoRail(c, Left, root)
			ui.Box(c.Key("auto-workspace")).Grow(1).FillHeight().Children(func() {
				w.topLayout(c, central, root)
			})
			w.autoRail(c, Right, root)
		})
		w.autoRail(c, Bottom, root)
	})
}

func (w *Workspace) autoRail(c *ui.Context, edge Location, root ui.Rect) {
	group := w.autoGroup(edge)
	if len(group) == 0 {
		return
	}
	vertical := edge == Left || edge == Right
	key := fmt.Sprintf("auto-rail-scroll:%d", edge)
	if vertical {
		ui.Scroll(c.Key(key)).Width(autoRailSize).FillHeight().Background(c.Theme().Surface).Children(func() {
			ui.Column(c.Key("auto-rail")).FillWidth().Children(func() {
				for _, p := range group {
					w.autoTab(c, p, root, true)
				}
			})
		})
	} else {
		ui.ScrollHorizontal(c.Key(key)).FillWidth().Height(autoRailSize).Background(c.Theme().Surface).Children(func() {
			ui.Row(c.Key("auto-rail")).FillHeight().Children(func() {
				for _, p := range group {
					w.autoTab(c, p, root, false)
				}
			})
		})
	}
}

func (w *Workspace) autoTab(c *ui.Context, p *panelState, root ui.Rect, vertical bool) {
	t := c.Theme()
	label := "Open " + p.panel.Title
	b := ui.ButtonBase(c.Key("auto-tab:" + p.panel.ID)).Center().Shrink(0).
		Label(label).Tooltip(p.panel.Title).Cursor(ui.CursorPointer)
	textWidth, textHeight := c.MeasureText(0, ui.Span{Text: p.panel.Title, Size: 12})
	length := max(float32(64), textWidth+24)
	if vertical {
		b.Width(autoRailSize).Height(length)
	} else {
		b.Height(autoRailSize).Padding(0, 14)
	}
	hovered := b.Hovered()
	if !hovered && w.autoDismissed == p.panel.ID {
		w.autoDismissed = ""
	}
	if hovered && w.drag == nil && w.autoDismissed != p.panel.ID {
		w.openAutoHide(p)
	}
	active := w.autoOpen == p.panel.ID
	if active {
		w.autoRailHot = w.autoRailHot || hovered || b.FocusVisible()
		if r := b.Bounds(); r.W > 0 && r.H > 0 {
			w.autoTabRect = ui.Rect{X: r.X - root.X, Y: r.Y - root.Y, W: r.W, H: r.H}
		}
		b.Background(t.Background)
	} else if hovered {
		b.Background(t.SurfaceHover)
	}
	ink := t.TextMuted
	if active {
		ink = t.Text
	}
	if vertical {
		b.Draw(func(painter *ui.Painter, r ui.Rect) {
			x, y := r.X+r.W/2, r.Y+r.H/2
			painter.Transform(ui.Rotation(-90), x, y, func() {
				painter.Text(x-textWidth/2, y-textHeight/2, p.panel.Title, 12, ink)
			})
		})
	} else {
		b.Children(func() { ui.Text(c, p.panel.Title).FontSize(12).TextColor(ink) })
	}
	b.OnClick(func() {
		w.openAutoHide(p)
		// An accessibility or keyboard activation has no pointer over the
		// tab. Keep it open until an outside click or Escape.
		if !hovered {
			w.autoHold = true
		}
	})
}

func (w *Workspace) autoOverlay(c *ui.Context, root ui.Rect) {
	p := w.byID[w.autoOpen]
	if p == nil || !p.visible || !p.autoHide || root.W <= 0 || root.H <= 0 {
		return
	}
	r := w.autoOverlayRect(p.location, root.W, root.H)
	w.autoRect = r
	t := c.Theme()
	box := ui.Column(c.Key("auto-panel:"+p.panel.ID)).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).
		Background(t.Background).Border(1, t.Border).Shadow(0, 3, 12, 0, ui.RGBA(0, 0, 0, 0.35)).Clip()
	hot, focused := box.Hovered(), box.FocusWithin()
	box.Children(func() {
		ui.Row(c.Key("auto-title")).FillWidth().Height(38).Background(t.Surface).AlignItems(ui.Center).Children(func() {
			ui.ScrollHorizontal(c.Key("auto-title-tab")).Grow(1).Shrink(1).MinWidth(0).FillHeight().Children(func() {
				w.tab(c, p, root, true, false)
			})
			w.pinButton(c, p)
			w.closeButton(c, p)
		})
		ui.Scroll(c.Key("auto-content:" + p.panel.ID)).FillWidth().Grow(1).Children(func() {
			if w.drag == nil || w.drag.id != p.panel.ID || p.window == nil {
				p.panel.Content(c)
			}
		})
	})
	if hot || focused || w.autoRailHot || w.autoHold || w.drag != nil {
		w.autoHideAt = time.Time{}
	} else if w.autoHideAt.IsZero() {
		w.autoHideAt = c.Now().Add(autoHideDelay)
		c.After(autoHideDelay)
	} else if !c.Now().Before(w.autoHideAt) {
		w.autoOpen = ""
		w.autoHold = false
		w.autoHideAt = time.Time{}
		c.Invalidate()
	} else {
		c.After(w.autoHideAt.Sub(c.Now()))
	}
}

func (w *Workspace) autoOverlayRect(edge Location, width, height float32) ui.Rect {
	var left, right, top, bottom float32
	if len(w.autoGroup(Left)) != 0 {
		left = autoRailSize
	}
	if len(w.autoGroup(Right)) != 0 {
		right = autoRailSize
	}
	if len(w.autoGroup(Top)) != 0 {
		top = autoRailSize
	}
	if len(w.autoGroup(Bottom)) != 0 {
		bottom = autoRailSize
	}
	innerW, innerH := max(0, width-left-right), max(0, height-top-bottom)
	r := ui.Rect{X: left, Y: top, W: innerW, H: innerH}
	if edge == Left || edge == Right {
		r.W = min(innerW, max(200, innerW*0.28))
		if edge == Right {
			r.X = width - right - r.W
		}
	} else {
		r.H = min(innerH, max(140, innerH*0.32))
		if edge == Bottom {
			r.Y = height - bottom - r.H
		}
	}
	return r
}

func (w *Workspace) observeAutoHideInput(ev ui.InputEvent) {
	if w.autoOpen == "" || w.drag != nil {
		return
	}
	if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape ||
		ev.Kind == ui.InputPointerDown && !contains(w.autoRect, ev.X, ev.Y) && !contains(w.autoTabRect, ev.X, ev.Y) {
		if ev.Kind == ui.InputKeyDown {
			w.autoDismissed = w.autoOpen
		}
		w.autoOpen = ""
		w.autoHold = false
		w.autoHideAt = time.Time{}
		w.invalidate()
	}
}

func contains(r ui.Rect, x, y float32) bool {
	return r.W > 0 && r.H > 0 && x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

func (w *Workspace) pinButton(c *ui.Context, p *panelState) {
	label := "Auto-hide " + p.panel.Title
	if p.autoHide {
		label = "Pin " + p.panel.Title
	}
	t := c.Theme()
	b := ui.ButtonBase(c.Key("pin:"+p.panel.ID)).Size(34, 34).Shrink(0).Center().Radius(4).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	ink := t.TextMuted
	if p.autoHide {
		ink = t.Accent
	}
	b.Draw(func(painter *ui.Painter, r ui.Rect) {
		x, y := r.X+r.W/2, r.Y+r.H/2
		painter.Line(x-4, y-6, x+4, y-6, 1.5, ink)
		painter.Line(x-3, y-6, x-2, y, 1.5, ink)
		painter.Line(x+3, y-6, x+2, y, 1.5, ink)
		painter.Line(x-4, y+1, x+4, y+1, 1.5, ink)
		painter.Line(x, y+1, x, y+7, 1.5, ink)
	})
	b.OnClick(func() { _ = w.SetAutoHide(p.panel.ID, !p.autoHide) })
}
