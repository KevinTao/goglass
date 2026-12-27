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
	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/theme"
)

// FlatFill resolves the fill of a pane drawn without backdrop blur.
func FlatFill(c *ui.Context, fill sty.Color) sty.Color {
	if !c.Preferences().ReduceTransparency {
		return fill
	}
	background := c.Theme().Background
	background.A = 255
	return fill.Over(background)
}

// FlatSelection draws the built-in tab and segment underlay. Compose the
// segment tint before fading so the whole fill gives way to the lens at once.
func FlatSelection(p *ui.Painter, box ui.Rect, radii [4]float32, tint sty.Color, lift float32) {
	prefs := p.Preferences()
	if prefs.HighContrast || prefs.ReduceTransparency {
		opaqueSelection(p, box, radii, tint)
		return
	}
	fill := sty.RGBA(255, 255, 255, .72)
	if p.Theme().Dark {
		fill = sty.RGBA(0, 0, 0, .42)
	}
	fill = selectionTint(p, fill, tint)
	corner.Fill(p, box, radii, fill.Alpha(1-lift))
}

func selectionTint(p *ui.Painter, fill, tint sty.Color) sty.Color {
	if tint.A == 0 {
		return fill
	}
	amount := float32(.14)
	if p.Theme().Dark {
		amount = .18
	}
	return p.Theme().Resolve(tint).Alpha(amount).Over(fill)
}

// OpaqueSelection paints a contrasting navigation pane beneath its labels.
func OpaqueSelection(p *ui.Painter, box ui.Rect, radii [4]float32) {
	opaqueSelection(p, box, radii, sty.Transparent)
}

func opaqueSelection(p *ui.Painter, box ui.Rect, radii [4]float32, tint sty.Color) {
	background, text := p.Theme().Background, p.Theme().Text
	background.A = 255
	corner.Fill(p, box, radii, selectionTint(p, text.Alpha(0.16).Over(background), tint))
	if p.Preferences().HighContrast {
		corner.Stroke(p, box, radii, 2, text)
	}
}

// ApplyPane draws a Solid Glass pane with the requested backdrop blur and fill.
func ApplyPane(c *ui.Context, el ui.Element, blur float32, fill sty.Color) {
	if blur > 0 {
		el.Material(Pane(blur, fill))
	} else {
		el.Style(sty.Background(func() sty.Color { return FlatFill(c, fill) }))
	}
}

// ApplyThemedPane draws a Solid Glass pane whose blur radius and fill resolve
// dynamically from the active theme on each paint, so theme changes update in
// place without rebuilding the element.
func ApplyThemedPane(el ui.Element, spec func(theme.Theme) (blur float32, fill sty.Color)) {
	el.Material(ThemedPane(spec))
}

// ThemedPane returns a Solid Glass pane material whose blur radius and fill
// resolve dynamically from p.Theme() on each paint.
func ThemedPane(spec func(theme.Theme) (blur float32, fill sty.Color)) ui.Material {
	return themedPane{spec: spec}
}

// Pane returns a pane material for a positive backdrop blur radius.
func Pane(blur float32, fill sty.Color) ui.Material {
	return pane{blur: glass.Blur{Radius: blur}, fill: fill}
}

type pane struct {
	blur glass.Blur
	fill sty.Color
}

func (m pane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if m.blur.Radius > 0 {
		m.blur.PaintMaterial(p, r, radii)
	} else if p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
		bg := p.Theme().Background
		bg.A = 255
		m.fill = m.fill.Over(bg)
	}
	p.FillRadii(r, radii, m.fill)
}

type themedPane struct {
	spec func(theme.Theme) (blur float32, fill sty.Color)
}

func (m themedPane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	blur, fill := m.spec(theme.FromUI(p.Theme()))
	if blur > 0 {
		glass.Blur{Radius: blur}.PaintMaterial(p, r, radii)
		p.FillRadii(r, radii, fill)
		return
	}
	if p.Preferences().ReduceTransparency {
		bg := p.Theme().Background
		bg.A = 255
		fill = fill.Over(bg)
	}
	p.FillRadii(r, radii, fill)
}

// FocusInsetFrom paints the keyboard focus ring inside a clipped control using
// the active theme from read, so theme changes update in place.
func FocusInsetFrom(el ui.Element, read func() theme.Theme, radius func(theme.Theme) float32) {
	ui.Effect(func() { el.FocusVisible(); read(); el.Repaint() })
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !el.FocusVisible() {
			return
		}
		t := ui.Untrack(read)
		rad := t.ControlRadius
		if radius != nil {
			rad = radius(t)
		}
		const inset, width = 2, 2
		if r.W > 2*inset && r.H > 2*inset {
			box := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
			corner.Stroke(p, box, corner.Uniform(max(0, rad-inset)), width, t.FocusLine)
		}
	})
}

// FocusInset paints the keyboard focus ring inside a clipped control.
func FocusInset(el ui.Element, color sty.Color, radius float32) {
	ui.Effect(func() { el.FocusVisible(); el.Repaint() })
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !el.FocusVisible() {
			return
		}
		const inset, width = 2, 2
		if r.W > 2*inset && r.H > 2*inset {
			box := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
			corner.Stroke(p, box, corner.Uniform(max(0, radius-inset)), width, color)
		}
	})
}

// Line is one of the stylesheet's inner shadows: "inset 0 1px 0" a line of light
// along the top, "inset 0 -1px 0" a line of shade along the bottom, and
// "inset 0 0 0 1px" a ring inside the edge. The design system draws them hard,
// without blur.
type Line struct {
	X, Y, Blur, Spread float32
	C                  sty.Color
}

// Draw paints fill, the inner lines and the border of a box r rounded by
// radius (as continuous squircle corners), with a border width.
//
// The lines along an edge taper toward their ends by ends, as light gathers
// where a pane's rounded corners turn away from it; ends of 1 draws them flat,
// as the stylesheet does.
func Draw(p *ui.Painter, r ui.Rect, radius, border float32, fill, borderColor sty.Color, insets []Line, ends float32) {
	DrawRadii(p, r, corner.Uniform(radius), border, fill, borderColor, insets, ends)
}

// DrawRadii paints fill, the inner lines and the border of a box r with four
// independent continuous-corner radii (TL, TR, BR, BL).
func DrawRadii(p *ui.Painter, r ui.Rect, radii [4]float32, border float32, fill, borderColor sty.Color, insets []Line, ends float32) {
	inner, innerRadii := insetBox(r, radii, border)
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

func insetBox(r ui.Rect, radii [4]float32, border float32) (ui.Rect, [4]float32) {
	inner := ui.Rect{
		X: r.X + border, Y: r.Y + border,
		W: max(r.W-2*border, 0), H: max(r.H-2*border, 0),
	}
	var innerRadii [4]float32
	for i := range radii {
		innerRadii[i] = max(radii[i]-border, 0)
	}
	return inner, innerRadii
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
	if ends < 1 {
		h = min(r.H, max(h, 1/p.Scale()))
	}
	band := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}
	if l.Y < 0 {
		band.Y = r.Y + r.H - h
	}
	corner.Clip(p, r, radii, func() {
		Glint(p, band, 0, l.C, ends)
	})
}

// Glint tapers a single bright stroke along its long axis. It also works
// for separators and ticks too thin to contain a second contour.
func Glint(p *ui.Painter, band ui.Rect, radius float32, color sty.Color, ends float32) {
	angle := float32(90)
	if band.H > band.W {
		angle = 180
	}
	if p.Preferences().HighContrast || p.Preferences().ReduceTransparency {
		ends = 1
	}
	if ends >= 1 {
		p.Fill(band, color, radius)
		return
	}
	dim := color.Alpha(ends)
	outer := (1 - span) / 2
	p.FillGradient(band, ui.LinearGradient{
		Angle: angle,
		Stops: []ui.GradientStop{
			{Color: dim, At: 0},
			{Color: dim, At: outer},
			{Color: color, At: outer + span/2},
			{Color: dim, At: 1 - outer},
			{Color: dim, At: 1},
		},
	}, radius)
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
func Ring(p *ui.Painter, r ui.Rect, radius, width float32, c sty.Color) {
	RingRadii(p, r, corner.Uniform(radius), width, c)
}

// RingRadii paints the hairline round the outside of r with four independent
// continuous-corner radii (TL, TR, BR, BL).
func RingRadii(p *ui.Painter, r ui.Rect, radii [4]float32, width float32, c sty.Color) {
	if width <= 0 || c.A == 0 {
		return
	}
	// A device pixel at least, so that the line still stands outside a box
	// whose edge rounds over it where a DIP is a pixel.
	width = max(width, 1/p.Scale())
	outer := ui.Rect{X: r.X - width, Y: r.Y - width, W: r.W + 2*width, H: r.H + 2*width}
	if !corner.HasRadius(radii) {
		p.Border(outer, c, width, 0)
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

// GlassValue extracts the glass configuration for tint and interaction queries.
func GlassValue(m ui.Material) (glass.Glass, bool) {
	switch g := m.(type) {
	case Liquid:
		return glass.Glass(g), true
	case glass.Glass:
		return g, true
	case *glass.Glass:
		if g != nil {
			return *g, true
		}
	}
	return glass.Glass{}, false
}
