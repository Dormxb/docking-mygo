// Package main demonstrates embedding a workspace with one independent panel.
package main

import (
	"log"

	docking "github.com/Dormxb/docking-mygo"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	var workspace docking.Workspace
	notes := "Hello from a docking panel."
	if err := workspace.Register(docking.Panel{
		ID: "notes", Title: "Notes",
		Content: func(c *ui.Context) {
			ui.Column(c).Fill().MinHeight(180).Padding(12).Children(func() {
				ui.TextArea(c, &notes).Fill()
			})
		},
	}, docking.Left); err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "Docking example", Width: 900, Height: 600,
			Content: ui.View(func(c *ui.Context) {
				workspace.View(c, func(c *ui.Context) {
					ui.Box(c).Fill().Center().Children(func() { ui.Text(c, "Main content") })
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
