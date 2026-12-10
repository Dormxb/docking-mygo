package docking

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNarrowDockKeepsPanelActionsReachable(t *testing.T) {
	for _, action := range []string{"Auto-hide ", "Close "} {
		t.Run(action, func(t *testing.T) {
			f := testWorkspace(t, Left)
			title := "A very long panel title"
			if err := f.w.Register(Panel{ID: "long", Title: title, Content: func() {}}, Left); err != nil {
				t.Fatal(err)
			}
			f.main.Resize(640, 480)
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
	checked := ui.NewSignal(false)
	if err := f.w.Register(Panel{ID: "scroll", Title: "Scroll", Content: func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(260), s.Padding(8), s.Gap(6)).Children(func() {
			for i := 0; i < 6; i++ {
				ui.Textf("Line %d", i).Style(s.Height(26))
			}
			ui.Checkbox(checked, "Bottom control")
		})
	}}, Bottom); err != nil {
		t.Fatal(err)
	}
	f.main.Resize(640, 480)
	f.main.Frame()
	r := f.w.dockAreaBounds(Bottom)
	root := f.w.workspaceBounds()
	if r.H <= 45 {
		t.Fatalf("bottom dock too small to test scrolling: %+v", r)
	}
	f.main.Scroll(ui.Point{X: root.X + r.X + r.W/2, Y: root.Y + r.Y + min(r.H-8, 65)}, 0, 400)
	if err := f.main.Click("Bottom control"); err != nil {
		t.Fatalf("cannot reach content after scrolling: %v", err)
	}
	if !checked.Peek() {
		t.Fatal("scrolled control did not receive its click")
	}
}

func TestDockTabsRevealSelectionAndAllowScrolling(t *testing.T) {
	f := testWorkspace(t, Left)
	for i := 0; i < 4; i++ {
		title := fmt.Sprintf("Panel %d", i)
		if err := f.w.Register(Panel{ID: title, Title: title, Content: func() {}}, Left); err != nil {
			t.Fatal(err)
		}
	}
	f.main.Resize(640, 480)
	if err := f.main.Click("Panel 3"); err != nil {
		t.Fatalf("selected tab is not visible: %v", err)
	}
	r := f.w.dockAreaBounds(Left)
	root := f.w.workspaceBounds()
	f.main.Scroll(ui.Point{X: root.X + r.X + 20, Y: root.Y + r.Y + 20}, -1000, 0)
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
			if err := f.w.Register(Panel{ID: "long", Title: title, Content: func() {}}, Left); err != nil {
				t.Fatal(err)
			}
			var tt *ui.Tester
			if mode == "auto-hide" {
				if err := f.w.SetAutoHide("long", true); err != nil {
					t.Fatal(err)
				}
				if err := f.w.Show("long"); err != nil {
					t.Fatal(err)
				}
				f.main.Frame()
				tt = f.main
			} else {
				if err := f.w.Float("long"); err != nil {
					t.Fatal(err)
				}
				_, tt = f.floating(t, "long")
			}
			if err := tt.Click("Close " + title); err != nil {
				t.Fatalf("close button is not reachable: %v", err)
			}
			if f.w.Visible("long") {
				t.Fatal("close did not hide the panel")
			}
		})
	}
}
