package main

import (
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

// snapshot is one picture of the gallery: an appearance and the input that
// puts it in the state to show.
type snapshot struct {
	name   string
	dark   bool
	liquid bool
	lens   bool
	do     func(*ui.Tester)
}

// writeShots draws the gallery in a tester, as fast as a unit test, and writes
// each state as an image: the still ones, the pointer resting on a button and a
// button held down, and the keyboard focus. No window opens.
func writeShots(dir string, base *demo) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	shots := []snapshot{
		{name: "light"},
		{name: "liquid", liquid: true},
		{name: "lens", lens: true},
		{name: "dark", dark: true},
		{name: "components", do: scrollDown},
		{name: "components-liquid", liquid: true, do: scrollDown},
		{name: "components-lens", lens: true, do: scrollDown},
		{name: "hover", do: func(tt *ui.Tester) { hover(tt, "Outline") }},
		{name: "pressed", do: func(tt *ui.Tester) { press(tt, "Destructive") }},
		{name: "focus", do: func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) }},
		{name: "tabs", do: func(tt *ui.Tester) { scrollToText(tt, "Tab bar") }},
		{name: "tabs-dark", dark: true, do: func(tt *ui.Tester) { scrollToText(tt, "Tab bar") }},
	}

	for _, s := range shots {
		app := *base
		app.softwareLens = true
		if s.dark {
			app.appearance = appearanceDark
		}
		if s.liquid {
			app.skin = skinLiquid
		}
		if s.lens {
			app.skin = skinLens
		}
		tt := ui.NewTester(app.view, width, height)
		tt.SetScale(2)
		// The colors of a button ease over 150 ms; let them arrive.
		tt.Advance(250 * time.Millisecond)
		if s.do != nil {
			s.do(tt)
			tt.Advance(250 * time.Millisecond)
		}

		path := filepath.Join(dir, s.name+".jpg")
		if err := writeJPEG(path, tt); err != nil {
			return err
		}
		fmt.Println(path)
	}
	return nil
}

// writeJPEG writes a frame of the gallery. The photograph's grain makes a PNG
// of these several megabytes, and a JPEG at 92 is a third of that.
func writeJPEG(path string, tt *ui.Tester) error {
	img := tt.Image()
	if img == nil {
		return fmt.Errorf("goglass: the tester drew no frame for %s", path)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 92}); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// scrollDown scrolls the gallery to the card and the field.
func scrollDown(tt *ui.Tester) {
	tt.Scroll(width/2, height/2, 0, 600)
	tt.Frame()
}

// scrollToText scrolls the gallery until the text is in the middle of the
// window, for a snapshot of the section it heads.
func scrollToText(tt *ui.Tester, text string) {
	for range 8 {
		r, ok := tt.Find(text)
		if !ok {
			return
		}
		if r.Y < 121 && r.Y > 119 {
			return
		}
		tt.Scroll(width/2, height/2, 0, r.Y-120)
		tt.Frame()
	}
}

// hover moves the pointer to the middle of the element showing text.
func hover(tt *ui.Tester, text string) {
	if r, ok := tt.Find(text); ok {
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
	}
}

// press holds the pointer down on the middle of the element showing text.
func press(tt *ui.Tester, text string) {
	if r, ok := tt.Find(text); ok {
		tt.Press(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
	}
}
