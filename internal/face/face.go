// Package face paints the face of a control as Solid Glass's stylesheet
// composes it: a fill that stops inside the border, the hard lines of light and
// shade along the edges, the border over both, and a hairline round the
// outside.
//
// A mygo element fills its one box and draws its border on it, where CSS's
// background-clip: padding-box stops the fill at the border, so a pane's
// hairline composites over what is behind it rather than over its own fill.
// Painting the face in Element.Draw, which runs after the backdrop blur and
// before the content, gives the stylesheet's order back.
package face

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
)

// Line is one of the stylesheet's inner shadows: "inset 0 1px 0" a line of light
// along the top, "inset 0 -1px 0" a line of shade along the bottom, and
// "inset 0 0 0 1px" a ring inside the edge. The design system draws them hard,
// without blur.
type Line struct {
	X, Y, Blur, Spread float32
	C                  ui.Color
}

// Draw paints fill, the inner lines and the border of a box r rounded by
// radius (as continuous squircle corners), with a border width.
//
// The lines along an edge taper toward their ends by ends, as light gathers
// where a pane's rounded corners turn away from it; ends of 1 draws them flat,
// as the stylesheet does.
func Draw(p *ui.Painter, r ui.Rect, radius, border float32, fill, borderColor ui.Color, insets []Line, ends float32) {
	DrawRadii(p, r, corner.Uniform(radius), border, fill, borderColor, insets, ends)
}

// DrawRadii paints fill, the inner lines and the border of a box r with four
// independent continuous-corner radii (TL, TR, BR, BL).
func DrawRadii(p *ui.Painter, r ui.Rect, radii [4]float32, border float32, fill, borderColor ui.Color, insets []Line, ends float32) {
	inner := ui.Rect{
		X: r.X + border, Y: r.Y + border,
		W: max(r.W-2*border, 0), H: max(r.H-2*border, 0),
	}
	var innerRadii [4]float32
	for i := range radii {
		innerRadii[i] = max(radii[i]-border, 0)
	}

	if fill.A > 0 {
		corner.Fill(p, inner, innerRadii, fill)
	}
	// As in CSS's box-shadow list, the first line is the topmost: paint them
	// from the last to the first.
	for i := len(insets) - 1; i >= 0; i-- {
		line(p, inner, innerRadii, insets[i], ends)
	}
	if border > 0 && borderColor.A > 0 {
		corner.Stroke(p, r, radii, border, borderColor)
	}
}

// line paints one inner shadow, clipped to the continuous-corner rounded shape
// so that its ends follow the corners and never spill over the border.
func line(p *ui.Painter, r ui.Rect, radii [4]float32, l Line, ends float32) {
	if l.Blur > 0 || l.C.A == 0 {
		return // the design system draws its inner lines without blur
	}
	if l.Spread > 0 {
		corner.Stroke(p, r, radii, l.Spread, l.C)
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
	corner.Clip(p, r, radii, func() {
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

// Ring paints the hairline round the outside of r, rounded by radius, width
// DIPs thick, as CSS's box-shadow: 0 0 0 <width> does: the line stands just
// outside the box, over what is behind it, so that a pane keeps its size.
//
// It is a stroke rather than a shadow grown by a spread: mygo rounds a
// stroke's width and edges to whole device pixels and never to nothing, while
// a shadow's spread only moves the box it paints, so half a DIP of it rounds
// away where a DIP is a pixel.
func Ring(p *ui.Painter, r ui.Rect, radius, width float32, c ui.Color) {
	RingRadii(p, r, corner.Uniform(radius), width, c)
}

// RingRadii paints the hairline round the outside of r with four independent
// continuous-corner radii (TL, TR, BR, BL).
func RingRadii(p *ui.Painter, r ui.Rect, radii [4]float32, width float32, c ui.Color) {
	if width <= 0 || c.A == 0 {
		return
	}
	// A device pixel at least, so that the line still stands outside a box
	// whose edge rounds over it where a DIP is a pixel.
	width = max(width, 1/p.Scale())
	outer := ui.Rect{X: r.X - width, Y: r.Y - width, W: r.W + 2*width, H: r.H + 2*width}
	if !corner.HasRadius(radii) {
		p.Stroke(outer, c, 0, width)
		return
	}
	var outerRadii [4]float32
	for i := range radii {
		if radii[i] > 0 {
			outerRadii[i] = radii[i] + width
		}
	}
	corner.Stroke(p, outer, outerRadii, width, c)
}
