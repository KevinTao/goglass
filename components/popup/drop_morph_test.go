package popup_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popup"
)

func TestDropMorphInteraction(t *testing.T) {
	var open bool
	var pop popup.Popup
	dismissals := 0
	tt := ui.NewTester(func(c *ui.Context) {
		btn := button.New(c, "", button.Glass, button.Name("Trigger"), button.Pill(true), button.Content(func() { ui.Text(c, "Custom") }))
		btn.Absolute().Left(160).Top(50).Size(140, 44)
		if btn.Clicked() {
			open = !open
		}
		pop = popup.New(c, btn, &open, func() { ui.Button(c, "Inside") }, popup.IOSMorph(), popup.DropMorph(), popup.BottomCenter,
			popup.Title("Details"), popup.Width(240), popup.Gap(16), popup.Solid(true), popup.Closable(true),
			popup.OpenDuration(400*time.Millisecond), popup.OnDismiss(func() { dismissals++ }))
	}, 460, 420)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Trigger")
	tt.Advance(150 * time.Millisecond)
	if !open || pop.Progress() < .35 || pop.Progress() > .42 || pop.MergeRadius() <= 0 || tt.Image() == nil {
		t.Fatalf("missing drop: %g %g", pop.Progress(), pop.MergeRadius())
	}
	if _, ok := tt.Access("Inside"); ok {
		t.Fatal("content active during separation")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(60 * time.Millisecond)
	if open || pop.Progress() <= 0 || pop.Progress() >= .34 {
		t.Fatalf("did not reverse: %g", pop.Progress())
	}
	tt.Advance(time.Second)
	if pop.Valid() || dismissals != 1 {
		t.Fatal("escape did not dismiss once")
	}
	click("Trigger")
	tt.Advance(time.Second)
	panel, ok := tt.AccessByRole(ui.RolePopup, "Details")
	if !ok || panel.Bounds.W != 240 || panel.Bounds.X != 110 || panel.Bounds.Y != 110 {
		t.Fatalf("wrong placement: %+v", panel.Bounds)
	}
	tt.Press(125, 125)
	tt.Advance(200 * time.Millisecond)
	pressed, _ := tt.AccessByRole(ui.RolePopup, "Details")
	if pressed.Bounds.W <= panel.Bounds.W {
		t.Fatal("missing press feedback")
	}
	tt.Release(125, 125)
	tt.Advance(500 * time.Millisecond)
	click("Close")
	tt.Advance(time.Second)
	if open || pop.Valid() || dismissals != 2 {
		t.Fatal("close did not dismiss once")
	}
}

func TestDropAnchorPlacementAndReflow(t *testing.T) {
	for i, placement := range []popup.Placement{popup.BottomCenter, popup.TopCenter, popup.RightCenter, popup.LeftCenter} {
		open := true
		height := float32(90)
		tt := ui.NewTesterWith(func(c *ui.Context) {
			el := ui.ButtonBase(c).Absolute().Left(278).Top(238).Size(44, 44).Radius(22).Label("Custom")
			popup.NewAnchor(c, popup.Anchor{Element: el, CornerRadius: 22}, &open, func() { ui.Box(c).Height(height) },
				popup.DropMorph(), placement, popup.Width(160), popup.Padding(0), popup.Gap(12))
		}, 600, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true}})
		tt.Advance(50 * time.Millisecond)
		rect := func() ui.Rect {
			t.Helper()
			p, ok := tt.AccessByRole(ui.RolePopup, "")
			if !ok {
				t.Fatal("missing panel")
			}
			return p.Bounds
		}
		r := rect()
		if r.X != [...]float32{220, 220, 334, 106}[i] || r.Y != [...]float32{294, 136, 215, 215}[i] {
			t.Fatalf("placement %d: %+v", placement, r)
		}
		height = 130
		tt.Frame()
		if rect().H != 130 {
			t.Fatal("did not remeasure")
		}
		tt.ClickAt(10, 10)
		if open {
			t.Fatal("outside press did not dismiss")
		}
	}
}
