package light_test

import (
	"bytes"
	"image"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/light"
)

func TestModeString(t *testing.T) {
	cases := []struct {
		mode light.Mode
		want string
	}{
		{light.None, "None"},
		{light.Glow, "Glow"},
		{light.Sweep, "Sweep"},
		{light.Pointer, "Pointer"},
		{light.Iridescent, "Iridescent"},
		{light.Specular, "Specular"},
	}
	for _, tc := range cases {
		if got := tc.mode.String(); got != tc.want {
			t.Errorf("%d.String() = %q; want %q", tc.mode, got, tc.want)
		}
	}
}

func TestDrawRectModesAndPreferences(t *testing.T) {
	modes := []light.Mode{light.None, light.Glow, light.Sweep, light.Pointer, light.Iridescent, light.Specular}
	for _, dark := range []bool{false, true} {
		for _, mode := range modes {
			bg := sty.RGB(238, 242, 248)
			if dark {
				bg = sty.RGB(14, 18, 28)
			}
			tt := ui.NewTester(func() {

				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(24)).Children(func() {
					box := ui.Box().Style(sty.Width(180), sty.Height(96), sty.Radius(16), sty.Background(bg))
					ptr := light.Track(box, mode == light.Pointer)
					box.DrawOver(func(p *ui.Painter, r ui.Rect) {
						light.DrawRect(p, r, 16, light.Spec{
							Mode:     mode,
							Color:    sty.Oklch(0.70, 0.17, 240),
							Dark:     dark,
							Animated: true,
							Pointer:  ptr(),
							TipFlare: mode == light.Sweep,
						})
					})
				})
			}, 240, 150)
			tt.SetScale(1)
			if mode == light.Pointer {
				tt.MoveTo(ui.Point{X: 60, Y: 26})
			}
			tt.Advance(200 * time.Millisecond)
			img := tt.Image()
			if img == nil {
				t.Fatalf("dark=%v mode=%s: nil image", dark, mode)
			}
			changed := countNonBgPixels(img, bg)
			if mode == light.None && changed != 0 {
				t.Errorf("dark=%v mode=None drew %d pixels; want 0", dark, changed)
			}
			if mode != light.None && changed == 0 {
				t.Errorf("dark=%v mode=%s drew 0 pixels over background", dark, mode)
			}

			// Verify ReduceMotion & ReduceTransparency do not panic and still draw.
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			tt.Frame()
			if mode != light.None && countNonBgPixels(tt.Image(), bg) == 0 {
				t.Errorf("dark=%v mode=%s drew 0 pixels under ReduceMotion+ReduceTransparency", dark, mode)
			}
		}
	}
}

func TestDrawLineAndArcModes(t *testing.T) {
	bg := sty.RGB(12, 16, 26)
	modes := []light.Mode{light.Glow, light.Sweep, light.Pointer, light.Iridescent, light.Specular}
	for _, mode := range modes {
		tt := ui.NewTester(func() {

			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(20), sty.Gap(20)).Children(func() {
				lineBox := ui.Box().Style(sty.Width(200), sty.Height(16))
				linePtr := light.Track(lineBox, mode == light.Pointer)
				lineBox.Draw(func(p *ui.Painter, r ui.Rect) {
					light.DrawLine(p, r.X, r.Y+r.H/2, r.X+r.W, r.Y+r.H/2, light.Spec{
						Mode:     mode,
						Color:    sty.Oklch(0.72, 0.16, 210),
						Dark:     true,
						Animated: true,
						Pointer:  linePtr(),
						TipFlare: true,
					})
				})

				arcBox := ui.Box().Style(sty.Width(120), sty.Height(120))
				arcPtr := light.Track(arcBox, mode == light.Pointer)
				arcBox.Draw(func(p *ui.Painter, r ui.Rect) {
					cx, cy := r.X+r.W/2, r.Y+r.H/2
					light.DrawArcPointer(p, cx, cy, 42, float32(math.Pi*0.75), float32(math.Pi*1.95),
						r.X+arcPtr().X, r.Y+arcPtr().Y, light.Spec{
							Mode:     mode,
							Color:    sty.Oklch(0.68, 0.20, 28),
							Width:    5,
							Dark:     true,
							Animated: true,
							Pointer:  arcPtr(),
							TipFlare: true,
						})
				})
			})
		}, 260, 200)
		tt.SetScale(1)
		if mode == light.Pointer {
			tt.MoveTo(ui.Point{X: 100, Y: 28})
		}
		tt.Advance(180 * time.Millisecond)
		if countNonBgPixels(tt.Image(), bg) == 0 {
			t.Errorf("mode=%s drew nothing on line+arc", mode)
		}
	}
}

func TestLineGaussianBloom(t *testing.T) {
	for _, mode := range []light.Mode{light.Glow, light.Sweep} {
		t.Run(mode.String(), func(t *testing.T) {
			tt := ui.NewTester(func() {

				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(0, 0, 0))).Draw(func(p *ui.Painter, _ ui.Rect) {
					light.DrawLine(p, 16.5, 32.5, 112.5, 32.5, light.Spec{
						Mode: mode, Width: 2, Color: sty.RGB(255, 255, 255), Dark: true,
					})
				})
			}, 130, 64)
			tt.SetScale(1)
			img := tt.Image()
			const x = 74 // Inside the static sweep, away from its moving head.
			near, mid, far := img.RGBAAt(x, 34).R, img.RGBAAt(x, 35).R, img.RGBAAt(x, 36).R
			if near <= mid || mid <= far || far <= 0 {
				t.Errorf("halo should fall off smoothly beyond the core, got %d, %d, %d", near, mid, far)
			}
			if img.RGBAAt(x, 43).R != 0 {
				t.Error("Gaussian tail should fade to the background")
			}
			if mode == light.Glow && (img.RGBAAt(116, 32).R == 0 || img.RGBAAt(123, 32).R != 0) {
				t.Error("Glow should fade past the end of the line")
			}
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
			tt.Frame()
			img = tt.Image()
			if img.RGBAAt(x, 34).R != 0 || img.RGBAAt(x, 32).R == 0 {
				t.Error("reducing transparency should suppress the halo and keep the core")
			}
		})
	}
}

func TestLineFresnelReflectsAtGrazingAngles(t *testing.T) {
	render := func(angle float32, incidence *float32) *image.RGBA {
		tt := ui.NewTester(func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(0, 0, 0))).Draw(func(p *ui.Painter, _ ui.Rect) {
				light.DrawLine(p, 16.5, 32.5, 112.5, 32.5, light.Spec{
					Mode: light.Specular, Width: 6.25, Angle: angle, IncidenceAngle: incidence,
					Color: sty.RGB(255, 255, 255), Dark: true,
				})
			})
		}, 130, 64)
		tt.SetScale(1)
		return tt.Image()
	}
	above, below := render(-90, nil), render(90, nil)
	const x, upper, center, lower = 64, 27, 32, 37
	if above.RGBAAt(x, upper).R <= below.RGBAAt(x, upper).R || below.RGBAAt(x, lower).R <= above.RGBAAt(x, lower).R {
		t.Error("changing the light azimuth should swap the brighter bevel edge")
	}
	// At this azimuth the hotspot stays centered as the incidence changes.
	normal, grazing := float32(0), float32(80)
	if render(-90, &grazing).RGBAAt(x, center).R <= render(-90, &normal).RGBAAt(x, center).R {
		t.Error("grazing illumination should increase Fresnel reflection at the center")
	}
}

func TestPhysicalLightingDefaults(t *testing.T) {
	drawSamples := func(explicit bool, prefs ui.Preferences) *image.RGBA {
		tt := ui.NewTester(func() {

			ui.Column().Style(sty.Gap(8), sty.Padding(12), sty.Background(sty.RGB(15, 19, 29))).Children(func() {
				for _, mode := range []light.Mode{light.Glow, light.Sweep, light.Specular} {
					ui.Box().Style(sty.Width(238), sty.Height(62)).Draw(func(p *ui.Painter, r ui.Rect) {
						spec := light.Spec{Mode: mode, Color: sty.RGB(110, 227, 255), Dark: true, TipFlare: true}
						if explicit {
							incidence := float32(54)
							spec.BloomWidthScale = 1
							spec.IncidenceAngle = &incidence
						}
						light.DrawRect(p, ui.Rect{X: r.X + 8, Y: r.Y + 10, W: 56, H: 40}, 8, spec)
						light.DrawLine(p, r.X+86, r.Y+30, r.X+146, r.Y+30, spec)
						light.DrawArc(p, r.X+196, r.Y+36, 24, -math.Pi, 0, spec)
					})
				}
			})
		}, 262, 226)
		tt.SetScale(1)
		tt.SetPreferences(prefs)
		tt.Frame()
		return tt.Image()
	}
	for _, prefs := range []ui.Preferences{{}, {ReduceTransparency: true}, {HighContrast: true}} {
		defaults, explicit := drawSamples(false, prefs), drawSamples(true, prefs)
		if !bytes.Equal(defaults.Pix, explicit.Pix) {
			t.Errorf("default optics differ from 100%% halo and 54° incidence (ReduceTransparency=%v, HighContrast=%v)", prefs.ReduceTransparency, prefs.HighContrast)
		}
	}
}

func TestGaussianArcHaloFollowsTheCurve(t *testing.T) {
	render := func(width float32, clockwise bool) *image.RGBA {
		end := float32(0)
		if !clockwise {
			end = -math.Pi
		}
		tt := ui.NewTester(func() {

			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(0, 0, 0))).Draw(func(p *ui.Painter, _ ui.Rect) {
				light.DrawArc(p, 60.5, 60.5, 30, -math.Pi/2, end, light.Spec{
					Mode: light.Glow, Width: 2, Color: sty.RGB(255, 255, 255), Dark: true, BloomWidthScale: width,
				})
			})
		}, 121, 121)
		tt.SetScale(1)
		return tt.Image()
	}
	for _, clockwise := range []bool{true, false} {
		narrow, wide := render(0.5, clockwise), render(2, clockwise)
		x := 85
		if !clockwise {
			x = 120 - x
		}
		if wide.RGBAAt(x, 35).R <= narrow.RGBAAt(x, 35).R {
			t.Errorf("clockwise=%v: a wider halo should brighten pixels outside the arc", clockwise)
		}
		if wide.RGBAAt(120-x, 35).R != 0 {
			t.Errorf("clockwise=%v: halo appeared on the opposite side of the dial", clockwise)
		}
	}
}

func TestDrawPathAndDegenerateInputs(t *testing.T) {
	bg := sty.RGB(10, 12, 20)
	tt := ui.NewTester(func() {

		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg)).Draw(func(p *ui.Painter, r ui.Rect) {
			// Degenerate inputs must be safe no-ops.
			light.DrawRect(p, ui.Rect{}, 8, light.Spec{Mode: light.Glow})
			light.DrawLine(p, 10, 10, 10, 10, light.Spec{Mode: light.Sweep})
			light.DrawArc(p, 50, 50, 0, 0, 1, light.Spec{Mode: light.Glow})
			light.DrawArc(p, 50, 50, 20, 1, 1, light.Spec{Mode: light.Glow})
			light.DrawPath(p, nil, light.Spec{Mode: light.Glow})
			light.DrawTipFlare(p, 20, 20, 4, 16, sty.Transparent, 0, true)

			var wave ui.Path
			wave.MoveTo(r.X+10, r.Y+40).LineTo(r.X+60, r.Y+20).LineTo(r.X+110, r.Y+50)
			light.DrawPath(p, &wave, light.Spec{Mode: light.Glow, Dark: true})
			light.DrawPath(p, &wave, light.Spec{Mode: light.Iridescent, Dark: true})
		})
	}, 140, 80)
	tt.SetScale(1)
	if countNonBgPixels(tt.Image(), bg) == 0 {
		t.Fatal("DrawPath drew nothing")
	}
}

func TestSweepDeterministicUnderReduceMotion(t *testing.T) {
	bg := sty.RGB(10, 14, 22)
	tt := ui.NewTester(func() {

		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(16)).Children(func() {
			ui.Box().Style(sty.Width(140), sty.Height(60), sty.Radius(12)).DrawOver(func(p *ui.Painter, r ui.Rect) {
				light.DrawRect(p, r, 12, light.Spec{
					Mode:     light.Sweep,
					Dark:     true,
					Animated: true,
				})
			})
		})
	}, 180, 100)
	tt.SetScale(1)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	first := cloneRGBA(tt.Image())
	tt.Advance(600 * time.Millisecond)
	second := tt.Image()

	if len(first.Pix) != len(second.Pix) {
		t.Fatal("image size changed")
	}
	diffs := 0
	for i := range first.Pix {
		if first.Pix[i] != second.Pix[i] {
			diffs++
		}
	}
	if diffs != 0 {
		t.Errorf("Sweep under ReduceMotion changed %d bytes across 600ms; want 0", diffs)
	}
}

func TestSpecularStaysWithinBoxBounds(t *testing.T) {
	bg := sty.RGB(14, 18, 28)
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(30)).Children(func() {
			ui.Box().Style(sty.Width(120), sty.Height(60), sty.Radius(14), sty.Background(bg)).DrawOver(func(p *ui.Painter, r ui.Rect) {
				light.DrawRect(p, r, 14, light.Spec{
					Mode:      light.Specular,
					Color:     sty.Oklch(0.74, 0.16, 210),
					Secondary: sty.Oklch(0.72, 0.14, 165),
					Dark:      true,
				})
			})
		})
	}, 200, 140)
	tt.SetScale(1)
	img := tt.Image()
	// Sample 6px outside the top-left of the box (x=24, y=24) — Specular must
	// remain restrained on the glass edge with no wide outward bloom.
	c := img.RGBAAt(24, 24)
	if absDiff(c.R, bg.R) > 1 || absDiff(c.G, bg.G) > 1 || absDiff(c.B, bg.B) > 1 {
		t.Errorf("Specular bled outward to (24,24): got %v, want bg %v", c, bg)
	}
	if countNonBgPixels(img, bg) == 0 {
		t.Error("Specular drew 0 pixels on the glass edge")
	}
}

func TestSpecularAngleSpreadAndTintVariations(t *testing.T) {
	bg := sty.RGB(14, 18, 28)
	render := func(spec light.Spec) *image.RGBA {
		tt := ui.NewTester(func() {

			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(20)).Children(func() {
				ui.Box().Style(sty.Width(120), sty.Height(80), sty.Radius(16), sty.Background(bg)).DrawOver(func(p *ui.Painter, r ui.Rect) {
					light.DrawRect(p, r, 16, spec)
				})
			})
		}, 160, 120)
		tt.SetScale(1)
		return cloneRGBA(tt.Image())
	}

	lum := func(img *image.RGBA, x, y int) int {
		c := img.RGBAAt(x, y)
		return int(c.R) + int(c.G) + int(c.B)
	}

	// 1. Angle: -135 (top-left) vs -45 (top-right) should shift brightness across top corners.
	topLeft := render(light.Spec{Mode: light.Specular, Angle: -135, Spread: 24, Dark: true})
	topRight := render(light.Spec{Mode: light.Specular, Angle: -45, Spread: 24, Dark: true})
	if lum(topLeft, 30, 30) <= lum(topRight, 30, 30) {
		t.Errorf("Angle=-135 should be brighter at top-left (30,30): got %d vs %d",
			lum(topLeft, 30, 30), lum(topRight, 30, 30))
	}
	if lum(topRight, 130, 30) <= lum(topLeft, 130, 30) {
		t.Errorf("Angle=-45 should be brighter at top-right (130,30): got %d vs %d",
			lum(topRight, 130, 30), lum(topLeft, 130, 30))
	}

	// 2. Spread: wider Spread (38) should diffuse deeper into the interior than tight Spread (5).
	tight := render(light.Spec{Mode: light.Specular, Angle: -135, Spread: 5, Dark: true})
	wide := render(light.Spec{Mode: light.Specular, Angle: -135, Spread: 38, Dark: true})
	if lum(wide, 42, 42) <= lum(tight, 42, 42) {
		t.Errorf("Spread=38 should diffuse brighter deeper inside (42,42) than Spread=5: got %d vs %d",
			lum(wide, 42, 42), lum(tight, 42, 42))
	}

	// 3. Tint: cyan vs rose should shift R/B channel dominance.
	cyan := render(light.Spec{Mode: light.Specular, Color: sty.RGB(80, 220, 255), Angle: -135, Spread: 26, Dark: true})
	rose := render(light.Spec{Mode: light.Specular, Color: sty.RGB(255, 110, 175), Angle: -135, Spread: 26, Dark: true})
	cCyan := cyan.RGBAAt(28, 28)
	cRose := rose.RGBAAt(28, 28)
	if cCyan.B <= cCyan.R || cRose.R <= cRose.B {
		t.Errorf("tint channels did not reflect cyan (%v) vs rose (%v)", cCyan, cRose)
	}

	// 4. AdaptiveRim: on a pure white backdrop, AdaptiveRim should darken the
	// rim edge slightly for legible contrast instead of washing out.
	renderWhite := func(adaptive bool) *image.RGBA {
		white := sty.RGB(255, 255, 255)
		tt := ui.NewTester(func() {

			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(white), sty.Padding(20)).Children(func() {
				ui.Box().Style(sty.Width(120), sty.Height(80), sty.Radius(16), sty.Background(white)).DrawOver(func(p *ui.Painter, r ui.Rect) {
					light.DrawRect(p, r, 16, light.Spec{
						Mode:        light.Specular,
						Angle:       -135,
						Spread:      16,
						AdaptiveRim: adaptive,
					})
				})
			})
		}, 160, 120)
		tt.SetScale(1)
		return cloneRGBA(tt.Image())
	}
	// Sample the center of the top straight edge (80, 20), clear of the radius-16 corners.
	wPlain := renderWhite(false).RGBAAt(80, 20)
	wAdapt := renderWhite(true).RGBAAt(80, 20)
	if wAdapt.R >= wPlain.R {
		t.Errorf("Specular AdaptiveRim on white backdrop should darken rim: adaptive=%v plain=%v", wAdapt, wPlain)
	}
}

func countNonBgPixels(img *image.RGBA, bg sty.Color) int {
	if img == nil {
		return 0
	}
	b := img.Bounds()
	count := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if absDiff(c.R, bg.R) > 3 || absDiff(c.G, bg.G) > 3 || absDiff(c.B, bg.B) > 3 {
				count++
			}
		}
	}
	return count
}

func absDiff(a, b uint8) int {
	d := int(a) - int(b)
	if d < 0 {
		return -d
	}
	return d
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}
