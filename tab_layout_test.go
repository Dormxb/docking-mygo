package docking

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDockTabBoundsStayStableOnSelection(t *testing.T) {
	f := testWorkspace(t, Bottom)
	const longTitle = "Measurements and calibration settings"
	const neighborTitle = "Results"
	for _, panel := range []Panel{
		{ID: "calibration", Title: longTitle, Content: func() {}},
		{ID: "results", Title: neighborTitle, Content: func() {}},
	} {
		if err := f.w.Register(panel, Bottom); err != nil {
			t.Fatal(err)
		}
	}
	f.main.Resize(480, 420)
	if err := f.main.Click(neighborTitle); err != nil {
		t.Fatal(err)
	}

	bounds := func(label string) ui.Rect {
		t.Helper()
		r, ok := f.main.Find(label)
		if !ok || r.W <= 0 || r.H <= 0 {
			t.Fatalf("missing bounds for %q: %+v", label, r)
		}
		return r
	}
	tabs := []string{"Files", longTitle, neighborTitle}
	actions := []string{"Auto-hide ", "Close "}
	before := make(map[string]ui.Rect)
	for _, title := range tabs {
		before[title] = bounds(title)
	}
	for _, action := range actions {
		before[action] = bounds(action + neighborTitle)
	}
	checkBounds := func(selectedTitle string) {
		t.Helper()
		for _, title := range tabs {
			if got := bounds(title); got != before[title] {
				t.Errorf("tab %q with %q selected: got %+v, want %+v", title, selectedTitle, got, before[title])
			}
		}
		for _, action := range actions {
			if got := bounds(action + selectedTitle); got != before[action] {
				t.Errorf("%sbutton with %q selected: got %+v, want %+v", action, selectedTitle, got, before[action])
			}
		}
	}

	f.main.Key(ui.Shift, ui.KeyTab)
	f.main.Key(0, ui.KeyEnter)
	if got := f.w.edges[Bottom].selected.Peek(); got != f.w.byID["calibration"] {
		t.Fatalf("keyboard did not select %q", longTitle)
	}
	checkBounds(longTitle)

	r := before[neighborTitle]
	f.main.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	checkBounds(longTitle)
	if err := f.main.Click(neighborTitle); err != nil {
		t.Fatal(err)
	}
	if got := f.w.edges[Bottom].selected.Peek(); got != f.w.byID["results"] {
		t.Fatalf("pointer did not select %q", neighborTitle)
	}
	checkBounds(neighborTitle)
	if err := f.main.Click("Close " + neighborTitle); err != nil || f.w.Visible("results") {
		t.Fatalf("close button for %q did not close the panel: %v", neighborTitle, err)
	}
}
