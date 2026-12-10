package docking

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const autoRailSize = float32(34)
const autoHideDelay = 350 * time.Millisecond

// The rails occupy layout space; the temporarily expanded panel overlays it.
func (w *Workspace) autoLayout(central func()) {
	ui.Column().Key("auto-shell").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		w.autoRail(Top)
		ui.Row().Key("auto-body").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			w.autoRail(Left)
			ui.Box().Key("auto-workspace").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).
				Children(func() { w.dockLayout(central) })
			w.autoRail(Right)
		})
		w.autoRail(Bottom)
	})
}

func (w *Workspace) autoRail(edge Location) {
	rail := w.edges[edge].rail
	ui.Show(func() bool { return len(rail.Get()) != 0 }, func() {
		vertical := edge == Left || edge == Right
		bounds := s.Of(s.Width(s.Fill), s.Height(autoRailSize),
			s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
		if vertical {
			bounds = s.Of(s.Width(autoRailSize), s.Height(s.Fill))
		}
		ui.ScrollView().Key(fmt.Sprintf("auto-rail-scroll:%d", edge)).
			Style(bounds, s.NoShrink(true), s.Background(s.Palette.Surface)).Children(func() {
			ui.For(rail, panelID, func(p *panelState) { w.autoTab(p, vertical) })
		})
	})
}

func (w *Workspace) autoTab(p *panelState, vertical bool) {
	title := p.panel.Title
	b := ui.ButtonBase().Key("auto-tab:"+p.panel.ID).Ref(&p.railTab).
		Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				if w.autoOpen.Get() == p {
					return s.Background(s.Palette.Background)
				}
				return s.Hover(s.Background(s.Palette.SurfaceHover))
			})).
		Label("Open " + title).Tooltip(title).
		OnHover(func(in bool) {
			if in {
				w.autoRailHot.Set(p)
				if w.drag == nil {
					w.openAutoHide(p, false)
				}
			} else if w.autoRailHot.Peek() == p {
				w.autoRailHot.Set(nil)
			}
		}).
		OnClick(func() {
			// Keyboard or accessibility activation does not require a hovered tab.
			w.openAutoHide(p, w.autoRailHot.Peek() != p)
		})

	if vertical {
		label := ui.ShapeText(title, s.FontSize(12), 0)
		b.Style(s.Width(autoRailSize), s.Height(max(64, label.Width+24))).
			Draw(func(painter *ui.Painter, r ui.Rect) {
				ink := s.Palette.TextMuted
				if w.autoOpen.Peek() == p {
					ink = s.Palette.Text
				}
				x, y := r.X+r.W/2, r.Y+r.H/2
				painter.Transform(ui.Rotation(-90).Around(x, y), func() {
					painter.Text(label, x-label.Width/2, y-label.Height/2, ink)
				})
			})
		ui.Effect(func() {
			w.autoOpen.Get()
			b.Repaint()
		})
	} else {
		b.Style(s.Height(autoRailSize), s.Padding(0, 14)).Children(func() {
			ui.Text(title).Style(s.FontSize(12), s.TextColor(func() s.Color {
				if w.autoOpen.Get() == p {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}))
		})
	}
}

func (w *Workspace) autoOverlay() {
	size := w.root.Size()
	ui.DynamicOn(w.autoOpen.Get, func(p *panelState) {
		if p == nil {
			return
		}
		c := ui.Current()
		hovered := ui.NewSignal(false)
		box := ui.Column().Key("auto-panel:"+p.panel.ID).Ref(&w.autoPanel).
			Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
				bounds := size.Get()
				r := w.autoOverlayRect(p.location, bounds.Width, bounds.Height)
				return s.Of(s.Left(r.X), s.Top(r.Y), s.Width(r.W), s.Height(r.H))
			}), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Shadow(s.BoxShadow{Y: 3, Blur: 12, Color: s.RGBA(0, 0, 0, 0.35)}), s.Overflow(s.Clip)).
			OnHover(hovered.Set)
		box.Children(func() {
			ui.Row().Key("auto-title").Style(s.Width(s.Fill), s.Height(38), s.NoShrink(true),
				s.Background(s.Palette.Surface), s.Align(s.Center)).Children(func() {
				ui.ScrollView().Key("auto-title-tab").Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX),
					s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
					w.tab(p, func() bool { return true }, false)
				})
				w.pinButton(p)
				w.closeButton(p)
			})
			w.dockedContent(p)
		})
		keepOpen := func() bool {
			return w.autoHold.Get() || w.autoRailHot.Get() == p || p.railTab.FocusVisible() ||
				hovered.Get() || box.FocusWithin() || w.previewing.Get().visible
		}
		ui.Watch(keepOpen, func(keep, _ bool) {
			if keep {
				return
			}
			ui.OnCleanup(c.After(autoHideDelay, func() {
				if w.autoOpen.Peek() == p && w.drag == nil && !keepOpen() {
					w.dismissAutoHide()
				}
			}))
		})
	})
}

func (w *Workspace) autoOverlayRect(edge Location, width, height float32) ui.Rect {
	var left, right, top, bottom float32
	if len(w.edges[Left].rail.Get()) != 0 {
		left = autoRailSize
	}
	if len(w.edges[Right].rail.Get()) != 0 {
		right = autoRailSize
	}
	if len(w.edges[Top].rail.Get()) != 0 {
		top = autoRailSize
	}
	if len(w.edges[Bottom].rail.Get()) != 0 {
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
	p := w.autoOpen.Peek()
	if p == nil || w.drag != nil {
		return
	}
	switch ev.Kind {
	case ui.InputKeyDown:
		if ev.Key == ui.KeyEscape {
			w.dismissAutoHide()
		}
	case ui.InputPointerDown:
		x, y := w.root.LocalToWindow(ev.X, ev.Y)
		if !contains(w.autoPanel.Bounds(), x, y) && !contains(p.railTab.Bounds(), x, y) {
			w.dismissAutoHide()
		}
	}
}

func contains(r ui.Rect, x, y float32) bool {
	return r.W > 0 && r.H > 0 && x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

func (w *Workspace) pinButton(p *panelState) {
	label, ink := "Auto-hide "+p.panel.Title, s.Palette.TextMuted
	if p.autoHide {
		label, ink = "Pin "+p.panel.Title, s.Palette.Accent
	}
	ui.ButtonBase().Key("pin:"+p.panel.ID).
		Style(s.Width(34), s.Height(34), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
		Label(label).Tooltip(label).OnClick(func() { _ = w.SetAutoHide(p.panel.ID, !p.autoHide) }).
		Draw(func(painter *ui.Painter, r ui.Rect) {
			x, y := r.X+r.W/2, r.Y+r.H/2
			painter.Line(x-4, y-6, x+4, y-6, 1.5, ink)
			painter.Line(x-3, y-6, x-2, y, 1.5, ink)
			painter.Line(x+3, y-6, x+2, y, 1.5, ink)
			painter.Line(x-4, y+1, x+4, y+1, 1.5, ink)
			painter.Line(x, y+1, x, y+7, 1.5, ink)
		})
}
