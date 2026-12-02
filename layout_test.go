package docking

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNarrowDockKeepsPanelActionsReachable(t *testing.T) {
	for _, action := range []string{"Auto-hide ", "Close "} {
		t.Run(action, func(t *testing.T) {
			f := testWorkspace(t, Left)
			title := "A very long panel title"
			if err := f.w.Register(Panel{ID: "long", Title: title, Content: func(*ui.Context) {}}, Left); err != nil {
				t.Fatal(err)
			}
			f.main.SetSize(640, 480)
			if err := f.main.Click(action + title); err != nil {
				t.Fatalf("%sbutton is not usable in the narrow dock: %v", action, err)
			}
			if action == "Auto-hide " && !f.w.AutoHidden("long") {
				t.Fatal("auto-hide did not affect the selected panel")
			}
			if action == "Close " && f.w.Visible("long") {
				t.Fatal("close did not hide the selected panel")
			}
		})
	}
}

func TestSmallDockPanelContentCanScroll(t *testing.T) {
	f := testWorkspace(t, Bottom)
	var checked bool
	f.w.byID["files"].panel.Content = func(c *ui.Context) {
		ui.Column(c).Fill().MinHeight(260).Padding(8).Gap(6).Children(func() {
			for i := 0; i < 6; i++ {
				ui.Text(c, fmt.Sprintf("Line %d", i)).Height(26)
			}
			ui.Checkbox(c, &checked, "Bottom control")
		})
	}
	f.main.SetSize(640, 480)
	f.main.Frame()
	r := f.w.areaBounds[Bottom]
	root := f.w.rootBounds
	if r.H <= 45 {
		t.Fatalf("bottom dock too small to test scrolling: %+v", r)
	}
	f.main.Scroll(root.X+r.X+r.W/2, root.Y+r.Y+min(r.H-8, 65), 0, 400)
	if err := f.main.Click("Bottom control"); err != nil {
		t.Fatalf("cannot reach content after scrolling: %v", err)
	}
	if !checked {
		t.Fatal("scrolled control did not receive its click")
	}
}

func TestDockTabsRevealSelectionAndAllowScrolling(t *testing.T) {
	f := testWorkspace(t, Left)
	for i := 0; i < 4; i++ {
		title := fmt.Sprintf("Panel %d", i)
		if err := f.w.Register(Panel{ID: title, Title: title, Content: func(*ui.Context) {}}, Left); err != nil {
			t.Fatal(err)
		}
	}
	f.main.SetSize(640, 480)
	if err := f.main.Click("Panel 3"); err != nil {
		t.Fatalf("selected tab is not visible: %v", err)
	}
	r := f.w.areaBounds[Left]
	root := f.w.rootBounds
	f.main.Scroll(root.X+r.X+20, root.Y+r.Y+20, -1000, 0)
	if err := f.main.Click("Files"); err != nil {
		t.Fatalf("cannot scroll to an earlier tab: %v", err)
	}
	if !f.main.HasText("Panel setting") {
		t.Fatal("earlier tab did not activate")
	}
}

func TestLongTitleActionsRemainReachableInAutoHideAndFloating(t *testing.T) {
	for _, mode := range []string{"auto-hide", "floating"} {
		t.Run(mode, func(t *testing.T) {
			f := testWorkspace(t, Left)
			title := "A very long title that cannot fit alongside the panel buttons"
			f.w.byID["files"].panel.Title = title
			var tt *ui.Tester
			if mode == "auto-hide" {
				if err := f.w.SetAutoHide("files", true); err != nil {
					t.Fatal(err)
				}
				if err := f.w.Show("files"); err != nil {
					t.Fatal(err)
				}
				f.main.Frame()
				tt = f.main
			} else {
				if err := f.w.Float("files"); err != nil {
					t.Fatal(err)
				}
				_, tt = f.floating(t, "files")
			}
			if err := tt.Click("Close " + title); err != nil {
				t.Fatalf("close button is not reachable: %v", err)
			}
			if f.w.Visible("files") {
				t.Fatal("close did not hide the panel")
			}
		})
	}
}
