package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

// snapshot is one picture of the gallery: an appearance and the input that
// puts it in the state to show.
type snapshot struct {
	name string
	dark bool
	do   func(*ui.Tester)
}

// writeShots draws the gallery in a tester, as fast as a unit test, and writes
// each state as a PNG: the still ones, the pointer resting on a button and a
// button held down, and the keyboard focus. No window opens.
func writeShots(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	shots := []snapshot{
		{name: "light"},
		{name: "dark", dark: true},
		{name: "hover", do: func(tt *ui.Tester) { hover(tt, "Outline") }},
		{name: "pressed", do: func(tt *ui.Tester) { press(tt, "Destructive") }},
		{name: "focus", do: func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) }},
	}

	for _, s := range shots {
		app := newDemo()
		if s.dark {
			app.appearance = appearanceDark
		}
		tt := ui.NewTester(app.view, width, height)
		tt.SetScale(2)
		// The colors of a button ease over 150 ms; let them arrive.
		tt.Advance(250 * time.Millisecond)
		if s.do != nil {
			s.do(tt)
			tt.Advance(250 * time.Millisecond)
		}

		path := filepath.Join(dir, s.name+".png")
		if err := writePNG(path, tt); err != nil {
			return err
		}
		fmt.Println(path)
	}
	return nil
}

func writePNG(path string, tt *ui.Tester) error {
	img := tt.Image()
	if img == nil {
		return fmt.Errorf("goglass: the tester drew no frame for %s", path)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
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
