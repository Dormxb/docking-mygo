// Package main demonstrates embedding a workspace with one independent panel.
package main

import (
	"log"

	docking "github.com/Dormxb/docking-mygo"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	var workspace docking.Workspace
	notes := ui.NewSignal("Hello from a docking panel.")
	if err := workspace.Register(docking.Panel{
		ID: "notes", Title: "Notes",
		Content: func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(180), s.Padding(12)).Children(func() {
				ui.TextArea(notes).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		},
	}, docking.Left); err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "Docking example", Width: 900, Height: 600,
			Content: ui.View(func() {
				workspace.View(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Text("Main content") })
				})
			}),
		})
		if err := workspace.AttachWindow(window); err != nil {
			log.Fatal(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
