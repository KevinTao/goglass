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
	"math"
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
	// A lifted lens paints above text and icons: keep its interior crystal
	// clear (no nested white veil, light tint only) so underlying labels stay
	// sharp and legible while the outer bezel bends and catches light.
	m.Nested = false
	if m.Tint.A > 0 {
		m.Tint.A = uint8(float32(m.Tint.A) * 0.25)
	}
	// Clear explicit large panel values so paintLens applies the lifted-lens
	// short-side proportions (Bezel ~12%, Refraction ~15.5%).
	m.Bezel = 0
	m.Refraction = 0
	if m.Magnify <= 0 {
		m.Magnify = 1 + 0.06*lift
	} else {
		m.Magnify *= 1 + 0.06*lift
	}
	if f := 0.55 * lift; m.Fresnel < f {
		m.Fresnel = f
	}
	if d := 0.65 * lift; m.Dispersion < d {
		m.Dispersion = d
	}
	m.AdaptiveRim = true
	m.lift = lift
	return m
}

// Enhanced returns m with goglass's calibrated optical defaults enabled:
// chromatic bezel dispersion (0.48) and smooth backdrop-luminance-adaptive rim
// contrast, while keeping the outer 1-device-pixel specular rim razor-sharp.
// Any field already set to a non-zero value on m is preserved.
func (m Material) Enhanced() Material {
	if m.Dispersion == 0 {
		m.Dispersion = 0.48
	}
	m.AdaptiveRim = true
	return m
}

// AsNested returns a copy of m marked as nested glass sitting inside a parent
// glass container, tightening bezel/refraction, reducing double-blur, adding a
// subtle surface lift, and boosting rim separation.
func (m Material) AsNested() Material {
	m.Nested = true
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

// BezelProfile selects the refractive cross-section curve across the glass
// bezel.
type BezelProfile uint8

const (
	// BezelCircle is the classic convex circular-arc lens profile (default),
	// pulling strongest right at the outer rim.
	BezelCircle BezelProfile = iota
	// BezelSoft is a gently eased S-curve bevel suited to large glass cards
	// and panels, reducing edge pinching near content.
	BezelSoft
	// BezelConcave bends light outward like a recessed glass groove or track
	// (such as slider rails and gauge channels).
	BezelConcave
)

// String names the bezel refraction profile.
func (p BezelProfile) String() string {
	switch p {
	case BezelSoft:
		return "Soft"
	case BezelConcave:
		return "Concave"
	default:
		return "Circle"
	}
}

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
	// BezelProfile selects the refractive cross-section curve across Bezel
	// (BezelCircle by default, BezelSoft for gentle panel bevels, BezelConcave
	// for recessed grooves).
	BezelProfile BezelProfile
	// Magnify scales what shows through the lens around its center, as a raised
	// tab or thumb lens does (e.g. 1.08 for an 8% magnification). Zero defaults
	// to 1 (no magnification).
	Magnify float32
	// Specular lights the rim along the top and the bottom edges, fixed, as
	// the design system's own panes are lit: one device pixel of light, the
	// sides left to the pane's edge. It does not follow the pointer.
	Specular bool
	// Dispersion controls chromatic edge aberration in the curved bezel in
	// [0, 1]. Zero uses a calibrated optical default (0.40 for Clear, 0.32 for
	// Regular) so refracting edges exhibit natural prism color fringing; a
	// negative value explicitly disables chromatic dispersion.
	Dispersion float32
	// Fresnel adds smooth angle-dependent glass bevel reflectivity across the
	// bezel in [0, 1] (0 keeps the classic 1px hairline specular). When
	// positive, Specular wraps smoothly around corners with an inward frosted
	// catch-light.
	Fresnel float32
	// LightAngle rotates the specular light direction in degrees (e.g. -135
	// for upper-left, -45 for upper-right). Zero keeps the classic vertical
	// top/bottom rim light when Fresnel is 0, or defaults to -135° upper-left
	// when Fresnel > 0.
	LightAngle float32
	// SpecularTint optionally tints the specular/Fresnel edge highlight. Zero
	// alpha uses neutral white specular.
	SpecularTint ui.Color
	// AdaptiveRim modulates the edge highlight and contact shade against the
	// local sampled backdrop luminance so glass contours remain legible over
	// both bright white and dark backgrounds.
	AdaptiveRim bool
	// Nested marks glass sitting on top of another glass surface (such as an
	// active pill inside a glass tab bar or a control inside a glass card).
	// Nested panes tighten bezel and refraction, reduce double-blur, add a
	// subtle surface lift, and sharpen rim contrast so inner controls separate
	// cleanly from their parent glass.
	Nested bool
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
	pressAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.42}}
	if press > 0 {
		pressAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.2}}
	}
	m.hover = e.AnimateTo("gg:liquid-hover", hover,
		ui.Animation{Spring: ui.SpringOptions{Duration: 160 * time.Millisecond}})
	m.press = e.AnimateTo("gg:liquid-press", press, pressAnim)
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
	if !m.Interactive || m.press == 0 {
		return box, radii
	}
	g := min(0.16, 8/max(box.W, box.H)) * m.press
	dx, dy := box.W*g/2, box.H*g/2
	if box.W+2*dx <= 0 || box.H+2*dy <= 0 {
		return box, radii
	}
	box = ui.Rect{X: box.X - dx, Y: box.Y - dy, W: box.W + 2*dx, H: box.H + 2*dy}
	d := (dx + dy) / 2
	for i := range radii {
		if radii[i] > 0 {
			radii[i] = max(0, radii[i]+d)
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
		// Raised optical lens: outer ~16% bends with ~19% max rim displacement
		// so overhanging bar/rail borders visibly refract through the curved
		// bezel while the central ~68% stays flat and crisp over the label.
		lift := m.lift
		if lift <= 0 {
			lift = 1
		}
		bezel = m.Bezel
		if bezel <= 0 {
			bezel = max(1, 0.16*shortSide)
		}
		bezel = min(bezel, max(1, 0.18*shortSide))
		refraction = m.Refraction
		if refraction <= 0 {
			refraction = max(1, 0.19*shortSide*lift)
		}
		refraction = min(refraction, max(1, 0.22*shortSide))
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
	if m.lift > 0 {
		// Suppress milky tone lift on a lifted lens so underlying text stays
		// high-contrast and crisp through the enlarged glass.
		keep := max(1-m.lift, 0)
		tone.shadowLift *= keep
		tone.rolloff *= keep
		tone.tintWeight *= keep
	}
	rim, shade := float32(0), float32(0)
	if m.Specular {
		rim, shade = 0.55, 0.30
		if dark {
			// In dark mode, white-on-dark contrast is much stronger in sRGB;
			// a gentler rim prevents harsh staircasing and ripples on curves.
			rim, shade = 0.36, 0.24
		}
	}
	if rim > 0 && m.hover > 0 {
		hoverBoost := float32(0.18)
		if dark {
			hoverBoost = 0.12
		}
		rim = min(rim+hoverBoost*m.hover, 1)
	}
	if rim > 0 && m.lift > 0 {
		liftBoost := float32(0.16)
		if dark {
			liftBoost = 0.14
		}
		rim = min(rim+liftBoost*m.lift, 1)
	}
	adaptiveRim := m.AdaptiveRim
	nestedLift := float32(0)
	blur := float32(0)
	if m.Style == Regular {
		blur = frostBlur
	}
	if m.Nested {
		bezel = max(4, bezel*0.72)
		refraction = max(4, refraction*0.65)
		blur *= 0.68
		if rim > 0 {
			boost := float32(0.12)
			if dark {
				boost = 0.08
			}
			rim = min(rim+boost, 1)
		}
		adaptiveRim = true
		nestedLift = 0.045
		if dark {
			nestedLift = 0.055
		}
	}
	tint := [4]float32{
		float32(m.Tint.R) / 255, float32(m.Tint.G) / 255,
		float32(m.Tint.B) / 255, float32(m.Tint.A) / 255,
	}
	if tint[3] > 0 {
		tint[3] = min(tint[3]*(1+0.1*m.hover), 1)
	}
	// The light runs along the top and the bottom edges by default, and
	// rotates to LightAngle (or -135° diagonal when Fresnel > 0) when optical
	// bevel specular is enabled.
	fresnel := min(max(m.Fresnel, 0), 1)
	var dispersion float32
	switch {
	case m.Dispersion < 0:
		dispersion = 0
	case m.Dispersion == 0:
		if m.Style == Clear {
			dispersion = 0.40
		} else {
			dispersion = 0.32
		}
	default:
		dispersion = min(m.Dispersion, 1)
	}
	lx, ly := float32(0), float32(-1)
	if m.LightAngle != 0 {
		rad := float64(m.LightAngle) * math.Pi / 180
		lx, ly = float32(math.Cos(rad)), float32(math.Sin(rad))
	} else if fresnel > 0 {
		rad := -135.0 * math.Pi / 180
		lx, ly = float32(math.Cos(rad)), float32(math.Sin(rad))
	}
	specTint := [4]float32{
		float32(m.SpecularTint.R) / 255, float32(m.SpecularTint.G) / 255,
		float32(m.SpecularTint.B) / 255, float32(m.SpecularTint.A) / 255,
	}
	magnify := m.Magnify
	if magnify <= 0 {
		magnify = 1
	}
	lensShader.Draw(p, box, shader.Options{
		BackdropBlur: blur,
		Uniforms: map[string]any{
			"Bezel":         bezel,
			"BezelMode":     float32(m.BezelProfile),
			"DepthInv":      1 / bezel,
			"Refraction":    refraction,
			"Dispersion":    dispersion,
			"Fresnel":       fresnel,
			"AdaptiveRim":   boolFloat(adaptiveRim),
			"NestedLift":    nestedLift,
			"SpecTint":      specTint,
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
		blur := float32(frostBlur)
		if m.Nested {
			blur *= 0.68
		}
		if corner.HasRadius(radii) && sm > 0 {
			p.ClipPath(corner.Path(box, radii, sm), func() {
				glass.Blur{Radius: blur}.PaintMaterial(p, box, [4]float32{})
			})
		} else {
			glass.Blur{Radius: blur}.PaintMaterial(p, box, radii)
		}
	}
	if m.lift > 0 {
		sheen := float32(0.18) * m.lift
		if p.Theme().Dark {
			sheen = 0.14 * m.lift
		}
		drawSheen := func() {
			p.FillGradient(box, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: ui.RGB(255, 255, 255).Alpha(sheen), At: 0},
					{Color: ui.RGB(255, 255, 255).Alpha(sheen * 0.22), At: 0.42},
					{Color: ui.Transparent, At: 0.85},
				},
			}, 0)
		}
		if corner.HasRadius(radii) && sm > 0 {
			p.ClipPath(corner.Path(box, radii, sm), drawSheen)
		} else {
			p.Clip(box, radii[0], drawSheen)
		}
	}
	if m.Nested {
		lift := ui.RGB(255, 255, 255).Alpha(0.06)
		if corner.HasRadius(radii) && sm > 0 {
			p.FillPath(corner.Path(box, radii, sm), lift)
		} else {
			p.FillRadii(box, radii, lift)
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
	edgeAlpha := float32(0.16)
	if m.Nested {
		edgeAlpha = 0.22
	}
	edge := p.Theme().Text.Alpha(edgeAlpha)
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
var BezelMode float
var DepthInv float
var Refraction float
var Dispersion float
var Fresnel float
var AdaptiveRim float
var NestedLift float
var SpecTint vec4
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
` + corner.KageShapeField + `

func bezelEdge(depth, mode float) float {
	if mode > 1.5 {
		// BezelConcave: bends light outward like a recessed glass channel.
		return -(1 - sqrt((2-depth)*depth)) * 0.72
	}
	if mode > 0.5 {
		// BezelSoft: smoothly eased bevel concentrated near the outer rim so
		// large cards bend gently without stretching textures into ripples.
		u := 1 - depth
		return u * u * u
	}
	// BezelCircle: classic convex circular-arc lens profile.
	return 1 - sqrt((2-depth)*depth)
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
	field := shapeField(p, half, Radii, Smoothing, Bezel)
	d := field.z
	n := field.xy
	// Antialias continuously across both straight edges and squircle corners so
	// subpixel layout bounds never cause a brightness step where a straight edge
	// meets a rounded corner. Unrounded rectangles keep crisp full coverage.
	alpha := float(1)
	if max(max(Radii.x, Radii.y), max(Radii.z, Radii.w)) > 0.001 {
		alpha = clamp(0.5-d*pixelScale(), 0, 1)
	}
	if alpha <= 0 {
		return vec4(0, 0, 0, 0)
	}
	t := max(-d, 0)
	depth := clamp(t*DepthInv, 0, 1)
	edge := bezelEdge(depth, BezelMode)
	qBase := p / max(Magnify, 0.001)
	var sample vec4
	var c vec3
	if t < Bezel && Dispersion > 0.001 {
		// 5-band spectral chromatic dispersion in the curved bezel:
		// wavelengths fan out along the bezel normal (Red -> Amber -> Green ->
		// Cyan -> Blue) proportionally to refraction displacement so curved
		// edges produce vivid rainbow prism fringing while uniform backdrops
		// and the flat interior remain completely neutral.
		disp := Refraction * edge
		chroma := min(abs(disp)*0.28, 3.2) * Dispersion
		s0 := backdropSample(qBase - n*(disp+chroma) + half)
		s1 := backdropSample(qBase - n*(disp+chroma*0.5) + half)
		s2 := backdropSample(qBase - n*disp + half)
		s3 := backdropSample(qBase - n*(disp-chroma*0.5) + half)
		s4 := backdropSample(qBase - n*(disp-chroma) + half)
		sample = s2
		c0 := s0.rgb / max(s0.a, 0.000001)
		c1 := s1.rgb / max(s1.a, 0.000001)
		c2 := s2.rgb / max(s2.a, 0.000001)
		c3 := s3.rgb / max(s3.a, 0.000001)
		c4 := s4.rgb / max(s4.a, 0.000001)
		c = vec3(
			c0.r*0.55+c1.r*0.45,
			c1.g*0.25+c2.g*0.50+c3.g*0.25,
			c3.b*0.45+c4.b*0.55,
		)
		// Amplify spectral saturation only where refracted wavelengths diverge,
		// keeping flat backgrounds completely achromatic.
		spread := abs(c0.r-c4.r) + abs(c0.g-c4.g) + abs(c0.b-c4.b)
		if spread > 0.001 {
			lum := dot(c, vec3(0.2126, 0.7152, 0.0722))
			boost := 1.0 + 0.40*Dispersion*clamp(spread*1.2, 0, 1)
			c = clamp(vec3(lum)+(c-vec3(lum))*boost, 0, 1)
		}
	} else {
		q := qBase
		if t < Bezel {
			q = q - n*(Refraction*edge)
		}
		sample = backdropSample(q + half)
		c = sample.rgb / max(sample.a, 0.000001)
	}
	if Clear > 0.5 {
		c = vec3(clearTone(c.r), clearTone(c.g), clearTone(c.b))
	} else {
		c = vec3(regularTone(c.r), regularTone(c.g), regularTone(c.b))
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		c = clamp(vec3(l)+(c-vec3(l))*Chroma, 0, 1)
	}
	if NestedLift > 0.001 {
		c = mix(c, vec3(1), NestedLift)
	}
	if Tint.a > 0 {
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		tinted := Tint.rgb * (TintBody + (1-TintBody)*l)
		c = mix(c, tinted, Tint.a)
	}
	// Specular rim lighting: razor-sharp 1-device-pixel outer rim with optional
	// tight Fresnel bevel sheen and smooth backdrop-adaptive contact contrast.
	px := t * pixelScale()
	specCol := mix(vec3(1), SpecTint.rgb, SpecTint.a)
	var contactEdge float
	if AdaptiveRim > 0.5 && px < 1.5 {
		// Average a small 3-point footprint along the tangent so Clear glass
		// over sharp textures never develops per-pixel rim ripples.
		tangent := vec2(-n.y, n.x) * 4.0
		bg0 := backdropSample(pos)
		bg1 := backdropSample(pos + tangent)
		bg2 := backdropSample(pos - tangent)
		rgb0 := bg0.rgb / max(bg0.a, 0.000001)
		rgb1 := bg1.rgb / max(bg1.a, 0.000001)
		rgb2 := bg2.rgb / max(bg2.a, 0.000001)
		smoothLum := dot((rgb0+rgb1+rgb2)/3.0, vec3(0.2126, 0.7152, 0.0722))
		contactEdge = smoothstep(0.76, 0.98, smoothLum) * 0.20
	}
	if Rim > 0 && Fresnel > 0.001 {
		f1 := max(dot(n, Light), 0)
		f2 := max(dot(n, -Light), 0)
		facing := max(f1, f2*0.62)

		// Tight, C2-smooth Fresnel bevel sheen hugging the inner rim without
		// washing out the crisp 1px outer specular hairline.
		if t < Bezel && px >= 1.5 {
			fresnelCurve := pow(clamp(1-depth, 0, 1), 4.5)
			bevelWeight := fresnelCurve * (0.12 + 0.88*facing) * Fresnel * Rim * 0.20
			c = mix(c, specCol, clamp(bevelWeight, 0, 0.36))
		}
		// Razor-sharp 1-device-pixel specular rim.
		if px < 1.5 {
			band := smoothstep(1.5, 0.25, px)
			shadeWeight := ((1-facing)*Shade*0.65 + contactEdge) * band
			c = c * (1 - clamp(shadeWeight, 0, 0.48))
			spec := pow(clamp((facing-0.08)/0.82, 0, 1), 1.2)
			rimMix := clamp((0.20+0.80*spec)*Rim*band*(1-contactEdge*0.9), 0, 0.96)
			c = mix(c, specCol, rimMix)
		}
	} else if Rim > 0 && px < 1.5 {
		band := smoothstep(1.5, 0.25, px)
		facing := abs(dot(n, Light))
		shadeWeight := ((1-facing)*Shade + contactEdge) * band
		c = c * (1 - clamp(shadeWeight, 0, 0.48))
		spec := pow(clamp((facing-0.12)/0.68, 0, 1), 1.3)
		rimMix := clamp(spec*Rim*band*(1-contactEdge*0.9), 0, 1)
		c = mix(c, specCol, rimMix)
	}
	result := vec4(c*sample.a, sample.a)
	if HighContrast > 0 {
		ring := clamp((2-t)*pixelScale()+0.5, 0, 1) * Outline.a
		result = mix(result, vec4(Outline.rgb, 1), ring)
	}
	return result*alpha
}
`)
