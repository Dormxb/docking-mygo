// Package docking provides an embeddable docking workspace for MyGo native UI.
//
// Panels are ordinary Go views, so applications can put them in independent
// packages and register only the ones they need. A Workspace belongs to one
// MyGo view and must be used on that view's main thread.
package docking

import (
	"errors"
	"fmt"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Location is where a panel is shown in a workspace.
type Location uint8

const (
	Left Location = iota + 1
	Right
	Top
	Bottom
	Floating
)

func (l Location) valid() bool { return l >= Left && l <= Floating }

// Panel describes an independently supplied view. Its ID must be unique and
// stable within a workspace. Content builds the panel when it mounts.
// Keep state that should survive docking in signals owned by the provider.
type Panel struct {
	ID      string
	Title   string
	Content func()
}

type panelState struct {
	panel    Panel
	location Location
	visible  bool
	autoHide bool
	railTab  ui.Element
	window   floatingWindow
	bounds   mygo.Rectangle // last independent window bounds in screen DIPs
}

type dragState struct {
	id             string
	start, point   ui.Point // workspace-relative DIPs for a docked drag
	grab           ui.Point
	screenStart    ui.Point
	originalBounds mygo.Rectangle
	previousBounds mygo.Rectangle
	native         bool
	moved          bool
	opening        bool
}

type dockEdge struct {
	tabs     *ui.Signal[[]*panelState]
	rail     *ui.Signal[[]*panelState]
	selected *ui.Signal[*panelState]
	split    *ui.Signal[float32] // percentage occupied by this edge's pane
	area     ui.Element
	motion   bool // last change that opened or emptied this edge
}

type dragPreview struct {
	visible bool
	edge    Location
}

// Workspace manages panels in one view. Its zero value is ready to use.
// A Workspace should not be used simultaneously in multiple windows.
type Workspace struct {
	panels []*panelState
	byID   map[string]*panelState
	edges  [Bottom + 1]dockEdge

	drag       *dragState
	previewing *ui.Signal[dragPreview]
	liveFloat  *ui.Signal[*panelState]

	autoOpen    *ui.Signal[*panelState]
	autoRailHot *ui.Signal[*panelState]
	autoHold    *ui.Signal[bool]
	autoPanel   ui.Element

	root    ui.Element
	tree    DockTree
	context *ui.Context
	host    workspaceHost
}

// Register adds a panel at its initial location. A panel's ID and content are
// required; attempting to register the same ID twice returns an error.
func (w *Workspace) Register(p Panel, at Location) error {
	if p.ID == "" || p.Content == nil {
		return errors.New("docking: a panel needs an ID and content")
	}
	if !at.valid() {
		return fmt.Errorf("docking: invalid location %d", at)
	}
	w.init()
	if _, exists := w.byID[p.ID]; exists {
		return fmt.Errorf("docking: duplicate panel ID %q", p.ID)
	}
	if p.Title == "" {
		p.Title = p.ID
	}
	s := &panelState{panel: p, location: at, visible: true}
	w.panels = append(w.panels, s)
	w.byID[p.ID] = s
	w.refreshLayout(s)
	if at == Floating && w.host != nil {
		w.scheduleFloat(s)
	}
	return nil
}

func (w *Workspace) init() {
	if w.byID != nil {
		return
	}
	w.byID = make(map[string]*panelState)
	initialSplit := [...]float32{Left: 23, Right: 23, Top: 25, Bottom: 28}
	for at := Left; at <= Bottom; at++ {
		w.edges[at] = dockEdge{
			tabs:     ui.NewSignalFunc([]*panelState(nil), slices.Equal),
			rail:     ui.NewSignalFunc([]*panelState(nil), slices.Equal),
			selected: ui.NewSignal((*panelState)(nil)),
			split:    ui.NewSignal(initialSplit[at]),
		}
	}
	_ = w.tree.Insert(&DockArea{ID: "central"}, Left)
	_ = w.tree.Insert(&DockArea{ID: "left"}, Left)
	_ = w.tree.Insert(&DockArea{ID: "right"}, Right)
	_ = w.tree.Insert(&DockArea{ID: "top"}, Top)
	_ = w.tree.Insert(&DockArea{ID: "bottom"}, Bottom)
	w.previewing = ui.NewSignal(dragPreview{})
	w.liveFloat = ui.NewSignal((*panelState)(nil))
	w.autoOpen = ui.NewSignal((*panelState)(nil))
	w.autoRailHot = ui.NewSignal((*panelState)(nil))
	w.autoHold = ui.NewSignal(false)
}

// Dock moves a registered panel to an edge and shows it.
func (w *Workspace) Dock(id string, edge Location) error {
	if edge < Left || edge > Bottom {
		return fmt.Errorf("docking: %d is not an edge", edge)
	}
	return w.move(id, edge, false)
}

// Float shows a registered panel in an independent child window. AttachWindow
// must be called before opening an independent window.
func (w *Workspace) Float(id string) error { return w.move(id, Floating, false) }

func (w *Workspace) move(id string, at Location, animate bool) error {
	p, ok := w.byID[id]
	if !ok {
		return fmt.Errorf("docking: unknown panel %q", id)
	}
	if at == Floating && w.host == nil {
		return errors.New("docking: attach the host window before floating a panel")
	}
	if w.drag != nil && w.drag.id == id {
		w.cancelDrag(p)
	}
	if w.autoOpen.Peek() == p {
		w.dismissAutoHide()
	}
	p.location, p.visible, p.autoHide = at, true, false
	if at != Floating {
		w.closeFloat(p)
	} else {
		w.scheduleFloat(p)
	}
	w.refreshLayoutWithMotion(p, animate)
	return nil
}

// Close hides a panel without destroying its provider's state.
func (w *Workspace) Close(id string) error {
	p, ok := w.byID[id]
	if !ok {
		return fmt.Errorf("docking: unknown panel %q", id)
	}
	if w.drag != nil && w.drag.id == id {
		w.cancelDrag(p)
	}
	p.visible = false
	if w.autoOpen.Peek() == p {
		w.dismissAutoHide()
	}
	w.closeFloat(p)
	w.refreshLayoutWithMotion(nil, true)
	return nil
}

// Show reveals a panel at its last location and makes it active.
func (w *Workspace) Show(id string) error {
	p, ok := w.byID[id]
	if !ok {
		return fmt.Errorf("docking: unknown panel %q", id)
	}
	if p.autoHide {
		p.visible = true
		w.refreshLayout(nil)
		w.openAutoHide(p, true)
		return nil
	}
	return w.move(id, p.location, true)
}

// SetAutoHide moves a docked panel to or from its edge's auto-hide rail.
// Closing and showing a panel preserves this setting. Floating panels must be
// docked before they can be auto-hidden.
func (w *Workspace) SetAutoHide(id string, enabled bool) error {
	p, ok := w.byID[id]
	if !ok {
		return fmt.Errorf("docking: unknown panel %q", id)
	}
	if p.location == Floating {
		return errors.New("docking: floating panels cannot be auto-hidden")
	}
	if w.drag != nil && w.drag.id == id {
		w.cancelDrag(p)
	}
	p.autoHide = enabled
	if w.autoOpen.Peek() == p {
		w.dismissAutoHide()
	}
	w.refreshLayoutWithMotion(p, true)
	return nil
}

// AutoHidden reports whether a panel is assigned to an auto-hide rail.
func (w *Workspace) AutoHidden(id string) bool {
	p := w.byID[id]
	return p != nil && p.autoHide
}

func (w *Workspace) openAutoHide(p *panelState, hold bool) {
	if !p.visible || !p.autoHide {
		return
	}
	if w.autoOpen.Peek() != p || hold {
		w.autoHold.Set(hold)
	}
	w.autoOpen.Set(p)
}

func (w *Workspace) dismissAutoHide() {
	w.autoOpen.Set(nil)
	w.autoHold.Set(false)
}

// Visible reports whether a registered panel is shown.
func (w *Workspace) Visible(id string) bool {
	p := w.byID[id]
	return p != nil && p.visible
}

// LocationOf returns the panel's last location, including when it is closed.
func (w *Workspace) LocationOf(id string) (Location, bool) {
	p := w.byID[id]
	if p == nil {
		return 0, false
	}
	return p.location, true
}

// Publish the latest membership and selection for each edge. The slices are
// replaced so unchanged groups keep their mounted views.
func (w *Workspace) refreshLayout(activate *panelState) {
	w.refreshLayoutWithMotion(activate, false)
}

func (w *Workspace) refreshLayoutWithMotion(activate *panelState, animate bool) {
	var tabs, rails [Bottom + 1][]*panelState
	for _, p := range w.panels {
		if !p.visible || p.location == Floating {
			continue
		}
		if p.autoHide {
			rails[p.location] = append(rails[p.location], p)
		} else {
			tabs[p.location] = append(tabs[p.location], p)
		}
	}
	for at := Left; at <= Bottom; at++ {
		edge := &w.edges[at]
		if (len(edge.tabs.Peek()) == 0) != (len(tabs[at]) == 0) {
			edge.motion = animate
		}
		edge.tabs.Set(tabs[at])
		edge.rail.Set(rails[at])
		selected := edge.selected.Peek()
		switch {
		case slices.Contains(tabs[at], activate):
			selected = activate
		case len(tabs[at]) == 0:
			selected = nil
		case !slices.Contains(tabs[at], selected):
			selected = tabs[at][0]
		}
		edge.selected.Set(selected)
	}
	if hot := w.autoRailHot.Peek(); hot != nil && (!hot.visible || !hot.autoHide) {
		w.autoRailHot.Set(nil)
	}
}
