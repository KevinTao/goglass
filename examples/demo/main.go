// Command demo shows goglass's buttons: the seven looks of Solid Glass and the
// sizes of the design system, on the page the design system draws them on.
//
//	go run .              # the window
//	go run . -shot shots  # PNG snapshots, without a window
package main

import (
	"flag"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The gallery's size, in DIPs.
const (
	width  = 760
	height = 620
)

func main() {
	shot := flag.String("shot", "", "write PNG snapshots of the gallery to `dir`, without a window")
	flag.Parse()

	if *shot != "" {
		if err := writeShots(*shot); err != nil {
			log.Fatal(err)
		}
		return
	}

	app := newDemo()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "goglass — Button",
			Width:     width,
			Height:    height,
			MinWidth:  600,
			MinHeight: 580,
			Content:   ui.View(app.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
