package docking_test

import (
	"testing"

	docking "github.com/Dormxb/docking-mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Exercise the public API as an embedding application, without depending on
// the workspace's private state or the demonstration application.
func TestWorkspaceEmbeddedInHost(t *testing.T) {
	var workspace docking.Workspace
	grid := ui.NewSignal(false)
	if err := workspace.Register(docking.Panel{
		ID: "inspector", Title: "Inspector",
		Content: func() {
			ui.Checkbox(grid, "Grid enabled")
		},
	}, docking.Right); err != nil {
		t.Fatal(err)
	}

	host := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			button := ui.ButtonBase().Key("restore").Label("Restore Inspector")
			button.Children(func() { ui.Text("Restore Inspector") })
			button.OnClick(func() { _ = workspace.Show("inspector") })
			ui.Box().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
				workspace.View(func() { ui.Text("Host editor") })
			})
		})
	}, 960, 640)
	t.Cleanup(host.Close)
	if !host.HasText("Host editor") {
		t.Fatal("the host's central content was not rendered")
	}
	if err := host.Click("Grid enabled"); err != nil || !grid.Peek() {
		t.Fatalf("panel state did not change: grid=%v, err=%v", grid.Peek(), err)
	}
	if err := host.Click("Close Inspector"); err != nil || workspace.Visible("inspector") {
		t.Fatalf("panel did not close: visible=%v, err=%v", workspace.Visible("inspector"), err)
	}
	if !host.HasText("Host editor") {
		t.Fatal("closing the panel removed the host's central content")
	}
	if err := host.Click("Restore Inspector"); err != nil || !workspace.Visible("inspector") {
		t.Fatalf("host could not restore the panel: visible=%v, err=%v", workspace.Visible("inspector"), err)
	}
	if !grid.Peek() {
		t.Fatal("the panel provider's state was lost after restoring")
	}
	if err := host.Click("Grid enabled"); err != nil || grid.Peek() {
		t.Fatalf("restored panel did not retain its state binding: grid=%v, err=%v", grid.Peek(), err)
	}
}
