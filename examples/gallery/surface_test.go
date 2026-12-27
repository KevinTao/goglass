package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestGallerySurfacePicker(t *testing.T) {
	app := newDemo()
	app.backdrop.Set(backdropGrid)
	app.skin.Set(skinLens)
	app.page.Set(pageFields)
	tt := ui.NewTesterWith(app.view, minWidth, minHeight, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.Advance(time.Second)
	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "Surface")
	if !ok || group.Offscreen || group.Bounds.X+group.Bounds.W > minWidth {
		t.Fatalf("surface picker at minimum window size: %+v", group)
	}
	pick := func(label string, mode theme.SurfaceMode) {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleRadio, label)
		if !ok || item.Offscreen {
			t.Fatal(label)
		}
		tt.ClickAt(item.Bounds.Center())
		tt.Advance(time.Second)
		if app.surfaceMode() != mode || app.skin.Peek() != skinLens || app.highlight.Peek() != theme.HighlightFlat {
			t.Fatal("surface, skin and highlight should switch independently", label)
		}
	}
	// Exclude header and navigation from the comparison.
	body := func() []byte {
		img := tt.Image()
		var pixels []byte
		for y := 180; y < img.Bounds().Dy(); y++ {
			pixels = append(pixels, img.Pix[y*img.Stride+320*4:(y+1)*img.Stride]...)
		}
		return pixels
	}
	pick("Flat", theme.SurfaceFlat)
	flat := body()
	pick("Glass", theme.SurfaceGlass)
	if bytes.Equal(flat, body()) {
		t.Fatal("picker did not change the fields")
	}
	app.page.Set(pageDataBrowser)
	app.appearance.Set(appearanceDark)
	tt.Advance(time.Second)
	if app.surfaceMode() != theme.SurfaceGlass {
		t.Fatal("page or appearance change reset the surface policy")
	}
	pick("Auto", theme.SurfaceAuto)
	if err := tt.Click("Search services"); err != nil {
		t.Fatal(err)
	}
	tt.Type("api")
	for _, mode := range []theme.SurfaceMode{theme.SurfaceGlass, theme.SurfaceFlat, theme.SurfaceAuto} {
		app.surface.Set(int(mode))
		tt.Advance(300 * time.Millisecond)
		if !tt.Focused("Search services") || app.dataBrowser.query.Peek() != "api" {
			t.Fatal("surface change lost search focus or query")
		}
	}
}

func TestGallerySurfacePages(t *testing.T) {
	app := newDemo()
	app.backdrop.Set(backdropGrid)
	app.skin.Set(skinLens)
	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	for i, name := range pageNames {
		app.page.Set(i)
		tt.Frame()
		for _, mode := range []theme.SurfaceMode{theme.SurfaceFlat, theme.SurfaceGlass, theme.SurfaceAuto} {
			app.surface.Set(int(mode))
			tt.Frame()
			tt.Frame()
			if app.page.Peek() != i || len(tt.OwnedWrites()) > 0 || len(tt.Untracked()) > 0 || len(tt.StaticEffects()) > 0 {
				t.Fatalf("%s mode %d: %v %v %v", name, mode, tt.OwnedWrites(), tt.Untracked(), tt.StaticEffects())
			}
		}
	}
}
