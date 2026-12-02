// Package docking provides an embeddable docking workspace for MyGo native UI.
//
// Panels are ordinary Go views, so applications can put them in independent
// packages and register only the ones they need. A Workspace belongs to one
// MyGo view and must be used on that view's main thread.
package docking

import (
	"errors"
	"fmt"
	"time"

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
// stable within a workspace. Content is called in the current MyGo build pass.
// State which must survive docking belongs to the provider, not ui.Element.
type Panel struct {
	ID      string
	Title   string
	Content func(*ui.Context)
}

type panelState struct {
	panel    Panel
	location Location
	visible  bool
	autoHide bool
	header   ui.Handle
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

// Workspace manages panels in one view. Its zero value is ready to use.
// A Workspace should not be used simultaneously in multiple windows.
type Workspace struct {
	panels   []*panelState
	byID     map[string]*panelState
	active   map[Location]string
	shownTab [5]string

	left, right, top, bottom float32
	initialized              bool
	drag                     *dragState
	autoOpen                 string
	autoDismissed            string
	autoHold                 bool
	autoHideAt               time.Time
	autoRect                 ui.Rect
	autoTabRect              ui.Rect
	autoRailHot              bool
	root                     ui.Handle
	rootBounds               ui.Rect
	areaBounds               [5]ui.Rect
	viewSize                 ui.Point
	measured                 bool
	zoom                     float32
	theme                    *ui.Theme
	host                     workspaceHost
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
	if at != Floating {
		w.active[at] = p.ID
	} else if w.host != nil {
		w.scheduleFloat(s)
	}
	return nil
}

func (w *Workspace) init() {
	if w.initialized {
		return
	}
	w.initialized = true
	w.byID = make(map[string]*panelState)
	w.active = make(map[Location]string)
	w.left, w.right, w.top, w.bottom = 23, 77, 25, 72
}

// Dock moves a registered panel to an edge and shows it.
func (w *Workspace) Dock(id string, edge Location) error {
	if edge < Left || edge > Bottom {
		return fmt.Errorf("docking: %d is not an edge", edge)
	}
	return w.move(id, edge)
}

// Float shows a registered panel in an independent child window. AttachWindow
// must be called before opening an independent window.
func (w *Workspace) Float(id string) error { return w.move(id, Floating) }

func (w *Workspace) move(id string, at Location) error {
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
	if w.autoOpen == id {
		w.autoOpen = ""
		w.autoHold = false
	}
	p.location, p.visible, p.autoHide = at, true, false
	if at != Floating {
		w.active[at] = id
		w.closeFloat(p)
	} else {
		w.scheduleFloat(p)
	}
	w.invalidate()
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
	if w.autoOpen == id {
		w.autoOpen = ""
		w.autoHold = false
	}
	w.closeFloat(p)
	w.invalidate()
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
		w.openAutoHide(p)
		w.autoHold = true
		return nil
	}
	return w.move(id, p.location)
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
	w.autoDismissed = ""
	if w.autoOpen == id {
		w.autoOpen = ""
		w.autoHold = false
	}
	if !enabled {
		w.active[p.location] = id
	}
	w.autoHideAt = time.Time{}
	w.invalidate()
	return nil
}

// AutoHidden reports whether a panel is assigned to an auto-hide rail.
func (w *Workspace) AutoHidden(id string) bool {
	p := w.byID[id]
	return p != nil && p.autoHide
}

func (w *Workspace) openAutoHide(p *panelState) {
	if p != nil && p.visible && p.autoHide {
		changed := w.autoOpen != p.panel.ID
		w.autoDismissed = ""
		if changed {
			w.autoHold = false
		}
		w.autoOpen = p.panel.ID
		w.autoHideAt = time.Time{}
		if changed {
			w.invalidate()
		}
	}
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

func (w *Workspace) group(at Location) []*panelState {
	var result []*panelState
	for _, p := range w.panels {
		if p.visible && !p.autoHide && p.location == at {
			result = append(result, p)
		}
	}
	return result
}

func (w *Workspace) autoGroup(at Location) []*panelState {
	var result []*panelState
	for _, p := range w.panels {
		if p.visible && p.autoHide && p.location == at {
			result = append(result, p)
		}
	}
	return result
}

func (w *Workspace) selected(at Location, group []*panelState) *panelState {
	for _, p := range group {
		if p.panel.ID == w.active[at] {
			return p
		}
	}
	if len(group) == 0 {
		return nil
	}
	w.active[at] = group[0].panel.ID
	return group[0]
}
