package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLightAndDarkPhotoBackdrops(t *testing.T) {
	app := newDemo()
	if app.photo == nil {
		t.Fatal("light backdrop photo did not decode")
	}
	if app.photoDark == nil {
		t.Fatal("dark backdrop photo did not decode")
	}
	if app.activePhoto(false) != app.photo {
		t.Fatal("activePhoto(false) did not return light backdrop")
	}
	if app.activePhoto(true) != app.photoDark {
		t.Fatal("activePhoto(true) did not return dark backdrop")
	}
	if app.photo == app.photoDark {
		t.Fatal("light and dark backdrops should be distinct bitmaps")
	}
}

func TestShowcasePageInteractive(t *testing.T) {
	for _, appearance := range []int{appearanceLight, appearanceDark} {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			app := newDemo()
			app.appearance.Set(appearance)
			app.skin.Set(skin)
			app.page.Set(pageShowcase)
			app.softwareLens = true

			tt := ui.NewTester(app.view, width, height)
			tt.Advance(200 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("appearance=%d skin=%d: Today view drew nothing", appearance, skin)
			}
			if _, ok := tt.Find("Mindful Oasis"); !ok {
				t.Fatalf("appearance=%d skin=%d: missing Mindful Oasis hero", appearance, skin)
			}

			// Switch to Practices tab.
			app.showcase.tab.Set(showcasePractices)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			if _, ok := tt.Find("Evening Breathing Reset"); !ok {
				t.Fatalf("appearance=%d skin=%d: missing featured practice", appearance, skin)
			}

			// Switch to Assistants tab.
			app.showcase.tab.Set(showcaseAssistants)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			if _, ok := tt.Find("Mirror"); !ok {
				t.Fatalf("appearance=%d skin=%d: missing Mirror assistant card", appearance, skin)
			}
		}
	}
}

func TestRenderShowcasePreviews(t *testing.T) {
	dir := os.Getenv("GOGLASS_PREVIEW_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		appearance int
		skin       int
		page       int
		tab        int
		scrollY    float32
	}{
		{"overview_light", appearanceLight, skinSolid, pageOverview, 0, 0},
		{"overview_dark", appearanceDark, skinSolid, pageOverview, 0, 0},
		{"showcase_today_light", appearanceLight, skinSolid, pageShowcase, showcaseToday, 0},
		{"showcase_today_light_scroll", appearanceLight, skinSolid, pageShowcase, showcaseToday, 320},
		{"showcase_today_dark", appearanceDark, skinSolid, pageShowcase, showcaseToday, 0},
		{"showcase_practices_light", appearanceLight, skinSolid, pageShowcase, showcasePractices, 0},
		{"showcase_assistants_light", appearanceLight, skinSolid, pageShowcase, showcaseAssistants, 0},
	}
	for _, tc := range cases {
		app := newDemo()
		app.appearance.Set(tc.appearance)
		app.skin.Set(tc.skin)
		app.page.Set(tc.page)
		app.showcase.tab.Set(tc.tab)
		app.softwareLens = true

		tt := ui.NewTester(app.view, width, height)
		tt.SetScale(2)
		tt.Advance(450 * time.Millisecond)
		if tc.scrollY > 0 {
			tt.Scroll(ui.Point{X: width/2 + 100, Y: height / 2}, 0, tc.scrollY)
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
		}
		if err := writeJPEG(filepath.Join(dir, tc.name+".jpg"), tt); err != nil {
			t.Fatal(err)
		}
	}
}
