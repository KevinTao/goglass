package morph

import (
	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

type Skin uint8

const (
	Lens Skin = iota
	Liquid
	Solid
	Custom
)

// Surface carries the selected finish and the optics for the brief
// two-lobed silhouette. Backdrop blur is animated separately.
type Surface struct {
	Skin     Skin
	Material liquid.Material
}

func NewSurface(skin Skin, t theme.Theme) Surface {
	m := liquid.Material{Style: liquid.Clear, Specular: true, Refraction: 38, Bezel: 18, Smoothing: .8125, Dispersion: .18}
	switch skin {
	case Solid:
		m.Tint = t.Popover
	case Liquid:
		m.Tint = t.Popover.Alpha(.25)
	case Lens:
		m.Tint = t.Popover.Alpha(.58)
		m.AdaptiveRim = true
	}
	return Surface{Skin: skin, Material: m}
}

// FromTrigger keeps the face color through contraction. Only expansion
// changes it to the menu tint, on either track and during reversals.
func (s Surface) FromTrigger(f Frame, tint sty.Color) Surface {
	if tint.A > 0 && f.Growth < 1 {
		dest := s.Material.Tint
		if dest.A == 0 {
			dest = tint.Alpha(0)
		}
		s.Material.Tint = tint.Mix(dest, f.Growth)
	}
	return s
}

// SurfaceOpacity accounts for the original button under the moving face.
// Solve alpha-over for the missing coverage so the backdrop cannot flash
// through two fading layers. Glass applies at most 88% of its tint.
func (f Frame) SurfaceOpacity(tint sty.Color) float32 {
	a := min(.88, float32(tint.A)/255)
	return (1 - f.Source) / (1 - a*f.Source)
}

// Paint draws the single moving surface. While joined, both lobes share
// one refractive rim. Backdrop frost follows the focus of the new content.
func (f Frame) Paint(p *ui.Painter, t theme.Theme, surface Surface, blur float32) {
	if t.FlatSurface {
		if f.Merge > 0 {
			path := corner.Path(f.Body, corner.Uniform(f.Radius), corner.DefaultSmoothing)
			corner.Trace(path, f.Tail, corner.Capsule(f.Tail.W, f.Tail.H), corner.DefaultSmoothing)
			p.FillPath(path, t.Popover.Over(t.Background))
		} else {
			face.FlatSurfaceFill(p, f.Bounds, f.Radius, t, t.Popover, t.PopoverEdge)
		}
		return
	}
	shadow := t.Lift
	mat := surface.Material
	if f.Merge > 0 {
		bar := f.Tail
		p.Shadow(f.Body, f.Radius, 0, 5, 24, -4, shadow)
		p.Shadow(bar, min(bar.W, bar.H)/2, 0, 4, 18, -4, shadow.Alpha(min(1, f.Merge/16)))
		if p.Preferences().ReduceTransparency {
			// Fill the union once so neither lobe disappears or gets a seam.
			path := corner.Path(f.Body, corner.Uniform(f.Radius), corner.DefaultSmoothing)
			corner.Trace(path, bar, corner.Capsule(bar.W, bar.H), corner.DefaultSmoothing)
			fill := mat.Tint
			if surface.Skin != Solid {
				fill = fill.Alpha(.88)
			}
			p.FillPath(path, fill.Over(p.Theme().Background))
			return
		}
		liquid.Morph{Material: mat, From: bar, FromRadii: corner.Capsule(bar.W, bar.H),
			To: f.Body, ToRadii: corner.Uniform(f.Radius), AnchorAlpha: 1 - f.tailFade,
			GroupBlend: true, Merge: f.Merge, Dispersion: mat.Dispersion}.Paint(p)
		return
	}
	p.Shadow(f.Bounds, f.Radius, 0, 5, 24, -4, shadow)
	radii := corner.Uniform(f.Radius)
	if f.Content > 0 && blur > 0 && !p.Preferences().ReduceTransparency {
		glass.Blur{Radius: blur * f.Content * f.Content}.PaintMaterial(p, f.Bounds, radii)
	}
	switch surface.Skin {
	case Solid:
		fill := mat.Tint
		if p.Preferences().ReduceTransparency {
			fill = fill.Over(p.Theme().Background)
		}
		corner.Fill(p, f.Bounds, radii, fill)
		face.PopoverEdge(p, f.Bounds, f.Radius, t, t.PopoverEdge)
	case Liquid:
		face.Liquid{Style: glass.Clear, Tint: mat.Tint}.PaintMaterial(p, f.Bounds, radii)
	default:
		mat.PaintMaterial(p, f.Bounds, radii)
	}
}
