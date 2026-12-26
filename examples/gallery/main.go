// Command demo shows goglass's components — buttons, cards, fields, selects,
// progress bars, sliders, gauges, tab bars, the module navigator and the
// sidebar — on the page the design system draws them on, in the stylesheet's
// glass, mygo's glass plugin and goglass's own Liquid Glass.
//
//	go run .              # the window
//	go run . -shot shots  # JPEG snapshots, without a window
package main

import (
	"flag"
	"log"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The gallery's size, in DIPs.
const (
	width  = 960
	height = 680

	// The smallest window the gallery lays out in: the sidebar, the gap and
	// the page's sections need about 780 DIPs beside the 40 DIP margins.
	minWidth  = 780
	minHeight = 600
)

func main() {
	shot := flag.String("shot", "", "write JPEG snapshots of the gallery to `dir`, without a window")
	clips := flag.String("clips", "", "write animated WebP motion clips of the gallery to `dir`, without a window")
	backdrop := flag.String("backdrop", "", "backdrop to start on: mesh, grid, photo or prism (default photo)")
	skin := flag.String("skin", "", "face to start on: solid, liquid or lens (default solid)")
	page := flag.String("page", "", `page to start on (e.g. "3D Glass Lab", "Cards")`)
	photo := flag.String("photo", "", "show this JPEG or PNG in the Photo backdrop instead of the sample")
	flag.Parse()

	app := newDemo()
	if *page != "" {
		switch strings.ToLower(*page) {
		case "card pull", "liquid button":
			*page = pageNames[pagePopup]
			app.popupMode.Set(popupDrop)
		case "ios popup":
			*page = pageNames[pagePopup]
			app.popupMode.Set(popupIOS)
		}
		p, ok := parseName(pageNames, *page)
		if !ok {
			log.Fatalf("unknown page %q", *page)
		}
		app.page.Set(p)
	}
	if *backdrop != "" {
		mode, ok := parseName(backdropNames, *backdrop)
		if !ok {
			log.Fatalf("unknown backdrop %q: use mesh, grid, photo or prism", *backdrop)
		}
		app.backdrop.Set(mode)
	}
	if *skin != "" {
		s, ok := parseName(skinNames, *skin)
		if !ok {
			log.Fatalf("unknown skin %q: use solid, liquid or lens", *skin)
		}
		app.skin.Set(s)
	}
	if *photo != "" {
		data, err := os.ReadFile(*photo)
		if err != nil {
			log.Fatal(err)
		}
		bitmap, err := ui.DecodeBitmap(data)
		if err != nil {
			log.Fatal(err)
		}
		app.photo = bitmap
		app.photoDark = bitmap
	}

	if *shot != "" {
		if err := writeShots(*shot, app); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *clips != "" {
		if err := writeClips(*clips, app); err != nil {
			log.Fatal(err)
		}
		return
	}

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "goglass",
			Width:     width,
			Height:    height,
			MinWidth:  minWidth,
			MinHeight: minHeight,
			Content:   ui.View(app.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// parseName matches one of names, ignoring case, for the gallery's flags.
func parseName(names []string, s string) (int, bool) {
	for i, name := range names {
		if strings.EqualFold(name, s) {
			return i, true
		}
	}
	return 0, false
}
