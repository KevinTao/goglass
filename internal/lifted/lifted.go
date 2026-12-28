// Package lifted shares lifted-lens placement and PassThrough overlay drawing
// across interactive navigation controls (Tabs, Segmented, Sidebar) while
// leaving component-specific geometry, radii, selection, and keyboard semantics
// in each control.
package lifted

import (
	"math"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

// Geometry is a lifted lens's outline relative to its host element's top-left
// corner, in DIPs before the host's window transform is applied.
type Geometry struct {
	Host  ui.Element
	Box   ui.Rect
	Radii [4]float32
}

// Placement is the lens's window transform for one frame and the window-space
// centre of its local box.
type Placement struct {
	// Transform maps host-local coordinates to the window.
	Transform        ui.Matrix
	CenterX, CenterY float32
	// The affine these were built from: (x, y) ↦ (A·x + C·y + X, B·x + D·y + Y).
	A, B, C, D, X, Y float32
}

// Point maps a host-local point to the window through this placement.
func (p Placement) Point(x, y float32) (float32, float32) {
	return p.A*x + p.C*y + p.X, p.B*x + p.D*y + p.Y
}

// PlacementOf resolves the affine transform from host-local coordinates to
// the window, and the window centre of box. Call it while the frame paints:
// LocalToWindow reads the frame's committed layout there, while during the
// build it still holds the previous frame's coordinates. The transform covers
// translation, scroll, axis scaling, rotation and shear.
func PlacementOf(host ui.Element, box ui.Rect) (Placement, bool) {
	x0, y0 := host.LocalToWindow(0, 0)
	x1, y1 := host.LocalToWindow(1, 0)
	x2, y2 := host.LocalToWindow(0, 1)
	a, b := x1-x0, y1-y0
	c, d := x2-x0, y2-y0
	finite := func(v ...float32) bool {
		for _, n := range v {
			if math.IsNaN(float64(n)) || math.IsInf(float64(n), 0) {
				return false
			}
		}
		return true
	}
	if !finite(a, b, c, d, x0, y0) {
		return Placement{}, false
	}

	// Decompose the 2×2 linear part L into Rotation·SkewX·Scale:
	//   sx = |L·e1|, θ = angle(L·e1), skew = c'/d', sy = d'.
	sx := float32(math.Hypot(float64(a), float64(b)))
	if sx <= 1e-5 {
		return Placement{}, false
	}
	theta := math.Atan2(float64(b), float64(a))
	cos, sin := float32(math.Cos(theta)), float32(math.Sin(theta))
	c2 := c*cos + d*sin
	d2 := -c*sin + d*cos
	if math.Abs(float64(d2)) <= 1e-5 {
		return Placement{}, false
	}
	skew := math.Atan(float64(c2 / d2))
	degrees := float32(180 / math.Pi)

	// Apply scale, then the skew along local x, then rotation, then translate.
	t := ui.Scaling(sx, d2).
		Then(ui.Skewing(float32(skew)*degrees, 0)).
		Then(ui.Rotation(float32(theta) * degrees)).
		Then(ui.Translation(x0, y0))
	return Placement{
		Transform: t,
		CenterX:   x0 + a*(box.X+box.W/2) + c*(box.Y+box.H/2),
		CenterY:   y0 + b*(box.X+box.W/2) + d*(box.Y+box.H/2),
		A:         a, B: b, C: c, D: d, X: x0, Y: y0,
	}, true
}

// OverlaySpec describes a lifted refractive lens overlay. Resolve is called
// whenever the overlay paints, not when it is installed, so its geometry
// follows this frame's layout and transforms.
type OverlaySpec struct {
	Resolve func() (Geometry, bool)
	Bloom   float32
	Lean    float32
	Pane    ui.Material
	Strip   bool // use the thin cross-section over a tab or segmented tray
	Shadow  bool
	Shade   sty.Color
}

// PaintOverlay installs a pointer-pass-through ui.Overlay that paints a
// liquid.LiftedLens above already-painted labels and icons so refraction
// samples the foreground content cleanly. The lens geometry is resolved and
// mapped to the window at paint time so it stays aligned with its host while
// ancestors scroll or animate their transforms.
func PaintOverlay(spec OverlaySpec) {
	ui.Overlay(func() { overlayCanvas().Draw(func(p *ui.Painter, _ ui.Rect) { Paint(p, spec) }) })
}

func overlayCanvas() ui.Element {
	return ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Width(sty.Fill), sty.Height(sty.Fill)).PassThrough(true)
}

// LensSeed normalizes any resting pane material (including nil on Solid or
// face.Liquid on Liquid) into a clear Lens liquid.Material seed so that
// pressed/dragged highlights always lift as a unified refractive Lens.
func LensSeed(base ui.Material) liquid.Material {
	if m, ok := base.(liquid.Material); ok {
		m.Style = liquid.Clear
		m.Nested = false
		m.Specular = true
		return m
	}
	m := liquid.Material{
		Style:    liquid.Clear,
		Bezel:    7,
		Specular: true,
	}
	if g, ok := base.(interface{ NativeGlass() glass.Glass }); ok {
		m.Tint = g.NativeGlass().Tint
	} else if g, ok := base.(glass.Glass); ok {
		m.Tint = g.Tint
	}
	return m
}

// Weight returns the fraction drawn above the content. Both passes must
// agree, including on software renderers that only draw the resting pane.
func Weight(p *ui.Painter, pane ui.Material, glass float32) float32 {
	if glass <= 0 || pane == nil || p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
		return 0
	}
	if _, ok := pane.(liquid.Material); !ok && !p.Accelerated() {
		return 0
	}
	return min(1, glass)
}

// PaintBase fades the glass under the labels as the clear lens above them
// takes over. A software renderer without that overlay keeps the base intact.
func PaintBase(p *ui.Painter, pane ui.Material, box ui.Rect, radii [4]float32, lift float32) {
	if pane == nil || lift >= 1 {
		return
	}
	if lift > 0 {
		if m, ok := pane.(interface {
			PaintStrength(*ui.Painter, ui.Rect, [4]float32, float32)
		}); ok {
			m.PaintStrength(p, box, radii, 1-lift)
			return
		}
	}
	pane.PaintMaterial(p, box, radii)
}

func Paint(p *ui.Painter, spec OverlaySpec) {
	seed := LensSeed(spec.Pane)
	bloom := Weight(p, seed, spec.Bloom)
	if bloom <= 0 {
		return
	}
	if spec.Resolve == nil {
		return
	}
	geo, ok := spec.Resolve()
	if !ok || geo.Box.W <= 0 || geo.Box.H <= 0 {
		return
	}
	place, ok := PlacementOf(geo.Host, geo.Box)
	if !ok {
		return
	}
	shade := spec.Shade
	if !spec.Shadow {
		shade = sty.Transparent
	} else {
		shade = ShadowFor(p, shade)
	}
	paint := func() {
		paintLens(p, geo.Box, geo.Radii, seed, bloom, shade, spec.Strip)
	}
	draw := func() { p.Transform(place.Transform.Around(0, 0), paint) }
	if spec.Lean != 0 {
		p.Transform(ui.Skewing(spec.Lean, 0).Around(place.CenterX, place.CenterY), draw)
	} else {
		draw()
	}
}
