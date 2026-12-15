package lifted_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/liquid"
)

// paintPlacement runs view in a Tester and calls check with the placement of
// box in host's local coordinates while the frame paints. It fails the test if
// the host's DrawOver callback did not run.
func paintPlacement(t *testing.T, sizeW, sizeH int, view func(c *ui.Context, setHost func(ui.Element, ui.Rect))) {
	t.Helper()
	var host ui.Element
	var box ui.Rect
	called := false
	var failure string
	tt := ui.NewTester(func(c *ui.Context) {
		view(c, func(h ui.Element, b ui.Rect) {
			host, box = h, b
			h.DrawOver(func(p *ui.Painter, _ ui.Rect) {
				place, ok := lifted.PlacementOf(host, box)
				if !ok {
					failure = "PlacementOf returned ok=false"
					called = true
					return
				}
				pts := [][2]float32{
					{box.X, box.Y},
					{box.X + box.W, box.Y},
					{box.X, box.Y + box.H},
					{box.X + box.W, box.Y + box.H},
					{box.X + box.W/2, box.Y + box.H/2},
				}
				for _, pt := range pts {
					wantX, wantY := host.LocalToWindow(pt[0], pt[1])
					gotX, gotY := place.Point(pt[0], pt[1])
					if math.Abs(float64(gotX-wantX)) > 0.02 || math.Abs(float64(gotY-wantY)) > 0.02 {
						failure = fmt.Sprintf("point %v mapped to (%.3f,%.3f), LocalToWindow says (%.3f,%.3f)",
							pt, gotX, gotY, wantX, wantY)
						break
					}
				}
				cx, cy := host.LocalToWindow(box.X+box.W/2, box.Y+box.H/2)
				if math.Abs(float64(place.CenterX-cx)) > 0.02 || math.Abs(float64(place.CenterY-cy)) > 0.02 {
					failure = fmt.Sprintf("centre = (%.3f,%.3f), LocalToWindow says (%.3f,%.3f)",
						place.CenterX, place.CenterY, cx, cy)
				}
				called = true
			})
		})
	}, sizeW, sizeH)
	tt.Frame()
	if !called {
		t.Fatal("host DrawOver callback did not run; placement was not checked")
	}
	if failure != "" {
		t.Fatal(failure)
	}
}

// TestPlacementTracksTranslationScaleRotationAndShear checks that the shared
// placement maps a lens box exactly where its host's own transform puts it,
// including the non-axis-aligned cases the old two-corner mapping could not
// represent.
func TestPlacementTracksTranslationScaleRotationAndShear(t *testing.T) {
	cases := []struct {
		name string
		tr   ui.Transform
	}{
		{"translation", ui.Translation(37, -11)},
		{"uniform scale", ui.Scaling(1.5, 1.5)},
		{"non-uniform scale", ui.Scaling(1.25, 0.8)},
		{"rotation", ui.Rotation(17)},
		{"skew", ui.Skewing(12, -8)},
		{"translate-scale-rotate-skew",
			ui.Translation(13, 7).Then(ui.Scaling(1.1, 0.9)).Then(ui.Rotation(-11)).Then(ui.Skewing(7, 3))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			box := ui.Rect{X: 8, Y: 5, W: 62, H: 28}
			paintPlacement(t, 360, 220, func(c *ui.Context, setHost func(ui.Element, ui.Rect)) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					ui.Box(c).Size(240, 96).Transform(tc.tr).Children(func() {
						host := ui.Box(c).Size(120, 40)
						setHost(host, box)
					})
				})
			})
		})
	}
}

// TestPlacementUsesPaintTimeCoordinates drives a parent transform at a fixed
// step on every frame. A placement read during the build would lag one frame
// (the old bug); the overlay's paint-time placement must be the current one.
func TestPlacementUsesPaintTimeCoordinates(t *testing.T) {
	const step = float32(10)
	builtX := float32(0)
	paintX := float32(0)
	frame := 0
	view := func(c *ui.Context, setHost func(ui.Element, ui.Rect)) {
		frame++
		offset := float32(frame) * step
		ui.Column(c).Fill().Padding(20).Children(func() {
			ui.Box(c).Size(240, 40).Transform(ui.Translation(offset, 0)).Children(func() {
				host := ui.Box(c).Size(120, 32)
				if frame > 1 {
					// Sample the centre of the box the placement is checked
					// against: X=10 W=80 → 50, Y=4 H=24 → 16.
					builtX, _ = host.LocalToWindow(50, 16)
				}
				setHost(host, ui.Rect{X: 10, Y: 4, W: 80, H: 24})
			})
		})
	}

	var host ui.Element
	var box ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		view(c, func(h ui.Element, b ui.Rect) {
			host, box = h, b
			h.DrawOver(func(p *ui.Painter, _ ui.Rect) {
				place, ok := lifted.PlacementOf(host, box)
				if !ok {
					t.Fatal("PlacementOf returned ok=false")
				}
				paintX = place.CenterX
			})
		})
	}, 420, 180)
	tt.Frame()
	first := paintX
	tt.Frame()
	if builtX == 0 {
		t.Fatal("build-time coordinates were not read")
	}
	// The builder reads the previous frame's committed box; the placement read
	// while painting must be one step further, matching the current frame.
	if math.Abs(float64(paintX-builtX-step)) > 0.05 {
		t.Fatalf("paint-time centre %.2f is not the current frame's %.2f (built %.2f + step %.2f)",
			paintX, builtX+step, builtX, step)
	}
	if math.Abs(float64(paintX-first-step)) > 0.05 {
		t.Fatalf("frame-to-frame centre moved by %.2f, want %.2f", paintX-first, step)
	}
}

// TestPlacementFollowsScrollAndPartialClip checks that the shared placement
// keeps the lens over its host inside a scrolled, clipped viewport, without
// touching the lens box itself (which may intentionally overhang its bar).
func TestPlacementFollowsScrollAndPartialClip(t *testing.T) {
	lastY := float32(0)
	var frame int
	// Use a Tester so real wheel scroll events move the content. The box fills
	// the host so its centre is also the text's centre.
	box := ui.Rect{W: 120, H: 40}
	tt := ui.NewTester(func(c *ui.Context) {
		frame++
		ui.Box(c).Size(300, 140).Clip().Children(func() {
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).Padding(10).Gap(8).Children(func() {
					ui.Box(c).Height(40)
					host := ui.Row(c).Size(120, 40).AlignItems(ui.Center).Justify(ui.Center)
					h := host
					var label ui.Element
					host.Children(func() { label = ui.Text(c, "Drafts") })
					h.DrawOver(func(p *ui.Painter, _ ui.Rect) {
						place, ok := lifted.PlacementOf(h, box)
						if !ok {
							t.Fatal("PlacementOf returned ok=false")
						}
						wantX, wantY := h.LocalToWindow(box.X+box.W/2, box.Y+box.H/2)
						if math.Abs(float64(place.CenterX-wantX)) > 0.02 || math.Abs(float64(place.CenterY-wantY)) > 0.02 {
							t.Fatalf("frame %d: centre = (%.2f,%.2f), LocalToWindow says (%.2f,%.2f)",
								frame, place.CenterX, place.CenterY, wantX, wantY)
						}
						lw, lh := label.LayoutBounds().W, label.LayoutBounds().H
						textX, textY := label.LocalToWindow(lw/2, lh/2)
						if math.Abs(float64(place.CenterX-textX)) > 1.2 || math.Abs(float64(place.CenterY-textY)) > 1.2 {
							t.Fatalf("frame %d: lens centre (%.2f,%.2f), label centre (%.2f,%.2f)",
								frame, place.CenterX, place.CenterY, textX, textY)
						}
						lastY = place.CenterY
					})
					ui.Box(c).Height(200)
				})
			})
		})
	}, 300, 140)
	// Let the column settle, then scroll the clipped viewport by a fixed amount.
	tt.Frame()
	before := lastY
	tt.Scroll(150, 70, 0, 70)
	for range 5 {
		tt.Frame()
	}
	after := lastY
	if after >= before {
		t.Fatalf("placement did not follow scroll: before y=%.2f, after y=%.2f", before, after)
	}
}

// TestPlacementStaysAlignedWhileTransformAnimates compares the lens centre
// with a label's LocalToWindow centre on every frame of an animated parent
// transform, the per-frame relative-position check the acceptance requires.
func TestPlacementStaysAlignedWhileTransformAnimates(t *testing.T) {
	var label ui.Element
	var host ui.Element
	box := ui.Rect{W: 140, H: 40}
	frames := 0
	tt := ui.NewTester(func(c *ui.Context) {
		frames++
		progress := float32(frames)
		tr := ui.Translation(4*progress, 2*progress).Then(ui.Scaling(1+0.004*progress, 1+0.004*progress)).
			Then(ui.Rotation(progress)).Then(ui.Skewing(progress*0.5, 0))
		ui.Column(c).Fill().Padding(24).Children(func() {
			ui.Box(c).Size(320, 100).Transform(tr).Children(func() {
				host = ui.Row(c).Size(140, 40).AlignItems(ui.Center).Justify(ui.Center)
				h := host
				host.Children(func() { label = ui.Text(c, "Lens") })
				host.DrawOver(func(p *ui.Painter, _ ui.Rect) {
					place, ok := lifted.PlacementOf(h, box)
					if !ok {
						t.Fatal("PlacementOf returned ok=false")
					}
					// The label sits at the lens box's centre and must stay
					// under it in window coordinates.
					lw, lh := label.LayoutBounds().W, label.LayoutBounds().H
					wantX, wantY := label.LocalToWindow(lw/2, lh/2)
					if math.Abs(float64(place.CenterX-wantX)) > 1.5 || math.Abs(float64(place.CenterY-wantY)) > 1.5 {
						t.Fatalf("frame %d: lens centre (%.2f,%.2f) vs label centre (%.2f,%.2f)",
							frames, place.CenterX, place.CenterY, wantX, wantY)
					}
				})
			})
		})
	}, 420, 220)
	for range 12 {
		tt.Frame()
	}
	if frames < 12 {
		t.Fatalf("animated view built only %d frames", frames)
	}
}

// TestPaintOverlayPlacesLensUnderRotatedShearedHost checks the painted overlay
// itself, not only the placement arithmetic: its changed pixels are centred on
// the window point the rotated and sheared host maps its box centre to.
func TestPaintOverlayPlacesLensUnderRotatedShearedHost(t *testing.T) {
	withOverlay := false
	var wantX, wantY float32
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.RGB(30, 30, 30)).Children(func() {
			ui.Box(c).Size(300, 120).
				Transform(ui.Translation(40, 80).Then(ui.Rotation(10)).Then(ui.Skewing(6, 0))).
				Children(func() {
					host := ui.Box(c).Size(120, 44).Background(ui.RGB(90, 90, 90))
					host.Children(func() { ui.Text(c, "Label").FontSize(20).TextColor(ui.RGB(240, 240, 240)) })
					h := host
					h.DrawOver(func(p *ui.Painter, _ ui.Rect) { wantX, wantY = h.LocalToWindow(60, 22) })
					if withOverlay {
						lifted.PaintOverlay(c, lifted.OverlaySpec{
							Resolve: func() (lifted.Geometry, bool) {
								return lifted.Geometry{
									Host:  h,
									Box:   ui.Rect{W: 120, H: 44},
									Radii: [4]float32{14, 14, 14, 14},
								}, true
							},
							Bloom: 1,
							Pane:  liquid.Material{Style: liquid.Clear, Specular: true, SoftwareLens: true},
							Shade: ui.RGB(0, 0, 0),
						})
					}
				})
		})
	}, 460, 420)
	tt.Frame()
	before := tt.Image()
	withOverlay = true
	tt.Frame()
	after := tt.Image()

	minX, minY, maxX, maxY := len(before.Pix), len(before.Pix), 0, 0
	changed := 0
	for y := 0; y < after.Rect.Dy(); y++ {
		for x := 0; x < after.Rect.Dx(); x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				changed++
				minX, maxX = min(minX, x), max(maxX, x)
				minY, maxY = min(minY, y), max(maxY, y)
			}
		}
	}
	if changed == 0 {
		t.Fatal("the overlay painted no changed pixels")
	}
	gotX, gotY := float32(minX+maxX)/2, float32(minY+maxY)/2
	if math.Abs(float64(gotX-wantX)) > 2 || math.Abs(float64(gotY-wantY)) > 2 {
		t.Fatalf("painted lens centre (%.1f, %.1f); rotated host maps the box centre to (%.1f, %.1f)",
			gotX, gotY, wantX, wantY)
	}
}
