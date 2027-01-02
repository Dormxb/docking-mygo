package docking

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (w *Workspace) dockLayout(central func()) {
	w.renderDockNode(w.tree.Root, central)
}

func (w *Workspace) renderDockNode(node DockNode, central func()) {
	switch n := node.(type) {
	case *DockArea:
		if n.ID == "central" {
			ui.Box().Key("central").Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
				if central != nil {
					central()
				}
			})
			return
		}
		at, ok := areaLocation(n.ID)
		if ok {
			w.docked(&w.edges[at])
		}
	case *DockSplitter:
		if len(n.Children) == 0 {
			return
		}
		w.renderDockChildren(n, 0, central)
	}
}

// Render an n-way splitter as nested two-pane splitters. Same-axis children
// remain siblings in the model, while MyGo's splitter primitive is binary.
func (w *Workspace) renderDockChildren(n *DockSplitter, index int, central func()) {
	if index == len(n.Children)-1 {
		w.renderDockNode(n.Children[index], central)
		return
	}
	first := n.Children[index]
	endpoint, second := splitterEndpoint(first, n.Children[index+1:])
	var edge *dockEdge
	if endpoint != 0 {
		edge = &w.edges[endpoint]
	}
	initial := float32(50)
	if edge != nil {
		initial = 0
		if len(edge.tabs.Peek()) != 0 {
			initial = 1
		}
	}
	progress := ui.NewAnimated(initial, ui.Animation{Duration: 160 * time.Millisecond})
	rendered := ui.NewSignal(initial * func() float32 {
		if edge == nil {
			return 50
		}
		return edge.split.Peek()
	}())
	if edge != nil {
		open := func() bool { return len(edge.tabs.Get()) != 0 }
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
		ui.Watch(func() float32 { return progress.Get() * edge.split.Get() }, func(v, _ float32) {
			rendered.Set(v)
		})
	}
	firstPane := func() { w.renderDockNode(first, central) }
	secondPane := func() { w.renderDockChildren(n, index+1, central) }
	var split *ui.SplitElement
	if n.Direction == Vertical {
		split = ui.SplitVerticalPercent(rendered, firstPane, secondPane)
	} else {
		split = ui.SplitPercent(rendered, firstPane, secondPane)
	}
	split.Key(fmt.Sprintf("dock-tree:%s:%d", n.key, index)).Style(s.Width(s.Fill), s.Height(s.Fill))
	if second {
		split.Second()
	}
	if edge != nil {
		split.Collapsed(func() bool { return progress.Get() == 0 && progress.Settled() }).OnChange(func() {
			if len(edge.tabs.Peek()) == 0 {
				rendered.Set(progress.Peek() * edge.split.Peek())
				return
			}
			edge.split.Set(rendered.Peek())
			progress.Jump(1)
		})
	}
}

func splitterEndpoint(first DockNode, rest []DockNode) (Location, bool) {
	if area, ok := first.(*DockArea); ok {
		if at, valid := areaLocation(area.ID); valid {
			return at, false
		}
	}
	if len(rest) != 0 {
		if area, ok := rest[len(rest)-1].(*DockArea); ok {
			if at, valid := areaLocation(area.ID); valid {
				return at, true
			}
		}
	}
	return 0, false
}

func areaLocation(id string) (Location, bool) {
	switch id {
	case "left":
		return Left, true
	case "right":
		return Right, true
	case "top":
		return Top, true
	case "bottom":
		return Bottom, true
	default:
		return 0, false
	}
}

func (w *Workspace) dockAreaBounds(edge Location) ui.Rect {
	area, root := w.edges[edge].area.Bounds(), w.workspaceBounds()
	return ui.Rect{X: area.X - root.X, Y: area.Y - root.Y, W: area.W, H: area.H}
}
