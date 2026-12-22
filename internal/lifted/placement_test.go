package lifted_test

import (
	"fmt"
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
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
	tt := ui.NewTester(func() {
		c := ui.Current()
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
	}, float32(sizeW), float32(sizeH))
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
		tr   []sty.Transform
	}{
		{"translation", []sty.Transform{{X: 37, Y: -11}}},
		{"uniform scale", []sty.Transform{{Scale: 1.5}}},
		{"non-uniform scale", []sty.Transform{{ScaleX: 1.25, ScaleY: .8}}},
		{"rotation", []sty.Transform{{Rotate: 17}}},
		{"skew", []sty.Transform{{SkewX: 12, SkewY: -8}}},
		{"translate-scale-rotate-skew", []sty.Transform{{X: 13, Y: 7}, {ScaleX: 1.1, ScaleY: .9}, {Rotate: -11}, {SkewX: 7, SkewY: 3}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			box := ui.Rect{X: 8, Y: 5, W: 62, H: 28}
			paintPlacement(t, 360, 220, func(c *ui.Context, setHost func(ui.Element, ui.Rect)) {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					ui.Box().Style(sty.Width(240), sty.Height(96), ui.Transforms(tc.tr)).Children(func() {
						host := ui.Box().Style(sty.Width(120), sty.Height(40))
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
	offset := ui.NewSignal(step)
	view := func(c *ui.Context, setHost func(ui.Element, ui.Rect)) {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			ui.Box().Style(sty.Width(240), sty.Height(40), sty.Dynamic(func() sty.Attr { return sty.Translate(offset.Get(), 0) })).Children(func() {
				host := ui.Box().Style(sty.Width(120), sty.Height(32))
				ui.OnFrame(func(ui.Frame) bool {
					builtX, _ = host.LocalToWindow(50, 16)
					offset.Set(offset.Peek() + step)
					return true
				})
				setHost(host, ui.Rect{X: 10, Y: 4, W: 80, H: 24})
			})
		})
	}

	var host ui.Element
	var box ui.Rect
	tt := ui.NewTester(func() {
		c := ui.Current()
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
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(300), sty.Height(140), sty.Overflow(sty.Clip)).Children(func() {
			ui.ScrollView().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				ui.Column().Style(sty.Padding(10), sty.Gap(8)).Children(func() {
					ui.Box().Style(sty.Height(40))
					host := ui.Row().Style(sty.Width(120), sty.Height(40), sty.Align(sty.Center), sty.Justify(sty.Center))
					h := host
					var label ui.Element
					host.Children(func() { label = ui.Text("Drafts") })
					h.DrawOver(func(p *ui.Painter, _ ui.Rect) {
						frame++
						p.RepaintNext()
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
					ui.Box().Style(sty.Height(200))
				})
			})
		})
	}, 300, 140)
	// Let the column settle, then scroll the clipped viewport by a fixed amount.
	tt.Frame()
	before := lastY
	tt.Scroll(ui.Point{X: 150, Y: 70}, 0, 70)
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
	tt := ui.NewTester(func() {
		progress := ui.NewSignal(float32(0))
		ui.OnFrame(func(ui.Frame) bool { frames++; progress.Set(float32(frames)); return true })
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			ui.Box().Style(sty.Width(320), sty.Height(100), ui.Transforms(func() []sty.Transform {
				v := progress.Get()
				return []sty.Transform{{X: 4 * v, Y: 2 * v}, {ScaleX: 1 + .004*v, ScaleY: 1 + .004*v}, {Rotate: v}, {SkewX: v * .5}}
			})).Children(func() {
				host = ui.Row().Style(sty.Width(140), sty.Height(40), sty.Align(sty.Center), sty.Justify(sty.Center))
				h := host
				host.Children(func() { label = ui.Text("Lens") })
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
	withOverlay := ui.NewSignal(false)
	var wantX, wantY float32
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(30, 30, 30))).Children(func() {
			ui.Box().Style(sty.Width(300), sty.Height(120), ui.Transforms([]sty.Transform{{X: 40, Y: 80}, {Rotate: 10}, {SkewX: 6}})).
				Children(func() {
					host := ui.Box().Style(sty.Width(120), sty.Height(44), sty.Background(sty.RGB(90, 90, 90)))
					host.Children(func() { ui.Text("Label").Style(sty.FontSize(20), sty.TextColor(sty.RGB(240, 240, 240))) })
					h := host
					h.DrawOver(func(p *ui.Painter, _ ui.Rect) { wantX, wantY = h.LocalToWindow(60, 22) })
					ui.Show(withOverlay, func() {
						lifted.PaintOverlay(lifted.OverlaySpec{
							Resolve: func() (lifted.Geometry, bool) {
								return lifted.Geometry{
									Host:  h,
									Box:   ui.Rect{W: 120, H: 44},
									Radii: [4]float32{14, 14, 14, 14},
								}, true
							},
							Bloom: 1,
							Pane:  liquid.Material{Style: liquid.Clear, Specular: true, SoftwareLens: true},
							Shade: sty.RGB(0, 0, 0),
						})
					})
				})
		})
	}, 460, 420)
	tt.Frame()
	before := tt.Image()
	withOverlay.Set(true)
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
