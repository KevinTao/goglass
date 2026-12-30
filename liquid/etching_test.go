package liquid_test

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

func solidMask(w, h int) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	// A soft-edged horizontal ridge in the middle so vertical gradients are strong.
	cy := float64(h) * 0.5
	for y := 0; y < h; y++ {
		dy := math.Abs(float64(y)-cy) / (float64(h) * 0.22)
		v := math.Max(0, 1-dy*dy)
		a := uint8(math.Round(v * 255))
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: a, G: a, B: a, A: a})
		}
	}
	return ui.NewBitmap(img)
}

func renderEtchedPane(t *testing.T, m liquid.Material) *image.RGBA {
	t.Helper()
	m.SoftwareLens = true
	view := func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, sty.RGB(36, 56, 78), 0)
			m.PaintMaterial(p, ui.Rect{X: 20, Y: 20, W: 160, H: 120}, [4]float32{22, 22, 22, 22})
		})
	}
	tt := ui.NewTester(view, 200, 160)
	defer tt.Close()
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame")
	}
	return img
}

func TestEtchingModesAndPolarity(t *testing.T) {
	mask := solidMask(160, 120)
	base := renderEtchedPane(t, liquid.Material{Style: liquid.Clear, Specular: true})

	wm := renderEtchedPane(t, liquid.Material{
		Style:    liquid.Clear,
		Specular: true,
		Etching: &liquid.Etching{
			Mask:      mask,
			Mode:      liquid.EtchingWatermark,
			Placement: liquid.EtchingFill,
			Opacity:   0.18,
		},
	})
	etched := renderEtchedPane(t, liquid.Material{
		Style:    liquid.Clear,
		Specular: true,
		Etching: &liquid.Etching{
			Mask:       mask,
			Mode:       liquid.EtchingEtched,
			Placement:  liquid.EtchingFill,
			Opacity:    0.16,
			Depth:      1.4,
			Specular:   1.5,
			LightAngle: -90, // light from top
		},
	})
	embossed := renderEtchedPane(t, liquid.Material{
		Style:    liquid.Clear,
		Specular: true,
		Etching: &liquid.Etching{
			Mask:       mask,
			Mode:       liquid.EtchingEmbossed,
			Placement:  liquid.EtchingFill,
			Opacity:    0.16,
			Depth:      1.4,
			Specular:   1.5,
			LightAngle: -90, // light from top
		},
	})

	// Center ridge is at y=80 (pane Y=20, H=120). Watermark should visibly tint center.
	if wm.RGBAAt(100, 80) == base.RGBAAt(100, 80) {
		t.Errorf("watermark did not visibly affect center: base=%v wm=%v", base.RGBAAt(100, 80), wm.RGBAAt(100, 80))
	}

	// Upper slope (y=68) vs lower slope (y=92) should invert brightness between Etched and Embossed.
	etchedDiff := int(etched.RGBAAt(100, 68).B) - int(etched.RGBAAt(100, 92).B)
	embossedDiff := int(embossed.RGBAAt(100, 68).B) - int(embossed.RGBAAt(100, 92).B)
	if etchedDiff*embossedDiff >= 0 {
		t.Errorf("expected Etched and Embossed to have opposite light polarity, got etchedDiff=%d embossedDiff=%d", etchedDiff, embossedDiff)
	}
}

func TestEtchingPointerReveal(t *testing.T) {
	mask := solidMask(160, 120)
	base := renderEtchedPane(t, liquid.Material{Style: liquid.Clear, Specular: true})

	hidden := renderEtchedPane(t, liquid.Material{
		Style:    liquid.Clear,
		Specular: true,
		Etching: &liquid.Etching{
			Mask:          mask,
			Mode:          liquid.EtchingEtched,
			Placement:     liquid.EtchingFill,
			Opacity:       0.20,
			FollowLight:   true,
			PointerReveal: 1.0,
		},
	}.WithPointer(80, 60, 0))

	revealed := renderEtchedPane(t, liquid.Material{
		Style:    liquid.Clear,
		Specular: true,
		Etching: &liquid.Etching{
			Mask:          mask,
			Mode:          liquid.EtchingEtched,
			Placement:     liquid.EtchingFill,
			Opacity:       0.20,
			FollowLight:   true,
			PointerReveal: 1.0,
		},
	}.WithPointer(80, 60, 1))

	if hidden.RGBAAt(100, 80) != base.RGBAAt(100, 80) {
		t.Errorf("PointerReveal=1 with strength=0 should match base: got %v want %v", hidden.RGBAAt(100, 80), base.RGBAAt(100, 80))
	}
	if revealed.RGBAAt(100, 80) == base.RGBAAt(100, 80) {
		t.Errorf("PointerReveal=1 with strength=1 should reveal etching under pointer")
	}
}

func TestEtchingAccessibleBackdrop(t *testing.T) {
	render := func(e *liquid.Etching, prefs ui.Preferences) *image.RGBA {
		m := liquid.Material{Style: liquid.Clear, SoftwareLens: true, Etching: e}
		tt := ui.NewTesterWith(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				stripes(p, r)
				m.PaintMaterial(p, r, [4]float32{})
			})
		}, 96, 80, ui.TesterOptions{Preferences: prefs})
		defer tt.Close()
		return tt.Image()
	}
	mask := image.NewAlpha(image.Rect(0, 0, 96, 80))
	for y := 0; y < 80; y++ {
		for x := 48; x < 96; x++ {
			mask.SetAlpha(x, y, color.Alpha{255})
		}
	}
	e := &liquid.Etching{Mask: ui.NewBitmap(mask), Mode: liquid.EtchingEmbossed, Refraction: 4}
	for _, prefs := range []ui.Preferences{{}, {HighContrast: true}, {ReduceTransparency: true}} {
		base, etched := render(nil, prefs), render(e, prefs)
		if same, want := bytes.Equal(base.Pix, etched.Pix), prefs.HighContrast || prefs.ReduceTransparency; same != want {
			t.Errorf("prefs %+v: identical pixels = %t, want %t", prefs, same, want)
		}
	}
}

func TestEtchingVisibility(t *testing.T) {
	e := &liquid.Etching{Mask: solidMask(160, 120), Opacity: .2, Color: sty.RGB(255, 255, 255)}
	m := liquid.Material{Etching: e}
	red := func(m liquid.Material) int { return int(renderEtchedPane(t, m).RGBAAt(100, 80).R) }
	base := red(liquid.Material{})
	full := red(m) - base
	e.Color = e.Color.Alpha(.5)
	if half := red(m) - base; full < 10 || math.Abs(float64(half*2-full)) > 2 {
		t.Errorf("expected half-strength watermark, full %d half %d", full, half)
	}
	e.Mode, e.Roughness, e.PointerReveal = liquid.EtchingEtched, 1, 1
	bright := red(m.WithPointer(80, 60, 1)) - base
	if dim := red(m.WithPointer(80, 60, .01)) - base; dim > 2 || bright < 5 {
		t.Errorf("frost should fade with pointer strength: bright %d dim %d", bright, dim)
	}
}

func BenchmarkEtching(b *testing.B) {
	mask := solidMask(160, 120)
	for _, mode := range []liquid.EtchingMode{liquid.EtchingWatermark, liquid.EtchingEtched} {
		b.Run(mode.String(), func(b *testing.B) {
			m := liquid.Material{SoftwareLens: true, Etching: &liquid.Etching{Mask: mask, Mode: mode, Placement: liquid.EtchingBottom}}
			tt := ui.NewTester(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Material(m)
			}, 160, 120)
			defer tt.Close()
			for b.Loop() {
				tt.Image()
			}
		})
	}
}

func TestEtchingMaskChannelsAndPlacement(t *testing.T) {
	gray := image.NewGray(image.Rect(0, 0, 16, 16))
	alpha := image.NewAlpha(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := 8; x < 16; x++ {
			gray.SetGray(x, y, color.Gray{255})
			alpha.SetAlpha(x, y, color.Alpha{255})
		}
	}
	e := &liquid.Etching{Mask: ui.NewBitmap(gray), UseLuminance: true, Opacity: .5, Color: sty.RGB(255, 255, 255)}
	m := liquid.Material{Etching: e}
	base := renderEtchedPane(t, liquid.Material{})
	img := renderEtchedPane(t, m)
	if img.RGBAAt(65, 80) != base.RGBAAt(65, 80) || img.RGBAAt(135, 80) == base.RGBAAt(135, 80) {
		t.Fatal("only the white half of an opaque grayscale mask should tint the pane")
	}
	e.Mask, e.UseLuminance = ui.NewBitmap(alpha), false
	if other := renderEtchedPane(t, m); !bytes.Equal(img.Pix, other.Pix) {
		t.Error("equivalent grayscale and alpha masks rendered differently")
	}
	for _, tc := range []struct {
		placement       liquid.EtchingPlacement
		inside, outside image.Point
	}{
		{liquid.EtchingCenter, image.Pt(118, 80), image.Pt(155, 80)},
		{liquid.EtchingTopRight, image.Pt(164, 49), image.Pt(118, 80)},
		{liquid.EtchingEdges, image.Pt(132, 28), image.Pt(132, 80)},
		{liquid.EtchingBottom, image.Pt(118, 123), image.Pt(118, 60)},
	} {
		e.Placement, e.Scale = tc.placement, 1
		if e.Placement == liquid.EtchingBottom {
			e.Scale = .4
		}
		frame := renderEtchedPane(t, m)
		changed := func(p image.Point) bool { return frame.RGBAAt(p.X, p.Y) != base.RGBAAt(p.X, p.Y) }
		if !changed(tc.inside) || changed(tc.outside) {
			t.Errorf("%s: wrong mask bounds", tc.placement)
		}
	}
}
