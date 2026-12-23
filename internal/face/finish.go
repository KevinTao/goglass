package face

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/theme"
)

// ControlEnds keeps the center of a Solid control's hairline at full strength.
const ControlEnds float32 = 0.55

// SolidRimEnabled also lets interactive panes skip pointer-driven repaints.
func SolidRimEnabled(t theme.Theme, prefs ui.Preferences) bool {
	return t.Blur > 0 && t.Hairline > 0 && t.Rim.A > 0 && !prefs.HighContrast && !prefs.ReduceTransparency
}

// SolidRim paints the inner reflection over the fill and returns the outer
// stroke color and the end brightness for Draw. Zero-blur panes keep their
// original hairlines without a backdrop read.
func SolidRim(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, pointer light.PointerState, edge sty.Color) (sty.Color, float32) {
	prefs := p.Preferences()
	if !SolidRimEnabled(t, prefs) {
		return edge, 1
	}
	strength, ends := float32(0.22), float32(1)
	if t.Dark {
		strength, ends = 0.34, ControlEnds
		// A second bright line beside the reflection makes a wide grey
		// band. Separate the lit glass from its backdrop with a dark seam.
		// Preserve explicitly tinted edges (e.g. status toasts).
		if edge.R == 255 && edge.G == 255 && edge.B == 255 {
			seam := t.Shade
			seam.A = edge.A
			edge = seam
		}
	}
	if prefs.ReduceMotion {
		pointer.Strength = 0
	}
	light.DrawRect(p, r, radius, light.Spec{
		Mode: light.Specular, Angle: -135, Width: t.Hairline, SharpRim: true, Intensity: strength,
		Dark: t.Dark, AdaptiveRim: true, Pointer: pointer,
	})
	return edge, ends
}

// PopoverEdge draws the shared Solid overlay finish. Toasts can tint the edge.
func PopoverEdge(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, edge sty.Color) {
	edge, ends := SolidRim(p, r, radius, t, light.PointerState{}, edge)
	Draw(p, r, radius, 0, sty.Color{}, sty.Color{}, []Line{
		{Y: t.Hairline, C: t.Rim},
		{Y: -t.Hairline, C: t.PopoverUnder},
	}, ends)
	Ring(p, r, radius, t.Hairline, edge)
}
