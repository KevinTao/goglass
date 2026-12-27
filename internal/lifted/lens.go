package lifted

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
)

// OpticalGap is the full-lift distance above the control, in local DIPs.
const OpticalGap = 3.0

// Lens is the First profile shared by all raised highlights. Keep the
// caller's tint and rendering backend, but use one optical handoff.
func Lens(base ui.Material, lift float32) liquid.Material {
	lift = min(1, max(0, lift))
	m := liquid.LiftedLens(LensSeed(base), lift).WithLiftGeometry(.20, .16)
	m.Magnify = 1 - .04*lift
	m.Dispersion = .32 * lift
	m.OpticalGap = OpticalGap * lift
	return m
}

// FloatingShadow projects the current outline onto the tray. Matching
// inner and outer fades leave the centre clear and the top arc visible
// through the lens. Draw it before painting the glass.
func FloatingShadow(p *ui.Painter, box ui.Rect, radii [4]float32, shade sty.Color, lift, gap float32) {
	if lift <= 0 || shade.A == 0 {
		return
	}
	box.Y += .52 * gap
	blur := 6 + .65*gap
	ink := sty.RGB(0, 0, 0).Alpha(float32(shade.A) / 255 * .36 * lift)
	p.ShadowRadii(box, radii, 0, 0, blur, 0, ink)
	p.InsetShadowRadii(box, radii, 0, 0, 0, blur, 0, ink)
}

// PaintLens draws one transient highlight in the caller's coordinate space.
// Use a transparent shade where a docked edge suppresses the shadow.
func PaintLens(p *ui.Painter, box ui.Rect, radii [4]float32, base ui.Material, lift float32, shade sty.Color) {
	if lift <= 0 || p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
		return
	}
	lift = min(1, lift)
	m := Lens(base, lift)
	FloatingShadow(p, box, radii, shade, lift, m.OpticalGap)
	m.PaintStrength(p, box, radii, lift)
}
