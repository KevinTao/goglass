package lifted

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

func TestFirstProfile(t *testing.T) {
	base := liquid.Material{Style: liquid.Regular, Nested: true, SoftwareLens: true, Magnify: 1.2}
	for _, lift := range []float32{0, .5, 1} {
		m := Lens(base, lift)
		if m.Style != liquid.Clear || m.Nested || !m.SoftwareLens || m.BezelProfile != liquid.BezelCircle ||
			m.Magnify != 1-.04*lift || m.Dispersion != .32*lift || m.OpticalGap != 3*lift {
			t.Fatalf("unexpected First profile at lift %v: %+v", lift, m)
		}
	}
	for _, h := range []float32{24, 40, 65.6} {
		opt := Lens(nil, 1).ResolveOptics(109.6, h, false)
		if absDiff(opt.Bezel, h*.20) > .001 || absDiff(opt.Refraction, h*.16) > .001 || opt.OpticalGap != 3 {
			t.Fatalf("unexpected optics at height %.1f: %+v", h, opt)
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
