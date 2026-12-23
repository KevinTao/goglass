package face

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/theme"
)

// Control paints a Solid control without a backdrop read. The first inset
// supplies the tint and opacity of the reflection, including during fades.
func Control(p *ui.Painter, r ui.Rect, radius, border float32, fill, edge sty.Color, insets []Line, t theme.Theme) {
	ControlRadii(p, r, corner.Uniform(radius), border, fill, edge, insets, t)
}

// ControlRadii preserves the independent corners of docked or moving controls.
func ControlRadii(p *ui.Painter, r ui.Rect, radii [4]float32, border float32, fill, edge sty.Color, insets []Line, t theme.Theme) {
	if len(insets) == 0 || insets[0].C.A == 0 || !canReflect(p, t) {
		DrawRadii(p, r, radii, border, fill, edge, insets, 1)
		return
	}
	// Keep the outline and reflection on adjacent device pixels, including
	// on 1x displays. Very narrow fills may have no room for an outline.
	w := max(t.Hairline, 1/p.Scale())
	if border > 0 && min(r.W, r.H) > 2*w {
		border = max(border, w)
	}
	inner, curves := insetBox(r, radii, border)
	if min(inner.W, inner.H) <= 2*w {
		DrawRadii(p, r, radii, border, fill, edge, insets, ControlEnds)
		return
	}
	DrawRadii(p, r, radii, border, fill, contactEdge(t, edge), insets, ControlEnds)

	// Carry the top highlight around curved sides. The existing top and
	// bottom lines keep their center brightness. Recessed wells supply
	// their shade as the first line, reversing the relief naturally.
	rim := insets[0].C
	// Saturated progress fills may use a fully opaque top line. Limit
	// the side reflection so it cannot turn into a second data mark.
	strength := min(float32(.9), 44/float32(rim.A))
	if min(inner.W, inner.H) < 6 {
		strength *= .3
	}
	box, radii := insetBox(inner, curves, w/2)
	path := corner.Path(box, radii, corner.DefaultSmoothing)
	path.Join(ui.RoundJoin)
	p.StrokePathConicGradient(path, w, RimGradient(rim.Alpha(strength)))
}

func canReflect(p *ui.Painter, t theme.Theme) bool {
	prefs := p.Preferences()
	return t.Hairline > 0 && t.Rim.A > 0 && !prefs.HighContrast && !prefs.ReduceTransparency
}

// RimGradient is the vector equivalent of a light at -135 degrees in
// screen coordinates. Conic gradients measure clockwise from the top.
// The weaker return at the lower right keeps both shoulders visible.
func RimGradient(c sty.Color) ui.ConicGradient {
	return ui.ConicGradient{
		Angle: 315,
		Stops: []ui.GradientStop{
			{At: 0, Color: c},
			{At: .10, Color: c.Alpha(0)},
			{At: .25, Color: c.Alpha(0)},
			{At: .46, Color: c.Alpha(.62)},
			{At: .56, Color: c.Alpha(.35)},
			{At: .625, Color: c.Alpha(.25)},
			{At: .75, Color: c.Alpha(0)},
			{At: 1, Color: c},
		},
	}
}

// PathEdge keeps a single, continuous rim around a non-rectangular Solid
// surface such as an arrow or a joined popup. Use the same path as the fill.
func PathEdge(p *ui.Painter, path *ui.Path, t theme.Theme, edge sty.Color, alpha float32) {
	w := max(t.Hairline, 1/p.Scale())
	if canReflect(p, t) {
		p.ClipPath(path, func() {
			p.StrokePathConicGradient(path, 2*w, RimGradient(t.Rim.Alpha(alpha)))
		})
		edge = contactEdge(t, edge)
	}
	p.StrokePath(path, w, edge.Alpha(alpha))
}

// ControlRing paints a glass control whose outline sits outside the fill.
func ControlRing(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, edge sty.Color) {
	if canReflect(p, t) {
		edge = contactEdge(t, edge)
	}
	Ring(p, r, radius, t.Hairline, edge)
}

// FlatEdge uses only rounded primitives on dense photo grids. No clip mask,
// shader or additional backdrop is needed for these small highlights.
func FlatEdge(p *ui.Painter, r ui.Rect, radius float32, t theme.Theme, rim, edge sty.Color) {
	w := max(t.Hairline, 1/p.Scale())
	if canReflect(p, t) {
		edge = contactEdge(t, edge)
		inset := max(w, min(radius, min(r.W, r.H)/2)*.75)
		if rim.A > 0 && r.W > 2*inset && r.H >= 3*w {
			Glint(p, ui.Rect{X: r.X + inset, Y: r.Y + w, W: r.W - 2*inset, H: w}, 0, rim, ControlEnds)
		}
	}
	p.Border(r, edge, w, radius)
}

// LiftedControl keeps the same contact edge when a thumb or a selection
// lifts. The moving sheen stays inside the outline even at full lift.
func LiftedControl(p *ui.Painter, box ui.Rect, radii [4]float32, t theme.Theme, fill, edge, rim sty.Color, lift float32) {
	ControlRadii(p, box, radii, t.Hairline, fill, edge, []Line{{Y: t.Hairline, C: rim}}, t)
	if lift <= .01 || !canReflect(p, t) {
		return
	}
	w := max(t.Hairline, 1/p.Scale())
	inner, curves := insetBox(box, radii, w)
	if min(inner.W, inner.H) <= 2*w {
		return
	}
	top, bottom := float32(.32), float32(.14)
	if t.Dark {
		top, bottom = .22, .10
	}
	white := sty.RGB(255, 255, 255)
	corner.Clip(p, inner, curves, func() {
		p.FillGradient(inner, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: white.Alpha(top * lift), At: 0},
			{Color: white.Alpha(top * .24 * lift), At: .36},
			{Color: sty.Transparent, At: .62},
			{Color: white.Alpha(bottom * lift), At: 1},
		}}, 0)
	})
}
