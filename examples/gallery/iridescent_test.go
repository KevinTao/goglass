package main

import (
	"errors"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestIridescentLab(t *testing.T) {
	app := newDemo()
	app.appearance.Set(appearanceDark)
	app.page.Set(pageIridescent)
	app.softwareLens = true

	tt := ui.NewTester(app.view, width, height)
	tt.SetScale(2)
	tt.Advance(250 * time.Millisecond)

	for _, text := range []string{"Glass Card", "Highlights", "Iridescent Pill", "Optical Parameters"} {
		if !tt.HasText(text) {
			t.Errorf("3D Glass Lab missing text %q", text)
		}
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("3D Glass Lab rendered no image")
	}

	if out := os.Getenv("GOGLASS_LAB_SHOT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatalf("create snapshot: %v", err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("encode snapshot: %v", errors.Join(err, f.Close()))
		}
		if err := f.Close(); err != nil {
			t.Fatalf("close snapshot: %v", err)
		}
	}
}
