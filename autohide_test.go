package docking

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAutoHideHoverAndPinOnEveryEdge(t *testing.T) {
	for _, tc := range []struct {
		name string
		edge Location
	}{{"left", Left}, {"right", Right}, {"top", Top}, {"bottom", Bottom}} {
		t.Run(tc.name, func(t *testing.T) {
			f := testWorkspace(t, tc.edge)
			if err := f.main.Click("Auto-hide Files"); err != nil {
				t.Fatal(err)
			}
			if !f.w.AutoHidden("files") || !f.w.Visible("files") || f.main.HasText("Panel setting") {
				t.Fatalf("panel did not collapse: hidden=%v visible=%v texts=%v", f.w.AutoHidden("files"), f.w.Visible("files"), f.main.Texts())
			}
			r, ok := f.main.Find("Open Files")
			if !ok || r.W <= 0 || r.H <= 0 {
				t.Fatalf("edge tab missing: %+v", r)
			}
			f.main.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			if !f.main.HasText("Panel setting") {
				t.Fatalf("hover did not expand: %v", f.main.Texts())
			}
			f.main.MoveTo(ui.Point{X: 500, Y: 350})
			// Advance also runs a 16 ms frame. Check on both sides of the
			// deadline with enough room for the input and timer frames.
			f.main.Advance(autoHideDelay - 40*time.Millisecond)
			if !f.main.HasText("Panel setting") {
				t.Fatal("panel collapsed before the grace period")
			}
			f.main.Advance(40 * time.Millisecond)
			if f.main.HasText("Panel setting") {
				t.Fatal("panel did not collapse after leaving")
			}
			if err := f.main.Click("Open Files"); err != nil {
				t.Fatal(err)
			}
			if !f.main.HasText("Panel setting") {
				t.Fatal("click did not expand")
			}
			f.main.MoveTo(ui.Point{X: 500, Y: 350})
			f.main.Advance(autoHideDelay + time.Millisecond)
			f.main.Frame()
			if f.main.HasText("Panel setting") {
				t.Fatal("mouse click kept panel open after the pointer left")
			}
			f.main.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			if err := f.main.Click("Pin Files"); err != nil {
				t.Fatal(err)
			}
			if f.w.AutoHidden("files") || !f.main.HasText("Panel setting") || len(f.w.edges[tc.edge].tabs.Peek()) != 1 {
				t.Fatal("pin did not restore the docked panel")
			}
		})
	}
}

func TestAutoHideVerticalLabelIsRendered(t *testing.T) {
	f := testWorkspace(t, Left)
	if err := f.w.SetAutoHide("files", true); err != nil {
		t.Fatal(err)
	}
	f.main.Frame()
	r, ok := f.main.Find("Open Files")
	if !ok || r.W < 8 || r.H < 8 {
		t.Fatalf("missing edge label: %+v", r)
	}
	img := f.main.Image()
	bg := img.RGBAAt(int(r.X+2), int(r.Y+2))
	pixels := 0
	for y := int(r.Y + 3); y < int(r.Y+r.H-3); y++ {
		for x := int(r.X + 3); x < int(r.X+r.W-3); x++ {
			c := img.RGBAAt(x, y)
			d := absColor(c.R, bg.R) + absColor(c.G, bg.G) + absColor(c.B, bg.B)
			if d > 75 {
				pixels++
			}
		}
	}
	if pixels < 10 {
		t.Fatalf("vertical edge label has too few visible pixels: %d", pixels)
	}
}

func absColor(a, b uint8) int {
	d := int(a) - int(b)
	if d < 0 {
		return -d
	}
	return d
}

func TestAutoHideFocusOutsideClickAndState(t *testing.T) {
	f := testWorkspace(t, Left)
	if err := f.main.Click("Panel setting"); err != nil {
		t.Fatal(err)
	}
	if err := f.main.Click("Auto-hide Files"); err != nil {
		t.Fatal(err)
	}
	r, ok := f.main.Find("Open Files")
	if !ok {
		t.Fatal("edge tab missing")
	}
	f.main.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if err := f.main.Click("Panel setting"); err != nil {
		t.Fatal(err)
	}
	f.main.MoveTo(ui.Point{X: 500, Y: 350})
	f.main.Advance(time.Second)
	if !f.main.HasText("Panel setting") {
		t.Fatal("focused panel collapsed while being edited")
	}
	f.main.ClickAt(ui.Point{X: 500, Y: 350})
	if f.main.HasText("Panel setting") {
		t.Fatal("outside click did not collapse panel")
	}
	f.main.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if f.checked.Peek() {
		t.Fatal("panel state was not preserved")
	}
	if err := f.main.Click("Close Files"); err != nil {
		t.Fatal(err)
	}
	if f.w.Visible("files") {
		t.Fatal("close did not hide panel")
	}
	if err := f.w.Show("files"); err != nil {
		t.Fatal(err)
	}
	f.main.Frame()
	if !f.w.AutoHidden("files") || !f.w.Visible("files") || !f.main.HasText("Panel setting") {
		t.Fatal("show did not restore the auto-hidden panel")
	}
}

func TestAutoHideGroupAndMoves(t *testing.T) {
	f := testWorkspace(t, Left)
	if err := f.w.Register(Panel{ID: "other", Title: "Other", Content: func() { ui.Text("Other content") }}, Left); err != nil {
		t.Fatal(err)
	}
	if err := f.w.SetAutoHide("other", true); err != nil {
		t.Fatal(err)
	}
	f.main.Frame()
	if len(f.w.edges[Left].tabs.Peek()) != 1 || !f.main.HasText("Panel setting") || !f.main.HasText("Other") {
		t.Fatal("auto-hiding one tab affected its docked sibling")
	}
	if err := f.w.Dock("other", Right); err != nil {
		t.Fatal(err)
	}
	if f.w.AutoHidden("other") || len(f.w.edges[Right].tabs.Peek()) != 1 {
		t.Fatal("moving panel should restore normal docking")
	}
	if err := f.w.Float("other"); err != nil {
		t.Fatal(err)
	}
	if err := f.w.SetAutoHide("other", true); err == nil {
		t.Fatal("floating panel accepted auto-hide")
	}
	if err := f.w.SetAutoHide("missing", true); err == nil {
		t.Fatal("unknown panel accepted auto-hide")
	}
}

func TestAutoHideResizeKeepsOtherEdges(t *testing.T) {
	f := testWorkspace(t, Left)
	for _, item := range []struct {
		id   string
		edge Location
	}{{"right", Right}, {"bottom", Bottom}} {
		if err := f.w.Register(Panel{ID: item.id, Title: item.id, Content: func() { ui.Text("content") }}, item.edge); err != nil {
			t.Fatal(err)
		}
	}
	f.main.Frame()
	if err := f.main.Click("Auto-hide Files"); err != nil {
		t.Fatal(err)
	}
	f.main.Resize(640, 480)
	if f.w.AutoHidden("right") || f.w.AutoHidden("bottom") || len(f.w.edges[Right].tabs.Peek()) != 1 || len(f.w.edges[Bottom].tabs.Peek()) != 1 {
		t.Fatal("resizing changed the other panels")
	}
}

func TestAutoHideRailsOccupyTheirOwnEdges(t *testing.T) {
	f := testWorkspace(t, Left)
	for _, item := range []struct {
		id   string
		edge Location
	}{{"Right", Right}, {"Top", Top}, {"Bottom", Bottom}} {
		if err := f.w.Register(Panel{ID: item.id, Title: item.id, Content: func() {}}, item.edge); err != nil {
			t.Fatal(err)
		}
		if err := f.w.SetAutoHide(item.id, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.w.SetAutoHide("files", true); err != nil {
		t.Fatal(err)
	}
	f.main.Frame()
	left, lok := f.main.Find("Open Files")
	right, rok := f.main.Find("Open Right")
	top, tok := f.main.Find("Open Top")
	bottom, bok := f.main.Find("Open Bottom")
	if !lok || !rok || !tok || !bok {
		t.Fatalf("missing edge labels: %v", f.main.Texts())
	}
	root := f.w.workspaceBounds()
	if left.X > root.X+2 || right.X+right.W < root.X+root.W-2 || top.Y > root.Y+2 || bottom.Y+bottom.H < root.Y+root.H-2 {
		t.Fatalf("incorrect label positions: root=%+v left=%+v right=%+v top=%+v bottom=%+v", root, left, right, top, bottom)
	}
}

func TestDragExpandedAutoHidePanelToFloat(t *testing.T) {
	f := testWorkspace(t, Left)
	if err := f.w.SetAutoHide("files", true); err != nil {
		t.Fatal(err)
	}
	f.main.Frame()
	r, ok := f.main.Find("Open Files")
	if !ok {
		t.Fatal("edge tab missing")
	}
	f.main.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	dragTitle(t, f.main, "Files", 1200, 350)
	if at, _ := f.w.LocationOf("files"); at != Floating || f.w.AutoHidden("files") {
		t.Fatalf("drag left panel at %v with auto-hide %v", at, f.w.AutoHidden("files"))
	}
	f.floating(t, "files")
}

func TestAutoHideEscapeWhilePointerRemainsOnTab(t *testing.T) {
	f := testWorkspace(t, Left)
	if err := f.main.Click("Auto-hide Files"); err != nil {
		t.Fatal(err)
	}
	if err := f.main.Click("Open Files"); err != nil {
		t.Fatal(err)
	}
	if !f.main.HasText("Panel setting") {
		t.Fatal("panel did not open")
	}
	f.main.Key(0, ui.KeyEscape)
	if f.main.HasText("Panel setting") {
		t.Fatal("escape did not dismiss the hovered panel")
	}
	r, _ := f.main.Find("Open Files")
	f.main.MoveTo(ui.Point{X: 500, Y: 350})
	f.main.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if !f.main.HasText("Panel setting") {
		t.Fatal("panel did not reopen after entering tab again")
	}
}
