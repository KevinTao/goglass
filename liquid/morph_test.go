package liquid_test

import (
	"fmt"
	"image"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

func TestMorphRimContinuityAtSeparation(t *testing.T) {
	for _, scale := range []int{1, 2} {
		for _, dark := range []bool{false, true} {
			for _, specular := range []bool{false, true} {
				name := fmt.Sprintf("%dx/dark=%t/specular=%t", scale, dark, specular)
				t.Run(name, func(t *testing.T) {
					m := liquid.Morph{
						Material:      liquid.Material{Style: liquid.Regular, Refraction: 38, Bezel: 18, Specular: specular, SoftwareLens: true},
						From:          ui.Rect{X: 70, Y: 20, W: 80, H: 32},
						FromRadii:     [4]float32{16, 16, 16, 16},
						To:            ui.Rect{X: 30, Y: 62, W: 160, H: 90},
						ToRadii:       [4]float32{18, 18, 18, 18},
						Merge:         0.26,
						ExcludeAnchor: true,
						Dispersion:    0.18,
					}
					tt := ui.NewTesterWith(func() {

						ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
							p.Fill(r, sty.RGB(20, 20, 24), 0)
							m.Paint(p)
						})
					}, 220, 180, ui.TesterOptions{Dark: dark})
					tt.SetScale(float32(scale))
					samples := []struct {
						name       string
						x, y, diff int
					}{
						{"bottom", 110 * scale, 152*scale - 1, 2},
						{"left", 30 * scale, 107 * scale, 2},
						{"right", 190*scale - 1, 107 * scale, 2},
						{"center", 110 * scale, 107 * scale, 0},
					}
					for _, merge := range []float32{0.24, 0.26} {
						before := tt.Image()
						m.Merge = merge
						tt.Frame()
						after := tt.Image()
						for _, p := range samples {
							a, b := before.RGBAAt(p.x, p.y), after.RGBAAt(p.x, p.y)
							for _, c := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
								if delta := int(c[0]) - int(c[1]); delta < -p.diff || delta > p.diff {
									t.Errorf("merge %.2f, %s: %v → %v exceeds delta %d", merge, p.name, a, b, p.diff)
									break
								}
							}
						}
					}
				})
			}
		}
	}
}

func renderMorph(t *testing.T, merge, anchorAlpha float32, softwareLens bool) *image.RGBA {
	t.Helper()
	return renderMorphFrame(t, liquid.Morph{
		Material: liquid.Material{
			Style:        liquid.Regular,
			Tint:         sty.RGBA(40, 120, 255, 180),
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
	tt := ui.NewTester(func() {

		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, sty.RGB(20, 20, 24), 0)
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
					Tint:         sty.RGBA(40, 120, 255, 220),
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
					Tint:         sty.RGBA(40, 120, 255, 220),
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

// TestMorphGroupBlendUsesFacingWidth verifies GroupBlend swaps the localized
// liquid bridge for the broad Liquidum GlassGroup union: across a parallel
// 22 DIP gap the blend reaches most of the 180 DIP panel's facing edge instead
// of narrowing to a center neck. It also exercises the forced shader path on
// a software painter (SoftwareLens remains false).
func TestMorphGroupBlendUsesFacingWidth(t *testing.T) {
	m := liquid.Morph{
		Material:      liquid.Material{Style: liquid.Regular, Tint: sty.RGBA(40, 120, 255, 220)},
		From:          ui.Rect{X: 24, Y: 18, W: 152, H: 34},
		FromRadii:     [4]float32{12, 12, 12, 12},
		To:            ui.Rect{X: 14, Y: 74, W: 180, H: 70},
		ToRadii:       [4]float32{12, 12, 12, 12},
		Direction:     ui.Point{Y: 1},
		ExcludeAnchor: true,
		Merge:         72,
	}
	span := func(img *image.RGBA) int {
		n := 0
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.RGBAAt(x, 63).B > 64 {
				n++
			}
		}
		return n
	}
	bridge := renderMorphFrame(t, m)
	m.GroupBlend = true
	group := renderMorphFrame(t, m)

	if got := span(bridge); got >= 65 {
		t.Fatalf("default bridge should stay localized, got %d DIP", got)
	}
	if got := span(group); got < 150 || got > 180 {
		t.Fatalf("GroupBlend should span the facing edge (150..180 DIP), got %d", got)
	}
	if got := group.RGBAAt(100, 46); got.B > 35 {
		t.Fatalf("GroupBlend covered the excluded anchor interior: %v", got)
	}
}

func TestTrioIndependentBridges(t *testing.T) {
	// Each half of the group should match the corresponding two-pane
	// Morph, including its tint, even when only one end is connected.
	mat := liquid.Material{Style: liquid.Regular, Bezel: 12, Refraction: 16, Specular: true, SoftwareLens: true}
	radii := [4]float32{17, 17, 17, 17}
	panes := [3]liquid.Pane{
		{Box: ui.Rect{X: 12, Y: 12, W: 34, H: 34}, Radii: radii, Tint: sty.RGB(210, 60, 40)},
		{Box: ui.Rect{X: 51, Y: 12, W: 60, H: 34}, Radii: radii, Tint: sty.RGB(190, 190, 190)},
		{Box: ui.Rect{X: 116, Y: 12, W: 34, H: 34}, Radii: radii, Tint: sty.RGB(40, 100, 210)},
	}
	render := func(paint func(*ui.Painter)) *image.RGBA {
		tt := ui.NewTester(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, sty.RGB(40, 50, 60), 0)
				paint(p)
			})
		}, 162, 58)
		defer tt.Close()
		tt.SetScale(1)
		return tt.Image()
	}
	for _, group := range []bool{true, false} {
		merge := [2]float32{0, 16}
		trio := render(func(p *ui.Painter) { liquid.PaintTrio(p, mat, panes, merge, true, group) })
		for i, end := range []liquid.Pane{panes[0], panes[2]} {
			pair := render(func(p *ui.Painter) {
				m := mat
				m.Tint = panes[1].Tint
				liquid.Morph{Material: m, From: end.Box, FromRadii: radii, FromEllipse: true, FromTint: &end.Tint,
					To: panes[1].Box, ToRadii: radii, AnchorAlpha: 1, GroupBlend: group, Merge: merge[i]}.Paint(p)
			})
			for _, x := range []int{29, 48, 66, 80} {
				if i == 1 {
					x = 161 - x
				}
				for _, y := range []int{18, 28, 34} {
					got, want := trio.RGBAAt(x, y), pair.RGBAAt(x, y)
					if got != want {
						t.Fatalf("group=%t, (%d,%d): trio %v, pair %v", group, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestMorphDispersionSplitsBezelAndMeniscus(t *testing.T) {
	render := func(disp float32) *image.RGBA {
		tt := ui.NewTester(func() {
			ui.Box().Style(sty.Width(180), sty.Height(100)).Draw(func(p *ui.Painter, r ui.Rect) {
				// High-contrast vertical stripe edge crossing the meniscus bridge.
				p.Fill(r, sty.RGB(18, 18, 22), 0)
				p.Fill(ui.Rect{X: 0, Y: 48, W: r.W, H: r.H - 48}, sty.RGB(242, 242, 246), 0)
				liquid.Morph{
					Material: liquid.Material{
						Style:        liquid.Clear,
						Refraction:   30,
						Bezel:        16,
						Specular:     true,
						SoftwareLens: true,
					},
					From:        ui.Rect{X: 24, Y: 28, W: 56, H: 44},
					FromRadii:   [4]float32{22, 22, 22, 22},
					To:          ui.Rect{X: 88, Y: 28, W: 68, H: 44},
					ToRadii:     [4]float32{22, 22, 22, 22},
					Merge:       18,
					AnchorAlpha: 1,
					Dispersion:  disp,
					GroupBlend:  true,
				}.Paint(p)
			})
		}, 180, 100)
		defer tt.Close()
		tt.SetScale(1)
		return tt.Image()
	}

	off := render(0)
	on := render(0.45)

	maxSplitOff, maxSplitOn := 0, 0
	for y := 28; y < 72; y++ {
		for x := 24; x < 156; x++ {
			a, b := off.RGBAAt(x, y), on.RGBAAt(x, y)
			da := int(a.R) - int(a.B)
			if da < 0 {
				da = -da
			}
			db := int(b.R) - int(b.B)
			if db < 0 {
				db = -db
			}
			if da > maxSplitOff {
				maxSplitOff = da
			}
			if db > maxSplitOn {
				maxSplitOn = db
			}
		}
	}
	if maxSplitOn < 16 {
		t.Fatalf("morph Dispersion=0.45 max |R-B| = %d; want >= 16", maxSplitOn)
	}
	if maxSplitOn <= maxSplitOff+10 {
		t.Fatalf("morph Dispersion=0.45 (%d) did not exceed disabled (%d) sufficiently", maxSplitOn, maxSplitOff)
	}
}

func TestTrioCrossingCenterline(t *testing.T) {
	// Both ends are above the center, with their horizontal order reversed.
	// Neither should be cropped by the old left/right split.
	radii := [4]float32{15, 15, 15, 15}
	panes := [3]liquid.Pane{
		{Box: ui.Rect{X: 62, Y: 10, W: 30, H: 30}, Radii: radii, Tint: sty.RGB(240, 30, 30)},
		{Box: ui.Rect{X: 45, Y: 40, W: 30, H: 30}, Radii: radii, Tint: sty.RGB(30, 230, 30)},
		{Box: ui.Rect{X: 28, Y: 10, W: 30, H: 30}, Radii: radii, Tint: sty.RGB(30, 30, 240)},
	}
	render := func(joins [2]float32) *image.RGBA {
		tt := ui.NewTester(func() {
			ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, sty.RGB(22, 22, 22), 0)
				liquid.PaintTrio(p, liquid.Material{Style: liquid.Clear, Bezel: 8, SoftwareLens: true}, panes, joins, true, true)
			})
		}, 120, 80)
		defer tt.Close()
		tt.SetScale(1)
		return tt.Image()
	}
	joined := render([2]float32{18, 18})
	left, right := joined.RGBAAt(43, 25), joined.RGBAAt(77, 25)
	if left.B <= left.R || right.R <= right.B {
		t.Fatalf("end tints lost after crossing: %v %v", left, right)
	}
	separate := render([2]float32{18, 0})
	if a, b := joined.RGBAAt(60, 25), separate.RGBAAt(60, 25); a.R <= b.R+15 || a.B <= b.B+15 {
		t.Fatalf("outer bridge: joined %v, separate %v", a, b)
	}
	for _, x := range []int{51, 68} {
		if c := joined.RGBAAt(x, 40); c.G <= 32 {
			t.Errorf("gap in center connection at x=%d: %v", x, c)
		}
	}
}
