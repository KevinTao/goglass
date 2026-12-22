package main

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestIOSPopupGallery(t *testing.T) {
	app := newDemo()
	app.page.Set(pagePopup)
	app.popupMode.Set(popupIOS)
	s := &app.iosPopup
	tt := ui.NewTester(app.view, minWidth, minHeight)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	openRole(tt, "Calendar view")
	tt.Advance(100 * time.Millisecond)
	if _, ok := tt.AccessNamed("Calendar views"); ok || !s.Open {
		t.Fatal("menu should be opening but inert")
	}
	tt.Advance(400 * time.Millisecond)
	if item, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "单日"); !ok || !item.Checked {
		t.Fatal("missing single day selection")
	}
	click("多日")
	tt.Advance(600 * time.Millisecond)
	if s.Open || s.selected.Peek() != 1 || s.Running() {
		t.Fatalf("menu did not dismiss after selection: %+v", s)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	click("Open menu")
	tt.Advance(35 * time.Millisecond)
	if item, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "多日"); !ok || !item.Checked || s.Running() {
		t.Fatalf("reduced motion should immediately show the selected view: %+v", s)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(35 * time.Millisecond)
	if s.Open {
		t.Fatal("Escape did not close the menu")
	}
	openRole(tt, "Calendar view")
	tt.Advance(35 * time.Millisecond)
	click("十二月")
	tt.Advance(35 * time.Millisecond)
	if s.Open || s.Running() {
		t.Fatal("outside press did not dismiss the menu")
	}
}

func TestIOSPopupPlayback(t *testing.T) {
	app := newDemo()
	app.page.Set(pagePopup)
	app.popupMode.Set(popupIOS)
	s := &app.iosPopup
	tt := ui.NewTester(app.view, width, height)
	if err := tt.Click("0.25×"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Open menu"); err != nil {
		t.Fatal(err)
	}
	// Click and Advance each include a 16 ms refresh.
	tt.Advance((400 - 2*16) * time.Millisecond)
	if elapsed := s.Time * 420; elapsed < 95 || elapsed > 101 {
		t.Fatalf("quarter speed at 400 ms: %f", elapsed)
	}
	pressSlider(tt, "Animation time")
	paused := s.Time * 420
	tt.Advance(200 * time.Millisecond)
	if paused < 200 || paused > 220 || s.Time*420 != paused {
		t.Fatalf("scrubbing did not freeze at midpoint: %f -> %f", paused, s.Time*420)
	}
	track, _ := tt.AccessByRole(ui.RoleSlider, "Animation time")
	r := track.Bounds
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if err := tt.Click("Resume"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !s.Open || s.Running() || s.Time != 1 {
		t.Fatalf("did not resume: %+v", s)
	}
}

func TestMorphExamples(t *testing.T) {
	app := newDemo()
	app.page.Set(pagePopup)
	app.popupMode.Set(popupIOS)
	tt := ui.NewTesterWith(app.view, minWidth, minHeight, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	scrollToText(tt, "Button morphs")
	tt.Advance(300 * time.Millisecond)
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	for i, ex := range morphExamples {
		click(ex.title)
		panel, ok := tt.AccessByRole(ui.RolePopup, ex.title)
		if !ok || math.Abs(float64(panel.Bounds.W-ex.width)) > 0.001 || !app.morphLab.open[i].Peek() {
			t.Fatalf("%s: expected width %.0f, got %+v", ex.title, ex.width, panel.Bounds)
		}
		if ex.title == "Layout" {
			click("Decrease")
			resized, ok := tt.AccessByRole(ui.RolePopup, ex.title)
			if !ok || resized.Bounds.H >= panel.Bounds.H || tt.HasText("Columns") {
				t.Fatalf("menu did not resize: %+v -> %+v", panel.Bounds, resized.Bounds)
			}
		}
		item, ok := tt.AccessByRole(ui.RoleMenuItemRadio, ex.choices[1])
		if !ok {
			t.Fatalf("missing %s option in %s", ex.choices[1], ex.title)
		}
		r := item.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Advance(30 * time.Millisecond)
		if app.morphLab.open[i].Peek() || app.morphLab.selection[i].Peek() != 1 {
			t.Fatalf("%s did not select and dismiss", ex.title)
		}
	}
	click("Scrub opening")
	click("Filter")
	if !app.morphLab.scrub.Peek() || app.morphLab.preview.Peek() != 1 {
		t.Fatal("preview did not switch to Filter")
	}
	pressSlider(tt, "Morph progress")
	if app.morphLab.position.Peek() < .49 || app.morphLab.position.Peek() > .51 {
		t.Fatalf("preview time %g", app.morphLab.position.Peek())
	}
}

func TestIOSPopupCalendarSkins(t *testing.T) {
	app := newDemo()
	app.page.Set(pagePopup)
	app.popupMode.Set(popupIOS)
	app.appearance.Set(appearanceLight)
	tt := ui.NewTesterWith(app.view, minWidth, minHeight, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, NoHover: true}})
	// Sample the red date behind the gap between the second and third
	// rows. The backdrop stays fixed as the gallery's skin changes.
	var red [3]int
	for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
		if err := tt.Click(skinNames[skin]); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Open menu"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(50 * time.Millisecond)
		info, ok := tt.AccessByRole(ui.RolePopUpButton, "Calendar view")
		if !ok || !app.iosPopup.Open || app.skin.Peek() != skin {
			t.Fatalf("failed to open calendar with %s", skinNames[skin])
		}
		x := int(info.Bounds.X - calendarToolbar.Bounds.X + 201)
		y := int(info.Bounds.Y - calendarToolbar.Bounds.Y + 109)
		px := tt.Image().RGBAAt(x, y)
		red[skin] = int(px.R) - int(px.G)
		if err := tt.Click("Close menu"); err != nil {
			t.Fatal(err)
		}
	}
	if red[skinSolid] >= red[skinLens] || red[skinLens] >= red[skinLiquid] {
		t.Errorf("date showing through Solid, Liquid, Lens: %v", red)
	}
}
