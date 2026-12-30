package lifted

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// OpticalGap is the full-lift distance above the control, in local DIPs.
const OpticalGap = 3.0

// Lens sets the common optics for raised highlights.
// The resting pane supplies the tint and the rendering backend.
func Lens(base ui.Material, lift float32) liquid.Material {
	lift = min(1, max(0, lift))
	m := liquid.LiftedLens(LensSeed(base), lift).WithLiftGeometry(.20, 0)
	m.BezelProfile = liquid.BezelAspheric
	m.Magnify = 1 - .04*lift
	m.Dispersion = .42 * lift
	m.OpticalGap = OpticalGap * lift
	return m
}

// ShadowFor returns shade when opaque, or falls back to the active theme's
// Shade when a container's FlatSurface policy zeroed t.Shade so transient
// lifted lenses still cast a subtle floating shadow while pressed or dragged.
func ShadowFor(p *ui.Painter, shade sty.Color) sty.Color {
	if shade.A != 0 {
		return shade
	}
	return theme.FromUI(p.Theme()).Shade
}

// FloatingShadow projects an optical caustic shadow beneath a lifted lens onto
// the underlying tray: curved lens edges deflect light inward into a soft
// luminous caustic arc while leaving a gentle dark penumbra around the rim.
// Draw it before painting the glass so the caustic is visible through the lens.
func FloatingShadow(p *ui.Painter, box ui.Rect, radii [4]float32, shade sty.Color, lift, gap float32) {
	if lift <= 0 || shade.A == 0 {
		return
	}
	lift = min(1, max(0, lift))
	box.Y += .56 * gap
	prefs := p.Preferences()
	if prefs.ReduceTransparency || prefs.HighContrast {
		eased := lift * lift
		blur := (2 + 4*lift) + .65*gap
		baseAlpha := float32(shade.A) / 255 * .42 * eased
		outer := sty.RGB(0, 0, 0).Alpha(baseAlpha)
		inner := sty.RGB(0, 0, 0).Alpha(baseAlpha * .72)
		p.ShadowRadii(box, radii, 0, 0, blur, 0, outer)
		p.InsetShadowRadii(box, radii, 0, 0, 0, blur, 0, inner)
		return
	}
	paintCausticShadow(p, box, radii, shade, lift, gap)
}

// PaintLens draws one transient highlight in the caller's coordinate space.
// Use a transparent shade where a docked edge suppresses the shadow.
func PaintLens(p *ui.Painter, box ui.Rect, radii [4]float32, base ui.Material, lift float32, shade sty.Color) {
	paintLens(p, box, radii, base, lift, shade, false)
}

// PaintThinLens keeps the edge of the underlying track visible through the
// highlight, using the same thin cross-section as tabs and segmented trays.
func PaintThinLens(p *ui.Painter, box ui.Rect, radii [4]float32, base ui.Material, lift float32, shade sty.Color) {
	paintLens(p, box, radii, base, lift, shade, true)
}

func paintLens(p *ui.Painter, box ui.Rect, radii [4]float32, base ui.Material, lift float32, shade sty.Color, thin bool) {
	if lift <= 0 || p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
		return
	}
	lift = min(1, lift)
	m := Lens(base, lift)
	if thin {
		m.BezelProfile = liquid.BezelAsphericThin
	}
	FloatingShadow(p, box, radii, shade, lift, m.OpticalGap)
	m.PaintStrength(p, box, radii, lift)
}
