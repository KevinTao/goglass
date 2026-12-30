package lifted

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

func TestSharedAsphericLens(t *testing.T) {
	base := liquid.Material{Style: liquid.Regular, Nested: true, SoftwareLens: true, Magnify: 1.2,
		BezelProfile: liquid.BezelConcave, Refraction: 1}
	for _, lift := range []float32{0, .5, 1} {
		m := Lens(base, lift)
		if m.Style != liquid.Clear || m.Nested || !m.SoftwareLens || m.BezelProfile != liquid.BezelAspheric ||
			m.Magnify != 1-.04*lift || m.Dispersion != .42*lift || m.OpticalGap != 3*lift {
			t.Fatalf("unexpected raised lens at lift %v: %+v", lift, m)
		}
	}
	// Check the rim at the smaller thumb size, the thickness limit and
	// a two-line tab. Neither the resting material nor the orientation
	// should change the fully raised ray.
	theta := math.Atan(2)
	g := theta - math.Asin(math.Sin(theta)/1.5)
	a := math.Asin(1.5 * math.Sin(g))
	for _, h := range []float32{24, 32, 40, 65.6} {
		thickness := .55 * min(h, 32)
		shift := float32(float64(thickness)*math.Tan(g) + 3*math.Tan(a))
		for _, opt := range []liquid.ResolvedOptics{
			Lens(nil, 1).ResolveOptics(109.6, h, false),
			Lens(base, 1).ResolveOptics(h, 109.6, true),
		} {
			if absDiff(opt.Bezel, h*.20) > .001 || opt.EdgeThickness != thickness ||
				absDiff(opt.Refraction, shift) > .001 || opt.OpticalGap != 3 {
				t.Fatalf("unexpected optics at short side %.1f: %+v", h, opt)
			}
		}
	}
}

// A full-height stacked tab used to project the icon and label a second
// time, upside down at the opposite ends of the vertical cross-section.
func TestStackedTabKeepsInkOutOfRim(t *testing.T) {
	for _, full := range []bool{false, true} {
		tt := ui.NewTester(func() {
			ui.Box().Style(sty.Width(110), sty.Height(66)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, sty.RGB(240, 240, 240), 0)
				for _, y := range []float32{16, 40} {
					p.Fill(ui.Rect{X: 40, Y: y, W: 30, H: 10}, sty.RGB(12, 12, 12), 0)
				}
				paintLens(p, r, [4]float32{33, 33, 33, 33}, liquid.Material{SoftwareLens: full}, 1, sty.Transparent, true)
			})
		}, 110, 66)
		tt.SetScale(2)
		img := tt.Image()
		for y := range 24 {
			if img.RGBAAt(110, y).G < 150 || img.RGBAAt(110, 131-y).G < 150 {
				t.Errorf("full=%v: duplicate ink at rim depth %d px", full, y)
				break
			}
		}
		if img.RGBAAt(110, 42).G > 100 || img.RGBAAt(110, 90).G > 100 {
			t.Errorf("full=%v: original ink missing", full)
		}
		tt.Close()
	}
}

// Match the old strip's visible tray intersection on both edges without
// prescribing the colour of a particular device pixel or specular rim.
func TestStripTrayRefraction(t *testing.T) {
	const scale = 4
	for _, full := range []bool{false, true} {
		for _, size := range []struct{ height, tray int }{{66, 46}, {44, 32}} {
			h := size.height
			inset := (h - size.tray) / 2
			tt := ui.NewTester(func() {
				ui.Box().Style(sty.Width(110), sty.Height(h)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, sty.RGB(12, 12, 12), 0)
					p.Fill(ui.Rect{Y: float32(inset), W: r.W, H: float32(size.tray)}, sty.RGB(240, 240, 240), 0)
					radius := r.H / 2
					paintLens(p, r, [4]float32{radius, radius, radius, radius}, liquid.Material{SoftwareLens: full}, 1, sty.Transparent, true)
				})
			}, 110, float32(h))
			tt.SetScale(scale)
			img := tt.Image()
			for _, top := range []bool{true, false} {
				// Skip the outer specular stroke. The page should remain
				// visible up to the single transition into the tray.
				crossing := -1
				for depth := scale; depth < h*scale/2; depth++ {
					y := depth
					if !top {
						y = h*scale - 1 - depth
					}
					if img.RGBAAt(55*scale, y).G >= 128 {
						if crossing < 0 {
							crossing = depth
						}
					} else if crossing >= 0 {
						t.Errorf("height=%d full=%t top=%t: duplicate boundary at pixel %d", h, full, top, depth)
						break
					}
				}
				shift := float32(crossing)/scale - float32(inset)
				if shift < .5 || shift > 2 {
					t.Errorf("height=%d full=%t top=%t: tray moved %.2f DIP, want 0.5–2", h, full, top, shift)
				}
			}
			tt.Close()
		}
	}
}

func TestFirstStripGeometry(t *testing.T) {
	for _, width := range []float32{56, 84, 128, 210} {
		slot := ui.Rect{X: 60, Y: 3, W: width, H: 40}
		for _, lift := range []float32{0, .5, 1} {
			box := StripBox(ui.Rect{W: 300, H: 46}, nil, slot, 0, lift, lift, true)
			margin := 12.8 * lift
			if absDiff(box.W, width+2*margin) > .001 || absDiff(box.H, slot.H+2*margin) > .001 ||
				absDiff(box.X, slot.X-margin) > .001 || absDiff(box.Y, slot.Y-margin) > .001 {
				t.Fatalf("uneven lift of %v at %v: %v", slot, lift, box)
			}
		}
	}
	if LabelZoom(84) != .05 {
		t.Fatal("full label scale should be 1.05")
	}
}

// TestLiftedLensChromaticDispersion verifies that lifted aspheric lenses split
// red and blue channels across high-contrast edges at the curved bezel on both
// full (GPU) and simplified (software) shader paths.
func TestLiftedLensChromaticDispersion(t *testing.T) {
	for _, full := range []bool{false, true} {
		for _, thin := range []bool{false, true} {
			tt := ui.NewTester(func() {
				ui.Box().Style(sty.Width(110), sty.Height(48)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, sty.RGB(18, 18, 22), 0)
					edgeY := float32(12)
					if thin {
						edgeY = 6
					}
					p.Fill(ui.Rect{Y: edgeY, W: r.W, H: r.H - 2*edgeY}, sty.RGB(242, 242, 246), 0)
					radius := r.H / 2
					paintLens(p, r, [4]float32{radius, radius, radius, radius}, liquid.Material{SoftwareLens: full}, 1, sty.Transparent, thin)
				})
			}, 110, 48)
			tt.SetScale(2)
			img := tt.Image()
			maxSplit := 0
			for y := 2; y < 30; y++ {
				px := img.RGBAAt(110, y)
				d := int(px.R) - int(px.B)
				if d < 0 {
					d = -d
				}
				if d > maxSplit {
					maxSplit = d
				}
			}
			tt.Close()
			if maxSplit < 12 {
				t.Errorf("full=%v thin=%v: max |R-B| at bezel = %d; want >= 12 for visible chromatic dispersion", full, thin, maxSplit)
			}
		}
	}
}

// TestCausticShadowProjectsLuminousInnerBand verifies that FloatingShadow
// projects a soft dark penumbra outside the lens contour while focusing a
// brighter luminous caustic arc inside the lower projected footprint.
func TestCausticShadowProjectsLuminousInnerBand(t *testing.T) {
	const bgVal = 140
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(140), sty.Height(80)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, sty.RGB(bgVal, bgVal, bgVal), 0)
			box := ui.Rect{X: 24, Y: 20, W: 92, H: 36}
			FloatingShadow(p, box, [4]float32{18, 18, 18, 18}, sty.RGB(0, 0, 0).Alpha(0.55), 1, OpticalGap)
		})
	}, 140, 80)
	defer tt.Close()
	tt.SetScale(2)
	img := tt.Image()

	// Sample vertical centerline (x = 70 DIP -> 140 px):
	// Outer penumbra just below the projected bottom edge should darken the backdrop,
	// while the inner focal caustic band should brighten it above bgVal.
	minOuter := 255
	maxInner := 0
	for yDIP := 42; yDIP < 66; yDIP++ {
		px := img.RGBAAt(140, yDIP*2)
		lum := int(px.G)
		if yDIP >= 44 && yDIP <= 54 {
			if lum > maxInner {
				maxInner = lum
			}
		}
		if yDIP >= 59 && yDIP <= 64 {
			if lum < minOuter {
				minOuter = lum
			}
		}
	}
	if maxInner <= bgVal+6 {
		t.Errorf("inner caustic band max luminance = %d, want > %d (luminous focal highlight)", maxInner, bgVal+6)
	}
	if minOuter >= bgVal-3 {
		t.Errorf("outer penumbra min luminance = %d, want < %d (soft rim shadow)", minOuter, bgVal-3)
	}
}
