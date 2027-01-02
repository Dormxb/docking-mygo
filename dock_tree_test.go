package docking

import "testing"

func TestDockTreeInsertMergesMatchingDirectionAndWrapsDifferentDirection(t *testing.T) {
	var tree DockTree
	for _, item := range []struct {
		id   string
		side Location
	}{{"center", Left}, {"left", Left}, {"right", Right}, {"top", Top}, {"bottom", Bottom}} {
		if err := tree.Insert(&DockArea{ID: item.id}, item.side); err != nil {
			t.Fatal(err)
		}
	}
	root, ok := tree.Root.(*DockSplitter)
	if !ok || root.Direction != Vertical || len(root.Children) != 3 {
		t.Fatalf("root = %#v, want vertical splitter with top, horizontal tree, bottom", tree.Root)
	}
	if area, ok := root.Children[0].(*DockArea); !ok || area.ID != "top" {
		t.Fatalf("first root child = %#v, want top area", root.Children[0])
	}
	if area, ok := root.Children[2].(*DockArea); !ok || area.ID != "bottom" {
		t.Fatalf("last root child = %#v, want bottom area", root.Children[2])
	}
	middle, ok := root.Children[1].(*DockSplitter)
	if !ok || middle.Direction != Horizontal || len(middle.Children) != 3 {
		t.Fatalf("middle = %#v, want horizontal splitter with left, center, right", root.Children[1])
	}
	for i, id := range []string{"left", "center", "right"} {
		area, ok := middle.Children[i].(*DockArea)
		if !ok || area.ID != id {
			t.Fatalf("middle child %d = %#v, want %q", i, middle.Children[i], id)
		}
	}
}

func TestDockTreeRemoveContractsEmptySplitters(t *testing.T) {
	var tree DockTree
	for _, item := range []struct {
		id   string
		side Location
	}{{"center", Left}, {"left", Left}, {"right", Right}, {"top", Top}, {"bottom", Bottom}} {
		if err := tree.Insert(&DockArea{ID: item.id}, item.side); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"top", "left", "right", "bottom"} {
		if !tree.Remove(id) {
			t.Fatalf("Remove(%q) returned false", id)
		}
	}
	area, ok := tree.Root.(*DockArea)
	if !ok || area.ID != "center" {
		t.Fatalf("root after removing outer areas = %#v, want center area", tree.Root)
	}
	if !tree.Remove("center") || tree.Root != nil {
		t.Fatalf("removing final area left root %#v", tree.Root)
	}
	if tree.Remove("missing") {
		t.Fatal("removing missing area returned true")
	}
}

func TestDockTreeRejectsDuplicateAreasAndInvalidSides(t *testing.T) {
	var tree DockTree
	if err := tree.Insert(&DockArea{ID: "center"}, Left); err != nil {
		t.Fatal(err)
	}
	if err := tree.Insert(&DockArea{ID: "center"}, Right); err == nil {
		t.Fatal("duplicate area ID accepted")
	}
	if err := tree.Insert(&DockArea{ID: "other"}, Floating); err == nil {
		t.Fatal("floating insertion side accepted")
	}
}
