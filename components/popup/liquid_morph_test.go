package popup

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
)

func TestLiquidBridgeStaysCentered(t *testing.T) {
	a := ui.Rect{X: 100, Y: 50, W: 104, H: 40}
	b := ui.Rect{X: 26, Y: 114, W: 252, H: 136}
	cfg := config{merge: 56, pinchStart: .60, pinchEnd: .95, leadPower: .88, sizeStart: .1}
	transpose := func(r ui.Rect) ui.Rect { return ui.Rect{X: r.Y, Y: r.X, W: r.H, H: r.W} }
	for _, p := range []Placement{BottomCenter, TopCenter, RightCenter, LeftCenter} {
		cfg.placement = p
		anchor, target := a, b
		if p == TopCenter || p == LeftCenter {
			target.Y = a.Y - 24 - b.H
		}
		if p.horizontal() {
			anchor, target = transpose(anchor), transpose(target)
		}
		at := func(t float32) morphFrame {
			return morphGeometry(anchor, target, 26, cfg, popupMotion{t, t, t, 1}, true)
		}
		for i := 0; i <= 100; i++ {
			f := at(float32(i) / 100)
			body := f.rect
			if p.horizontal() {
				body = transpose(body)
			}
			if offset := body.X + body.W/2 - (a.X + a.W/2); offset < -.001 || offset > .001 {
				t.Fatalf("placement %d, phase %d: center shifted by %g", p, i, offset)
			}
		}
		cfg.merge = 0
		if f := at(.42); f.merge != 0 || f.stretch != 0 {
			t.Fatalf("Merge(0) still produced a bridge: %+v", f)
		}
		cfg.merge = 56
	}
}

func TestLiquidMorphSingleBridge(t *testing.T) {
	for _, tc := range []struct {
		name         string
		lens, groups bool
	}{
		{"vector", false, false}, {"shader", true, false}, {"groups", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			progress := ui.NewSignal(.42)
			tt := ui.NewTesterWith(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 18, 22))).Children(func() {
					btn := button.New("Share", button.Primary, button.Pill(true), button.LG)
					btn.Style(sty.Position(sty.Absolute), sty.Left(100), sty.Top(50), sty.Width(104), sty.Height(40))
					New(btn, ui.NewSignal(true), func() { ui.Box().Style(sty.Height(104)) },
						LiquidMorph(), Width(252), Gap(24), BottomCenter, Radius(26),
						Tint(sty.RGB(40, 120, 235)), ManualProgress(progress), SoftwareLens(tc.lens), Groups(tc.groups))
				})
			}, 304, 280, ui.TesterOptions{Dark: true})
			defer tt.Close()
			tt.SetScale(1)
			tt.Frame()
			tt.Frame()
			// A centered popup has one unbroken neck and clear space on
			// both sides of the emerging head, even in the paused preview.
			img := tt.Image()
			for y := 91; y <= 125; y++ {
				if c := img.RGBAAt(152, y); c.B < 70 {
					t.Fatalf("gap through bridge at %d: %v", y, c)
				}
			}
			for _, x := range []int{113, 190} {
				if c := img.RGBAAt(x, 110); c.B > 60 {
					t.Fatalf("unexpected side lobe at %d: %v", x, c)
				}
			}
			mid := img.RGBAAt(152, 110)
			progress.Set(.68)
			tt.Frame()
			progress.Set(.42)
			tt.Frame()
			if c := tt.Image().RGBAAt(152, 110); c != mid {
				t.Fatalf("scrubbing back changed the bridge: %v → %v", mid, c)
			}
			progress.Set(1)
			tt.Frame()
			if c := tt.Image().RGBAAt(152, 102); c.B > 60 {
				t.Fatalf("residual bridge in gap: %v", c)
			}
		})
	}
}

func TestLiquidBridgeThinsWithGap(t *testing.T) {
	cfg := config{merge: 56, pinchStart: .60, pinchEnd: .95, leadPower: .88, sizeStart: .1}
	for _, gap := range []float32{4, 20, 60} {
		anchor := ui.Rect{W: 100, H: 40}
		panel := ui.Rect{X: -60, Y: 40 + gap, W: 220, H: 136}
		width := func(phase float32) float32 {
			f := morphGeometry(anchor, panel, 26, cfg, popupMotion{1, 1, phase, 1}, false)
			liveGap := f.rect.Y - anchor.H
			if f.merge <= 2*liveGap {
				return 0
			}
			return 1 - 2*liveGap/f.merge // squared waist width, relative to the blend span
		}
		wide := width(.6)
		mid := width(.6875)
		tip := width(.75)
		if !(wide > 0 && mid > .24*wide && mid < .26*wide && tip > 0 && tip < mid && width(.8) == 0) {
			t.Fatalf("gap %g: unexpected squared widths %g, %g, %g", gap, wide, mid, tip)
		}
	}
}

func TestLiquidMorphElongatedButtonBowsAndRecoils(t *testing.T) {
	progress := ui.NewSignal(0.45)
	tt := ui.NewTesterWith(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 20, 26))).Children(func() {
			btn := button.New("Share", button.Primary, button.Pill(true), button.LG)
			btn.Style(sty.Position(sty.Absolute), sty.Left(100), sty.Top(40), sty.Width(140), sty.Height(40))
			New(btn, ui.NewSignal(true), func() { ui.Box().Style(sty.Height(100)) },
				LiquidMorph(), BottomCenter, Width(220), Gap(24), Radius(24),
				Tint(sty.RGBA(40, 130, 245, 220)), ManualProgress(progress), SoftwareLens(true))
		})
	}, 340, 280, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.SetScale(1)
	tt.Frame()
	tt.Frame()

	// Mid-pull: the elongated button's facing edge (resting y=80) visibly bows
	// downward even along its shoulders (x = 170 ± 32) outside the narrow neck,
	// and the bridge root keeps the button's color instead of prematurely
	// taking on the popup's blue tint.
	mid := tt.Image()
	btnColor := mid.RGBAAt(120, 58)
	for _, x := range []int{138, 170, 202} {
		c := mid.RGBAAt(x, 82)
		if c.B < 120 {
			t.Fatalf("expected bowed button edge at (%d, 82) mid-pull, got %v", x, c)
		}
		if diff := int(c.R) - int(btnColor.R); diff < -45 || diff > 45 {
			t.Fatalf("bridge/bow color at (%d, 82) diverged from button color: got %v, button %v", x, c, btnColor)
		}
	}

	// After separation, the button completely recovers to its resting silhouette.
	progress.Set(1.0)
	tt.Frame()
	tt.Frame()
	rest := tt.Image()
	for _, x := range []int{138, 170, 202} {
		if c := rest.RGBAAt(x, 83); c.B > 45 {
			t.Fatalf("button did not recoil to rest at (%d, 83), got %v", x, c)
		}
	}
}

func TestLiquidMorphAllDirectionsBridge(t *testing.T) {
	cases := []struct {
		name      string
		placement Placement
		btnX      float32
		btnY      float32
		gapX      int
		gapY      int
	}{
		{"bottom_start", BottomStart, 40, 40, 110, 86},
		{"top_center", TopCenter, 100, 210, 170, 204},
		{"right_start", RightStart, 30, 80, 176, 100},
		{"left_start", LeftStart, 240, 80, 234, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			progress := ui.NewSignal(0.45)
			tt := ui.NewTesterWith(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 20, 26))).Children(func() {
					btn := button.New("Share", button.Primary, button.Pill(true), button.LG)
					btn.Style(sty.Position(sty.Absolute), sty.Left(tc.btnX), sty.Top(tc.btnY), sty.Width(140), sty.Height(40))
					New(btn, ui.NewSignal(true), func() { ui.Box().Style(sty.Height(100)) },
						LiquidMorph(), tc.placement, Width(210), Gap(24), Radius(24),
						Tint(sty.RGBA(40, 130, 245, 220)), ManualProgress(progress), SoftwareLens(true))
				})
			}, 410, 300, ui.TesterOptions{Dark: true})
			defer tt.Close()
			tt.SetScale(1)
			tt.Frame()
			tt.Frame()
			if c := tt.Image().RGBAAt(tc.gapX, tc.gapY); c.B < 100 {
				t.Fatalf("expected liquid bridge at (%d, %d) mid-pull, got %v", tc.gapX, tc.gapY, c)
			}
			progress.Set(1.0)
			tt.Frame()
			tt.Frame()
			if c := tt.Image().RGBAAt(tc.gapX, tc.gapY); c.B > 50 {
				t.Fatalf("expected clear gap at (%d, %d) after separation, got %v", tc.gapX, tc.gapY, c)
			}
		})
	}
}

func TestLiquidMorphGlassButtonNoSeam(t *testing.T) {
	progress := ui.NewSignal(0.48)
	tt := ui.NewTesterWith(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(18, 22, 30))).Children(func() {
			btn := button.New("Share", button.Glass, button.MD)
			btn.Style(sty.Position(sty.Absolute), sty.Left(40), sty.Top(30), sty.Width(104), sty.Height(36))
			New(btn, ui.NewSignal(true), func() { ui.Box().Style(sty.Height(110)) },
				LiquidMorph(), BottomStart, Width(240), Gap(20), Radius(24),
				ManualProgress(progress), SoftwareLens(true))
		})
	}, 320, 260, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.SetScale(1)
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	// Check vertically across the original button bottom edge (y=66) and
	// through the bowed edge & liquid bridge (y=63..78) for any sudden seam jump.
	for y := 63; y <= 78; y++ {
		prev, cur := img.RGBAAt(92, y-1), img.RGBAAt(92, y)
		dr := int(cur.R) - int(prev.R)
		if dr < 0 {
			dr = -dr
		}
		if dr > 6 {
			t.Errorf("visible horizontal seam at y=%d: prev=%v cur=%v", y, prev, cur)
		}
	}
}
