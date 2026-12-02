package liquid_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

func renderMorph(t *testing.T, merge, anchorAlpha float32, softwareLens bool) *image.RGBA {
	t.Helper()
	return renderMorphFrame(t, liquid.Morph{
		Material: liquid.Material{
			Style:        liquid.Regular,
			Tint:         ui.RGBA(40, 120, 255, 180),
			Refraction:   30,
			Bezel:        16,
			Specular:     true,
			SoftwareLens: softwareLens,
		},
		From:        ui.Rect{X: 70, Y: 20, W: 80, H: 32},
		FromRadii:   [4]float32{16, 16, 16, 16},
		To:          ui.Rect{X: 30, Y: 62, W: 160, H: 90},
		ToRadii:     [4]float32{18, 18, 18, 18},
		Merge:       merge,
		AnchorAlpha: anchorAlpha,
	})
}

func renderMorphFrame(t *testing.T, m liquid.Morph) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, ui.RGB(20, 20, 24), 0)
			m.Paint(p)
		})
	}, 220, 180)
	tt.SetScale(1)
	img := tt.Image()
	if img == nil {
		t.Fatal("no frame rendered")
	}
	return img
}

func TestMorphRootMatchesFacingEdge(t *testing.T) {
	for _, tc := range []struct {
		name       string
		horizontal bool
		lens       bool
	}{
		{name: "vertical/lens", lens: true},
		{name: "vertical/software"},
		{name: "horizontal/lens", horizontal: true, lens: true},
		{name: "horizontal/software", horizontal: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := liquid.Morph{
				Material: liquid.Material{
					Style:        liquid.Regular,
					Tint:         ui.RGBA(40, 120, 255, 220),
					SoftwareLens: tc.lens,
				},
				From:          ui.Rect{X: 32, Y: 20, W: 136, H: 34},
				To:            ui.Rect{X: 80, Y: 51, W: 40, H: 44},
				ToRadii:       [4]float32{20, 20, 20, 20},
				Direction:     ui.Point{Y: 1},
				ExcludeAnchor: true,
				Merge:         48,
				RootSpread:    1,
			}
			if tc.horizontal {
				m.From = ui.Rect{X: 20, Y: 32, W: 34, H: 136}
				m.To = ui.Rect{X: 51, Y: 80, W: 44, H: 40}
				m.Direction = ui.Point{X: 1}
			}
			full := renderMorphFrame(t, m)
			m.RootSpread = 0
			localized := renderMorphFrame(t, m)
			crossSection := func(img *image.RGBA, along int) int {
				n := 0
				for across := 0; across < 180; across++ {
					x, y := across, along
					if tc.horizontal {
						x, y = along, across
					}
					if img.RGBAAt(x, y).B > 64 {
						n++
					}
				}
				return n
			}
			atEdge := crossSection(full, 54)
			if atEdge < 132 || atEdge > 138 {
				t.Errorf("root spans %d DIP at the facing edge, want approximately 136", atEdge)
			}
			if next := crossSection(full, 65); next >= atEdge-12 {
				t.Errorf("expected the bridge to narrow below its root, got %d and %d DIP", atEdge, next)
			}
			if next := crossSection(localized, 54); next >= atEdge/2 {
				t.Errorf("expected the wide root to release, got %d DIP", next)
			}

			m.RootSpread = 1
			m.FromRadii = [4]float32{12, 12, 12, 12}
			rounded := renderMorphFrame(t, m)
			atRoundedEdge := crossSection(rounded, 54)
			if atRoundedEdge <= crossSection(localized, 54) || atRoundedEdge >= atEdge {
				t.Errorf("expected rounded shoulders to taper by the facing edge, got %d DIP", atRoundedEdge)
			}
			if tip := crossSection(rounded, 65); tip >= atRoundedEdge {
				t.Errorf("expected the taper to continue below the rounded edge, got %d DIP", tip)
			}
		})
	}
}

func TestMorphNeckNarrowsAndRecoilsBetweenParallelEdges(t *testing.T) {
	for _, tc := range []struct {
		name         string
		softwareLens bool
	}{
		{name: "lens", softwareLens: true},
		{name: "software"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := liquid.Morph{
				Material: liquid.Material{
					Style:        liquid.Regular,
					Tint:         ui.RGBA(40, 120, 255, 220),
					SoftwareLens: tc.softwareLens,
				},
				From:          ui.Rect{X: 24, Y: 18, W: 152, H: 34},
				FromRadii:     [4]float32{12, 12, 12, 12},
				To:            ui.Rect{X: 14, Y: 74, W: 180, H: 70},
				ToRadii:       [4]float32{12, 12, 12, 12},
				Direction:     ui.Point{Y: 1},
				ExcludeAnchor: true,
				Merge:         72,
			}
			wide := renderMorphFrame(t, m)
			m.Merge = 48
			narrow := renderMorphFrame(t, m)

			// At the 22 DIP gap's midpoint, both frames still have a neck.
			// Lower adhesion should shrink its width while leaving its center.
			span := func(img *image.RGBA) int {
				n := 0
				for x := 0; x < img.Bounds().Dx(); x++ {
					if img.RGBAAt(x, 63).B > 64 {
						n++
					}
				}
				return n
			}
			if wideSpan, narrowSpan := span(wide), span(narrow); narrowSpan == 0 || narrowSpan >= wideSpan || wideSpan >= 65 {
				t.Errorf("expected a localized neck that narrows before separating, got widths %d and %d", wideSpan, narrowSpan)
			}
			if got := wide.RGBAAt(100, 46); got.B > 35 {
				t.Errorf("anchor interior was covered by the tinted neck: %v", got)
			}

			m.Merge = 41
			pinched := renderMorphFrame(t, m)
			m.Merge = 29
			recoiled := renderMorphFrame(t, m)
			if gap := span(pinched); gap != 0 {
				t.Errorf("expected a clear midpoint after pinch-off, got width %d", gap)
			}
			for _, y := range []int{54, 71} {
				if tip := pinched.RGBAAt(100, y); tip.B <= 64 {
					t.Errorf("expected a visible tip at y=%d after pinch-off, got %v", y, tip)
				}
				if tip := recoiled.RGBAAt(100, y); tip.B > 35 {
					t.Errorf("expected the tip at y=%d to retract, got %v", y, tip)
				}
			}

			m.Merge = 41
			m.NeckBias = 0.65
			biased := renderMorphFrame(t, m)
			reach := func(img *image.RGBA, edge, step int) int {
				n := 0
				for y := edge; y >= 52 && y < 74 && img.RGBAAt(100, y).B > 64; y += step {
					n++
				}
				return n
			}
			from, to := reach(pinched, 52, 1), reach(pinched, 73, -1)
			biasedFrom, biasedTo := reach(biased, 52, 1), reach(biased, 73, -1)
			if biasedFrom >= from || biasedTo <= to {
				t.Errorf("expected bias to shorten the anchor tip and lengthen the panel tail, got (%d, %d) from (%d, %d)", biasedFrom, biasedTo, from, to)
			}
		})
	}
}

// TestMorphLiquidBridgeFormsAndSnaps verifies that a positive Merge radius
// creates a continuous liquid bridge in the 10 DIP gap between From and To,
// and that Merge=0 with AnchorAlpha=0 leaves the gap completely clear.
func TestMorphLiquidBridgeFormsAndSnaps(t *testing.T) {
	// Gap between From (y=20..52) and To (y=62..152) is y=53..61 along x=110.
	merged := renderMorph(t, 32, 1.0, true)
	separated := renderMorph(t, 0, 0.0, true)

	midMerged := merged.RGBAAt(110, 57)
	midSep := separated.RGBAAt(110, 57)

	// Background is RGB(20, 20, 24). When separated, the gap should stay
	// untouched background; when merged, the tinted blue glass bridge must
	// visibly paint the gap.
	if midSep.B > 35 {
		t.Errorf("expected clear background in gap when separated, got %v", midSep)
	}
	if midMerged.B <= midSep.B+30 {
		t.Errorf("expected liquid bridge in gap when merged: merged=%v separated=%v", midMerged, midSep)
	}
}

// TestMorphSoftwarePath verifies the fast software fallback renders cleanly
// both while merged and when separated.
func TestMorphSoftwarePath(t *testing.T) {
	merged := renderMorph(t, 32, 1.0, false)
	separated := renderMorph(t, 0, 0.0, false)

	midMerged := merged.RGBAAt(110, 57)
	midSep := separated.RGBAAt(110, 57)
	if midMerged.B <= midSep.B+20 {
		t.Errorf("expected software bridge in gap when merged: merged=%v separated=%v", midMerged, midSep)
	}
}
