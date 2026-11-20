package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
