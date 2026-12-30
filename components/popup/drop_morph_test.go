package popup_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popup"
)

func TestDropMorphInteraction(t *testing.T) {
	open := ui.NewSignal(false)
	var pop *popup.Popup
	dismissals := 0
	tt := ui.NewTester(func() {
		btn := button.New("", button.Glass, button.Name("Trigger"), button.Pill(true), button.Content(func() { ui.Text("Custom") }))
		btn.Style(sty.Position(sty.Absolute), sty.Left(160), sty.Top(50), sty.Width(140), sty.Height(44))
		btn.OnClick(func() {
			open.Set(!open.Peek())
		})
		pop = popup.New(btn, open, func() { ui.Button("Inside") }, popup.IOSMorph(), popup.DropMorph(), popup.BottomCenter,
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
	tt.Advance(118 * time.Millisecond)
	if !open.Peek() || pop.Progress() < .35 || pop.Progress() > .42 || pop.MergeRadius() <= 0 || tt.Image() == nil {
		t.Fatalf("missing drop: %g %g", pop.Progress(), pop.MergeRadius())
	}
	if _, ok := tt.AccessNamed("Inside"); ok {
		t.Fatal("content active during separation")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(60 * time.Millisecond)
	if open.Peek() || pop.Progress() <= 0 || pop.Progress() >= .34 {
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
		t.Fatalf("wrong placement: %+v progress %v", panel.Bounds, pop.Progress())
	}
	tt.Press(ui.Point{X: 125, Y: 125}, 0)
	tt.Advance(200 * time.Millisecond)
	pressed, _ := tt.AccessByRole(ui.RolePopup, "Details")
	if pressed.Bounds.W <= panel.Bounds.W {
		t.Fatal("missing press feedback")
	}
	tt.Release(ui.Point{X: 125, Y: 125})
	tt.Advance(500 * time.Millisecond)
	click("Close")
	tt.Advance(time.Second)
	if open.Peek() || pop.Valid() || dismissals != 2 {
		t.Fatal("close did not dismiss once")
	}
}

func TestDropAnchorPlacementAndReflow(t *testing.T) {
	for i, placement := range []popup.Placement{popup.BottomCenter, popup.TopCenter, popup.RightCenter, popup.LeftCenter} {
		open := ui.NewSignal(true)
		height := ui.NewSignal(float32(90))
		tt := ui.NewTesterWith(func() {
			el := ui.ButtonBase().Style(sty.Position(sty.Absolute), sty.Left(278), sty.Top(238), sty.Width(44), sty.Height(44), sty.Radius(22)).Label("Custom")
			popup.NewAnchor(popup.Anchor{Element: el, CornerRadius: 22}, open, func() { ui.Box().Style(sty.Height(height)) },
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
		height.Set(130)
		tt.Frame()
		if rect().H != 130 {
			t.Fatal("did not remeasure")
		}
		tt.ClickAt(ui.Point{X: 10, Y: 10})
		if open.Peek() {
			t.Fatal("outside press did not dismiss")
		}
	}
}

func TestAnchorStaysReplacedUntilSeparation(t *testing.T) {
	for name, mode := range map[string]popup.Option{"liquid": popup.LiquidMorph(), "drop": popup.DropMorph()} {
		t.Run(name, func(t *testing.T) {
			progress := ui.NewSignal(.32)
			active, releases := false, 0
			tt := ui.NewTester(func() {
				btn := button.New("Open", button.Glass)
				popup.NewAnchor(popup.Anchor{
					Element: btn.Element, CornerRadius: 14,
					ReplaceSurface: func(draw func(*ui.Painter, ui.Rect)) {
						if draw == nil && active {
							releases++
						}
						active = draw != nil
						btn.ReplaceSurface(draw)
					},
				}, ui.NewSignal(true), func() { ui.Text("Contents") }, mode, popup.ManualProgress(progress), popup.Width(160), popup.Gap(18))
			}, 360, 280)
			defer tt.Close()
			tt.Frame()
			for _, p := range []float64{.35, .4, .45, .5} {
				progress.Set(p)
				tt.Frame()
				if !active || releases != 0 {
					t.Fatalf("lost anchor at %g: active=%t, releases=%d", p, active, releases)
				}
			}
			progress.Set(1)
			tt.Frame()
			if active || releases != 1 {
				t.Fatalf("anchor not restored at rest: active=%t, releases=%d", active, releases)
			}
		})
	}
}
