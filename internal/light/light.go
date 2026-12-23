// Package light provides reusable edge, line, and arc lighting effects for
// goglass components (such as card borders, separator hairlines, and gauge
// progress arcs).
//
// Five composable lighting modes are supported through a single Spec:
//
//   - Glow: Gaussian bloom with a crisp luminous core and optional tip flare.
//   - Sweep: an animated light beam gliding continuously along a border, line,
//     or arc (degrading to a calm static specular highlight under ReduceMotion).
//   - Pointer: a pointer-following specular highlight that illuminates the
//     nearest edge or line segment as the cursor approaches.
//   - Iridescent: a Kage-shader chromatic rim with dual specular hotspots and
//     soft outer bloom on rounded rects (and a multi-stop iridescent bloom
//     stroke on lines and arcs), respecting ReduceTransparency.
//   - Specular: a directional Fresnel highlight along a tinted glass edge.
package light

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/motion"
)

// Mode selects the lighting effect painted along an edge, line, or path.
type Mode uint8

const (
	// None disables extra edge lighting.
	None Mode = iota
	// Glow paints a luminous core with soft bloom.
	Glow
	// Sweep animates a flowing light beam along the perimeter, line, or arc.
	Sweep
	// Pointer illuminates the edge or line segment nearest to the pointer.
	Pointer
	// Iridescent paints a chromatic iridescent rim with specular hotspots.
	Iridescent
	// Specular paints a restrained, tinted translucent glass-edge highlight
	// with directional catch-lights and no wide outer bloom.
	Specular
)

// String names the lighting mode.
func (m Mode) String() string {
	switch m {
	case Glow:
		return "Glow"
	case Sweep:
		return "Sweep"
	case Pointer:
		return "Pointer"
	case Iridescent:
		return "Iridescent"
	case Specular:
		return "Specular"
	default:
		return "None"
	}
}

// PointerState holds the tracked pointer coordinates (in the element's local
// DIPs) and eased visibility strength in [0, 1] returned by Track.
type PointerState struct {
	X, Y     float32
	Strength float32
}

// Track attaches the edge light to pointer movement. A fading light keeps
// its last local position until the pointer enters again.
func Track(el ui.Element, active bool) func() PointerState {
	if !active {
		return func() PointerState { return PointerState{} }
	}
	var pos PointerState
	strength := ui.NewAnimated(0, motion.Color)
	el.OnHover(func(over bool) { strength.Set(motion.Bool(over)) })
	el.OnPointerMove(func(x, y float32) { pos.X, pos.Y = x, y; el.Repaint() })
	ui.Effect(func() { strength.Get(); el.Repaint() })
	return func() PointerState { pos.Strength = strength.Peek(); return pos }
}

// Spec configures how an edge, line, or arc light is rendered. Zero values
// select sensible defaults for each geometry and mode.
type Spec struct {
	// Mode selects the lighting effect.
	Mode Mode
	// Color is the primary light tint. Zero alpha defaults to a cool azure
	// highlight.
	Color sty.Color
	// Secondary is an optional second tint blended along gradients or trails.
	Secondary sty.Color
	// Width is the core stroke width in DIPs (<= 0 uses a geometry default).
	Width float32
	// BloomWidthScale multiplies the Gaussian halo width of Glow and Sweep.
	// Nonpositive values select the default width (1).
	BloomWidthScale float32
	// Intensity scales brightness and bloom strength (<= 0 defaults to 1.0).
	Intensity float32
	// Dark tunes alpha and bloom contrast for dark surfaces.
	Dark bool
	// Animated enables continuous motion for Sweep and Iridescent rotation.
	// Always suppressed when the desktop sets ReduceMotion.
	Animated bool
	// Period is one full cycle duration for Sweep (<= 0 defaults to 2400ms).
	Period time.Duration
	// Span is the fraction of the perimeter or length lit by a Sweep beam in
	// (0, 1] (<= 0 defaults to 0.28).
	Span float32
	// PhaseOffset shifts the normalized [0, 1) phase, useful for staggering
	// sibling elements (such as dual separator halves).
	PhaseOffset float32
	// Pointer holds the local pointer state returned by Track.
	Pointer PointerState
	// TipFlare adds a radial luminous flare at the leading tip of an arc, line,
	// or sweeping beam.
	TipFlare bool
	// Spread controls the outer bloom padding in DIPs for Iridescent rects
	// (<= 0 defaults to 10) and the reveal radius in DIPs for Pointer mode
	// (<= 0 defaults to 96).
	Spread float32
	// Angle rotates directional specular/iridescence in degrees.
	Angle float32
	// IncidenceAngle measures the Specular light from the screen normal in
	// degrees. Nil uses 54°. Angle controls the in-plane direction.
	IncidenceAngle *float32
	// AdaptiveRim modulates Specular highlight & contact edge against the
	// underlying backdrop luminance so glass rims remain legible over both
	// bright white and dark backgrounds (works on Solid, Liquid, and Lens).
	AdaptiveRim bool
	// SharpRim confines Specular to Width with pixel coverage at the edges.
	// Solid panes use this to avoid a diffuse halo under their hairlines.
	SharpRim bool
}

// defaultColor is the fallback light tint when Spec.Color is unset.
var defaultColor = sty.Oklch(0.70, 0.16, 245)

func (s Spec) resolvedColor() sty.Color {
	if s.Color.A == 0 {
		return defaultColor
	}
	return s.Color
}

func (s Spec) resolvedIntensity() float32 {
	if s.Intensity <= 0 {
		return 1
	}
	return min(s.Intensity, 2.5)
}

func (s Spec) resolvedWidth(fallback float32) float32 {
	if s.Width > 0 {
		return s.Width
	}
	return fallback
}

func (s Spec) resolvedBloomWidthScale() float32 {
	if s.BloomWidthScale > 0 {
		return s.BloomWidthScale
	}
	return 1
}

func restrictTransparency(p *ui.Painter) bool {
	prefs := p.Preferences()
	return prefs.ReduceTransparency || prefs.HighContrast
}

func (s Spec) resolvedPeriod() time.Duration {
	if s.Period > 0 {
		return s.Period
	}
	return 2400 * time.Millisecond
}

func (s Spec) resolvedSpan() float32 {
	if s.Span <= 0 {
		return 0.28
	}
	return min(max(s.Span, 0.05), 1.0)
}

func (s Spec) resolvedSpread(fallback float32) float32 {
	if s.Spread > 0 {
		return s.Spread
	}
	return fallback
}

// bloomScale softens bloom slightly on light surfaces where additive-like halos
// wash out faster than on dark glass.
func (s Spec) bloomScale() float32 {
	if s.Dark {
		return 1.0
	}
	return 0.72
}

// phase computes the normalized animation phase in [0, 1) and schedules the
// next animation frame when Animated is true and ReduceMotion is off.
func (s Spec) phase(p *ui.Painter, staticDefault float32) float32 {
	if s.Animated && !p.Preferences().ReduceMotion {
		p.AnimationFrame()
		periodMs := float64(s.resolvedPeriod().Milliseconds())
		if periodMs <= 0 {
			periodMs = 2400
		}
		raw := math.Mod(float64(p.Now().UnixMilli())/periodMs, 1.0)
		if raw < 0 {
			raw += 1
		}
		return wrap01(float32(raw) + s.PhaseOffset)
	}
	return wrap01(staticDefault + s.PhaseOffset)
}

// DrawRect paints edge lighting around box r with uniform continuous-corner
// radius (squircle).
func DrawRect(p *ui.Painter, r ui.Rect, radius float32, spec Spec) {
	if radius < 0 {
		radius = 0
	}
	DrawRectRadii(p, r, corner.Uniform(radius), spec)
}

// DrawRectRadii paints edge lighting around box r with four independent
// continuous-corner radii (TL, TR, BR, BL).
func DrawRectRadii(p *ui.Painter, r ui.Rect, radii [4]float32, spec Spec) {
	if spec.Mode == None || p == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	w := spec.resolvedWidth(1.35)
	if s := p.Scale(); s > 0 {
		w = max(w, 1/s)
	}

	switch spec.Mode {
	case Glow:
		drawRectGlow(p, r, radii, w, spec)
	case Sweep:
		ph := spec.phase(p, 0.14)
		drawRectSweep(p, r, radii, w, ph, spec)
	case Pointer:
		drawRectPointer(p, r, radii, w, r.X+spec.Pointer.X, r.Y+spec.Pointer.Y, spec)
	case Iridescent:
		drawRectIridescent(p, r, radii, w, spec)
	case Specular:
		drawRectSpecular(p, r, radii, spec.resolvedWidth(1.15), spec)
	}
}

// DrawLine paints lighting along a straight line segment from (x0, y0) to
// (x1, y1), such as a horizontal or vertical separator.
func DrawLine(p *ui.Painter, x0, y0, x1, y1 float32, spec Spec) {
	drawLine(p, x0, y0, x1, y1, spec, false)
}

// DrawLegacyLine paints the previous line lighting for the Gallery comparison.
func DrawLegacyLine(p *ui.Painter, x0, y0, x1, y1 float32, spec Spec) {
	drawLine(p, x0, y0, x1, y1, spec, true)
}

func drawLine(p *ui.Painter, x0, y0, x1, y1 float32, spec Spec, legacy bool) {
	if spec.Mode == None || p == nil {
		return
	}
	length := float32(math.Hypot(float64(x1-x0), float64(y1-y0)))
	if length <= 0.5 {
		return
	}
	w := spec.resolvedWidth(1.25)
	if s := p.Scale(); s > 0 {
		w = max(w, 1/s)
	}

	pts := sampleLine(x0, y0, x1, y1)
	shape := strokeShape{a: pts[0], b: pts[1]}
	var gaussian *strokeShape
	if !legacy {
		gaussian = &shape
	}
	switch spec.Mode {
	case Glow:
		drawPolylineGlow(p, pts, false, w, spec, spec.resolvedBloomWidthScale(), gaussian)
	case Sweep:
		ph := spec.phase(p, 0.52)
		drawPolylineSweep(p, pts, false, w, ph, spec, spec.resolvedBloomWidthScale(), gaussian)
	case Pointer:
		// PointerState is local to the element; caller passes line coords in
		// painter space, so align relative to the segment origin.
		px := min(x0, x1) + spec.Pointer.X
		py := min(y0, y1) + spec.Pointer.Y
		drawPolylinePointer(p, pts, false, w, px, py, spec)
	case Iridescent:
		ph := spec.phase(p, 0.0)
		drawPolylineIridescent(p, pts, false, w, ph, spec)
	case Specular:
		w := spec.resolvedWidth(1.15)
		if s := p.Scale(); s > 0 {
			w = max(w, 1/s)
		}
		if legacy {
			drawLegacyLineSpecular(p, x0, y0, x1, y1, w, spec)
		} else {
			drawFresnelStroke(p, shape, w, spec)
		}
	}
}

// DrawArc paints lighting along a circular arc centered at (cx, cy) with
// radius rad from startRad to endRad (in radians, clockwise from 3 o'clock).
func DrawArc(p *ui.Painter, cx, cy, rad, startRad, endRad float32, spec Spec) {
	if spec.Mode == None || p == nil || rad <= 0 {
		return
	}
	if math.Abs(float64(endRad-startRad)) <= 1e-4 {
		return
	}
	w := spec.resolvedWidth(4.0)
	if s := p.Scale(); s > 0 {
		w = max(w, 1/s)
	}

	pts := sampleArc(cx, cy, rad, startRad, endRad)
	if len(pts) < 2 {
		return
	}
	shape := strokeShape{center: pt{cx, cy}, arcRadius: rad, start: startRad,
		sweep: clampF32(endRad-startRad, -2*math.Pi, 2*math.Pi)}
	switch spec.Mode {
	case Glow:
		drawPolylineGlow(p, pts, false, w, spec, spec.resolvedBloomWidthScale(), &shape)
	case Sweep:
		ph := spec.phase(p, 0.72)
		drawPolylineSweep(p, pts, false, w, ph, spec, spec.resolvedBloomWidthScale(), &shape)
	case Pointer:
		// Pointer coordinates are relative to the dial's top-left; callers
		// using DrawArc with Pointer should pass Pointer coordinates offset
		// into painter space via DrawArcPointer, or center-relative. Here we
		// use Pointer.X/Y directly as painter coordinates when DrawArcAt is
		// used, or center-box origin otherwise.
		px := (cx - rad) + spec.Pointer.X
		py := (cy - rad) + spec.Pointer.Y
		drawPolylinePointer(p, pts, false, w, px, py, spec)
	case Iridescent:
		ph := spec.phase(p, 0.0)
		drawPolylineIridescent(p, pts, false, w, ph, spec)
	case Specular:
		drawFresnelStroke(p, shape, w, spec)
	}
}

// DrawArcPointer paints lighting along a circular arc with explicit painter-
// space pointer coordinates (px, py) for Pointer mode. For all other modes it
// behaves identically to DrawArc.
func DrawArcPointer(p *ui.Painter, cx, cy, rad, startRad, endRad, px, py float32, spec Spec) {
	if spec.Mode != Pointer {
		DrawArc(p, cx, cy, rad, startRad, endRad, spec)
		return
	}
	if p == nil || rad <= 0 || math.Abs(float64(endRad-startRad)) <= 1e-4 {
		return
	}
	w := spec.resolvedWidth(4.0)
	if s := p.Scale(); s > 0 {
		w = max(w, 1/s)
	}
	pts := sampleArc(cx, cy, rad, startRad, endRad)
	if len(pts) < 2 {
		return
	}
	drawPolylinePointer(p, pts, false, w, px, py, spec)
}

// DrawPath paints Glow, Iridescent, or Specular lighting along a ui.Path.
func DrawPath(p *ui.Painter, path *ui.Path, spec Spec) {
	if spec.Mode == None || p == nil || path == nil {
		return
	}
	w := spec.resolvedWidth(2.0)
	if s := p.Scale(); s > 0 {
		w = max(w, 1/s)
	}
	intensity := spec.resolvedIntensity()
	scale := spec.bloomScale() * intensity
	col := spec.resolvedColor()
	reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast

	if spec.Mode == Iridescent {
		if !reduceTrans {
			p.StrokePathGradient(path, w*3.0, iridescentLinearGradient(spec.Angle, 0.14*scale))
			p.StrokePathGradient(path, w*1.8, iridescentLinearGradient(spec.Angle, 0.30*scale))
		}
		p.StrokePathGradient(path, w, iridescentLinearGradient(spec.Angle, min(1, 0.95*intensity)))
		return
	}
	if spec.Mode == Specular {
		col = lineSpecularTint(spec.Color)
		angle := spec.Angle
		if angle == 0 {
			angle = 140
		}
		sec := spec.Secondary
		if sec.A == 0 {
			sec = mixColor(col, sty.RGB(255, 255, 255), 0.35)
		}
		// Treat an arbitrary path as a flat ribbon facing the camera.
		fresnel := float32(0.04 + 0.96*math.Pow(1-math.Cos(spec.resolvedIncidence()), 5))
		peak := mixColor(col, sty.RGB(255, 255, 255), 0.25+0.45*fresnel)
		reflection := 0.36 + 0.64*fresnel
		rimScale := float32(0.85)
		if spec.Dark {
			rimScale = 1.0
		}
		p.StrokePathGradient(path, w, ui.LinearGradient{
			Angle: angle,
			Oklab: true,
			Stops: []ui.GradientStop{
				{Color: scaleAlpha(peak, 0.90*reflection*rimScale*intensity), At: 0},
				{Color: scaleAlpha(col, 0.48*reflection*rimScale*intensity), At: 0.30},
				{Color: scaleAlpha(col, 0.15*reflection*rimScale*intensity), At: 0.56},
				{Color: scaleAlpha(sec, 0.45*reflection*rimScale*intensity), At: 1},
			},
		})
		return
	}

	if !reduceTrans {
		// Sample the Gaussian with nested strokes so paths retain their own
		// dashes, joins and caps. Compensate for accumulated source-over alpha.
		sigma := w * spec.resolvedBloomWidthScale()
		peak := min(1, 0.28*scale) * float32(col.A) / 255
		var previous float32
		for i := 6; i > 0; i-- {
			distance := float32(i) * 0.5
			alpha := peak * float32(math.Exp(-0.5*float64(distance*distance)))
			p.StrokePath(path, w+2*sigma*distance, col.Alpha((alpha-previous)/(1-previous)))
			previous = alpha
		}
	}
	p.StrokePath(path, w, scaleAlpha(col, min(1, 0.92*intensity)))
	core := mixColor(col, sty.RGB(255, 255, 255), 0.52)
	p.StrokePath(path, max(0.8, w*0.36), scaleAlpha(core, min(1, 0.80*intensity)))
}

// DrawTipFlare paints a Gaussian halo and crisp white-hot core dot at (x, y).
func DrawTipFlare(p *ui.Painter, x, y, width, outerRadius float32, color sty.Color, intensity float32, dark bool) {
	if p == nil || intensity <= 0.004 {
		return
	}
	if color.A == 0 {
		color = defaultColor
	}
	if outerRadius <= 0 {
		outerRadius = max(12, width*4.5)
	}
	if !restrictTransparency(p) {
		strength := Spec{Dark: dark}.bloomScale() * min(intensity, 2)
		tint := scaleAlpha(color, 0.52*strength)
		tip := pt{x, y}
		drawGaussianStroke(p, strokeShape{a: tip, b: tip}, max(0.5, outerRadius*0.28), tint, tint)
	}
	drawTipCore(p, x, y, width, color, intensity)
}

// drawGradientTipFlare is the colored flare used by Iridescent and by the
// original Glow and Sweep comparison samples.
func drawGradientTipFlare(p *ui.Painter, x, y, width, outerRadius float32, color sty.Color, intensity float32, dark bool) {
	if p == nil || intensity <= 0.004 {
		return
	}
	if color.A == 0 {
		color = defaultColor
	}
	scale := float32(1)
	if !dark {
		scale = 0.72
	}
	scale *= min(intensity, 2.0)

	reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast
	if !reduceTrans {
		if outerRadius <= 0 {
			outerRadius = max(12, width*4.5)
		}
		outerBox := ui.Rect{X: x - outerRadius, Y: y - outerRadius, W: 2 * outerRadius, H: 2 * outerRadius}
		p.FillRadialGradient(outerBox, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: outerRadius,
			Stops: []ui.GradientStop{
				{Color: scaleAlpha(color, 0.42*scale), At: 0},
				{Color: scaleAlpha(color, 0.16*scale), At: 0.42},
				{Color: sty.Transparent, At: 1},
			},
		}, 0)

		innerR := clampF32(outerRadius*0.42, 6, 20)
		innerBox := ui.Rect{X: x - innerR, Y: y - innerR, W: 2 * innerR, H: 2 * innerR}
		hot := mixColor(color, sty.RGB(255, 255, 255), 0.45)
		p.FillRadialGradient(innerBox, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: innerR,
			Stops: []ui.GradientStop{
				{Color: scaleAlpha(hot, 0.90*scale), At: 0},
				{Color: scaleAlpha(color, 0.45*scale), At: 0.45},
				{Color: sty.Transparent, At: 1},
			},
		}, 0)
	}

	drawTipCore(p, x, y, width, color, intensity)
}

func drawTipCore(p *ui.Painter, x, y, width float32, color sty.Color, intensity float32) {
	dotR := max(1.3, width*0.42)
	core := mixColor(color, sty.RGB(255, 255, 255), 0.78)
	p.Fill(ui.Rect{X: x - dotR, Y: y - dotR, W: 2 * dotR, H: 2 * dotR}, scaleAlpha(core, min(1, 0.96*intensity)), dotR)
}

// drawLegacyLineSpecular paints a restrained, tinted translucent glass bevel
// highlight along a straight line. Angle shifts the specular hotspot along the
// line (0 deg = centered, negative = left/top, positive = right/bottom), and
// Spread controls the soft frosted diffusion width in DIPs.
func drawLegacyLineSpecular(p *ui.Painter, x0, y0, x1, y1, w float32, spec Spec) {
	tint := lineSpecularTint(spec.Color)
	sec := spec.Secondary
	if sec.A == 0 {
		sec = tint
	}
	peak := mixColor(tint, sty.RGB(255, 255, 255), 0.58)
	intensity := clampF32(spec.resolvedIntensity(), 0, 2.0)
	scale := float32(0.76)
	if spec.Dark {
		scale = 1.0
	}
	reduceTrans := p.Preferences().ReduceTransparency || p.Preferences().HighContrast

	center := lineSpecularCenter(spec)
	loStop := max(0.05, center-0.28)
	hiStop := min(0.95, center+0.28)

	// CSS linear-gradient angle along the segment.
	angle := float32(math.Atan2(float64(y1-y0), float64(x1-x0))*180/math.Pi) + 90

	var line ui.Path
	line.MoveTo(x0, y0).LineTo(x1, y1).Cap(ui.RoundCap)

	if !reduceTrans {
		spreadW := clampF32(spec.resolvedSpread(6)*0.45, w*1.5, w*5.0)
		p.StrokePathGradient(&line, spreadW, ui.LinearGradient{
			Angle: angle,
			Oklab: true,
			Stops: []ui.GradientStop{
				{Color: sty.Transparent, At: 0},
				{Color: scaleAlpha(tint, 0.10*scale*intensity), At: loStop},
				{Color: scaleAlpha(tint, 0.22*scale*intensity), At: center},
				{Color: scaleAlpha(sec, 0.10*scale*intensity), At: hiStop},
				{Color: sty.Transparent, At: 1},
			},
		})
	}

	p.StrokePathGradient(&line, w, ui.LinearGradient{
		Angle: angle,
		Oklab: true,
		Stops: []ui.GradientStop{
			{Color: sty.Transparent, At: 0},
			{Color: scaleAlpha(tint, 0.28*scale*intensity), At: loStop},
			{Color: scaleAlpha(peak, 0.66*scale*intensity), At: center},
			{Color: scaleAlpha(sec, 0.28*scale*intensity), At: hiStop},
			{Color: sty.Transparent, At: 1},
		},
	})
}

func lineSpecularTint(color sty.Color) sty.Color {
	if color.A == 0 {
		return sty.RGB(244, 248, 255)
	}
	return color
}

const defaultIncidence = 54 * math.Pi / 180

func (s Spec) resolvedIncidence() float64 {
	if s.IncidenceAngle != nil {
		return float64(clampF32(*s.IncidenceAngle, 0, 90)) * math.Pi / 180
	}
	return defaultIncidence
}

func (s Spec) incidentLightDirection(azimuth float32) [3]float32 {
	angle := float64(azimuth) * math.Pi / 180
	incidence := s.resolvedIncidence()
	return [3]float32{
		float32(math.Cos(angle) * math.Sin(incidence)),
		float32(math.Sin(angle) * math.Sin(incidence)),
		float32(math.Cos(incidence)),
	}
}

func lineSpecularCenter(spec Spec) float32 {
	if spec.Angle == 0 {
		return 0.5
	}
	// A face-on light has no in-plane offset. Use the same projected light
	// direction for the legacy gradient and Fresnel highlight envelope.
	projection := math.Cos(float64(spec.Angle)*math.Pi/180) * math.Sin(spec.resolvedIncidence())
	return clampF32(0.5+0.35*float32(projection/math.Sin(defaultIncidence)), 0.15, 0.85)
}

// iridescentPalette samples the 5-stop neon-iridescent spectrum for t in [0, 1).
func iridescentPalette(t float32) sty.Color {
	u := wrap01(t)
	c0 := sty.RGB(89, 219, 255)  // ice cyan
	c1 := sty.RGB(158, 115, 255) // electric violet
	c2 := sty.RGB(245, 117, 219) // orchid magenta
	c3 := sty.RGB(255, 168, 92)  // warm amber-peach
	c4 := sty.RGB(140, 184, 255) // periwinkle blue

	switch {
	case u < 0.22:
		return mixColor(c0, c1, smoothstep(0.0, 0.22, u))
	case u < 0.44:
		return mixColor(c1, c2, smoothstep(0.22, 0.44, u))
	case u < 0.68:
		return mixColor(c2, c3, smoothstep(0.44, 0.68, u))
	case u < 0.86:
		return mixColor(c3, c4, smoothstep(0.68, 0.86, u))
	default:
		return mixColor(c4, c0, smoothstep(0.86, 1.0, u))
	}
}

func iridescentLinearGradient(angle, alpha float32) ui.LinearGradient {
	a := clampF32(alpha, 0, 1)
	return ui.LinearGradient{
		Angle: angle,
		Oklab: true,
		Stops: []ui.GradientStop{
			{Color: sty.RGB(89, 219, 255).Alpha(a), At: 0},
			{Color: sty.RGB(158, 115, 255).Alpha(a), At: 0.28},
			{Color: sty.RGB(245, 117, 219).Alpha(a), At: 0.55},
			{Color: sty.RGB(255, 168, 92).Alpha(a), At: 0.80},
			{Color: sty.RGB(140, 184, 255).Alpha(a), At: 1},
		},
	}
}

func scaleAlpha(c sty.Color, factor float32) sty.Color {
	a := (float32(c.A) / 255.0) * clampF32(factor, 0, 1)
	return c.Alpha(clampF32(a, 0, 1))
}

func mixColor(a, b sty.Color, t float32) sty.Color {
	t = clampF32(t, 0, 1)
	lerp := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x) + (float64(y)-float64(x))*float64(t)))
	}
	return sty.Color{
		R: lerp(a.R, b.R),
		G: lerp(a.G, b.G),
		B: lerp(a.B, b.B),
		A: lerp(a.A, b.A),
	}
}

func smoothstep(edge0, edge1, x float32) float32 {
	if edge1 <= edge0 {
		return 0
	}
	t := clampF32((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

func wrap01(v float32) float32 {
	r := float32(math.Mod(float64(v), 1.0))
	if r < 0 {
		r += 1
	}
	return r
}

func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
