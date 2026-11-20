// Package face paints the face of a control as Solid Glass's stylesheet
// composes it: a fill that stops inside the border, the hard lines of light and
// shade along the edges, and the border over both.
//
// A mygo element fills its one box and draws its border on it, where CSS's
// background-clip: padding-box stops the fill at the border, so a pane's
// hairline composites over what is behind it rather than over its own fill.
// Painting the face in Element.Draw, which runs after the backdrop blur and
// before the content, gives the stylesheet's order back.
package face

import "github.com/egoist/mygo/ui"

// Line is one of the stylesheet's inner shadows: "inset 0 1px 0" a line of light
// along the top, "inset 0 -1px 0" a line of shade along the bottom, and
// "inset 0 0 0 1px" a ring inside the edge. The design system draws them hard,
// without blur.
type Line struct {
	X, Y, Blur, Spread float32
	C                  ui.Color
}

// Draw paints fill, the inner lines and the border of a box r rounded by
// radius, with a border width.
//
// The lines along an edge taper toward their ends by ends, as light gathers
// where a pane's rounded corners turn away from it; ends of 1 draws them flat,
// as the stylesheet does.
func Draw(p *ui.Painter, r ui.Rect, radius, border float32, fill, borderColor ui.Color, insets []Line, ends float32) {
	inner := ui.Rect{
		X: r.X + border, Y: r.Y + border,
		W: max(r.W-2*border, 0), H: max(r.H-2*border, 0),
	}
	rad := max(radius-border, 0)

	if fill.A > 0 {
		p.Fill(inner, fill, rad)
	}
	// As in CSS's box-shadow list, the first line is the topmost: paint them
	// from the last to the first.
	for i := len(insets) - 1; i >= 0; i-- {
		line(p, inner, rad, insets[i], ends)
	}
	if border > 0 && borderColor.A > 0 {
		p.Stroke(r, borderColor, radius, border)
	}
}

// line paints one inner shadow, clipped to the rounded shape so that its ends
// follow the corners and never spill over the border.
func line(p *ui.Painter, r ui.Rect, radius float32, l Line, ends float32) {
	if l.Blur > 0 || l.C.A == 0 {
		return // the design system draws its inner lines without blur
	}
	if l.Spread > 0 {
		p.Stroke(r, l.C, radius, l.Spread)
	}
	if l.Y == 0 {
		return
	}
	h := l.Y
	if h < 0 {
		h = -h
	}
	band := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}
	if l.Y < 0 {
		band.Y = r.Y + r.H - h
	}
	p.Clip(r, radius, func() {
		if ends >= 1 {
			p.Fill(band, l.C, 0)
			return
		}
		dim := l.C.Alpha(ends)
		outer := (1 - span) / 2
		p.FillGradient(band, ui.LinearGradient{
			Angle: 90, // across the edge, left to right
			Stops: []ui.GradientStop{
				{Color: dim, At: 0},
				{Color: dim, At: outer},
				{Color: l.C, At: outer + span/2},
				{Color: dim, At: 1 - outer},
				{Color: dim, At: 1},
			},
		}, 0)
	})
}

// span is the share of an edge the light's falloff climbs across, centered: the
// outer 15% keeps the ends' level, and the light gathers in the middle 70%.
const span float32 = 0.7
