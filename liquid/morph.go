package liquid

import (
	"math"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
)

// Morph paints two Liquid Glass surfaces (From and To) unified by a polynomial
// smooth-minimum (metaball) SDF, creating a continuous liquid bridge/meniscus
// as To separates from or merges back into From.
//
// It shares the optical model of Material (Glass-HQ/liquid-glass): continuous
// squircle corners (SQUIRCLE = 0.8125), 20 DIP lens band, inward edge
// refraction, calibrated tone curves, luminance-modulated tint and a 1-pixel
// specular rim light that wraps smoothly around the concave liquid neck.
type Morph struct {
	// Material configures the glass optics (Style, Tint, Refraction, Bezel,
	// Specular, SoftwareLens, Smoothing, Circular).
	Material Material
	// From is the stationary anchor shape (e.g. a trigger button) in window
	// DIPs.
	From ui.Rect
	// FromRadii are the four corner radii (TL, TR, BR, BL) of From in DIPs
	// for a rounded rectangular anchor.
	FromRadii [4]float32
	// FromEllipse makes the anchor an ellipse inscribed in From, so a
	// circular trigger stays curved while it stretches.
	FromEllipse bool
	// FromTint keeps the anchor's tint while blending into Material.Tint
	// along the joined glass surface. Nil uses the material tint throughout.
	FromTint *ui.Color
	// To is the expanding or separating glass surface in window DIPs.
	To ui.Rect
	// ToRadii are the four corner radii (TL, TR, BR, BL) of To in DIPs.
	ToRadii [4]float32
	// Direction is the outward axis of separation. The largest component
	// selects the facing edge. A zero point infers the axis from From and To.
	Direction ui.Point
	// Merge is the polynomial smooth-minimum radius k in DIPs. Larger values
	// stretch a wider liquid bridge between From and To; 0 keeps them separate.
	Merge float32
	// RootSpread controls the bridge's attachment to From (0..1). At 1
	// the attachment spans the full width between the trigger's flanks.
	RootSpread float32
	// NeckBias moves the narrowest part of the bridge toward From (0..1).
	// At 0 the bridge pinches at the middle of the gap.
	NeckBias float32
	// AnchorAlpha scales the visibility of the From lobe (0..1). Ignored when
	// ExcludeAnchor is true.
	AnchorAlpha float32
	// ExcludeAnchor masks out the interior of From (dA < 0) so the overlay
	// never covers or blurs the trigger button itself, while still computing
	// the full smin liquid meniscus clinging to From's outer edge.
	ExcludeAnchor bool
	// Dispersion splits R/G/B refraction offsets along the curved bezel and
	// liquid meniscus (0 = none, ~0.18 = subtle plasma-ui chromatic rim).
	Dispersion float32
}

// Paint draws the liquid-merged glass surface onto p.
func (m Morph) Paint(p *ui.Painter) {
	if m.To.W <= 0 || m.To.H <= 0 {
		return
	}
	if p.Preferences().ReduceTransparency {
		m.Material.paintOpaque(p, m.To, m.ToRadii)
		return
	}

	merge := max(m.Merge, 0)
	anchorAlpha := clamp01(m.AnchorAlpha)
	hasFrom := m.From.W > 0 && m.From.H > 0 && (merge > 0.25 || (!m.ExcludeAnchor && anchorAlpha > 0.01) || (m.ExcludeAnchor && rectsOverlap(m.From, m.To)))

	// When fully separated (no bridge and no overlap with From), delegate to
	// the standard single-pane Material so resting frames have zero extra cost.
	if !hasFrom {
		m.Material.PaintMaterial(p, m.To, m.ToRadii)
		return
	}

	bridge := m.bridgeLayout(merge)
	if !p.Accelerated() && !m.Material.SoftwareLens {
		m.paintSoftware(p, bridge, merge, !m.ExcludeAnchor && anchorAlpha >= 0.999)
		return
	}
	m.paintShader(p, bridge, merge, anchorAlpha)
}

func rectsOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y
}

func (m Morph) unionBounds(merge float32) ui.Rect {
	x0 := min(m.From.X, m.To.X)
	y0 := min(m.From.Y, m.To.Y)
	x1 := max(m.From.X+m.From.W, m.To.X+m.To.W)
	y1 := max(m.From.Y+m.From.H, m.To.Y+m.To.H)
	pad := min(merge*0.35, 36) + 6
	return ui.Rect{
		X: x0 - pad,
		Y: y0 - pad,
		W: (x1 - x0) + 2*pad,
		H: (y1 - y0) + 2*pad,
	}
}

func (m Morph) paintShader(p *ui.Painter, bridge bridgeLayout, merge, anchorAlpha float32) {
	union := m.unionBounds(merge)
	if union.W <= 0 || union.H <= 0 {
		return
	}

	shortSide := min(m.To.W, m.To.H)
	bezel := m.Material.Bezel
	if bezel <= 0 {
		bezel = 16
	}
	bezel = min(bezel, max(1, 0.22*shortSide))

	refraction := m.Material.Refraction
	if refraction <= 0 {
		refraction = 36
	}
	refraction = min(refraction, max(1, 0.28*shortSide))

	dark := p.Theme().Dark
	tone := toneFor(m.Material.Style, dark)
	rim, shade := float32(0), float32(0)
	if m.Material.Specular {
		rim, shade = 0.55, 0.30
		if dark {
			rim, shade = 0.62, 0.36
		}
	}
	tint := func(c ui.Color) [4]float32 {
		return [4]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}
	}
	fromTint, toTint := tint(m.Material.Tint), tint(m.Material.Tint)
	if m.FromTint != nil {
		fromTint = tint(*m.FromTint)
	}
	tintStart, tintEnd := bridge.tintRange()
	blur := float32(0)
	if m.Material.Style == Regular {
		blur = frostBlur
	}

	fromRel := [4]float32{
		m.From.X - union.X, m.From.Y - union.Y, m.From.W, m.From.H,
	}
	toRel := [4]float32{
		m.To.X - union.X, m.To.Y - union.Y, m.To.W, m.To.H,
	}

	morphShader.Draw(p, union, shader.Options{
		BackdropBlur: blur,
		Uniforms: map[string]any{
			"RectA":         fromRel[:],
			"RadiiA":        fitRadii(m.From, m.FromRadii),
			"FromEllipse":   boolFloat(m.FromEllipse),
			"RectB":         toRel[:],
			"RadiiB":        fitRadii(m.To, m.ToRadii),
			"Merge":         merge,
			"Attach":        []float32{bridge.center.X - union.X, bridge.center.Y - union.Y},
			"Direction":     []float32{bridge.direction.X, bridge.direction.Y},
			"SpanInv":       1 / bridge.span,
			"DepthFadeInv":  1 / bridge.depth,
			"Gap":           max(0, bridge.gap),
			"RootCenter":    []float32{bridge.root.center.X - union.X, bridge.root.center.Y - union.Y},
			"RootAxes":      []float32{bridge.root.halfWidth, bridge.root.reach, bridge.root.inset},
			"NeckBias":      bridge.bias,
			"AnchorAlpha":   anchorAlpha,
			"ExcludeAnchor": boolFloat(m.ExcludeAnchor),
			"Dispersion":    max(m.Dispersion, 0) * clamp01(merge/12),
			"Bezel":         bezel,
			"DepthInv":      1 / bezel,
			"Refraction":    refraction,
			"Smoothing":     m.Material.smoothing(),
			"HighContrast":  boolFloat(p.Preferences().HighContrast),
			"Outline":       p.Theme().Text,
			"Clear":         boolFloat(m.Material.Style == Clear),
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
			"Light":         []float32{0, -1},
			"Tint":          toTint,
			"FromTint":      fromTint,
			"TintRange":     []float32{tintStart, tintEnd},
			"TintBody":      tone.body,
		},
	})
}

// bridgeLayout describes the facing edge in window coordinates. Restricting
// blending in this frame makes a single neck even between long, flat edges.
type bridgeLayout struct {
	center, direction ui.Point
	span, depth       float32
	gap, toInset      float32
	bias              float32
	root              bridgeRoot
}

type bridgeRoot struct {
	center                  ui.Point
	halfWidth, reach, inset float32
}

func (m Morph) bridgeLayout(merge float32) bridgeLayout {
	a, b := m.From, m.To
	dx := b.X + b.W/2 - a.X - a.W/2
	dy := b.Y + b.H/2 - a.Y - a.H/2
	direction := m.Direction
	if direction == (ui.Point{}) {
		// Compare facing edges so long, offset panels still pull from the
		// side where there is the most separation.
		if abs(dx)-(a.W+b.W)/2 > abs(dy)-(a.H+b.H)/2 {
			direction.X = dx
		} else {
			direction.Y = dy
		}
	}
	horizontal := abs(direction.X) > abs(direction.Y)
	if horizontal {
		a = ui.Rect{X: a.Y, Y: a.X, W: a.H, H: a.W}
		b = ui.Rect{X: b.Y, Y: b.X, W: b.H, H: b.W}
		direction.X, direction.Y = direction.Y, direction.X
	}
	sign := float32(1)
	if direction.Y < 0 {
		sign = -1
	}
	aShort, bShort := min(a.W, a.H), min(b.W, b.H)
	inset := bShort * 0.24
	cross := min(max(a.X+a.W/2, b.X+inset), b.X+b.W-inset)
	cross = min(max(cross, a.X+aShort*0.12), a.X+a.W-aShort*0.12)
	fromFace := a.Y + a.H*(1+sign)/2
	toFace := b.Y + b.H*(1-sign)/2
	gap := sign * (toFace - fromFace)
	spread := clamp01(m.RootSpread)
	// The root only emerges after the drop has reached the facing edge.
	// Its transverse radius comes from the trigger, independently of the waist.
	reach := max(0, min(gap+b.H, max(aShort*0.52, gap*0.72), merge*0.32)) * spread
	shoulder := float32(0)
	if reach > 0.001 && m.FromEllipse {
		shoulder = a.H / 2 * spread
	} else if reach > 0.001 {
		r := fitRadii(m.From, m.FromRadii)
		first, second := r[3], r[2]
		switch {
		case horizontal && sign > 0:
			first, second = r[1], r[2]
		case horizontal:
			first, second = r[0], r[3]
		case sign < 0:
			first, second = r[0], r[1]
		}
		// Follow the trigger's sides into the drop. Starting at the corner
		// tangent gives the broad root a continuous silhouette on capsules.
		flank := max(first, second) * (1 + corner.Squircle*m.Material.smoothing())
		shoulder = min(a.H/2, flank) * spread
	}
	layout := bridgeLayout{
		center:    ui.Point{X: cross, Y: fromFace},
		direction: ui.Point{Y: sign},
		span:      max(1, min(a.W*0.53, aShort*0.94, b.W*0.58)),
		depth:     max(1, aShort*0.42),
		gap:       gap,
		toInset:   inset,
		bias:      clamp01(m.NeckBias),
		root: bridgeRoot{
			center:    ui.Point{X: a.X + a.W/2, Y: fromFace - sign*shoulder},
			halfWidth: a.W / 2 * spread,
			reach:     reach + shoulder,
			inset:     min(max(a.H-shoulder, 0), aShort*0.25, reach),
		},
	}
	if horizontal {
		layout.center.X, layout.center.Y = layout.center.Y, layout.center.X
		layout.direction = ui.Point{X: sign}
		layout.root.center.X, layout.root.center.Y = layout.root.center.Y, layout.root.center.X
	}
	return layout
}

func abs(v float32) float32 { return max(v, -v) }

func (b bridgeLayout) tintRange() (float32, float32) {
	return -b.depth * 1.25, max(0, b.gap) + b.depth*0.70
}

// paintSoftware approximates the same local neck with vector curves. Clip
// the blur and tint to a single union so the join has no double fill.
func (m Morph) paintSoftware(p *ui.Painter, b bridgeLayout, merge float32, includeAnchor bool) {
	sm := m.Material.smoothing()
	bounds := m.unionBounds(merge)
	paint := func() {
		profiles := b.neckProfiles(merge)
		hasRoot := b.root.reach > 0.001 && b.root.halfWidth > 0.001
		if len(profiles) == 0 && !hasRoot && !includeAnchor {
			m.Material.paintSoftware(p, m.To, m.ToRadii)
			return
		}
		contour := corner.Path(m.To, m.ToRadii, sm)
		if includeAnchor {
			m.traceAnchor(contour, sm)
		}
		var outsideNeck, neckRim ui.Path
		for _, profile := range profiles {
			b.trace(contour, profile, true)
			b.trace(&outsideNeck, profile, true)
			b.trace(&neckRim, profile, false)
		}
		if hasRoot {
			b.root.trace(contour, b.direction)
		}
		p.ClipPath(contour, func() {
			if m.Material.Style == Regular {
				glass.Blur{Radius: frostBlur}.PaintMaterial(p, bounds, [4]float32{})
			}
			m.paintMorphTint(p, b, bounds)
		})

		// Clip each rim away from the interior of the other shape.
		outsidePane := outsideRect(corner.Path(m.To, m.ToRadii, sm), bounds)
		outsideRect(&outsideNeck, bounds)
		width, ink := 1/p.Scale(), p.Theme().Text.Alpha(0.16)
		paneRim := func(box ui.Rect, radii [4]float32) {
			strokeRadii(p, box, radii, ink, width, sm)
			if m.Material.Specular {
				lightLines(p, box, radii, ui.RGB(255, 255, 255).Alpha(0.45), width, sm)
			}
		}
		var root, outsideRoot ui.Path
		if hasRoot {
			b.root.trace(&root, b.direction)
			b.root.trace(&outsideRoot, b.direction)
			outsideRect(&outsideRoot, bounds)
		}
		withoutRoot := func(paint func()) {
			if hasRoot {
				p.ClipPath(&outsideRoot, paint)
			} else {
				paint()
			}
		}
		paintRims := func() {
			withoutRoot(func() {
				p.ClipPath(&outsideNeck, func() { paneRim(m.To, m.ToRadii) })
				if len(profiles) > 0 {
					p.ClipPath(outsidePane, func() { p.StrokePath(&neckRim, width, ink) })
				}
			})
			if hasRoot {
				p.ClipPath(outsidePane, func() {
					p.ClipPath(&outsideNeck, func() { p.StrokePath(&root, width, ink) })
				})
			}
		}
		if !includeAnchor {
			paintRims()
			return
		}
		var anchorCutout ui.Path
		m.traceAnchor(&anchorCutout, sm)
		outsideAnchor := outsideRect(&anchorCutout, bounds)
		p.ClipPath(outsideAnchor, paintRims)
		p.ClipPath(outsidePane, func() {
			p.ClipPath(&outsideNeck, func() {
				withoutRoot(func() {
					if !m.FromEllipse {
						paneRim(m.From, m.FromRadii)
						return
					}
					var ellipse ui.Path
					m.traceAnchor(&ellipse, sm)
					p.ClipPath(&ellipse, func() {
						p.StrokePath(&ellipse, width*2, ink)
						if m.Material.Specular {
							light := ui.RGB(255, 255, 255).Alpha(0.45)
							p.Fill(ui.Rect{X: m.From.X, Y: m.From.Y, W: m.From.W, H: width}, light, 0)
							p.Fill(ui.Rect{X: m.From.X, Y: m.From.Y + m.From.H - width, W: m.From.W, H: width}, light, 0)
						}
					})
				})
			})
		})
	}
	if m.ExcludeAnchor {
		var anchorCutout ui.Path
		m.traceAnchor(&anchorCutout, sm)
		p.ClipPath(outsideRect(&anchorCutout, bounds), paint)
		return
	}
	paint()
}

func (m Morph) traceAnchor(path *ui.Path, smoothing float32) {
	if !m.FromEllipse {
		corner.Trace(path, m.From, m.FromRadii, smoothing)
		return
	}
	const k = 0.55228475
	w, h := m.From.W/2, m.From.H/2
	x, y := m.From.X+w, m.From.Y+h
	path.MoveTo(x+w, y)
	path.CubeTo(x+w, y+h*k, x+w*k, y+h, x, y+h)
	path.CubeTo(x-w*k, y+h, x-w, y+h*k, x-w, y)
	path.CubeTo(x-w, y-h*k, x-w*k, y-h, x, y-h)
	path.CubeTo(x+w*k, y-h, x+w, y-h*k, x+w, y)
	path.Close()
}

func (m Morph) paintMorphTint(p *ui.Painter, b bridgeLayout, bounds ui.Rect) {
	strength := 0.88 + 0.1*m.Material.hover
	to := m.Material.Tint.Alpha(strength)
	if m.FromTint == nil {
		p.Fill(bounds, to, 0)
		return
	}

	angle, offset, extent := float32(180), b.center.Y-bounds.Y, bounds.H
	switch b.direction {
	case ui.Point{X: 1}:
		angle, offset, extent = 90, b.center.X-bounds.X, bounds.W
	case ui.Point{X: -1}:
		angle, offset, extent = 270, bounds.X+bounds.W-b.center.X, bounds.W
	case ui.Point{Y: -1}:
		angle, offset = 0, bounds.Y+bounds.H-b.center.Y
	}
	start, end := b.tintRange()
	from := m.FromTint.Alpha(strength)
	var stops [5]ui.GradientStop
	for i := range stops {
		t := float32(i) / float32(len(stops)-1)
		stops[i] = ui.GradientStop{
			Color: from.MixOklab(to, t*t*(3-2*t)),
			At:    clamp01((offset + start + (end-start)*t) / extent),
		}
	}
	p.FillGradient(bounds, ui.LinearGradient{Angle: angle, Stops: stops[:]}, 0)
}

func (r bridgeRoot) trace(path *ui.Path, direction ui.Point) {
	point := func(across, along float32) (float32, float32) {
		return r.center.X + direction.Y*across + direction.X*along,
			r.center.Y - direction.X*across + direction.Y*along
	}
	curve := func(across1, along1, across2, along2, across, along float32) {
		x1, y1 := point(across1, along1)
		x2, y2 := point(across2, along2)
		x, y := point(across, along)
		path.CubeTo(x1, y1, x2, y2, x, y)
	}
	// A linear axial coordinate and eased width give this cubic the same
	// cross-section as the shader, including a tangent at the shoulder.
	w, tip, back := r.halfWidth, r.reach, r.inset
	path.MoveTo(point(w, 0))
	curve(w, tip/3, 0, 2*tip/3, 0, tip)
	curve(0, 2*tip/3, -w, tip/3, -w, 0)
	curve(-w, -back/3, 0, -2*back/3, 0, -back)
	curve(0, -2*back/3, w, -back/3, w, 0)
	path.Close()
}

type neckSample struct {
	along, width float32
}

// neckProfiles samples the same polynomial smooth minimum as the shader
// along two facing flat edges. For z DIP from the first edge, the blend
// required to reach the surface is gap + 2*sqrt(z*(gap-z)). Inverting the
// shader's crosswise falloff gives the half-width there. Bias remaps z
// before evaluating the width, shifting both lips toward the anchor.
func (b bridgeLayout) neckProfiles(merge float32) [][]neckSample {
	if merge <= max(0, b.gap) || b.gap <= -b.toInset {
		return nil
	}
	root := func(v float32) float32 { return float32(math.Sqrt(float64(max(0, v)))) }
	inset := min(merge*0.18, b.depth)
	span := b.span * (0.72 + 0.28*clamp01(b.gap/b.depth))
	if b.gap <= 0 {
		width := span * (1 + b.gap/b.toInset)
		start, end := -inset, b.gap+b.toInset
		return [][]neckSample{{
			{start, 0}, {start + (end-start)*0.25, width * 0.85},
			{(start + end) / 2, width},
			{end - (end-start)*0.25, width * 0.85}, {end, 0},
		}}
	}

	warp := func(z float32) float32 {
		u := z / b.gap
		t := 2 * u * (1 - u)
		return z + b.gap*b.bias*t*t
	}
	mouth := span * root(1-b.gap/merge)
	sampleRange := func(start, end float32) []neckSample {
		const steps = 12
		samples := make([]neckSample, 0, steps+7)
		// Taper the outline inside each surface. A rounded drop's corner
		// may still be visible where the neck crosses its bounding edge.
		if start == 0 {
			samples = append(samples,
				neckSample{-inset, 0},
				neckSample{-inset * 0.65, mouth * 0.58},
				neckSample{-inset * 0.30, mouth * 0.91},
			)
		}
		for i := range steps + 1 {
			t := float32(i) / steps
			// Pack samples near the endpoints where the curve turns most.
			z := start + (end-start)*t*t*(3-2*t)
			warped := warp(z)
			required := b.gap + 2*root(warped*(b.gap-warped))
			width := span * root(1-required/merge)
			if (i == 0 && start > 0) || (i == steps && end < b.gap) {
				width = 0
			}
			samples = append(samples, neckSample{z, width})
		}
		if end == b.gap {
			samples = append(samples,
				neckSample{b.gap + b.toInset*0.30, mouth * 0.91},
				neckSample{b.gap + b.toInset*0.65, mouth * 0.58},
				neckSample{b.gap + b.toInset, 0},
			)
		}
		return samples
	}
	if merge >= 2*b.gap {
		return [][]neckSample{sampleRange(0, b.gap)}
	}

	excess := merge - b.gap
	tip := excess * excess / (2 * (b.gap + root(b.gap*b.gap-excess*excess)))
	if b.bias == 0 {
		return [][]neckSample{sampleRange(0, tip), sampleRange(b.gap-tip, b.gap)}
	}
	// Locate both tips in the unwarped gap so their ends remain closed
	// when the visible neck splits into two outlines.
	unwarp := func(z float32) float32 {
		lo, hi := float32(0), b.gap
		for range 12 {
			mid := (lo + hi) / 2
			if warp(mid) < z {
				lo = mid
			} else {
				hi = mid
			}
		}
		return (lo + hi) / 2
	}
	return [][]neckSample{
		sampleRange(0, unwarp(tip)),
		sampleRange(unwarp(b.gap-tip), b.gap),
	}
}

func (b bridgeLayout) trace(path *ui.Path, samples []neckSample, close bool) {
	point := func(sample neckSample, sign float32) (float32, float32) {
		return b.center.X + b.direction.Y*sample.width*sign + b.direction.X*sample.along,
			b.center.Y - b.direction.X*sample.width*sign + b.direction.Y*sample.along
	}
	path.MoveTo(point(samples[0], 1))
	for _, sample := range samples[1:] {
		path.LineTo(point(sample, 1))
	}
	tail := samples[len(samples)-1]
	if close || tail.width == 0 {
		path.LineTo(point(tail, -1))
	} else {
		path.MoveTo(point(tail, -1))
	}
	for i := len(samples) - 2; i >= 0; i-- {
		path.LineTo(point(samples[i], -1))
	}
	if close {
		path.Close()
	}
}

func outsideRect(path *ui.Path, bounds ui.Rect) *ui.Path {
	path.MoveTo(bounds.X, bounds.Y)
	path.LineTo(bounds.X+bounds.W, bounds.Y)
	path.LineTo(bounds.X+bounds.W, bounds.Y+bounds.H)
	path.LineTo(bounds.X, bounds.Y+bounds.H)
	return path.Close().FillRule(ui.EvenOdd)
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// morphShader renders the polynomial smooth-minimum union of two continuous-
// corner squircle boxes (RectA = trigger button, RectB = expanding popup) with
// Glass-HQ/liquid-glass refraction, tone curve, luminance-modulated tint and
// hairline specular rim lighting.
var morphShader = shader.MustCompile(`package main

var RectA vec4
var RadiiA vec4
var FromEllipse float
var RectB vec4
var RadiiB vec4
var Merge float
var Attach vec2
var Direction vec2
var SpanInv float
var DepthFadeInv float
var Gap float
var RootCenter vec2
var RootAxes vec3
var NeckBias float
var AnchorAlpha float
var ExcludeAnchor float
var Dispersion float
var Bezel float
var DepthInv float
var Refraction float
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
var FromTint vec4
var TintRange vec2
var TintBody float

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
// half-size h with four continuous corners (Radii = TL, TR, BR, BL), matching
// Glass-HQ/liquid-glass's glass.frag.glsl.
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

func smoothStep(e0, e1, x float) float {
	t := clamp((x-e0)/max(e1-e0, 0.0001), 0, 1)
	return t * t * (3 - 2*t)
}

func regularTone(v float) float {
	return clamp(mix(v, ToneA+ToneB*v+ToneQ*v*v, ToneWeight), 0, 1)
}

func clearTone(v float) float {
	tone := v + ShadowLift*pow(max(1-v, 0), 3) - Rolloff*v*v*v
	tinted := TintSlope*v + TintIntercept
	return clamp(mix(tone, tinted, TintWeight), 0, 1)
}

// ellipseField returns the signed distance estimated from the ellipse's
// gradient, together with its outward normal for the refracting rim.
func ellipseField(rel, halfSize vec2) vec3 {
	q := rel / halfSize
	gradient := q / halfSize
	magnitude := length(gradient)
	if magnitude <= 0.0001 {
		return vec3(0, -1, -min(halfSize.x, halfSize.y))
	}
	n := gradient / magnitude
	level := length(q)
	return vec3(n, (level-1)*level/magnitude)
}

func Fragment(dst vec4, pos vec2) vec4 {
	halfA := RectA.zw * 0.5
	halfB := RectB.zw * 0.5
	relA := pos - (RectA.xy + halfA)
	var fA vec3
	if FromEllipse > 0.5 {
		fA = ellipseField(relA, halfA)
	} else {
		fA = shapeField(relA, halfA, RadiiA, Smoothing, Bezel)
	}
	fB := shapeField(pos-(RectB.xy+halfB), halfB, RadiiB, Smoothing, Bezel)
	dA := fA.z
	dB := fB.z

	// Same-facing edges stay flat. Across the join, the local blend
	// falls off toward each shoulder and behind the anchor's pull edge.
	across := vec2(Direction.y, -Direction.x)
	x := dot(pos-Attach, across) * SpanInv
	along := dot(pos-Attach, Direction)
	y := clamp(1+along*DepthFadeInv, 0, 1)
	crossFade := max(1-x*x, 0)
	depthFade := y*y*(3-2*y)
	facing := clamp((1-dot(fA.xy, fB.xy))/0.8, 0, 1)
	k := Merge * facing * crossFade * depthFade
	var d float
	var s float
	var n vec2
	if k > 0.001 {
		shift := float(0)
		slope := float(0)
		if Gap > 0 && NeckBias > 0 {
			u := clamp(along/Gap, 0, 1)
			t := 2*u*(1-u)
			shift = Gap*NeckBias*t*t
			slope = 4*NeckBias*t*(1-2*u)
		}
		s = clamp(0.5+0.5*(dB-dA-2*shift)/k, 0.0, 1.0)
		d = mix(dB-shift, dA+shift, s) - k*s*(1.0-s)
		// The spatial blend contributes to the curved rim normal. At the
		// waist, the two facing normals can cancel each other out.
		dk := Merge*facing*(-2*x*SpanInv*depthFade*across +
			crossFade*6*y*(1-y)*DepthFadeInv*Direction)
		n = mix(fB.xy, fA.xy, s) - s*(1-s)*dk + (2*s-1)*slope*Direction
		l := length(n)
		if l > 0.0001 {
			n = n / l
		} else {
			n = vec2(0, -1)
		}
	} else {
		if dA <= dB {
			d, s, n = dA, 1.0, fA.xy
		} else {
			d, s, n = dB, 0.0, fB.xy
		}
	}

	// A broad meniscus pulls away from the trigger before the narrow
	// bridge takes over. Its maximum width occurs at the corner tangent.
	if RootAxes.x > 0.001 && RootAxes.y > 0.001 {
		rootAlong := dot(pos-RootCenter, Direction)
		axialRadius := RootAxes.y
		axialSign := float(1)
		if rootAlong < 0 {
			axialRadius = RootAxes.z
			axialSign = -1
		}
		u := clamp(abs(rootAlong)/axialRadius, 0, 1)
		rootWidth := RootAxes.x * (1-u*u*(3-2*u))
		rootX := dot(pos-RootCenter, across)
		slope := 6*RootAxes.x*u*(1-u)*axialSign/axialRadius
		normalLength := sqrt(1+slope*slope)
		rootD := (abs(rootX)-rootWidth)/normalLength
		rootNormal := (sign(rootX)*across+slope*Direction)/normalLength
		// Keep antialiasing within the trigger's width when the root is
		// only a fraction of a DIP deep and its side slope is very steep.
		side := abs(rootX) - RootAxes.x
		if side > rootD {
			rootD = side
			rootNormal = sign(rootX)*across
		}
		cap := abs(rootAlong) - axialRadius
		if cap > rootD {
			rootD = cap
			rootNormal = axialSign*Direction
		}
		// Soften the join lower down, keeping the contact span exact.
		blend := min(2, RootAxes.y*0.24) * smoothStep(0.08, 0.72, rootAlong/RootAxes.y)
		weight := clamp(0.5+0.5*(d-rootD)/max(blend, 0.001), 0, 1)
		if weight > 0 {
			d = mix(d, rootD, weight) - blend*weight*(1-weight)
			n = mix(n, rootNormal, weight)
			n = n / max(length(n), 0.0001)
			s *= 1-weight
		}
	}

	alpha := clamp(0.5-d*pixelScale(), 0, 1)
	if ExcludeAnchor > 0.5 {
		// Never cover or blur the trigger button itself: clip cleanly along
		// the button's outer boundary (dA = 0) while preserving the full
		// liquid meniscus and emerging popup outside the button.
		alpha *= clamp(dA*pixelScale()+0.5, 0, 1)
	} else {
		lobe := smoothStep(0.62, 0.92, s)
		alpha *= mix(1.0, AnchorAlpha, lobe)
	}
	if alpha <= 0.001 {
		return vec4(0, 0, 0, 0)
	}

	t := max(-d, 0)
	depth := clamp(t*DepthInv, 0, 1)
	edge := 1 - sqrt((2-depth)*depth)

	off := vec2(0, 0)
	if t < Bezel {
		off = -n * (Refraction * edge)
	}
	px := t * pixelScale()

	var sample vec4
	if Dispersion > 0.001 && t < Bezel {
		sR := backdropSample(pos + off*(1.0+Dispersion))
		sG := backdropSample(pos + off)
		sB := backdropSample(pos + off*(1.0-Dispersion))
		sample = vec4(sR.r, sG.g, sB.b, sG.a)
	} else {
		sample = backdropSample(pos + off)
	}
	c := sample.rgb / max(sample.a, 0.000001)
	if Clear > 0.5 {
		c = vec3(clearTone(c.r), clearTone(c.g), clearTone(c.b))
	} else {
		c = vec3(regularTone(c.r), regularTone(c.g), regularTone(c.b))
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		c = clamp(vec3(l)+(c-vec3(l))*Chroma, 0, 1)
	}
	tintMix := smoothStep(TintRange.x, TintRange.y, along)
	tintAlpha := mix(FromTint.a, Tint.a, tintMix)
	if tintAlpha > 0 {
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		tint := mix(FromTint.rgb*FromTint.a, Tint.rgb*Tint.a, tintMix) / tintAlpha
		tinted := tint * (TintBody + (1-TintBody)*l)
		c = mix(c, tinted, tintAlpha)
	}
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
	return result * alpha
}
`)
