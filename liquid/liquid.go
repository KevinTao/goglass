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
// The material is a prototype of the reference implementation's optics, not a
// port of its WebGPU maps and SVG filters. Two of its features are approximated:
// Regular's second, wide fill blur (mygo reads one backdrop, not two), and the
// continuous-corner SDF (the lens uses circular corners).
package liquid

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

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
	// Specular lights the rim from the top left and the bottom right, fixed,
	// as the reference's specular layer does at rest. It does not follow the
	// pointer: the rim stays put while the pointer moves.
	Specular bool
	// Interactive grows the pane a little while it is pressed and lights its
	// rim while the pointer rests on it, as AppKit's interactive glass does.
	Interactive bool
	// SoftwareLens enables full optical rendering on a software renderer for
	// offline snapshots. The default uses cheaper drawing primitives there.
	SoftwareLens bool

	// hover and press are the eased state of an interactive pane.
	hover, press float32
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
	if m.Interactive && m.press > 0 {
		g := min(0.16, 8/max(box.W, box.H)) * m.press
		dx, dy := box.W*g/2, box.H*g/2
		box = ui.Rect{X: box.X - dx, Y: box.Y - dy, W: box.W + 2*dx, H: box.H + 2*dy}
		d := (dx + dy) / 2
		for i := range radii {
			if radii[i] > 0 {
				radii[i] += d
			}
		}
	}

	if !p.Accelerated() && !m.SoftwareLens {
		m.paintSoftware(p, box, radii)
		return
	}
	m.paintLens(p, box, radii)
}

const frostBlur = 7.33

func (m Material) paintLens(p *ui.Painter, box ui.Rect, radii [4]float32) {
	bezel := m.Bezel
	if bezel <= 0 {
		bezel = 20
	}
	bezel = min(bezel, min(box.W, box.H)/2)
	refraction := m.Refraction
	if refraction <= 0 {
		refraction = 60
	}
	refraction = min(refraction, 0.9*min(box.W, box.H))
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
	// The light rests at the top left and the bottom right, as the
	// reference's specular layer does, and never moves with the pointer.
	lx, ly := float32(-0.70710678), float32(-0.70710678)
	blur := float32(0)
	if m.Style == Regular {
		blur = frostBlur
	}
	lensShader.Draw(p, box, shader.Options{
		BackdropBlur: blur,
		Uniforms: map[string]any{
			"Bezel":         bezel,
			"DepthInv":      1 / bezel,
			"Refraction":    refraction,
			"Radii":         fitRadii(box, radii),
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
	if m.Style == Regular {
		glass.Blur{Radius: frostBlur}.PaintMaterial(p, box, radii)
	}
	if m.Tint.A != 0 {
		p.FillRadii(box, radii, m.Tint.Alpha(0.88+0.1*m.hover))
	}
	color := p.Theme().Text.Alpha(0.16)
	if m.Specular {
		color = ui.RGB(255, 255, 255).Alpha(0.45 + 0.18*m.hover)
	}
	width := 1 / p.Scale()
	if p.Preferences().HighContrast {
		color, width = p.Theme().Text, 2
	}
	strokeRadii(p, box, radii, color, width)
}

// Fit adjacent corners to their shared side, keeping their proportions.
// An individual corner can extend past the center of the pane.
func fitRadii(box ui.Rect, r [4]float32) [4]float32 {
	for i := range r {
		r[i] = max(r[i], 0)
	}
	width := max(box.W, r[0]+r[1], r[3]+r[2])
	height := max(box.H, r[0]+r[3], r[1]+r[2])
	scale := min(box.W/width, box.H/height)
	for i := range r {
		r[i] *= scale
	}
	return r
}

func strokeRadii(p *ui.Painter, box ui.Rect, radii [4]float32, c ui.Color, width float32) {
	if radii == [4]float32{radii[0], radii[0], radii[0], radii[0]} {
		p.Stroke(box, c, radii[0], width)
		return
	}
	if 2*width >= min(box.W, box.H) {
		p.FillRadii(box, radii, c)
		return
	}
	// StrokePath is centered on its curve. Inset the centerline by half
	// the stroke width so even a square corner stays inside the pane.
	inset := width / 2
	x, y := box.X+inset, box.Y+inset
	right, bottom := box.X+box.W-inset, box.Y+box.H-inset
	r := fitRadii(box, radii)
	for i := range r {
		r[i] = max(r[i]-inset, 0)
	}
	r = fitRadii(ui.Rect{W: right - x, H: bottom - y}, r)
	const k = 0.55228475 // cubic control distance for a quarter circle
	var path ui.Path
	path.MoveTo(x+r[0], y).LineTo(right-r[1], y).
		CubeTo(right-(1-k)*r[1], y, right, y+(1-k)*r[1], right, y+r[1]).
		LineTo(right, bottom-r[2]).
		CubeTo(right, bottom-(1-k)*r[2], right-(1-k)*r[2], bottom, right-r[2], bottom).
		LineTo(x+r[3], bottom).
		CubeTo(x+(1-k)*r[3], bottom, x, bottom-(1-k)*r[3], x, bottom-r[3]).
		LineTo(x, y+r[0]).
		CubeTo(x, y+(1-k)*r[0], x+(1-k)*r[0], y, x+r[0], y).
		Close().Join(ui.MiterJoin)
	p.StrokePath(&path, width, c)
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
	p.FillRadii(box, radii, c)
	if p.Preferences().HighContrast {
		strokeRadii(p, box, radii, p.Theme().Text, 2)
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

// lensShader is the pane's fragment shader: the reference's lens, its per-channel
// tone, its tint and a one-pixel rim light. It reads what the frame painted
// under the pane through backdropSample, blurred by Options.BackdropBlur.
var lensShader = shader.MustCompile(`package main

var Bezel float
var DepthInv float
var Refraction float
var Radii vec4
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

// field holds the outward normal and signed distance. Only a point in
// the corner's arc quadrant can be closer to the arc than to a side.
func cornerField(field vec3, toSides vec2, direction vec2, r float) vec3 {
	q := vec2(r) - toSides
	if q.x > 0 && q.y > 0 {
		lengthQ := length(q)
		if lengthQ-r > field.z {
			return vec3(direction*q/lengthQ, lengthQ-r)
		}
	}
	return field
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
	field := vec3(0, sign(p.y), -toSide.y)
	if toSide.x < toSide.y {
		field = vec3(sign(p.x), 0, -toSide.x)
	}
	opposite := size - pos
	field = cornerField(field, pos, vec2(-1,-1), Radii.x)
	field = cornerField(field, vec2(opposite.x,pos.y), vec2(1,-1), Radii.y)
	field = cornerField(field, opposite, vec2(1,1), Radii.z)
	field = cornerField(field, vec2(pos.x,opposite.y), vec2(-1,1), Radii.w)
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
	q := p
	if t < Bezel {
		q = p - n*(Refraction*edge)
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
	if Rim > 0 && t < 1.5 {
		band := clamp(1-abs(t-0.5), 0, 1)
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
