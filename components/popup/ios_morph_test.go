package popup_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popup"
)

func TestIOSMorphInteraction(t *testing.T) {
	open := ui.NewSignal(false)
	var pop *popup.Popup
	dismissed := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(50)).Children(func() {
			btn := button.New("Open", button.Pill(true))
			btn.OnClick(func() {
				open.Set(!open.Peek())
			})
			pop = popup.New(btn, open, func() { ui.Text("Body") },
				popup.Title("Popup"), popup.Description("Description"), popup.Closable(true),
				popup.Footer(func() {
					ui.Button("Apply").OnClick(func() {
						open.Set(false)
					})
				}),
				popup.OnDismiss(func() { dismissed++ }), popup.OpenDuration(300*time.Millisecond),
				popup.IOSMorph(), popup.CloseDuration(450*time.Millisecond))
		})
	}, 500, 420)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Open")
	tt.Advance(68 * time.Millisecond)
	if !open.Peek() || pop.Progress() < .25 || pop.Progress() > .35 {
		t.Fatalf("opening %g", pop.Progress())
	}
	if _, ok := tt.AccessNamed("Apply"); ok {
		t.Fatal("footer interactive while blurred")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(50 * time.Millisecond)
	if open.Peek() || pop.Progress() >= .33 || pop.Progress() <= 0 {
		t.Fatalf("did not reverse: %g", pop.Progress())
	}
	tt.Advance(150 * time.Millisecond)
	if pop.Valid() || dismissed != 1 {
		t.Fatalf("still mounted or dismissal count %d", dismissed)
	}
	click("Open")
	tt.Advance(350 * time.Millisecond)
	if !tt.HasText("Description") || pop.Progress() != 1 {
		t.Fatal("failed to settle")
	}
	click("Apply")
	tt.Advance(200 * time.Millisecond)
	if open.Peek() || pop.Progress() <= .45 || pop.Progress() >= .65 {
		t.Fatalf("closing %g", pop.Progress())
	}
	tt.Advance(300 * time.Millisecond)
	if pop.Valid() || dismissed != 1 {
		t.Fatal("action should close without OnDismiss")
	}
	click("Open")
	tt.Advance(350 * time.Millisecond)
	click("Close")
	tt.Advance(500 * time.Millisecond)
	if pop.Valid() || dismissed != 2 {
		t.Fatal("header close failed")
	}
}

func TestIOSMorphAnchorReflow(t *testing.T) {
	open := ui.NewSignal(false)
	rows := ui.NewSignal(1)
	tt := ui.NewTesterWith(func() {
		el := ui.ButtonBase().Style(sty.Position(sty.Absolute), sty.Right(10), sty.Bottom(10), sty.Width(60), sty.Height(32)).Label("Anchor")
		el.OnClick(func() {
			open.Set(!open.Peek())
		})
		popup.NewAnchor(popup.Anchor{Element: el, CornerRadius: 16}, open, func() {
			ui.Dynamic(func() {
				for range rows.Get() {
					ui.Text("Dynamic row")
				}
			})
		}, popup.IOSMorph(), popup.BottomStart, popup.Width(210), popup.Title("Auto flip"))
	}, 410, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true}})
	if err := tt.Click("Anchor"); err != nil {
		t.Fatal(err)
	}
	bounds := func() ui.Rect {
		t.Helper()
		el, ok := tt.AccessByRole(ui.RolePopup, "Auto flip")
		if !ok {
			t.Fatal("missing popup")
		}
		return el.Bounds
	}
	a := bounds()
	if a.W != 210 || a.X != 190 || a.Y+a.H < 289 || a.Y+a.H > 291 {
		t.Fatalf("not flipped and aligned: %+v", a)
	}
	rows.Set(4)
	tt.Resize(float32(510), float32(360))
	b := bounds()
	if b.H <= a.H || b.X != 290 || b.Y+b.H < 349 || b.Y+b.H > 351 {
		t.Fatalf("did not remeasure after resize: %+v", b)
	}
	tt.ClickAt(ui.Point{X: 12, Y: 12})
	tt.Advance(50 * time.Millisecond)
	if open.Peek() {
		t.Fatal("outside press should dismiss")
	}
}

// Sample the middle of a label-free primary button to isolate the face
// from glyph antialiasing, hover feedback and press highlights.
func TestIOSMorphPrimaryContraction(t *testing.T) {
	for _, tc := range []struct {
		name   string
		button button.Option
		panel  popup.Option
	}{
		{"Solid", button.Solid(true), popup.Solid(true)},
		{"Liquid", button.Liquid(true), popup.Liquid(true)},
		{"Lens", button.Lens(true), popup.Lens(true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			progress := ui.NewSignal(float64(0))
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(244, 245, 247)), sty.Padding(40)).Children(func() {
					b := button.New("", button.Primary, button.IconSM, button.Circle(true), tc.button)
					b.Label("Create")
					popup.New(b, open, func() { ui.Box().Style(sty.Height(60)) }, popup.IOSMorph(), tc.panel, popup.Width(156), popup.ManualProgress(progress))
				})
			}, 260, 220)
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RoleButton, "Create")
			if !ok {
				t.Fatal("missing trigger")
			}
			r := info.Bounds
			face := func() int { return int(tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)).R) }
			rest := face()
			for _, ms := range []int{16, 24, 33, 42, 54} {
				progress.Set(float64(ms) / 420)
				tt.Frame()
				if v := face(); v > rest+38 || v < rest-38 {
					t.Errorf("primary changed from %d to %d during contraction at %d ms", rest, v, ms)
				}
			}
		})
	}
}

func TestIOSMorphPanelSkins(t *testing.T) {
	// All three panels cover the same blue backdrop with no text. Sample
	// inside the panel, well away from the trigger and the refracting rim.
	render := func(option popup.Option) int {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(36, 88, 144)), sty.Padding(30)).Children(func() {
				b := button.New("Open")
				popup.New(b, open, func() { ui.Box().Style(sty.Height(96)) }, popup.IOSMorph(), popup.Width(180), option, popup.ManualProgress(1))
			})
		}, 260, 220)
		tt.Frame()
		return int(tt.Image().RGBAAt(120, 94).R)
	}
	solid, liquid, lens := render(popup.Solid(true)), render(popup.Liquid(true)), render(popup.Lens(true))
	if solid-lens < 20 || lens-liquid < 20 {
		t.Fatalf("expected progressively clearer faces, got Solid=%d Lens=%d Liquid=%d", solid, lens, liquid)
	}
}

func TestIOSMorphAllPlacementsLiquidTrail(t *testing.T) {
	cases := []struct {
		name      string
		placement popup.Placement
		btnX      float32
		btnY      float32
		btnW      float32
		btnH      float32
		circle    bool
		popW      float32
	}{
		{"bottom_start", popup.BottomStart, 24, 24, 32, 32, true, 170},
		{"bottom_center", popup.BottomCenter, 120, 24, 80, 32, false, 200},
		{"bottom_end", popup.BottomEnd, 180, 24, 120, 36, false, 236},
		{"right_start", popup.RightStart, 24, 24, 88, 32, false, 260},
		{"left_start", popup.LeftStart, 200, 24, 110, 36, false, 240},
		{"top_end", popup.TopEnd, 200, 180, 100, 36, false, 260},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			progress := ui.NewSignal(0.095)
			var pop *popup.Popup
			tt := ui.NewTesterWith(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(20, 24, 32))).Children(func() {
					var btn button.Button
					if tc.circle {
						btn = button.New("+", button.Primary, button.Circle(true), button.MD)
					} else {
						btn = button.New("Sort", button.Glass, button.Pill(true), button.MD)
					}
					btn.Style(sty.Position(sty.Absolute), sty.Left(tc.btnX), sty.Top(tc.btnY), sty.Width(tc.btnW), sty.Height(tc.btnH))
					pop = popup.New(btn, ui.NewSignal(true), func() { ui.Box().Style(sty.Height(90)) },
						popup.IOSMorph(), tc.placement, popup.Width(tc.popW), popup.Radius(23),
						popup.ManualProgress(progress))
				})
			}, 340, 240, ui.TesterOptions{Dark: true})
			defer tt.Close()
			tt.SetScale(1)
			tt.Frame()
			tt.Frame()
			if pop.MergeRadius() <= 0 {
				t.Fatalf("expected active liquid trail at 9.5%%, got MergeRadius=%g", pop.MergeRadius())
			}
			progress.Set(1.0)
			tt.Frame()
			tt.Frame()
			if pop.MergeRadius() != 0 {
				t.Fatalf("expected trail to settle at 100%%, got MergeRadius=%g", pop.MergeRadius())
			}
		})
	}
}
