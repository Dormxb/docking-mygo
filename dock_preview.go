package docking

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

func (w *Workspace) previewArea(edge Location, root ui.Rect) ui.Rect {
	var dragged *panelState
	if w.drag != nil {
		dragged = w.byID[w.drag.id]
	}

	// A drop can remove the source's last tab or auto-hide rail item.
	hasOtherPanel := func(panels []*panelState) bool {
		return len(panels) > 1 || len(panels) == 1 && panels[0] != dragged
	}
	var rails [Bottom + 1]float32
	for at := Left; at <= Bottom; at++ {
		if hasOtherPanel(w.edges[at].rail.Get()) {
			rails[at] = autoRailSize
		}
	}
	remaining := ui.Rect{
		X: rails[Left], Y: rails[Top],
		W: max(0, root.W-rails[Left]-rails[Right]),
		H: max(0, root.H-rails[Top]-rails[Bottom]),
	}

	// Follow dockLayout's outer-to-inner order. The target will have a
	// tab after the drop, even when that edge is currently collapsed.
	for _, at := range [...]Location{Top, Bottom, Left, Right} {
		if at != edge && !hasOtherPanel(w.edges[at].tabs.Get()) {
			continue
		}
		area := remaining
		percent := w.edges[at].split.Get()
		switch at {
		case Top:
			area.H, remaining.H = previewSplit(remaining.H, percent)
			remaining.Y += area.H + previewDividerSize
		case Bottom:
			area.H, remaining.H = previewSplit(remaining.H, percent)
			area.Y += remaining.H + previewDividerSize
		case Left:
			area.W, remaining.W = previewSplit(remaining.W, percent)
			remaining.X += area.W + previewDividerSize
		case Right:
			area.W, remaining.W = previewSplit(remaining.W, percent)
			area.X += remaining.W + previewDividerSize
		}
		if at == edge {
			return area
		}
	}
	return ui.Rect{}
}

const previewDividerSize = 1

// Match MyGo's percent split: both panes keep at least 40 DIPs when
// space permits, and keep their minimum even when they overflow.
func previewSplit(total, percent float32) (pane, rest float32) {
	const minPane = 40
	room := total - previewDividerSize
	if room > 0 {
		pane = max(minPane, min(min(max(percent, 0), 100)/100*room, room-minPane))
	}
	return pane, max(minPane, room-pane)
}
