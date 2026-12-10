package docking

import (
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type testHost struct {
	bounds  mygo.Rectangle
	windows []*testWindow
	queue   []func()
	deferUI bool
}

func (h *testHost) contentBounds() mygo.Rectangle { return h.bounds }
func (h *testHost) post(fn func()) {
	if h.deferUI {
		h.queue = append(h.queue, fn)
	} else {
		fn()
	}
}
func (h *testHost) flush() {
	for len(h.queue) != 0 {
		fn := h.queue[0]
		h.queue = h.queue[1:]
		fn()
	}
}
func (h *testHost) open(title string, view func(), closed func(floatingWindow, mygo.Rectangle)) floatingWindow {
	win := &testWindow{title: title, view: view, closed: closed}
	h.windows = append(h.windows, win)
	return win
}

type testWindow struct {
	title    string
	rect     mygo.Rectangle
	view     func()
	closed   func(floatingWindow, mygo.Rectangle)
	dead     bool
	inactive bool
	focused  bool
}

func (w *testWindow) Bounds() mygo.Rectangle        { return w.rect }
func (w *testWindow) ContentBounds() mygo.Rectangle { return w.rect }
func (w *testWindow) SetBounds(r mygo.Rectangle)    { w.rect = r }
func (w *testWindow) SetPosition(x, y int)          { w.rect.X, w.rect.Y = x, y }
func (w *testWindow) Show()                         {}
func (w *testWindow) ShowInactive()                 { w.inactive = true }
func (w *testWindow) Focus()                        { w.focused = true }
func (w *testWindow) Close() {
	if !w.dead {
		w.dead = true
		w.closed(w, w.rect)
	}
}

type fixture struct {
	w       *Workspace
	host    *testHost
	main    *ui.Tester
	checked *ui.Signal[bool]
}

func testWorkspace(t *testing.T, at Location) *fixture {
	t.Helper()
	f := &fixture{w: &Workspace{}, checked: ui.NewSignal(false), host: &testHost{bounds: mygo.Rectangle{X: 100, Y: 100, Width: 1000, Height: 700}}}
	f.w.attach(f.host)
	if err := f.w.Register(Panel{ID: "files", Title: "Files", Content: func() {
		ui.Checkbox(f.checked, "Panel setting")
	}}, at); err != nil {
		t.Fatal(err)
	}
	f.main = ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(50), s.Width(s.Fill))
			ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				f.w.View(func() { ui.Text("Central") })
			})
		})
	}, 1000, 700)
	t.Cleanup(f.main.Close)
	return f
}

func (f *fixture) floating(t *testing.T, id string) (*testWindow, *ui.Tester) {
	t.Helper()
	win, ok := f.w.byID[id].window.(*testWindow)
	if !ok || win.dead {
		t.Fatalf("missing independent window for %q", id)
	}
	tester := ui.NewTester(win.view, float32(win.rect.Width), float32(win.rect.Height))
	t.Cleanup(tester.Close)
	return win, tester
}

func dragTitle(t *testing.T, tt *ui.Tester, title string, x, y float32) {
	t.Helper()
	r, ok := tt.Find(title)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("panel title %q unavailable: %+v, texts %v", title, r, tt.Texts())
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Release(ui.Point{X: x, Y: y})
}

func beginFloatDrag(t *testing.T, tt *ui.Tester) {
	t.Helper()
	r, ok := tt.Find("Files")
	if !ok {
		t.Fatal("missing floating title")
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
}

// Input is window-relative, while the window moves during the gesture.
func moveFloat(tt *ui.Tester, win *testWindow, screenX, screenY float32) {
	tt.MoveTo(ui.Point{X: screenX - float32(win.rect.X), Y: screenY - float32(win.rect.Y)})
}
func releaseFloat(tt *ui.Tester, win *testWindow, screenX, screenY float32) {
	tt.Release(ui.Point{X: screenX - float32(win.rect.X), Y: screenY - float32(win.rect.Y)})
}

func TestRegisterAndVisibility(t *testing.T) {
	var w Workspace
	panel := Panel{ID: "a", Title: "A", Content: func() {}}
	if err := w.Register(panel, Left); err != nil {
		t.Fatal(err)
	}
	if err := w.Register(panel, Right); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	if err := w.Register(Panel{ID: "bad"}, Left); err == nil {
		t.Fatal("missing content accepted")
	}
	if err := w.Dock("a", Floating); err == nil {
		t.Fatal("floating is not an edge")
	}
	if err := w.Float("a"); err == nil {
		t.Fatal("floating without a host was accepted")
	}
	if err := w.Close("a"); err != nil || w.Visible("a") {
		t.Fatalf("close: visible=%v err=%v", w.Visible("a"), err)
	}
	if err := w.Dock("a", Top); err != nil || !w.Visible("a") {
		t.Fatalf("dock: visible=%v err=%v", w.Visible("a"), err)
	}
	if err := w.Float("missing"); err == nil {
		t.Fatal("unknown panel accepted")
	}
}

func TestDockedDragToEdgesAndFloat(t *testing.T) {
	for _, tc := range []struct {
		name       string
		from, want Location
		x, y       float32
	}{
		{"left", Right, Left, 8, 350},
		{"right", Left, Right, 992, 350},
		{"top", Left, Top, 500, 58},
		{"bottom", Left, Bottom, 500, 692},
		{"outside", Left, Floating, 1200, 350},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := testWorkspace(t, tc.from)
			if err := f.main.Click("Panel setting"); err != nil {
				t.Fatal(err)
			}
			dragTitle(t, f.main, "Files", tc.x, tc.y)
			if got, _ := f.w.LocationOf("files"); got != tc.want {
				t.Fatalf("location = %v, want %v", got, tc.want)
			}
			if !f.checked.Peek() {
				t.Fatal("provider state was lost")
			}
			if tc.want == Floating {
				win, view := f.floating(t, "files")
				if win.rect.X <= f.host.bounds.X+f.host.bounds.Width {
					t.Fatalf("window did not open outside the host: %+v", win.rect)
				}
				if !view.HasText("Panel setting") {
					t.Fatal("missing content in independent window")
				}
			} else if !f.main.HasText("Panel setting") {
				t.Fatal("missing docked content")
			}
		})
	}
}

func TestDockedDragCreatesAndMovesWindowBeforeRelease(t *testing.T) {
	f := testWorkspace(t, Left)
	if err := f.main.Click("Panel setting"); err != nil {
		t.Fatal(err)
	}
	r, ok := f.main.Find("Files")
	if !ok {
		t.Fatal("missing title")
	}
	f.main.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	if f.w.byID["files"].window != nil {
		t.Fatal("a click must not create a floating window")
	}
	f.main.MoveTo(ui.Point{X: 500, Y: 350})
	win, floating := f.floating(t, "files")
	if !win.inactive || win.focused {
		t.Fatal("the live window stole focus during pointer capture")
	}
	if got, _ := f.w.LocationOf("files"); got != Left {
		t.Fatalf("the original location changed before release: %v", got)
	}
	if !floating.HasText("Panel setting") || !f.checked.Peek() {
		t.Fatal("the live window did not show the panel state")
	}
	first := win.rect
	f.main.MoveTo(ui.Point{X: 1200, Y: 350})
	if win.rect.X <= first.X+500 {
		t.Fatalf("window did not follow the held pointer: before %+v, after %+v", first, win.rect)
	}
	// The same held gesture can return to an edge without releasing first.
	f.main.MoveTo(ui.Point{X: 500, Y: 58})
	if f.w.drag == nil || f.w.previewing.Peek().edge != Top {
		t.Fatalf("missing top preview while dragging: %+v", f.w.drag)
	}
	f.main.Release(ui.Point{X: 500, Y: 58})
	if got, _ := f.w.LocationOf("files"); got != Top || !win.dead || !f.checked.Peek() {
		t.Fatalf("release did not redock: location=%v closed=%v checked=%v", got, win.dead, f.checked.Peek())
	}
}

func TestLiveTearOutCancelAndDeferredOpen(t *testing.T) {
	t.Run("cancel", func(t *testing.T) {
		f := testWorkspace(t, Left)
		original := mygo.Rectangle{X: 10, Y: 20, Width: 320, Height: 240}
		f.w.byID["files"].bounds = original
		r, _ := f.main.Find("Files")
		f.main.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		f.main.MoveTo(ui.Point{X: 500, Y: 350})
		win, _ := f.floating(t, "files")
		f.main.CancelPress()
		if !win.dead || f.w.byID["files"].bounds != original || !f.w.Visible("files") {
			t.Fatal("cancel did not discard the temporary window and restore the panel")
		}
		if got, _ := f.w.LocationOf("files"); got != Left {
			t.Fatalf("canceled drag changed location to %v", got)
		}
	})
	t.Run("release-before-open", func(t *testing.T) {
		f := testWorkspace(t, Left)
		f.host.deferUI = true
		dragTitle(t, f.main, "Files", 1200, 350)
		if f.w.byID["files"].window != nil {
			t.Fatal("deferred window opened too early")
		}
		f.host.flush()
		if len(f.host.windows) != 1 {
			t.Fatalf("deferred gesture opened %d windows", len(f.host.windows))
		}
		if got, _ := f.w.LocationOf("files"); got != Floating {
			t.Fatalf("released panel location = %v", got)
		}
	})
}

func TestDockPreviewHighlightsAnArea(t *testing.T) {
	f := testWorkspace(t, Left)
	before := f.main.Image().RGBAAt(850, 180)
	r, _ := f.main.Find("Files")
	f.main.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	f.main.MoveTo(ui.Point{X: 992, Y: 350})
	after := f.main.Image().RGBAAt(850, 180)
	if before == after {
		t.Fatalf("right dock preview did not visibly shade its area: %v", after)
	}
	f.main.CancelPress()
}

func TestFloatingWindowDragToAllEdges(t *testing.T) {
	for _, tc := range []struct {
		name string
		want Location
		x, y float32 // screen coordinates
	}{
		{"left", Left, 108, 450},
		{"right", Right, 1092, 450},
		{"top", Top, 600, 158},
		{"bottom", Bottom, 600, 792},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := testWorkspace(t, Floating)
			win, tt := f.floating(t, "files")
			if err := tt.Click("Panel setting"); err != nil {
				t.Fatal(err)
			}
			beginFloatDrag(t, tt)
			moveFloat(tt, win, tc.x, tc.y)
			if f.w.drag == nil || f.w.previewing.Peek().edge != tc.want {
				t.Fatalf("wrong preview: %+v", f.w.drag)
			}
			releaseFloat(tt, win, tc.x, tc.y)
			if got, _ := f.w.LocationOf("files"); got != tc.want || !win.dead {
				t.Fatalf("dock=%v closed=%v, want %v", got, win.dead, tc.want)
			}
			f.main.Frame()
			if !f.checked.Peek() || !f.main.HasText("Panel setting") {
				t.Fatal("panel or its state did not return to the host")
			}
		})
	}
}

func TestFloatingDragCancel(t *testing.T) {
	for _, escape := range []bool{false, true} {
		f := testWorkspace(t, Floating)
		win, tt := f.floating(t, "files")
		original := win.rect
		beginFloatDrag(t, tt)
		moveFloat(tt, win, float32(original.X+180), float32(original.Y+120))
		if win.rect == original {
			t.Fatal("native window did not follow the pointer")
		}
		if escape {
			tt.Key(0, ui.KeyEscape)
		} else {
			tt.CancelPress()
		}
		if win.rect != original || f.w.drag != nil {
			t.Fatalf("cancel did not restore position: %+v", win.rect)
		}
	}
}

func TestGroupSelectionCloseAndShow(t *testing.T) {
	f := testWorkspace(t, Left)
	if err := f.w.Register(Panel{ID: "other", Title: "Other", Content: func() { ui.Text("Other content") }}, Left); err != nil {
		t.Fatal(err)
	}
	f.main.Frame()
	if !f.main.HasText("Other content") {
		t.Fatal("new panel should be selected")
	}
	if err := f.main.Click("Files"); err != nil {
		t.Fatal(err)
	}
	if !f.main.HasText("Panel setting") {
		t.Fatal("click did not select panel")
	}
	if err := f.main.Click("Close Files"); err != nil {
		t.Fatal(err)
	}
	if f.w.Visible("files") || !f.main.HasText("Other content") {
		t.Fatal("close did not reveal the other panel")
	}
	if err := f.w.Show("files"); err != nil {
		t.Fatal(err)
	}
	f.main.Frame()
	if !f.main.HasText("Panel setting") {
		t.Fatal("show did not restore the panel")
	}
}

func TestKeyboardDockAndFloat(t *testing.T) {
	f := testWorkspace(t, Left)
	if err := f.main.Click("Files"); err != nil {
		t.Fatal(err)
	}
	f.main.Key(ui.Cmd|ui.Shift, ui.KeyRight)
	if got, _ := f.w.LocationOf("files"); got != Right {
		t.Fatalf("keyboard docking: got %v", got)
	}
	if err := f.main.Click("Files"); err != nil {
		t.Fatal(err)
	}
	f.main.Key(ui.Cmd|ui.Shift, ui.KeyF)
	if got, _ := f.w.LocationOf("files"); got != Floating {
		t.Fatalf("keyboard floating: got %v", got)
	}
	f.floating(t, "files")
}

func TestDividerResizesDockedArea(t *testing.T) {
	f := testWorkspace(t, Left)
	r, ok := f.main.Find("Divider")
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("missing divider: %+v", r)
	}
	before := f.w.edges[Left].split.Peek()
	x, y := r.X+r.W/2, r.Y+r.H/2
	f.main.Press(ui.Point{X: x, Y: y}, 0)
	f.main.MoveTo(ui.Point{X: x + 110, Y: y})
	f.main.Release(ui.Point{X: x + 110, Y: y})
	if f.w.edges[Left].split.Peek() <= before {
		t.Fatalf("divider did not enlarge the left area: before %v, after %v", before, f.w.edges[Left].split.Peek())
	}
}

func TestFloatingCloseRestoreAndDeferredCreation(t *testing.T) {
	f := testWorkspace(t, Floating)
	win, tt := f.floating(t, "files")
	if err := tt.Click("Panel setting"); err != nil {
		t.Fatal(err)
	}
	win.SetPosition(700, 500)
	win.Close()
	if f.w.Visible("files") {
		t.Fatal("closed window still visible")
	}
	if err := f.w.Show("files"); err != nil {
		t.Fatal(err)
	}
	reopenedWindow, reopened := f.floating(t, "files")
	if !f.checked.Peek() || !reopened.HasText("Panel setting") {
		t.Fatal("reopened panel lost provider state")
	}
	if reopenedWindow.rect.X != 700 || reopenedWindow.rect.Y != 500 {
		t.Fatalf("reopened window did not retain its position: %+v", reopenedWindow.rect)
	}
	if err := f.w.Dock("files", Left); err != nil {
		t.Fatal(err)
	}
	f.host.deferUI = true
	if err := f.w.Float("files"); err != nil {
		t.Fatal(err)
	}
	if err := f.w.Dock("files", Right); err != nil {
		t.Fatal(err)
	}
	f.host.flush()
	if got, _ := f.w.LocationOf("files"); got != Right || f.w.byID["files"].window != nil {
		t.Fatal("stale queued creation reopened a docked panel")
	}
}

func TestIndependentWindowsAndHostResize(t *testing.T) {
	f := testWorkspace(t, Floating)
	first, _ := f.floating(t, "files")
	if err := f.w.Register(Panel{ID: "other", Title: "Other", Content: func() { ui.Text("Other content") }}, Floating); err != nil {
		t.Fatal(err)
	}
	second, _ := f.floating(t, "other")
	if first == second {
		t.Fatal("two panels share a window")
	}
	if err := f.w.Close("other"); err != nil || !second.dead || first.dead {
		t.Fatal("closing one window affected the other")
	}
	f.host.bounds.Width, f.host.bounds.Height = 1200, 800
	f.main.Resize(1200, 800)
	f.main.Frame()
	if got := f.w.workspaceBounds(); got.W != 1200 || got.H != 750 {
		t.Fatalf("workspace geometry after resize = %+v", got)
	}
	_, tt := f.floating(t, "files")
	beginFloatDrag(t, tt)
	moveFloat(tt, first, 1292, 450)
	releaseFloat(tt, first, 1292, 450)
	if got, _ := f.w.LocationOf("files"); got != Right {
		t.Fatalf("drag after host resize docked at %v", got)
	}
}
