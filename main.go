package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/orgmi/touch-screen-toggle-app/elevation"
)

var page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24))

func view() {
	ui.Column().Style(page).Children(func() {
		ui.Text("触摸屏控制").Style(s.FontSize(26), s.FontWeight(s.Bold))
	})
}

func main() {
	if elevation.HandleChild(os.Args[1:]) {
		return
	}

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Touchscreen Toggle",
			Width:     420,
			Height:    260,
			MinWidth:  360,
			MinHeight: 220,
			StateKey:  "main",
			Content:   ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
