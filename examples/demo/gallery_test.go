package main

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// TestBackdrops checks that every backdrop draws a full gallery, and that the
// switcher chooses between them.
func TestBackdrops(t *testing.T) {
	for _, mode := range []int{backdropMesh, backdropGrid, backdropPhoto} {
		app := newDemo()
		app.backdrop = mode
		tt := ui.NewTester(app.view, width, height)
		if _, ok := tt.AccessByRole(ui.RoleButton, "Primary"); !ok {
			t.Errorf("%s: no Primary button", backdropNames[mode])
		}
		if tt.Image() == nil {
			t.Errorf("%s: nothing drawn", backdropNames[mode])
		}
	}
}

func TestBackdropSwitcher(t *testing.T) {
	app := newDemo()
	if app.photo == nil {
		t.Fatal("the sample photograph did not decode")
	}
	tt := ui.NewTester(app.view, width, height)
	if app.backdrop != backdropPhoto {
		t.Errorf("the gallery starts on %s; want Photo", backdropNames[app.backdrop])
	}
	for _, want := range []int{backdropMesh, backdropGrid, backdropPhoto} {
		if err := tt.Click(backdropNames[want]); err != nil {
			t.Fatal(err)
		}
		if app.backdrop != want {
			t.Errorf("clicking %s left the backdrop on %s", backdropNames[want], backdropNames[app.backdrop])
		}
	}
}

// TestLiquidSkin checks the gallery on the glass plugin's panes: the same
// buttons, and they still take a click.
func TestLiquidSkin(t *testing.T) {
	app := newDemo()
	app.skin = skinLiquid
	tt := ui.NewTester(app.view, width, height)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Primary"); !ok {
		t.Fatal("no Primary button")
	}
	// The counter sits at the bottom of the scrolling gallery.
	tt.Scroll(width/2, height/2, 0, 1000)
	tt.Frame()
	if err := tt.Click("Clicked 0 times"); err != nil {
		t.Fatal(err)
	}
	if app.clicks != 1 {
		t.Errorf("clicking the liquid button counted %d", app.clicks)
	}
}

// TestLensSkin checks the gallery on goglass's own Liquid Glass: the same
// buttons, drawn with the reference's optics, and they still take a click.
func TestLensSkin(t *testing.T) {
	app := newDemo()
	app.skin = skinLens
	tt := ui.NewTester(app.view, width, height)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Primary"); !ok {
		t.Fatal("no Primary button")
	}
	tt.Scroll(width/2, height/2, 0, 1000)
	tt.Frame()
	if err := tt.Click("Clicked 0 times"); err != nil {
		t.Fatal(err)
	}
	if app.clicks != 1 {
		t.Errorf("clicking the lens button counted %d", app.clicks)
	}
}

func TestPressScaleExample(t *testing.T) {
	for _, tc := range []struct {
		label string
		scale float32 // 0: the default press growth
	}{
		{"Primary", 0}, {"Default press", 0}, {"Press scale 97%", 0.97},
	} {
		t.Run(tc.label, func(t *testing.T) {
			app := newDemo()
			tt := ui.NewTester(func(c *ui.Context) {
				tokens := theme.Resolve(c)
				ui.Column(c).Fill().Padding(20).Children(func() {
					app.variants(c, tokens)
					app.pressExample(c, tokens)
				})
			}, 760, 240)
			info, ok := tt.AccessByRole(ui.RoleButton, tc.label)
			if !ok {
				t.Fatal("missing button")
			}
			before := info.Bounds
			tt.Press(before.X+before.W/2, before.Y+before.H/2)
			tt.Advance(300 * time.Millisecond)
			info, ok = tt.AccessByRole(ui.RoleButton, tc.label)
			if !ok {
				t.Fatal("missing button")
			}
			if tc.scale == 0 {
				if info.Bounds.W <= before.W {
					t.Errorf("pressed width %v, want more than the default's %v", info.Bounds.W, before.W)
				}
				return
			}
			if math.Abs(float64(info.Bounds.W-before.W*tc.scale)) > 0.1 {
				t.Errorf("pressed width %v, want %v", info.Bounds.W, before.W*tc.scale)
			}
		})
	}
}

func TestLensSwitcherAtMinimumWindowWidth(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, 600, height)
	info, ok := tt.AccessByRole(ui.RoleButton, "Lens")
	if !ok {
		t.Fatal("Lens button is missing")
	}
	r := info.Bounds
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if app.skin != skinLens || app.backdrop != backdropPhoto {
		t.Fatalf("clicking Lens selected skin %s and backdrop %s", skinNames[app.skin], backdropNames[app.backdrop])
	}
}

// TestTabBars checks the gallery's three faces of the tab bar, and that a tab
// clicked in one bar chooses it in all of them.
func TestTabBars(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(func(c *ui.Context) {
		tokens := theme.Resolve(c)
		ui.Column(c).Fill().Padding(20).Children(func() { app.tabBars(c, tokens) })
	}, 620, 260)
	for _, name := range []string{"Solid tabs", "Liquid tabs", "Lens tabs"} {
		if _, ok := tt.AccessByRole(ui.RoleTabList, name); !ok {
			t.Errorf("no tab bar named %q", name)
		}
	}
	if app.tab != 0 {
		t.Fatalf("the bars start on tab %d", app.tab)
	}
	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	if app.tab != 1 {
		t.Errorf("clicking Analytics chose tab %d; want 1", app.tab)
	}
	if !tt.HasText("Showing") || !tt.HasText("Analytics") {
		t.Error("the bar does not show the tab chosen")
	}
}
