// Package liquid draws Liquid Glass in mygo's native UI with the optics of
// Glass-HQ's liquid-glass: a 20 DIP lens band, 60 DIP displacement, the
// reference's calibrated tone curves and its luminance-modulated tint.
//
// It is a ui.Material, so it fills any element that has a Radius:
//
//	ui.Row(c).Padding(8, 16).Radius(22).Material(liquid.Material{
//		Style:       liquid.Regular,
//		Refraction:  60,
//		Bezel:       20,
//		Specular:    true,
//		Interactive: true,
//	})
//
// The pane reads what the frame painted under it. Regular frosts it by 7.33
// DIPs and tones it; Clear skips the frost. On a software renderer the pane
// uses blur, tint and an outline to keep interactive frames inexpensive.
// SoftwareLens enables the full lens for offline snapshots.
//
// Its light is the design system's, not the reference's diagonal specular: one
// device pixel along the top and bottom edges, the sides left to the pane's
// shade.
//
// The material is a prototype of the reference implementation's optics, not a
// port of its WebGPU maps and SVG filters. Regular's second, wide fill blur is
// approximated (mygo reads one backdrop, not two), while the corner geometry
// uses the reference's continuous-corner (squircle) SDF (SQUIRCLE = 0.8125,
// default smoothing = 1.0).
package liquid

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
)

// ConcentricRadii computes the four corner radii (TL, TR, BR, BL) of an inner
// rect nested inside a container of size (containerW, containerH) with
// containerRadii, mirroring Glass-HQ/liquid-glass's concentricRadii().
func ConcentricRadii(inner ui.Rect, containerW, containerH float32, containerRadii, own [4]float32) [4]float32 {
	return corner.ConcentricRadii(inner, containerW, containerH, containerRadii, own)
}

// LiftedLens returns a clear magnifying lens material tuned for a raised
// interactive pill (such as a pressed tab or sidebar pane), following
// Glass-HQ/liquid-glass's lensAt() proportions: only the outer ~12% bends with
// a ~15.5% rim displacement, keeping the center ~76% flat and legible with a
// subtle magnification and zero duplicated ghost text.
func LiftedLens(base ui.Material, lift float32) Material {
	if lift < 0 {
		lift = 0
	} else if lift > 1 {
		lift = 1
	}
	var m Material
	if lm, ok := base.(Material); ok {
		m = lm
	}
	m.Style = Clear
	m.Specular = true
	// Clear explicit large panel values so paintLens applies the lifted-lens
	// short-side proportions (Bezel ~12%, Refraction ~15.5%).
	m.Bezel = 0
	m.Refraction = 0
	if m.Magnify <= 0 {
		m.Magnify = 1 + 0.06*lift
	} else {
		m.Magnify *= 1 + 0.06*lift
	}
	m.lift = lift
	return m
}

// Style is the glass's material.
type Style uint8

const (
	// Clear barely frosts what shows through: for glass over photos and video,
	// where the content on it brings its own contrast.
	Clear Style = iota
	// Regular frosts and tones what shows through so that content on it reads
	// over anything: for bars, buttons and panels.
	Regular
)

// Material is a pane of Liquid Glass, a ui.Material.
type Material struct {
	// Style is Clear or Regular.
	Style Style
	// Tint colors the glass, its alpha blending the tint over the toned
	// backdrop as AppKit's does. A zero alpha draws no tint.
	Tint ui.Color
	// Refraction is how far, at most, the lens bends what shows through,
	// toward the pane's middle, in DIPs. Zero is the reference's 60; it is
	// clamped to 90% of the pane's shorter side.
	Refraction float32
	// Bezel is how deep the lens curves, in DIPs. Zero is the reference's 20;
	// it is clamped to half the pane's shorter side.
	Bezel float32
	// Magnify scales what shows through the lens around its center, as a raised
	// tab or thumb lens does (e.g. 1.08 for an 8% magnification). Zero defaults
	// to 1 (no magnification).
	Magnify float32
	// Specular lights the rim along the top and the bottom edges, fixed, as
	// the design system's own panes are lit: one device pixel of light, the
	// sides left to the pane's edge. It does not follow the pointer.
	Specular bool
	// Interactive grows the pane a little while it is pressed and lights its
	// rim while the pointer rests on it, as AppKit's interactive glass does.
	Interactive bool
	// SoftwareLens enables full optical rendering on a software renderer for
	// offline snapshots. The default uses cheaper drawing primitives there.
	SoftwareLens bool
	// Smoothing controls continuous-corner (squircle) curvature in (0, 1],
	// matching Glass-HQ/liquid-glass's uSmoothing (SQUIRCLE = 0.8125).
	// Zero defaults to 1.0 (full Apple continuous corners). Set Circular to
	// true for standard circular arcs (smoothing = 0).
	Smoothing float32
	// Circular forces standard circular corner arcs instead of continuous
	// squircle corners.
	Circular bool

	// hover, press and lift are the eased state of an interactive or raised pane.
	hover, press, lift float32
}

func (m Material) smoothing() float32 {
	if m.Circular {
		return 0
	}
	if m.Smoothing <= 0 {
		return corner.DefaultSmoothing
	}
	if m.Smoothing > 1 {
		return 1
	}
	return m.Smoothing
}

// BuildMaterial follows the element's hover and press when the material is
// interactive.
func (m Material) BuildMaterial(e ui.Element) ui.Material {
	if !m.Interactive {
		return m
	}
	hover := float32(0)
	if e.Hovered() {
		hover = 1
	}
	press := float32(0)
	if e.Pressed() {
		press = 1
	}
	m.hover = e.AnimateTo("gg:liquid-hover", hover,
		ui.Animation{Spring: ui.SpringOptions{Duration: 160 * time.Millisecond}})
	m.press = e.AnimateTo("gg:liquid-press", press,
		ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.2}})
	return m
}

// PaintMaterial paints the glass over box, rounded by radii.
func (m Material) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	if p.Preferences().ReduceTransparency {
		m.paintOpaque(p, box, radii)
		return
	}

	// An interactive pane grows as it is pressed. The reference scales the
	// whole surface, text included; growing the glass alone keeps the text
	// sharp, as mygo's own glass plugin does.
	box, radii = m.grown(box, radii)

	if !p.Accelerated() && !m.SoftwareLens {
		m.paintSoftware(p, box, radii)
		return
	}
	m.paintLens(p, box, radii)
}

// grown returns the box and corner radii the pane is painted with, expanded by
// the press of an interactive pane. The glass by itself grows, not the content
// over it, and by the same amount PaintMaterial paints it, so a caller drawing
// over the pane covers what it sees.
func (m Material) grown(box ui.Rect, radii [4]float32) (ui.Rect, [4]float32) {
	if !m.Interactive || m.press <= 0 {
		return box, radii
	}
	g := min(0.16, 8/max(box.W, box.H)) * m.press
	dx, dy := box.W*g/2, box.H*g/2
	box = ui.Rect{X: box.X - dx, Y: box.Y - dy, W: box.W + 2*dx, H: box.H + 2*dy}
	d := (dx + dy) / 2
	for i := range radii {
		if radii[i] > 0 {
			radii[i] += d
		}
	}
	return box, radii
}

// GlowBox returns the box and corner radius the pane is painted at for el,
// including the growth of an interactive press. A press highlight drawn over
// that box, rounded by that radius, reaches the grown pane's edge instead of
// stopping where the element's own box did.
func (m Material) GlowBox(el ui.Element, box ui.Rect, radius float32) (ui.Rect, float32) {
	if !m.Interactive {
		return box, radius
	}
	if !el.Valid() {
		return box, radius
	}
	if built, ok := m.BuildMaterial(el).(Material); ok {
		m = built
	}
	radii := [4]float32{radius, radius, radius, radius}
	box, radii = m.grown(box, radii)
	return box, radii[0]
}

const frostBlur = 7.33

func (m Material) paintLens(p *ui.Painter, box ui.Rect, radii [4]float32) {
	shortSide := min(box.W, box.H)
	if shortSide <= 0 {
		return
	}
	var bezel, refraction float32
	if m.lift > 0 || m.Magnify > 1.001 {
		// Raised optical lens (Glass-HQ/liquid-glass lensAt standard):
		// only the outer ~12% bends with ~15.5% max rim displacement, leaving
		// the center ~76% flat and sharp without duplicated ghost text.
		lift := m.lift
		if lift <= 0 {
			lift = 1
		}
		bezel = m.Bezel
		if bezel <= 0 {
			bezel = max(1, 0.12*shortSide)
		}
		bezel = min(bezel, max(1, 0.14*shortSide))
		refraction = m.Refraction
		if refraction <= 0 {
			refraction = max(1, 0.155*shortSide*lift)
		}
		refraction = min(refraction, max(1, 0.18*shortSide))
	} else {
		// Standard glass surface: cap bezel to 22% of the shorter side (so at
		// least 56% of the center stays unbent) and refraction to 28% (so rim
		// samples never pull across the center to duplicate text).
		bezel = m.Bezel
		if bezel <= 0 {
			bezel = 16
		}
		bezel = min(bezel, max(1, 0.22*shortSide))
		refraction = m.Refraction
		if refraction <= 0 {
			refraction = 36
		}
		refraction = min(refraction, max(1, 0.28*shortSide))
	}
	if bezel <= 0 || refraction <= 0 {
		return
	}

	dark := p.Theme().Dark
	tone := toneFor(m.Style, dark)
	rim, shade := float32(0), float32(0)
	if m.Specular {
		rim, shade = 0.55, 0.30
		if dark {
			rim, shade = 0.62, 0.36
		}
	}
	if rim > 0 && m.hover > 0 {
		rim = min(rim+0.18*m.hover, 1)
	}
	tint := [4]float32{
		float32(m.Tint.R) / 255, float32(m.Tint.G) / 255,
		float32(m.Tint.B) / 255, float32(m.Tint.A) / 255,
	}
	if tint[3] > 0 {
		tint[3] = min(tint[3]*(1+0.1*m.hover), 1)
	}
	// The light runs along the top and the bottom edges, and never moves
	// with the pointer.
	lx, ly := float32(0), float32(-1)
	blur := float32(0)
	if m.Style == Regular {
		blur = frostBlur
	}
	magnify := m.Magnify
	if magnify <= 0 {
		magnify = 1
	}
	lensShader.Draw(p, box, shader.Options{
		BackdropBlur: blur,
		Uniforms: map[string]any{
			"Bezel":         bezel,
			"DepthInv":      1 / bezel,
			"Refraction":    refraction,
			"Magnify":       magnify,
			"Radii":         fitRadii(box, radii),
			"Smoothing":     m.smoothing(),
			"HighContrast":  boolFloat(p.Preferences().HighContrast),
			"Outline":       p.Theme().Text,
			"Clear":         boolFloat(m.Style == Clear),
			"ToneA":         tone.a,
			"ToneB":         tone.b,
			"ToneQ":         tone.q,
			"Chroma":        tone.chroma,
			"ToneWeight":    tone.weight,
			"ShadowLift":    tone.shadowLift,
			"Rolloff":       tone.rolloff,
			"TintWeight":    tone.tintWeight,
			"TintSlope":     tone.tintSlope,
			"TintIntercept": tone.tintIntercept,
			"Rim":           rim,
			"Shade":         shade,
			"Light":         []float32{lx, ly},
			"Tint":          tint,
			"TintBody":      tone.body,
		},
	})
}

// paintSoftware avoids running the Kage interpreter for every device pixel.
// Blur reads premultiplied RGBA, including transparent parts of the backdrop.
func (m Material) paintSoftware(p *ui.Painter, box ui.Rect, radii [4]float32) {
	sm := m.smoothing()
	if m.Style == Regular {
		if corner.HasRadius(radii) && sm > 0 {
			p.ClipPath(corner.Path(box, radii, sm), func() {
				glass.Blur{Radius: frostBlur}.PaintMaterial(p, box, [4]float32{})
			})
		} else {
			glass.Blur{Radius: frostBlur}.PaintMaterial(p, box, radii)
		}
	}
	if m.Tint.A != 0 {
		tint := m.Tint.Alpha(0.88 + 0.1*m.hover)
		if corner.HasRadius(radii) && sm > 0 {
			p.FillPath(corner.Path(box, radii, sm), tint)
		} else {
			p.FillRadii(box, radii, tint)
		}
	}
	// The pane's edge, and the light along its top and bottom, as the lens
	// draws them: a device pixel each, the sides left to the edge.
	edge := p.Theme().Text.Alpha(0.16)
	light := ui.Color{}
	if m.Specular {
		light = ui.RGB(255, 255, 255).Alpha(0.45 + 0.18*m.hover)
	}
	width := 1 / p.Scale()
	if p.Preferences().HighContrast {
		edge, light, width = p.Theme().Text, ui.Color{}, 2
	}
	strokeRadii(p, box, radii, edge, width, sm)
	lightLines(p, box, radii, light, width, sm)
}

// lightLines lights the top and bottom edges of a pane, width DIPs thick,
// within its rounded shape so that the light follows the corners.
func lightLines(p *ui.Painter, box ui.Rect, radii [4]float32, c ui.Color, width, smoothing float32) {
	if c.A == 0 || box.W <= 0 || box.H <= 0 {
		return
	}
	drawBands := func() {
		p.Fill(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: width}, c, 0)
		p.Fill(ui.Rect{X: box.X, Y: box.Y + box.H - width, W: box.W, H: width}, c, 0)
	}
	if corner.HasRadius(radii) && smoothing > 0 {
		p.ClipPath(corner.Path(box, radii, smoothing), drawBands)
		return
	}
	p.Clip(box, radii[0], drawBands)
}

// Fit adjacent corners to their shared side, keeping their proportions.
// An individual corner can extend past the center of the pane.
func fitRadii(box ui.Rect, r [4]float32) [4]float32 {
	return corner.FitRadii(box.W, box.H, r)
}

func strokeRadii(p *ui.Painter, box ui.Rect, radii [4]float32, c ui.Color, width, smoothing float32) {
	if !corner.HasRadius(radii) {
		p.Stroke(box, c, 0, width)
		return
	}
	if smoothing <= 0 && radii == [4]float32{radii[0], radii[0], radii[0], radii[0]} {
		p.Stroke(box, c, radii[0], width)
		return
	}
	if 2*width >= min(box.W, box.H) {
		if smoothing > 0 {
			p.FillPath(corner.Path(box, radii, smoothing), c)
		} else {
			p.FillRadii(box, radii, c)
		}
		return
	}
	// StrokePath is centered on its curve. Inset the centerline by half
	// the stroke width so even a square corner stays inside the pane.
	inset := width / 2
	inner := ui.Rect{
		X: box.X + inset,
		Y: box.Y + inset,
		W: box.W - 2*inset,
		H: box.H - 2*inset,
	}
	r := fitRadii(box, radii)
	for i := range r {
		r[i] = max(r[i]-inset, 0)
	}
	path := corner.Path(inner, r, smoothing)
	path.Join(ui.RoundJoin)
	p.StrokePath(path, width, c)
}

// paintOpaque paints the flat pane Reduce Transparency asks for: the theme's
// surface, or the page's color for Clear glass, made fully opaque. A theme's
// Surface may be translucent (goglass's Card is), and filling it as it is would
// let a black background show through one pane and a white one through another.
func (m Material) paintOpaque(p *ui.Painter, box ui.Rect, radii [4]float32) {
	c := p.Theme().Background
	c.A = 255
	if m.Style == Regular {
		c = p.Theme().Surface.Over(c)
	}
	if m.Tint.A > 0 {
		c = c.Mix(m.Tint, float32(m.Tint.A)/255*0.88)
	}
	c.A = 255
	sm := m.smoothing()
	if corner.HasRadius(radii) && sm > 0 {
		p.FillPath(corner.Path(box, radii, sm), c)
	} else {
		p.FillRadii(box, radii, c)
	}
	if p.Preferences().HighContrast {
		strokeRadii(p, box, radii, p.Theme().Text, 2, sm)
	}
}

// tone is one appearance and material of the reference's calibrated tone.
type tone struct {
	a, b, q, chroma, weight  float32
	shadowLift, rolloff      float32
	tintWeight               float32
	tintSlope, tintIntercept float32
	body                     float32
}

// toneFor returns the reference's tone for style and appearance. The Regular
// curve is its per-channel table; the Clear one is its shadow lift and the
// shallow tint the reference mixes over it. The reference's extra lift for
// glass nested inside glass is not applied: a material cannot see its parents.
func toneFor(style Style, dark bool) tone {
	if style == Regular {
		if dark {
			return tone{a: 0.105, b: 0.83, q: -0.2091, chroma: 1.0648, weight: 0.9, body: 0.78}
		}
		return tone{a: 0.36, b: 0.67, q: -0.1113, chroma: 1.1031, weight: 0.8, body: 0.78}
	}
	t := tone{body: 0.68}
	if dark {
		t.shadowLift, t.rolloff = 0.15, 0.2
		t.tintWeight, t.tintSlope, t.tintIntercept = 0.14, 0.38, 0.2
	} else {
		t.shadowLift = 0.18
		t.tintWeight, t.tintSlope, t.tintIntercept = 0.06, 0.78, 0.26
	}
	return t
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// lensShader is the pane's fragment shader: the reference's lens, its
// per-channel tone, its tint and a one-device-pixel rim light along the top and
// bottom edges. It reads what the frame painted under the pane through
// backdropSample, blurred by Options.BackdropBlur.
var lensShader = shader.MustCompile(`package main

var Bezel float
var DepthInv float
var Refraction float
var Magnify float
var Radii vec4
var Smoothing float
var HighContrast float
var Outline vec4
var Clear float
var ToneA float
var ToneB float
var ToneQ float
var Chroma float
var ToneWeight float
var ShadowLift float
var Rolloff float
var TintWeight float
var TintSlope float
var TintIntercept float
var Rim float
var Shade float
var Light vec2
var Tint vec4
var TintBody float

// Continuous corners matching Glass-HQ/liquid-glass (glass.frag.glsl):
// a squircle at SQUIRCLE = 0.8125 with default Smoothing = 1.0.
const squircle = 0.8125
const halfPi = 1.5707963

func transition(s, psi float) vec2 {
	pa := halfPi - 0.7853982*s
	span := halfPi + atan(s) - pa
	if s < 0.001 || psi <= pa {
		return vec2(1, 0)
	}
	u := clamp((psi-pa)/span, 0, 1)
	root := sqrt(1 + s*s)
	m1 := s * root * span
	s2 := s * s
	k1 := s2 * (-0.76417 + s*(0.00658+s*(1.63745-0.77474*s)))
	k2 := s2 * (0.29963 + s*(-0.15395+s*(0.60184+0.57503*s)))
	u2 := u * u
	v := 1 - u
	hermite := (2*u2*u - 3*u2 + 1) + (3*u2-2*u2*u)*root + (u2*u-u2)*m1
	dHermite := (6*u2 - 6*u) + (6*u-6*u2)*root + (3*u2-2*u)*m1
	bump := u2 * v * v
	dBump := 2*u*v*v - 2*u2*v
	value := hermite + k1*bump + k2*bump*u
	slope := dHermite + k1*dBump + k2*(dBump*u+bump)
	return vec2(value, slope/span)
}

// shapeField returns vec3(normal.x, normal.y, signedDistance) for a box of
// half-size h with four continuous corners (Radii = TL, TR, BR, BL).
func shapeField(rel, h vec2, radii vec4, smoothing, bezel float) vec3 {
	splitLeft := h.y * (2*radii.x/max(radii.x+radii.w, 0.001) - 1)
	splitRight := h.y * (2*radii.y/max(radii.y+radii.z, 0.001) - 1)
	splitY := splitRight
	if rel.x < 0 {
		splitY = splitLeft
	}
	top := rel.y < splitY

	splitTop := h.x * (2*radii.x/max(radii.x+radii.y, 0.001) - 1)
	splitBottom := h.x * (2*radii.w/max(radii.w+radii.z, 0.001) - 1)
	splitX := splitBottom
	if top {
		splitX = splitTop
	}
	left := rel.x < splitX

	r := radii.z
	if left {
		if top {
			r = radii.x
		} else {
			r = radii.w
		}
	} else if top {
		r = radii.y
	}

	shareY := h.y - splitRight
	if left {
		if top {
			shareY = splitLeft + h.y
		} else {
			shareY = h.y - splitLeft
		}
	} else if top {
		shareY = splitRight + h.y
	}

	shareX := h.x - splitBottom
	if top {
		if left {
			shareX = splitTop + h.x
		} else {
			shareX = h.x - splitTop
		}
	} else if left {
		shareX = splitBottom + h.x
	}

	r = min(r, min(shareX, shareY))
	most := squircle * clamp(smoothing, 0, 1)
	sTop := float(0)
	sSide := float(0)
	if r > 0.001 {
		sTop = clamp(shareX/r-1, 0, most)
		sSide = clamp(shareY/r-1, 0, most)
	}

	side := vec2(1, 1)
	if left {
		side.x = -1
	}
	if top {
		side.y = -1
	}
	q := rel*side - (h - vec2(r))
	edge := max(q.x, q.y) - r
	span := length(q)
	phi := atan2(q.y, q.x)
	if r > 0.001 && span > 0.0001 && phi >= -atan(sSide) && phi <= halfPi+atan(sTop) {
		u := q / span
		var shape vec2
		if phi > 0.7853982 {
			shape = transition(sTop, phi)
		} else {
			shape = transition(sSide, halfPi-phi) * vec2(1, -1)
		}
		rho := r * shape.x
		slope := shape.y / shape.x
		stretch := sqrt(1 + slope*slope)
		n := (u - slope*vec2(-u.y, u.x)) / stretch * side
		return vec3(n.x, n.y, max((span-rho)/stretch, edge))
	}
	var n vec2
	if max(q.x, q.y) > 0 {
		if q.x > q.y {
			n = vec2(1, 0) * side
		} else {
			n = vec2(0, 1) * side
		}
	} else {
		w := exp((q - vec2(max(q.x, q.y))) / max(bezel*0.35, 1))
		n = normalize(w * side)
	}
	return vec3(n.x, n.y, edge)
}

func regularTone(v float) float {
	return clamp(mix(v, ToneA+ToneB*v+ToneQ*v*v, ToneWeight), 0, 1)
}

func clearTone(v float) float {
	tone := v + ShadowLift*pow(max(1-v, 0), 3) - Rolloff*v*v*v
	tinted := TintSlope*v + TintIntercept
	return clamp(mix(tone, tinted, TintWeight), 0, 1)
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	half := size * 0.5
	p := pos - half
	toSide := half - abs(p)
	field := shapeField(p, half, Radii, Smoothing, Bezel)
	d := field.z
	n := field.xy
	// The rectangular draw already covers the straight edges.
	alpha := float(1)
	if d > -min(toSide.x, toSide.y) {
		alpha = clamp(0.5-d*pixelScale(), 0, 1)
	}
	if alpha <= 0 {
		return vec4(0, 0, 0, 0)
	}
	t := max(-d, 0)
	depth := clamp(t*DepthInv, 0, 1)
	edge := 1 - sqrt((2-depth)*depth)
	q := p / max(Magnify, 0.001)
	if t < Bezel {
		q = q - n*(Refraction*edge)
	}
	sample := backdropSample(q+half)
	c := sample.rgb / max(sample.a, 0.000001)
	if Clear > 0.5 {
		c = vec3(clearTone(c.r), clearTone(c.g), clearTone(c.b))
	} else {
		c = vec3(regularTone(c.r), regularTone(c.g), regularTone(c.b))
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		c = clamp(vec3(l)+(c-vec3(l))*Chroma, 0, 1)
	}
	if Tint.a > 0 {
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		tinted := Tint.rgb * (TintBody + (1-TintBody)*l)
		c = mix(c, tinted, Tint.a)
	}
	// The rim is hairline work: the first device pixel of the pane, along
	// the edges the light faces.
	px := t * pixelScale()
	if Rim > 0 && px < 1.5 {
		band := clamp(1.5-px, 0, 1)
		facing := abs(dot(n, Light))
		spec := pow(clamp((facing-0.12)/0.68, 0, 1), 1.3)
		c = mix(c, vec3(1), spec*Rim*band)
		c = c * (1 - (1-facing)*Shade*band)
	}
	result := vec4(c*sample.a, sample.a)
	if HighContrast > 0 {
		ring := clamp((2-t)*pixelScale()+0.5, 0, 1) * Outline.a
		result = mix(result, vec4(Outline.rgb, 1), ring)
	}
	return result*alpha
}
`)
