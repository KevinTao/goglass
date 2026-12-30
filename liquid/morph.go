package liquid

import (
	"math"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/optics"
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
	FromTint *sty.Color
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
	// AnchorPull elastically bows From toward To along the pull axis (in DIPs),
	// peaking at the bridge attachment and decaying smoothly toward From's ends
	// so elongated buttons visibly flex toward the emerging popup and recoil
	// back to rest once the liquid bridge snaps. Negative values represent
	// slight elastic undershoot during recovery.
	AnchorPull float32
	// BackdropClipAlong, when non-zero, marks this pass as the front half of a
	// split morph starting at this distance along Direction from From's facing
	// edge. Backdrop reads are clamped past the blur bleed of the already-painted
	// anchor half so no horizontal seam appears along the split line.
	BackdropClipAlong float32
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
	// GroupBlend substitutes Liquidum's GlassGroup union for the localized
	// liquid bridge: the smooth-minimum width depends only on how directly
	// the two outward normals face, with no span/depth window, root meniscus
	// or neck bias. It is a comparison mode that reproduces the broad Group
	// melt; Merge still sets the maximum blend width.
	GroupBlend bool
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
	hasPull := abs(m.AnchorPull) > 0.05 && !m.ExcludeAnchor && anchorAlpha > 0.01
	hasFrom := m.From.W > 0 && m.From.H > 0 && (merge > 0.25 || hasPull || (!m.ExcludeAnchor && anchorAlpha > 0.01) || (m.ExcludeAnchor && rectsOverlap(m.From, m.To)))

	// When fully separated (no bridge and no overlap with From), delegate to
	// the standard single-pane Material so resting frames have zero extra cost.
	if !hasFrom {
		m.Material.PaintMaterial(p, m.To, m.ToRadii)
		return
	}

	bridge := m.bridgeLayout(merge)
	if !p.Accelerated() && !m.Material.SoftwareLens && !m.GroupBlend {
		m.paintSoftware(p, bridge, merge, !m.ExcludeAnchor && anchorAlpha >= 0.999)
		return
	}
	m.paintShader(p, bridge, merge, anchorAlpha, nil)
}

// Pane describes one surface in a horizontal glass group.
type Pane struct {
	Box   ui.Rect
	Radii [4]float32
	Tint  sty.Color
}

// PaintTrio joins three panes in one backdrop pass. Localized necks require
// horizontal order. With groupBlend, panes can move freely in two dimensions.
// The two outer panes can also join, using the smaller of the two radii.
// Each outer pane forms a Morph with the shared center, with independent
// merge radii in DIPs. Elliptical ends stay round under drag deformation.
func PaintTrio(p *ui.Painter, mat Material, panes [3]Pane, merge [2]float32, ellipse, groupBlend bool) {
	for _, pane := range panes {
		if pane.Box.W <= 0 || pane.Box.H <= 0 {
			return
		}
	}
	if p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
		for _, pane := range panes {
			mat.Tint = pane.Tint
			mat.paintOpaque(p, pane.Box, pane.Radii)
		}
		return
	}
	mat.Tint = panes[1].Tint
	flank := func(pane Pane, k, dir float32) Morph {
		return Morph{
			Material: mat, From: pane.Box, FromRadii: pane.Radii, FromEllipse: ellipse, FromTint: &pane.Tint,
			To: panes[1].Box, ToRadii: panes[1].Radii, Direction: ui.Point{X: dir},
			Merge: max(0, k), AnchorAlpha: 1, Dispersion: mat.Dispersion, GroupBlend: groupBlend,
		}
	}
	left, right := flank(panes[0], merge[0], 1), flank(panes[2], merge[1], -1)
	left.paintShader(p, left.bridgeLayout(left.Merge), left.Merge, 1, &right)
}

// When the two blend regions are well clear of the center split we can
// evaluate just one end per pixel. As panes converge or move off-axis,
// transition from the horizontal tint ramp to distance-field weights.
func trioBlend(a, b, c ui.Rect, radius float32) float32 {
	mid := b.X + b.W/2
	clearance := min(mid-a.X-a.W, c.X-mid)
	band := max(1, radius)
	overlap := 1 - clearance/band
	cy := b.Y + b.H/2
	offset := max(abs(a.Y+a.H/2-cy), abs(c.Y+c.H/2-cy)) / max(1, b.H)
	t := clamp01(max(overlap, (offset-.2)/.3))
	return t * t * (3 - 2*t)
}

func rectsOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y
}

func (m Morph) unionBounds(merge float32) ui.Rect {
	x0 := min(m.From.X, m.To.X)
	y0 := min(m.From.Y, m.To.Y)
	x1 := max(m.From.X+m.From.W, m.To.X+m.To.W)
	y1 := max(m.From.Y+m.From.H, m.To.Y+m.To.H)
	pad := min(merge*0.35, 36) + abs(m.AnchorPull) + 6
	return ui.Rect{
		X: x0 - pad,
		Y: y0 - pad,
		W: (x1 - x0) + 2*pad,
		H: (y1 - y0) + 2*pad,
	}
}

func (m Morph) paintShader(p *ui.Painter, bridge bridgeLayout, merge, anchorAlpha float32, right *Morph) {
	union := m.unionBounds(merge)
	if right != nil {
		r := right.unionBounds(right.Merge)
		x, y := min(union.X, r.X), min(union.Y, r.Y)
		union = ui.Rect{X: x, Y: y, W: max(union.X+union.W, r.X+r.W) - x, H: max(union.Y+union.H, r.Y+r.H) - y}
	}
	if union.W <= 0 || union.H <= 0 {
		return
	}
	// mygo snaps the shader quad and backdrop to device pixels. Use that
	// same origin for the shape uniforms so padding cannot shift the rim.
	scale := p.Scale()
	x1 := float32(math.Ceil(float64((union.X+union.W)*scale))) / scale
	y1 := float32(math.Ceil(float64((union.Y+union.H)*scale))) / scale
	union.X = float32(math.Floor(float64(union.X*scale))) / scale
	union.Y = float32(math.Floor(float64(union.Y*scale))) / scale
	union.W, union.H = x1-union.X, y1-union.Y

	th := p.Theme()
	m.Material.Tint = th.Resolve(m.Material.Tint)
	m.Material.SpecularTint = th.Resolve(m.Material.SpecularTint)
	opt := m.ResolveOptics(th.Dark)
	if opt.Bezel <= 0 {
		return
	}
	tint := func(c sty.Color) [4]float32 {
		return [4]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}
	}
	fromTint, toTint := opt.tint, opt.tint
	if m.FromTint != nil {
		fromTint = tint(th.Resolve(*m.FromTint))
	}
	tintStart, tintEnd := bridge.tintRange()
	radiiA := fitRadii(m.From, m.FromRadii)
	radiiB := fitRadii(m.To, m.ToRadii)

	values := morphShader.NewValues()
	if right != nil {
		if m.GroupBlend {
			values.Float(morphTrioBlend, trioBlend(m.From, m.To, right.From, max(merge, right.Merge)))
		}
		b := right.bridgeLayout(right.Merge)
		rr := fitRadii(right.From, right.FromRadii)
		start, end := b.tintRange()
		values.Vec4(morphRectC, right.From.X-union.X, right.From.Y-union.Y, right.From.W, right.From.H)
		values.Vec4(morphRadiiC, rr[0], rr[1], rr[2], rr[3])
		values.Color(morphRightTint, th.Resolve(*right.FromTint))
		values.Vec2(morphRightTintRange, start, end)
		values.Vec2(morphRightAttach, b.center.X-union.X, b.center.Y-union.Y)
		values.Vec3(morphRightBridge, right.Merge, 1/b.span, 1/b.depth)
	}
	values.Vec4(morphRectA, m.From.X-union.X, m.From.Y-union.Y, m.From.W, m.From.H)
	values.Vec4(morphRadiiA, radiiA[0], radiiA[1], radiiA[2], radiiA[3])
	values.Float(morphFromEllipse, boolFloat(m.FromEllipse))
	values.Vec4(morphRectB, m.To.X-union.X, m.To.Y-union.Y, m.To.W, m.To.H)
	values.Vec4(morphRadiiB, radiiB[0], radiiB[1], radiiB[2], radiiB[3])
	values.Float(morphMerge, merge)
	values.Vec2(morphAttach, bridge.center.X-union.X, bridge.center.Y-union.Y)
	values.Vec2(morphDirection, bridge.direction.X, bridge.direction.Y)
	values.Vec2(morphPullAxis, bridge.pullAxis.X, bridge.pullAxis.Y)
	values.Float(morphAnchorPull, m.AnchorPull)
	values.Vec2(morphFaceSize, bridge.faceSpan, bridge.faceDepth)
	backdropFloor := float32(-1e9)
	if m.BackdropClipAlong > 0 {
		backdropFloor = m.BackdropClipAlong + max(opt.Blur*1.6, 12)
	}
	values.Float(morphBackdropFloor, backdropFloor)
	values.Float(morphGroups, boolFloat(m.GroupBlend))
	values.Float(morphSpanInv, 1/bridge.span)
	values.Float(morphDepthFadeInv, 1/bridge.depth)
	values.Float(morphGap, max(0, bridge.pullGap))
	values.Vec2(morphRootCenter, bridge.root.center.X-union.X, bridge.root.center.Y-union.Y)
	values.Vec3(morphRootAxes, bridge.root.halfWidth, bridge.root.reach, bridge.root.inset)
	values.Float(morphNeckBias, bridge.bias)
	values.Float(morphAnchorAlpha, anchorAlpha)
	values.Float(morphExcludeAnchor, boolFloat(m.ExcludeAnchor))
	values.Float(morphDispersion, opt.Dispersion)
	values.Float(morphBezel, opt.Bezel)
	values.Float(morphDepthInv, 1/opt.Bezel)
	values.Float(morphRefraction, opt.Refraction)
	values.Float(morphSmoothing, opt.smoothing)
	values.Float(morphHighContrast, boolFloat(p.Preferences().HighContrast))
	values.Color(morphOutline, p.Theme().Text)
	values.Float(morphClear, boolFloat(m.Material.Style == Clear))
	values.Float(morphToneA, opt.tone.A)
	values.Float(morphToneB, opt.tone.B)
	values.Float(morphToneQ, opt.tone.Q)
	values.Float(morphChroma, opt.tone.Chroma)
	values.Float(morphToneWeight, opt.tone.Weight)
	values.Float(morphShadowLift, opt.tone.ShadowLift)
	values.Float(morphRolloff, opt.tone.Rolloff)
	values.Float(morphTintWeight, opt.tone.TintWeight)
	values.Float(morphTintSlope, opt.tone.TintSlope)
	values.Float(morphTintIntercept, opt.tone.TintIntercept)
	values.Float(morphRim, opt.Rim)
	values.Float(morphShade, opt.Shade)
	values.Vec2(morphLight, opt.LightX, opt.LightY)
	values.Vec4(morphTint, toTint[0], toTint[1], toTint[2], toTint[3])
	values.Vec4(morphFromTint, fromTint[0], fromTint[1], fromTint[2], fromTint[3])
	values.Vec2(morphTintRange, tintStart, tintEnd)
	values.Float(morphTintBody, opt.tone.Body)
	morphShader.Draw(p, union, shader.Options{BackdropBlur: opt.Blur, Values: values})
}

// bridgeLayout describes the facing edge in window coordinates. Restricting
// blending in this frame makes a single neck even between long, flat edges.
type bridgeLayout struct {
	center, direction, pullAxis ui.Point
	span, depth                 float32
	faceSpan, faceDepth         float32
	gap, pullGap, anchorPull    float32
	toInset                     float32
	bias                        float32
	root                        bridgeRoot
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
	inset := min(b.W*0.30, bShort*0.24)
	cross := min(max(a.X+a.W/2, b.X+inset), b.X+b.W-inset)
	margin := min(a.W*0.25, aShort*0.12)
	cross = min(max(cross, a.X+margin), a.X+a.W-margin)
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
	// Tilt the pull axis toward the emerging panel's center when off-center
	// (e.g. BottomStart, TopEnd, RightStart) so oblique bridges and elastic
	// button deformation align naturally with the actual separation vector.
	toCenterX, toCenterY := b.X+b.W/2, b.Y+b.H/2
	pullAlong := sign * (toCenterY - fromFace)
	pullAcross := toCenterX - cross
	pullAxis := ui.Point{Y: sign}
	effectiveGap := max(0, gap-max(0, m.AnchorPull))
	pullGap := effectiveGap
	if pullAlong > 2 && abs(pullAcross) > 0.5 {
		tiltWeight := clamp01((pullAlong - 2) / 16)
		tiltWeight = tiltWeight * tiltWeight * (3 - 2*tiltWeight)
		slope := clamp01(abs(pullAcross)/max(pullAlong, 1)/0.55) * 0.55 * tiltWeight
		if pullAcross < 0 {
			slope = -slope
		}
		invLen := 1 / float32(math.Hypot(float64(slope), 1))
		pullAxis = ui.Point{X: slope * invLen, Y: sign * invLen}
	}
	// Use a wider C1-smooth span that scales cleanly with the facing edge
	// while keeping localized necks crisp on elongated buttons.
	faceSpan := max(1, a.W)
	faceDepth := max(1, a.H)
	bridgeSpan := max(1, min(faceSpan*0.53, max(aShort*1.02, faceSpan*0.30), b.W*0.58))
	layout := bridgeLayout{
		center:    ui.Point{X: cross, Y: fromFace},
		direction: ui.Point{Y: sign},
		pullAxis:  pullAxis,
		span:      bridgeSpan,
		depth:     max(1, aShort*0.42),
		faceSpan:   faceSpan,
		faceDepth:  faceDepth,
		gap:        gap,
		pullGap:    pullGap,
		anchorPull: max(0, m.AnchorPull),
		toInset:    inset,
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
		layout.pullAxis = ui.Point{X: pullAxis.Y, Y: pullAxis.X}
		layout.root.center.X, layout.root.center.Y = layout.root.center.Y, layout.root.center.X
	}
	return layout
}

func abs(v float32) float32 { return max(v, -v) }

func (b bridgeLayout) tintRange() (float32, float32) {
	// Keep the anchor, its elastically bowed facing edge, and the root of the
	// liquid bridge in FromTint, transitioning smoothly into the popup's tint
	// as the bridge enters the popup body.
	start := b.anchorPull + max(0, b.pullGap)*0.25
	end := max(b.gap, start) + b.depth*1.35
	return start, end
}

// paintSoftware approximates the same local neck with vector curves. Clip
// the blur and tint to a single union so the join has no double fill.
func (m Morph) paintSoftware(p *ui.Painter, b bridgeLayout, merge float32, includeAnchor bool) {
	sm := m.Material.smoothing()
	bounds := m.unionBounds(merge)
	paint := func() {
		profiles := b.neckProfiles(merge)
		root := b.root
		if root.reach <= 0.001 && m.AnchorPull > 0.05 {
			root = bridgeRoot{
				center:    b.center,
				halfWidth: max(b.faceSpan*0.42, 12),
				reach:     m.AnchorPull,
				inset:     min(b.faceDepth*0.35, m.AnchorPull),
			}
		}
		hasRoot := root.reach > 0.001 && root.halfWidth > 0.001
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
			root.trace(contour, b.direction)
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
			m.Material.softwareRim(p, box, radii)
		}
		var rootPath, outsideRoot ui.Path
		if hasRoot {
			root.trace(&rootPath, b.direction)
			root.trace(&outsideRoot, b.direction)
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
					p.ClipPath(&outsideNeck, func() { p.StrokePath(&rootPath, width, ink) })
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
						p.StrokePath(&ellipse, 2*width, ink)
						if m.Material.Specular && !p.Preferences().HighContrast {
							rim, _ := m.Material.baseRim(p.Theme().Dark)
							c := sty.RGB(255, 255, 255).Alpha(rim)
							p.StrokePathGradient(&ellipse, 2*width, optics.VerticalRim(c, c, .5))
							p.StrokePathGradient(&ellipse, 4*width, optics.VerticalRim(c.Alpha(.35), c.Alpha(.35), .5))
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
	mouth := span * root(1-root(b.gap/merge))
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
			width := span * root(1-root(required/merge))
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
	dir := b.pullAxis
	if dir == (ui.Point{}) {
		dir = b.direction
	}
	point := func(sample neckSample, sign float32) (float32, float32) {
		return b.center.X + dir.Y*sample.width*sign + dir.X*sample.along,
			b.center.Y - dir.X*sample.width*sign + dir.Y*sample.along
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

var TrioBlend float
var RectC vec4
var RadiiC vec4
var RightTint vec4
var RightTintRange vec2
var RightAttach vec2
var RightBridge vec3
var RectA vec4
var RadiiA vec4
var FromEllipse float
var RectB vec4
var RadiiB vec4
var Merge float
var Attach vec2
var Direction vec2
var PullAxis vec2
var AnchorPull float
var FaceSize vec2
var BackdropFloor float
var SpanInv float
var DepthFadeInv float
var Gap float
var Groups float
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

` + corner.KageShapeField + kageBaseRim + optics.KageToneFuncs + `
func smoothStep(e0, e1, x float) float {
	t := clamp((x-e0)/max(e1-e0, 0.0001), 0, 1)
	return t * t * (3 - 2*t)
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

func endField(pos vec2, rect, radii vec4) vec3 {
	halfSize := rect.zw * 0.5
	rel := pos - (rect.xy + halfSize)
	if FromEllipse > 0.5 {
		return ellipseField(rel, halfSize)
	}
	return shapeField(rel, halfSize, radii, Smoothing, Bezel)
}

// Return the combined normal, signed distance and first pane's weight.
// A zero radius keeps a hard union even inside a three-way overlap.
func groupField(a,b vec3, radius float) vec4 {
	k := radius * clamp(0.5*(1-dot(a.xy,b.xy)),0,1)
	if k <= 0.001 {
		if a.z <= b.z { return vec4(a,1) }
		return vec4(b,0)
	}
	s := clamp(0.5+0.5*(b.z-a.z)/k,0,1)
	d := mix(b.z,a.z,s)-k*s*(1-s)
	n := mix(b.xy,a.xy,s)
	l := length(n)
	if l > 0.0001 {
		n = n/l
	} else {
		n = vec2(0,-1)
	}
	return vec4(n,d,s)
}

func safeBackdrop(p, attach, dir vec2) vec4 {
	if BackdropFloor > -1e8 {
		a := dot(p-attach, dir)
		if a < BackdropFloor {
			p += dir * (BackdropFloor - a)
		}
	}
	return backdropSample(p)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rectA := RectA
	radiiA := RadiiA
	fromTint := FromTint
	tintRange := TintRange
	attach := Attach
	direction := Direction
	merge := Merge
	spanInv := SpanInv
	depthFadeInv := DepthFadeInv
	// Both halves evaluate the same center field. Select the facing end
	// before computing distance and refraction, so no glass is sampled twice.
	if RectC.z > 0 && pos.x > RectB.x + RectB.z*0.5 {
		if TrioBlend <= 0 {
			rectA = RectC
			radiiA = RadiiC
		}
		fromTint = RightTint
		tintRange = RightTintRange
		attach = RightAttach
		direction = vec2(-1, 0)
		merge = RightBridge.x
		spanInv = RightBridge.y
		depthFadeInv = RightBridge.z
	}
	halfB := RectB.zw * 0.5
	pullAxis := PullAxis
	if length(pullAxis) < 0.001 {
		pullAxis = direction
	}
	var fA vec3
	if abs(AnchorPull) > 0.001 && RectC.z <= 0 {
		// Elastic liquid-glass button deformation distilled from 2D surface-tension
		// simulation: the facing edge bows smoothly toward PullAxis with a Gaussian
		// bell centered at the attachment point, while the back edge flexes
		// sympathetically (25%) and the ends stay grounded.
		faceAcross := vec2(direction.y, -direction.x)
		centerA := rectA.xy + rectA.zw*0.5
		sigma := max(FaceSize.x*0.36, 12.0)
		u := dot(pos-attach, faceAcross) / sigma
		bell := exp(-0.5 * u * u)
		dbellDu := -(u / sigma) * bell

		depth := max(FaceSize.y, 1.0)
		t := clamp(dot(pos-centerA, direction)/depth+0.5, 0.0, 1.0)
		faceW := 0.25 + 0.75*t*t*(3.0-2.0*t)
		dfaceWDv := float(0)
		if t > 0.0 && t < 1.0 {
			dfaceWDv = 0.75 * 6.0 * t * (1.0 - t) / depth
		}

		g := AnchorPull * bell * faceW
		gradG := AnchorPull * (dbellDu*faceW*faceAcross + bell*dfaceWDv*direction)
		slim := 1.0 + 0.004*max(AnchorPull, 0.0)
		warpDir := pullAxis
		if AnchorPull < 0 {
			warpDir = direction
		}
		relA := pos - centerA
		warpedPos := pos - warpDir*g + faceAcross*(dot(relA, faceAcross)*(slim-1.0))

		rawA := endField(warpedPos, rectA, radiiA)
		nWarp := rawA.xy - dot(rawA.xy, warpDir)*gradG + (slim-1.0)*dot(rawA.xy, faceAcross)*faceAcross
		nLen := max(length(nWarp), 0.25)
		fA = vec3(nWarp/nLen, rawA.z/nLen)
	} else {
		fA = endField(pos, rectA, radiiA)
	}
	fB := shapeField(pos-(RectB.xy+halfB), halfB, RadiiB, Smoothing, Bezel)
	dA := fA.z
	dB := fB.z

	along := dot(pos-attach, direction)
	var d float
	var s float
	var n vec2
	edgeGradient := float(1)
	outerWeight := float(1)
	if Groups > 0.5 {
		if TrioBlend > 0 {
			// Fuse the two ends first. The center then sees one field, so
			// moving an end across the centerline never clips its surface.
			fC := endField(pos, RectC, RadiiC)
			ends := groupField(fA,fC,min(Merge,RightBridge.x))
			fA = ends.xyz
			outerWeight = ends.w
			merge = mix(RightBridge.x,Merge,outerWeight)
		}
		field := groupField(fA,fB,merge)
		n,d,s = field.xy,field.z,field.w
	} else {
		// Same-facing edges stay flat. Across the join, the local blend
		// uses a C1-continuous quartic window aligned with the actual pull
		// vector so elongated and oblique bridges transition without kinks,
		// while depthFade and NeckBias stay perpendicular to the facing edge
		// so oblique pulls never notch the anchor's shoulder.
		across := vec2(pullAxis.y, -pullAxis.x)
		x := dot(pos-attach, across) * spanInv
		y := clamp(1+along*depthFadeInv, 0, 1)
		cx := clamp(1-x*x, 0, 1)
		crossFade := cx * cx
		depthFade := y*y*(3-2*y)
		facing := clamp((1-dot(fA.xy, fB.xy))/0.8, 0, 1)
		k := merge * facing * crossFade * depthFade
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
			dk := merge*facing*(-4*x*cx*spanInv*depthFade*across +
				crossFade*6*y*(1-y)*depthFadeInv*direction)
			n = mix(fB.xy, fA.xy, s) - s*(1-s)*dk + (2*s-1)*slope*direction
			l := length(n)
			// The blended field flattens between opposing normals.
			// Keep the antialiasing band narrow as the neck pinches off.
			edgeGradient = clamp(l,0.2,1)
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
			rootAcross := vec2(direction.y, -direction.x)
			rootAlong := dot(pos-RootCenter, direction)
			axialRadius := RootAxes.y
			axialSign := float(1)
			if rootAlong < 0 {
				axialRadius = RootAxes.z
				axialSign = -1
			}
			u := clamp(abs(rootAlong)/axialRadius, 0, 1)
			rootWidth := RootAxes.x * (1-u*u*(3-2*u))
			rootX := dot(pos-RootCenter, rootAcross)
			slope := 6*RootAxes.x*u*(1-u)*axialSign/axialRadius
			normalLength := sqrt(1+slope*slope)
			rootD := (abs(rootX)-rootWidth)/normalLength
			rootNormal := (sign(rootX)*rootAcross+slope*direction)/normalLength
			// Keep antialiasing within the trigger's width when the root is
			// only a fraction of a DIP deep and its side slope is very steep.
			side := abs(rootX) - RootAxes.x
			if side > rootD {
				rootD = side
				rootNormal = sign(rootX)*rootAcross
			}
			cap := abs(rootAlong) - axialRadius
			if cap > rootD {
				rootD = cap
				rootNormal = axialSign*direction
			}
			// Soften the join lower down, keeping the contact span exact.
			blend := min(2, RootAxes.y*0.24) * smoothStep(0.08, 0.72, rootAlong/RootAxes.y)
			weight := clamp(0.5+0.5*(d-rootD)/max(blend, 0.001), 0, 1)
			if weight > 0 {
				d = mix(d, rootD, weight) - blend*weight*(1-weight)
				n = mix(n, rootNormal, weight)
				n = n / max(length(n), 0.0001)
				edgeGradient = mix(edgeGradient,1.0,weight)
				s *= 1-weight
			}
		}
	}

	alpha := clamp(0.5-d*pixelScale()/edgeGradient, 0, 1)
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
	var c vec3
	if Dispersion > 0.001 && t < Bezel {
		// 5-band spectral chromatic dispersion along the curved bezel and
		// concave liquid meniscus (s*(1-s) peaks at the bridge waist).
		rimFocus := 0.72 + 0.52*(1-depth)*(1-depth)
		neckBoost := 1.0 + 0.45*(4*s*(1-s))
		dispMag := Refraction * edge
		chroma := min(abs(dispMag)*0.34*rimFocus*neckBoost, 4.2) * Dispersion
		s0 := safeBackdrop(pos-n*(dispMag+chroma), attach, direction)
		s1 := safeBackdrop(pos-n*(dispMag+chroma*0.5), attach, direction)
		s2 := safeBackdrop(pos-n*dispMag, attach, direction)
		s3 := safeBackdrop(pos-n*(dispMag-chroma*0.5), attach, direction)
		s4 := safeBackdrop(pos-n*(dispMag-chroma), attach, direction)
		sample = s2
		c0 := s0.rgb / max(s0.a, 0.000001)
		c1 := s1.rgb / max(s1.a, 0.000001)
		c2 := s2.rgb / max(s2.a, 0.000001)
		c3 := s3.rgb / max(s3.a, 0.000001)
		c4 := s4.rgb / max(s4.a, 0.000001)
		c = vec3(
			c0.r*0.58+c1.r*0.42,
			c1.g*0.24+c2.g*0.52+c3.g*0.24,
			c3.b*0.42+c4.b*0.58,
		)
		spread := abs(c0.r-c4.r) + abs(c0.g-c4.g) + abs(c0.b-c4.b)
		if spread > 0.001 {
			lum := dot(c, vec3(0.2126, 0.7152, 0.0722))
			boost := 1.0 + 0.55*Dispersion*neckBoost*clamp(spread*1.35, 0, 1)
			c = clamp(vec3(lum)+(c-vec3(lum))*boost, 0, 1)
		}
	} else {
		sample = safeBackdrop(pos+off, attach, direction)
		c = sample.rgb / max(sample.a, 0.000001)
	}
	if Clear > 0.5 {
		c = vec3(clearTone(c.r), clearTone(c.g), clearTone(c.b))
	} else {
		c = vec3(regularTone(c.r), regularTone(c.g), regularTone(c.b))
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		c = clamp(vec3(l)+(c-vec3(l))*Chroma, 0, 1)
	}
	tintMix := smoothStep(tintRange.x, tintRange.y, along)
	tintAlpha := mix(fromTint.a, Tint.a, tintMix)
	tintRGB := mix(fromTint.rgb*fromTint.a, Tint.rgb*Tint.a, tintMix)
	if TrioBlend > 0 {
		outerAlpha := mix(RightTint.a,FromTint.a,outerWeight)
		outerRGB := mix(RightTint.rgb*RightTint.a,FromTint.rgb*FromTint.a,outerWeight)
		tintAlpha = mix(tintAlpha,mix(Tint.a,outerAlpha,s),TrioBlend)
		tintRGB = mix(tintRGB,mix(Tint.rgb*Tint.a,outerRGB,s),TrioBlend)
	}
	if tintAlpha > 0 {
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		tint := tintRGB/tintAlpha
		tinted := tint * (TintBody + (1-TintBody)*l)
		c = mix(c, tinted, tintAlpha)
	}
	c = baseRim(c, vec3(1), n, px, 0)
	result := vec4(c*sample.a, sample.a)
	if HighContrast > 0 {
		ring := clamp((2-t)*pixelScale()+0.5, 0, 1) * Outline.a
		result = mix(result, vec4(Outline.rgb, 1), ring)
	}
	return result * alpha
}
`)

var (
	morphTrioBlend      = morphShader.Uniform("TrioBlend")
	morphRectC          = morphShader.Uniform("RectC")
	morphRadiiC         = morphShader.Uniform("RadiiC")
	morphRightTint      = morphShader.Uniform("RightTint")
	morphRightTintRange = morphShader.Uniform("RightTintRange")
	morphRightAttach    = morphShader.Uniform("RightAttach")
	morphRightBridge    = morphShader.Uniform("RightBridge")

	morphRectA         = morphShader.Uniform("RectA")
	morphRadiiA        = morphShader.Uniform("RadiiA")
	morphFromEllipse   = morphShader.Uniform("FromEllipse")
	morphRectB         = morphShader.Uniform("RectB")
	morphRadiiB        = morphShader.Uniform("RadiiB")
	morphMerge         = morphShader.Uniform("Merge")
	morphAttach        = morphShader.Uniform("Attach")
	morphDirection     = morphShader.Uniform("Direction")
	morphPullAxis      = morphShader.Uniform("PullAxis")
	morphAnchorPull    = morphShader.Uniform("AnchorPull")
	morphFaceSize      = morphShader.Uniform("FaceSize")
	morphBackdropFloor = morphShader.Uniform("BackdropFloor")
	morphGroups        = morphShader.Uniform("Groups")
	morphSpanInv       = morphShader.Uniform("SpanInv")
	morphDepthFadeInv  = morphShader.Uniform("DepthFadeInv")
	morphGap           = morphShader.Uniform("Gap")
	morphRootCenter    = morphShader.Uniform("RootCenter")
	morphRootAxes      = morphShader.Uniform("RootAxes")
	morphNeckBias      = morphShader.Uniform("NeckBias")
	morphAnchorAlpha   = morphShader.Uniform("AnchorAlpha")
	morphExcludeAnchor = morphShader.Uniform("ExcludeAnchor")
	morphDispersion    = morphShader.Uniform("Dispersion")
	morphBezel         = morphShader.Uniform("Bezel")
	morphDepthInv      = morphShader.Uniform("DepthInv")
	morphRefraction    = morphShader.Uniform("Refraction")
	morphSmoothing     = morphShader.Uniform("Smoothing")
	morphHighContrast  = morphShader.Uniform("HighContrast")
	morphOutline       = morphShader.Uniform("Outline")
	morphClear         = morphShader.Uniform("Clear")
	morphToneA         = morphShader.Uniform("ToneA")
	morphToneB         = morphShader.Uniform("ToneB")
	morphToneQ         = morphShader.Uniform("ToneQ")
	morphChroma        = morphShader.Uniform("Chroma")
	morphToneWeight    = morphShader.Uniform("ToneWeight")
	morphShadowLift    = morphShader.Uniform("ShadowLift")
	morphRolloff       = morphShader.Uniform("Rolloff")
	morphTintWeight    = morphShader.Uniform("TintWeight")
	morphTintSlope     = morphShader.Uniform("TintSlope")
	morphTintIntercept = morphShader.Uniform("TintIntercept")
	morphRim           = morphShader.Uniform("Rim")
	morphShade         = morphShader.Uniform("Shade")
	morphLight         = morphShader.Uniform("Light")
	morphTint          = morphShader.Uniform("Tint")
	morphFromTint      = morphShader.Uniform("FromTint")
	morphTintRange     = morphShader.Uniform("TintRange")
	morphTintBody      = morphShader.Uniform("TintBody")
)
