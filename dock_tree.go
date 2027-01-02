package docking

import "errors"

// SplitDirection is the axis along which a DockSplitter arranges its children.
type SplitDirection uint8

const (
	Horizontal SplitDirection = iota + 1
	Vertical
)

// DockNode is a node in a dock layout tree. Its concrete implementations are
// *DockArea and *DockSplitter.
type DockNode interface{ dockNode() }

// DockArea is a leaf in a dock layout tree. ID identifies the area and must be
// unique within a DockTree.
type DockArea struct{ ID string }

func (*DockArea) dockNode() {}

// DockSplitter groups two or more areas or splitters along one axis.
type DockSplitter struct {
	Direction SplitDirection
	Children  []DockNode
	key       string
}

func (*DockSplitter) dockNode() {}

// DockTree owns the root of a recursively nested dock layout.
type DockTree struct{ Root DockNode }

// Insert places area at the requested side of the current tree. If the root
// already splits along that axis, area joins that splitter; otherwise a new
// splitter wraps the old root and area. A nil root becomes area.
func (t *DockTree) Insert(area *DockArea, side Location) error {
	if area == nil || area.ID == "" {
		return errors.New("docking: area needs an ID")
	}
	direction, before, ok := insertionSide(side)
	if !ok {
		return errors.New("docking: invalid area insertion side")
	}
	if t.Root == nil {
		t.Root = area
		return nil
	}
	if containsArea(t.Root, area.ID) {
		return errors.New("docking: duplicate area ID " + area.ID)
	}
	if root, ok := t.Root.(*DockSplitter); ok && root.Direction == direction {
		index := len(root.Children)
		if before {
			index = 0
		}
		root.Children = append(root.Children, nil)
		copy(root.Children[index+1:], root.Children[index:])
		root.Children[index] = area
		return nil
	}
	children := []DockNode{t.Root, area}
	if before {
		children[0], children[1] = children[1], children[0]
	}
	t.Root = &DockSplitter{Direction: direction, Children: children, key: "split:" + area.ID}
	return nil
}

// Remove deletes an area and contracts every splitter left with fewer than two
// children. Removing the final area leaves a nil root.
func (t *DockTree) Remove(id string) bool {
	var removed bool
	t.Root, removed = removeDockNode(t.Root, id)
	return removed
}

func insertionSide(side Location) (SplitDirection, bool, bool) {
	switch side {
	case Left:
		return Horizontal, true, true
	case Right:
		return Horizontal, false, true
	case Top:
		return Vertical, true, true
	case Bottom:
		return Vertical, false, true
	default:
		return 0, false, false
	}
}

func containsArea(node DockNode, id string) bool {
	switch n := node.(type) {
	case *DockArea:
		return n.ID == id
	case *DockSplitter:
		for _, child := range n.Children {
			if containsArea(child, id) {
				return true
			}
		}
	}
	return false
}

func removeDockNode(node DockNode, id string) (DockNode, bool) {
	switch n := node.(type) {
	case *DockArea:
		if n.ID == id {
			return nil, true
		}
		return node, false
	case *DockSplitter:
		for i, child := range n.Children {
			replacement, removed := removeDockNode(child, id)
			if !removed {
				continue
			}
			if replacement == nil {
				n.Children = append(n.Children[:i], n.Children[i+1:]...)
			} else {
				n.Children[i] = replacement
			}
			switch len(n.Children) {
			case 0:
				return nil, true
			case 1:
				return n.Children[0], true
			default:
				return n, true
			}
		}
	}
	return node, false
}
