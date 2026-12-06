package light_test

import (
	"image"
	"math"
	"testing"
	"time"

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
			bg := ui.RGB(238, 242, 248)
			if dark {
				bg = ui.RGB(14, 18, 28)
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Background(bg).Padding(24).Children(func() {
					box := ui.Box(c).Size(180, 96).Radius(16).Background(bg)
					ptr := light.Track(box, mode == light.Pointer)
					box.DrawOver(func(p *ui.Painter, r ui.Rect) {
						light.DrawRect(p, r, 16, light.Spec{
							Mode:     mode,
							Color:    ui.Oklch(0.70, 0.17, 240),
							Dark:     dark,
							Animated: true,
							Pointer:  ptr,
							TipFlare: mode == light.Sweep,
						})
					})
				})
			}, 240, 150)
			tt.SetScale(1)
			if mode == light.Pointer {
				tt.Move(60, 26)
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
	bg := ui.RGB(12, 16, 26)
	modes := []light.Mode{light.Glow, light.Sweep, light.Pointer, light.Iridescent, light.Specular}
	for _, mode := range modes {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Background(bg).Padding(20).Gap(20).Children(func() {
				lineBox := ui.Box(c).Size(200, 16)
				linePtr := light.Track(lineBox, mode == light.Pointer)
				lineBox.Draw(func(p *ui.Painter, r ui.Rect) {
					light.DrawLine(p, r.X, r.Y+r.H/2, r.X+r.W, r.Y+r.H/2, light.Spec{
						Mode:     mode,
						Color:    ui.Oklch(0.72, 0.16, 210),
						Dark:     true,
						Animated: true,
						Pointer:  linePtr,
						TipFlare: true,
					})
				})

				arcBox := ui.Box(c).Size(120, 120)
				arcPtr := light.Track(arcBox, mode == light.Pointer)
				arcBox.Draw(func(p *ui.Painter, r ui.Rect) {
					cx, cy := r.X+r.W/2, r.Y+r.H/2
					light.DrawArcPointer(p, cx, cy, 42, float32(math.Pi*0.75), float32(math.Pi*1.95),
						r.X+arcPtr.X, r.Y+arcPtr.Y, light.Spec{
							Mode:     mode,
							Color:    ui.Oklch(0.68, 0.20, 28),
							Width:    5,
							Dark:     true,
							Animated: true,
							Pointer:  arcPtr,
							TipFlare: true,
						})
				})
			})
		}, 260, 200)
		tt.SetScale(1)
		if mode == light.Pointer {
			tt.Move(100, 28)
		}
		tt.Advance(180 * time.Millisecond)
		if countNonBgPixels(tt.Image(), bg) == 0 {
			t.Errorf("mode=%s drew nothing on line+arc", mode)
		}
	}
}

func TestDrawPathAndDegenerateInputs(t *testing.T) {
	bg := ui.RGB(10, 12, 20)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(bg).Draw(func(p *ui.Painter, r ui.Rect) {
			// Degenerate inputs must be safe no-ops.
			light.DrawRect(p, ui.Rect{}, 8, light.Spec{Mode: light.Glow})
			light.DrawLine(p, 10, 10, 10, 10, light.Spec{Mode: light.Sweep})
			light.DrawArc(p, 50, 50, 0, 0, 1, light.Spec{Mode: light.Glow})
			light.DrawArc(p, 50, 50, 20, 1, 1, light.Spec{Mode: light.Glow})
			light.DrawPath(p, nil, light.Spec{Mode: light.Glow})
			light.DrawTipFlare(p, 20, 20, 4, 16, ui.Transparent, 0, true)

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
	bg := ui.RGB(10, 14, 22)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(bg).Padding(16).Children(func() {
			ui.Box(c).Size(140, 60).Radius(12).DrawOver(func(p *ui.Painter, r ui.Rect) {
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
	bg := ui.RGB(14, 18, 28)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(bg).Padding(30).Children(func() {
			ui.Box(c).Size(120, 60).Radius(14).Background(bg).DrawOver(func(p *ui.Painter, r ui.Rect) {
				light.DrawRect(p, r, 14, light.Spec{
					Mode:      light.Specular,
					Color:     ui.Oklch(0.74, 0.16, 210),
					Secondary: ui.Oklch(0.72, 0.14, 165),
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
	bg := ui.RGB(14, 18, 28)
	render := func(spec light.Spec) *image.RGBA {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Background(bg).Padding(20).Children(func() {
				ui.Box(c).Size(120, 80).Radius(16).Background(bg).DrawOver(func(p *ui.Painter, r ui.Rect) {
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
	cyan := render(light.Spec{Mode: light.Specular, Color: ui.RGB(80, 220, 255), Angle: -135, Spread: 26, Dark: true})
	rose := render(light.Spec{Mode: light.Specular, Color: ui.RGB(255, 110, 175), Angle: -135, Spread: 26, Dark: true})
	cCyan := cyan.RGBAAt(28, 28)
	cRose := rose.RGBAAt(28, 28)
	if cCyan.B <= cCyan.R || cRose.R <= cRose.B {
		t.Errorf("tint channels did not reflect cyan (%v) vs rose (%v)", cCyan, cRose)
	}

	// 4. AdaptiveRim: on a pure white backdrop, AdaptiveRim should darken the
	// rim edge slightly for legible contrast instead of washing out.
	renderWhite := func(adaptive bool) *image.RGBA {
		white := ui.RGB(255, 255, 255)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Background(white).Padding(20).Children(func() {
				ui.Box(c).Size(120, 80).Radius(16).Background(white).DrawOver(func(p *ui.Painter, r ui.Rect) {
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

func countNonBgPixels(img *image.RGBA, bg ui.Color) int {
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
