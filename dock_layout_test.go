package docking

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDockLayoutRetainsCenterWhenOnlyPanelCloses(t *testing.T) {
	for _, tc := range []struct {
		name string
		edge Location
	}{
		{"left", Left}, {"right", Right}, {"top", Top}, {"bottom", Bottom},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var w Workspace
			if err := w.Register(Panel{ID: "panel", Content: func() {}}, tc.edge); err != nil {
				t.Fatal(err)
			}

			var scroll *ui.ScrollState
			mounts := 0
			tt := ui.NewTester(func() {
				w.View(func() {
					mounts++
					scroll = ui.NewScrollState()
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).
						Children(func() { ui.Box().Style(s.Height(2000), s.NoShrink(true)) })
				})
			}, 1200, 800)
			t.Cleanup(tt.Close)
			tt.SetReduceMotion(true)
			scroll.ScrollTo(0, 420)
			tt.Frame()
			if got := scroll.Y(); got != 420 {
				t.Fatalf("initial scroll = %v, want 420", got)
			}
			open := w.dockAreaBounds(tc.edge)

			if err := w.Close("panel"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if got := scroll.Y(); got != 420 || mounts != 1 {
				t.Fatalf("close reset center: scroll = %v, mounts = %d", got, mounts)
			}
			if err := w.Show("panel"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if got := scroll.Y(); got != 420 || mounts != 1 {
				t.Fatalf("show reset center: scroll = %v, mounts = %d", got, mounts)
			}
			if restored := w.dockAreaBounds(tc.edge); restored != open {
				t.Fatalf("restored bounds = %+v, want %+v", restored, open)
			}
		})
	}
}

func TestDockLayoutRetainsInnerPanelWhenOuterPanelCloses(t *testing.T) {
	var w Workspace
	innerMounts := 0
	if err := w.Register(Panel{ID: "outer", Content: func() {}}, Top); err != nil {
		t.Fatal(err)
	}
	if err := w.Register(Panel{ID: "inner", Content: func() { innerMounts++ }}, Right); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { w.View(nil) }, 1200, 800)
	t.Cleanup(tt.Close)
	tt.SetReduceMotion(true)
	for _, change := range []func(string) error{w.Close, w.Show} {
		if err := change("outer"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if innerMounts != 1 {
			t.Fatalf("changing the outer panel mounted the inner panel %d times", innerMounts)
		}
	}
}

func TestDockLayoutAnimatesTogglesAndHonorsReducedMotion(t *testing.T) {
	var w Workspace
	if err := w.Register(Panel{ID: "panel", Content: func() {}}, Right); err != nil {
		t.Fatal(err)
	}
	var center ui.Element
	tt := ui.NewTester(func() {
		w.View(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&center)
		})
	}, 1200, 800)
	t.Cleanup(tt.Close)
	openWidth := center.Bounds().W
	closedWidth := w.workspaceBounds().W
	if openWidth <= 0 || openWidth >= closedWidth {
		t.Fatalf("initial center width = %v, workspace width = %v", openWidth, closedWidth)
	}

	if err := w.Close("panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(64 * time.Millisecond)
	if width := center.Bounds().W; width <= openWidth || width >= closedWidth {
		t.Fatalf("closing width = %v, want between %v and %v", width, openWidth, closedWidth)
	}
	tt.Advance(200 * time.Millisecond)
	if width := center.Bounds().W; width != closedWidth {
		t.Fatalf("closed width = %v, want %v", width, closedWidth)
	}

	if err := w.Show("panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(64 * time.Millisecond)
	if width := center.Bounds().W; width <= openWidth || width >= closedWidth {
		t.Fatalf("opening width = %v, want between %v and %v", width, openWidth, closedWidth)
	}
	tt.SetReduceMotion(true)
	tt.Frame()
	if width := center.Bounds().W; width != openWidth {
		t.Fatalf("opening with reduced motion gave width %v, want %v", width, openWidth)
	}
}
