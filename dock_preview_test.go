package docking

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDockPreviewMatchesDrop(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		source, target, other     Location
		drop                      ui.Point
		width                     float32
		widen, autoHide, occupied bool
	}{
		{name: "widened empty left", source: Top, target: Left, other: Bottom,
			drop: ui.Point{X: 8, Y: 350}, widen: true},
		{name: "empty right", source: Left, target: Right, other: Top,
			drop: ui.Point{X: 992, Y: 350}},
		{name: "empty top", source: Bottom, target: Top, other: Left,
			drop: ui.Point{X: 500, Y: 58}},
		{name: "empty bottom under top", source: Right, target: Bottom, other: Top,
			drop: ui.Point{X: 500, Y: 692}},
		{name: "remove source rail", source: Left, target: Bottom, other: Top,
			drop: ui.Point{X: 500, Y: 692}, autoHide: true},
		{name: "occupied right after removing top", source: Top, target: Right, other: Bottom,
			drop: ui.Point{X: 992, Y: 350}, occupied: true},
		{name: "empty left uses minimum width", source: Top, target: Left, other: Bottom,
			drop: ui.Point{X: 8, Y: 350}, width: 170},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := testWorkspace(t, tc.target)
			if tc.width > 0 {
				f.main.Resize(tc.width, 700)
			}
			if tc.widen {
				divider, ok := f.main.Find("Divider")
				if !ok {
					t.Fatal("missing divider")
				}
				start := ui.Point{X: divider.X + divider.W/2, Y: divider.Y + divider.H/2}
				split := f.w.edges[tc.target].split
				initial := split.Peek()
				f.main.Drag(start, ui.Point{X: start.X + 150, Y: start.Y})
				if split.Peek() <= initial {
					t.Fatal("divider did not widen the target")
				}
			}
			if err := f.w.Dock("files", tc.source); err != nil {
				t.Fatal(err)
			}
			register := func(id string, edge Location) {
				t.Helper()
				if err := f.w.Register(Panel{ID: id, Title: id, Content: func() {}}, edge); err != nil {
					t.Fatal(err)
				}
			}
			register("Other panel", tc.other)
			if tc.occupied {
				register("Target panel", tc.target)
			}
			for _, rail := range []struct {
				name string
				edge Location
			}{{"Top rail", Top}, {"Right rail", Right}} {
				register(rail.name, rail.edge)
				if err := f.w.SetAutoHide(rail.name, true); err != nil {
					t.Fatal(err)
				}
			}
			f.main.Frame()
			if tc.autoHide {
				if err := f.w.SetAutoHide("files", true); err != nil {
					t.Fatal(err)
				}
				f.main.Frame()
				if err := f.main.Click("Open Files"); err != nil {
					t.Fatal(err)
				}
			}

			r, ok := f.main.Find("Files")
			if !ok || r.W <= 0 || r.H <= 0 {
				t.Fatalf("missing source tab: %+v", r)
			}
			f.main.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
			f.main.MoveTo(tc.drop)
			preview := f.w.previewing.Peek()
			if !preview.visible || preview.edge != tc.target {
				t.Fatalf("unexpected preview: %+v", preview)
			}
			highlight := f.w.previewArea(preview.edge, f.w.workspaceBounds())

			f.main.Release(tc.drop)
			f.main.Frame()
			if got, _ := f.w.LocationOf("files"); got != tc.target || f.w.AutoHidden("files") {
				t.Fatalf("panel did not dock at the target: %v", got)
			}
			actual := f.w.dockAreaBounds(tc.target)
			const tolerance = 0.05
			if math.Abs(float64(highlight.X-actual.X)) > tolerance ||
				math.Abs(float64(highlight.Y-actual.Y)) > tolerance ||
				math.Abs(float64(highlight.W-actual.W)) > tolerance ||
				math.Abs(float64(highlight.H-actual.H)) > tolerance {
				t.Fatalf("preview %+v, actual dock bounds %+v", highlight, actual)
			}
		})
	}
}
