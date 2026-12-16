package popup_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popup"
)

func TestIOSMorphInteraction(t *testing.T) {
	var open bool
	var pop popup.Popup
	dismissed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(50).Children(func() {
			btn := button.New(c, "Open", button.Pill(true))
			if btn.Clicked() {
				open = !open
			}
			pop = popup.New(c, btn, &open, func() { ui.Text(c, "Body") },
				popup.Title("Popup"), popup.Description("Description"), popup.Closable(true),
				popup.Footer(func() {
					if ui.Button(c, "Apply").Clicked() {
						open = false
					}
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
	tt.Advance(100 * time.Millisecond)
	if !open || pop.Progress() < .25 || pop.Progress() > .35 {
		t.Fatalf("opening %g", pop.Progress())
	}
	if _, ok := tt.Access("Apply"); ok {
		t.Fatal("footer interactive while blurred")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(50 * time.Millisecond)
	if open || pop.Progress() >= .33 || pop.Progress() <= 0 {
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
	if open || pop.Progress() <= .45 || pop.Progress() >= .65 {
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
	var open bool
	rows := 1
	tt := ui.NewTesterWith(func(c *ui.Context) {
		el := ui.ButtonBase(c).Absolute().Right(10).Bottom(10).Size(60, 32).Label("Anchor")
		if el.Clicked() {
			open = !open
		}
		popup.NewAnchor(c, popup.Anchor{Element: el, CornerRadius: 16}, &open, func() {
			for range rows {
				ui.Text(c, "Dynamic row")
			}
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
	rows = 4
	tt.SetSize(510, 360)
	b := bounds()
	if b.H <= a.H || b.X != 290 || b.Y+b.H < 349 || b.Y+b.H > 351 {
		t.Fatalf("did not remeasure after resize: %+v", b)
	}
	tt.ClickAt(12, 12)
	tt.Advance(50 * time.Millisecond)
	if open {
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
			var progress float32
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(ui.RGB(244, 245, 247)).Padding(40).Children(func() {
					b := button.New(c, "", button.Primary, button.IconSM, button.Circle(true), tc.button)
					b.Label("Create")
					popup.New(c, b, &open, func() { ui.Box(c).Height(60) }, popup.IOSMorph(), tc.panel, popup.Width(156), popup.ManualProgress(progress))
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
				progress = float32(ms) / 420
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
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.RGB(36, 88, 144)).Padding(30).Children(func() {
				b := button.New(c, "Open")
				popup.New(c, b, &open, func() { ui.Box(c).Height(96) }, popup.IOSMorph(), popup.Width(180), option, popup.ManualProgress(1))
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
