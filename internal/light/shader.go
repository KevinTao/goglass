package light

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
)

// drawRectIridescent paints the Kage-shader chromatic iridescent rim and soft
// bloom around a continuous-corner rounded rect. Under ReduceTransparency or
// HighContrast, it degrades cleanly to a crisp multi-stop border stroke with
// no translucent bloom.
func drawRectIridescent(p *ui.Painter, r ui.Rect, radii [4]float32, w float32, spec Spec) {
	intensity := spec.resolvedIntensity()
	ph := spec.phase(p, 0.0)
	angleRad := float32(spec.Angle*math.Pi/180.0) + ph*2*float32(math.Pi)

	if p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
		inset := w * 0.5
		inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: max(0, r.W-2*inset), H: max(0, r.H-2*inset)}
		if inner.W <= 0 || inner.H <= 0 {
			return
		}
		fitted := corner.FitRadii(r.W, r.H, radii)
		for i := range fitted {
			fitted[i] = max(0, fitted[i]-inset)
		}
		path := corner.Path(inner, fitted, corner.DefaultSmoothing)
		path.Join(ui.RoundJoin)
		p.StrokePathGradient(path, max(1.25, w), iridescentLinearGradient(spec.Angle+ph*360, min(1, 0.95*intensity)))
		return
	}

	pad := spec.resolvedSpread(10)
	outer := ui.Rect{
		X: r.X - pad,
		Y: r.Y - pad,
		W: r.W + 2*pad,
		H: r.H + 2*pad,
	}
	fitted := corner.FitRadii(r.W, r.H, radii)
	darkVal := float32(0)
	if spec.Dark {
		darkVal = 1
	}

	iridescentRimShader.Draw(p, outer, shader.Options{
		Uniforms: map[string]any{
			"Pad":        pad,
			"Radii":      fitted,
			"Smoothing":  float32(corner.DefaultSmoothing),
			"RimWidth":   max(1.1, w),
			"Intensity":  intensity,
			"LightAngle": angleRad,
			"Dark":       darkVal,
		},
	})
}

// iridescentRimShader is a pure edge-light Kage fragment shader: it evaluates
// the continuous-corner squircle SDF and emits only the chromatic iridescent
// rim, dual diagonal specular hotspots, subtle inward edge glow, and soft
// outward bloom — leaving the interior completely transparent so it composites
// cleanly over Solid, Liquid, Lens, or custom card surfaces.
var iridescentRimShader = shader.MustCompile(`package main

var Pad float
var Radii vec4
var Smoothing float
var RimWidth float
var Intensity float
var LightAngle float
var Dark float

const twoPi = 6.2831853
` + corner.KageShapeField + `

func iridescentPalette(t float) vec3 {
	u := fract(t)
	c0 := vec3(0.35, 0.86, 1.00) // ice cyan
	c1 := vec3(0.62, 0.45, 1.00) // electric violet
	c2 := vec3(0.96, 0.46, 0.86) // orchid magenta
	c3 := vec3(1.00, 0.66, 0.36) // warm amber-peach
	c4 := vec3(0.55, 0.72, 1.00) // periwinkle blue

	if u < 0.22 {
		return mix(c0, c1, smoothstep(0.0, 0.22, u))
	}
	if u < 0.44 {
		return mix(c1, c2, smoothstep(0.22, 0.44, u))
	}
	if u < 0.68 {
		return mix(c2, c3, smoothstep(0.44, 0.68, u))
	}
	if u < 0.86 {
		return mix(c3, c4, smoothstep(0.68, 0.86, u))
	}
	return mix(c4, c0, smoothstep(0.86, 1.0, u))
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	center := size * 0.5
	halfBox := max(center-vec2(Pad), vec2(1))
	p := pos - center

	field := shapeField(p, halfBox, Radii, Smoothing, 17.0)
	d := field.z
	n := field.xy

	ang := atan2(p.y, p.x)
	phase := (ang+LightAngle)/twoPi + 0.62
	iri := iridescentPalette(phase)

	l1 := vec2(cos(LightAngle-2.356), sin(LightAngle-2.356))
	l2 := -l1
	facing := max(max(dot(n, l1), 0), max(dot(n, l2), 0)*0.90)
	specPeak := pow(facing, 2.4)
	cornerBoost := pow(abs(n.x*n.y)*2.0, 1.4)

	themeScale := mix(0.76, 1.0, Dark)
	strength := clamp(Intensity, 0, 2.5) * themeScale

	// Outer bloom (d > 0) fading smoothly to zero at Pad.
	var outerRGB vec3
	var outerA float
	if d > -1.0 && Pad > 0.5 {
		od := max(d, 0)
		fade := clamp(1.0-od/Pad, 0, 1)
		fade = fade * fade
		g := exp(-od/max(Pad*0.36, 3.0)) * fade * (0.38 + 0.62*facing) * 0.55 * strength
		col := mix(iri, vec3(1.0), specPeak*0.32)
		outerRGB = col * g
		outerA = g * 0.65
	}

	// Interior edge glow + crisp specular rim (d <= 0).
	interiorMask := clamp(0.5-d*pixelScale(), 0, 1)
	if interiorMask <= 0.001 {
		return clamp(vec4(outerRGB, outerA), 0, 1)
	}

	t := max(-d, 0)
	inGlow := exp(-t/max(RimWidth*5.5, 6.0)) * (0.28 + 0.72*facing) * 0.24 * strength
	rimBand := smoothstep(RimWidth+0.8, 0.0, t)
	hot := pow(facing, 2.8)*0.75 + cornerBoost*0.40
	rimA := clamp(rimBand*(0.62+hot*0.38)*min(strength, 1.35), 0, 1)

	edgeCol := mix(iri, vec3(1.0), clamp(pow(facing, 2.6)*0.65+cornerBoost*0.25, 0, 1))
	inA := clamp(rimA+inGlow, 0, 1)
	inRGB := edgeCol*rimA + iri*inGlow

	rgb := mix(outerRGB, inRGB, interiorMask)
	a := mix(outerA, inA, interiorMask)
	return clamp(vec4(rgb, a), 0, 1)
}
`)

// drawRectSpecular paints a restrained, tinted translucent glass-edge specular
// highlight strictly inside the continuous-corner squircle using a Kage SDF
// shader. It supports configurable light angle (Angle in degrees), inward
// diffusion spread (Spread in DIPs), and primary/secondary tints (Color,
// Secondary), with zero outward bleed. Under ReduceTransparency or
// HighContrast, it degrades cleanly to a crisp single-pixel tinted border.
func drawRectSpecular(p *ui.Painter, r ui.Rect, radii [4]float32, w float32, spec Spec) {
	if s := p.Scale(); s > 0 {
		w = max(w, 1/s)
	}
	tint := spec.Color
	if tint.A == 0 {
		// Neutral frosted glass white by default when no tint is supplied.
		tint = sty.RGB(244, 248, 255)
	}
	sec := spec.Secondary
	hasSec := float32(0)
	if sec.A > 0 {
		hasSec = 1
	} else {
		sec = tint
	}

	angleDeg := spec.Angle
	if angleDeg == 0 {
		angleDeg = -135 // upper-left directional glass catch-light by default
	}
	intensity := clampF32(spec.resolvedIntensity(), 0, 2.5)
	spread := spec.resolvedSpread(18)
	if !spec.SharpRim {
		w = max(1, w)
	}

	fitted := corner.FitRadii(r.W, r.H, radii)
	darkVal := float32(0)
	if spec.Dark {
		darkVal = 1
	}
	adaptiveVal := float32(0)
	if spec.AdaptiveRim {
		adaptiveVal = 1
	}
	toVec3 := func(c sty.Color) [3]float32 {
		return [3]float32{
			float32(c.R) / 255.0,
			float32(c.G) / 255.0,
			float32(c.B) / 255.0,
		}
	}

	specularGlassShader.Draw(p, r, shader.Options{
		Uniforms: map[string]any{
			"Radii":        fitted,
			"Smoothing":    float32(corner.DefaultSmoothing),
			"RimWidth":     w,
			"SharpRim":     spec.SharpRim,
			"Spread":       max(2.0, spread),
			"Intensity":    intensity,
			"LightAngle":   angleDeg * float32(math.Pi) / 180.0,
			"LightDir":     spec.incidentLightDirection(angleDeg),
			"RimOnly":      restrictTransparency(p),
			"PrimaryCol":   toVec3(tint),
			"SecondaryCol": toVec3(sec),
			"HasSecondary": hasSec,
			"Dark":         darkVal,
			"AdaptiveRim":  adaptiveVal,
			"Pointer":      [3]float32{spec.Pointer.X, spec.Pointer.Y, spec.Pointer.Strength},
		},
	})
}

// KageSharpRim gives rectangular panes and arrow contours the same
// one-pixel coverage and upper-left reflection with a weaker return.
const KageSharpRim = `
func sharpRim(t, width float, n, light vec2) vec2 {
	band := clamp(0.5+(width-t)*pixelScale(), 0, 1)
	facing := max(dot(n, light), -0.72*dot(n, light))
	return vec2(band, 0.30+0.70*facing+0.55*n.y*n.y)
}
`

// specularGlassShader renders restrained glassmorphism edge specular & inward
// frosted diffusion strictly inside a continuous-corner squircle.
var specularGlassShader = shader.MustCompile(`package main

var Radii vec4
var Smoothing float
var RimWidth float
var Spread float
var Intensity float
var LightAngle float
var LightDir vec3
var RimOnly bool
var PrimaryCol vec3
var SecondaryCol vec3
var HasSecondary float
var Dark float
var AdaptiveRim float
var Pointer vec3
var SharpRim bool
` + corner.KageShapeField + kageSchlick + KageSharpRim + `

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	center := size * 0.5
	halfBox := max(center, vec2(1))
	p := pos - center

	// Skip the flat interior of a sharp rim before evaluating the squircle.
	// Beyond the corner centers the nearest edge is always straight.
	if SharpRim {
		r := max(max(Radii.x, Radii.y), max(Radii.z, Radii.w))
		inset := halfBox-abs(p)
		if min(inset.x, inset.y) >= max(r, RimWidth+0.5/pixelScale()) {
			return vec4(0)
		}
	}
	field := shapeField(p, halfBox, Radii, Smoothing, 17.0)
	d := field.z
	n := field.xy

	interiorMask := clamp(0.5-d*pixelScale(), 0, 1)
	if interiorMask <= 0.001 {
		return vec4(0)
	}

	t := max(-d, 0)
	if SharpRim && t >= RimWidth+0.5/pixelScale() {
		return vec4(0)
	}
	if RimOnly && t >= RimWidth+0.75 {
		return vec4(0)
	}
	pNorm := p / max(halfBox, vec2(1))
	l1 := vec2(cos(LightAngle), sin(LightAngle))
	l2 := -l1

	f1 := max(dot(n, l1), 0)
	f2 := max(dot(n, l2), 0)

	tintMix := smoothstep(-0.65, 0.65, dot(pNorm, l2))
	localTint := mix(PrimaryCol, SecondaryCol, tintMix)

	themeScale := mix(0.68, 1.0, Dark)
	strength := clamp(Intensity, 0, 2.5) * themeScale
	// Brighten only the existing reflection near an interactive card's
	// pointer. No second light pass or animation clock is needed.
	if Pointer.z > 0.0 && !RimOnly {
		proximity := 1.0-smoothstep(0.0, 64.0, length(pos-Pointer.xy))
		strength *= 1.0+0.6*Pointer.z*proximity
	}

	var diffA, wideVeil float
	rimBand := smoothstep(RimWidth+0.75, 0.0, t)
	rimFacing := 0.30 + 0.70*max(f1, f2*0.72)
	if SharpRim {
		// Cover the hairline with a single pixel of antialiasing. The
		// horizontal shoulders catch more light, without widening the rim.
		sharp := sharpRim(t, RimWidth, n, l1)
		rimBand = sharp.x
		rimFacing = sharp.y
	} else if !RimOnly {
		proj1 := smoothstep(-0.35, 1.0, dot(pNorm, l1))
		proj2 := smoothstep(-0.35, 1.0, dot(pNorm, l2))
		sp := max(Spread, 2.0)
		edgeDiffuse := exp(-t / sp)
		bounceScale := mix(0.62, 0.92, HasSecondary)
		dirWeight := clamp(0.24+0.76*max(f1*0.85+proj1*0.35, (f2*0.65+proj2*0.28)*bounceScale), 0, 1.15)
		diffA = edgeDiffuse * dirWeight * 0.34 * strength
		wideFactor := smoothstep(14.0, 44.0, sp)
		wideVeil = exp(-t/max(sp*1.85, 8.0)) * max(proj1, proj2*mix(0.45, 0.85, HasSecondary)) * 0.16 * wideFactor * strength
	}
	// The bevel turns from the screen normal toward the outer rim.
	u := clamp(1.0-t/(RimWidth+0.75), 0.0, 1.0)
	z := 1.0-u*u
	z *= z
	bevel := vec3(n*sqrt(max(0.0, 1.0-z*z)), z)
	facing := clamp(dot(bevel, LightDir), 0.0, 1.0)
	reflectance := schlick(facing)
	reflected := reflectance * smoothstep(0.0, 0.15, facing)
	rimA := clamp(rimBand*(rimFacing*0.2772+reflected)*min(strength, 1.35), 0, 1)
	rimCol := mix(localTint, vec3(1.0), 0.25+0.45*reflectance)
	if RimOnly {
		rimA = max(rimA, rimBand*0.42*min(strength, 1.35))
	}

	var contactA float
	if AdaptiveRim > 0.5 {
		bg := backdropSample(pos)
		bgRGB := bg.rgb / max(bg.a, 0.0001)
		bgLum := dot(bgRGB, vec3(0.2126, 0.7152, 0.0722))
		brightFade := mix(1.0, 0.56, smoothstep(0.62, 0.96, bgLum))
		diffA *= brightFade
		wideVeil *= brightFade
		rimA *= brightFade
		contactA = rimBand * smoothstep(0.68, 0.96, bgLum) * 0.28 * min(strength, 1.35)
	}

	// Compose premultiplied RGBA cleanly inside interiorMask.
	totalA := clamp((diffA+wideVeil+rimA+contactA)*interiorMask, 0, 0.92)
	rgb := (localTint*(diffA+wideVeil) + rimCol*rimA) * (1.0 - contactA*0.65) * interiorMask
	return clamp(vec4(rgb, totalA), 0, 1)
}
`)

// drawRectGlow paints a Gaussian halo around a continuous-corner
// rounded rect using the GPU Kage shader (zero path masks in the atlas).
func drawRectGlow(p *ui.Painter, r ui.Rect, radii [4]float32, w float32, spec Spec) {
	drawRectEdgeShader(p, r, radii, w, 1, 0, 0, 0, spec)
}

// drawRectSweep paints an animated perimeter light beam around a continuous-
// corner rounded rect using the GPU Kage shader (zero per-frame path masks).
func drawRectSweep(p *ui.Painter, r ui.Rect, radii [4]float32, w, phase float32, spec Spec) {
	drawRectEdgeShader(p, r, radii, w, 2, phase, 0, 0, spec)
}

// drawRectPointer paints a pointer-following specular edge highlight around a
// continuous-corner rounded rect using the GPU Kage shader (zero path masks).
func drawRectPointer(p *ui.Painter, r ui.Rect, radii [4]float32, w, px, py float32, spec Spec) {
	drawRectEdgeShader(p, r, radii, w, 3, 0, px, py, spec)
}

func drawRectEdgeShader(p *ui.Painter, r ui.Rect, radii [4]float32, w, mode, phase, px, py float32, spec Spec) {
	col := spec.resolvedColor()
	intensity := spec.resolvedIntensity()
	if p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
		corner.Stroke(p, r, radii, max(1.1, w), scaleAlpha(col, min(1, 0.85*intensity)))
		return
	}

	pad := spec.resolvedSpread(8)
	haloSigma := float32(0)
	if mode == 3 {
		// For Pointer mode, Spread is the reveal radius; keep outer bloom pad compact.
		pad = 7
	} else {
		haloSigma = w * spec.resolvedBloomWidthScale()
		pad = max(pad, 4*haloSigma)
	}
	outer := ui.Rect{
		X: r.X - pad,
		Y: r.Y - pad,
		W: r.W + 2*pad,
		H: r.H + 2*pad,
	}
	fitted := corner.FitRadii(r.W, r.H, radii)
	sec := spec.Secondary
	if sec.A == 0 {
		sec = col
	}
	darkVal := float32(0)
	if spec.Dark {
		darkVal = 1
	}
	toVec3 := func(c sty.Color) [3]float32 {
		return [3]float32{
			float32(c.R) / 255.0,
			float32(c.G) / 255.0,
			float32(c.B) / 255.0,
		}
	}
	revealSigma := spec.resolvedSpread(96) * 0.45
	if revealSigma < 8 {
		revealSigma = 8
	}

	rectEdgeLightShader.Draw(p, outer, shader.Options{
		Uniforms: map[string]any{
			"Pad":             pad,
			"Radii":           fitted,
			"Smoothing":       float32(corner.DefaultSmoothing),
			"RimWidth":        max(1.0, w),
			"HaloSigma":       haloSigma,
			"Mode":            mode,
			"Phase":           phase,
			"Span":            spec.resolvedSpan(),
			"Intensity":       intensity,
			"PrimaryCol":      toVec3(col),
			"SecondaryCol":    toVec3(sec),
			"PointerLocal":    []float32{px - outer.X, py - outer.Y},
			"PointerStrength": clampF32(spec.Pointer.Strength, 0, 1),
			"RevealSigma":     revealSigma,
			"Dark":            darkVal,
		},
	})
}

// rectEdgeLightShader renders Glow (Mode=1), Sweep (Mode=2), and Pointer
// (Mode=3) edge lighting around a continuous-corner squircle entirely on the
// GPU without consuming any path-mask atlas space.
var rectEdgeLightShader = shader.MustCompile(`package main

var Pad float
var Radii vec4
var Smoothing float
var RimWidth float
var HaloSigma float
var Mode float
var Phase float
var Span float
var Intensity float
var PrimaryCol vec3
var SecondaryCol vec3
var PointerLocal vec2
var PointerStrength float
var RevealSigma float
var Dark float

const twoPi = 6.2831853
` + corner.KageShapeField + kageGaussianHalo + `

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	center := size * 0.5
	halfBox := max(center-vec2(Pad), vec2(1))
	p := pos - center

	field := shapeField(p, halfBox, Radii, Smoothing, 17.0)
	d := field.z
	ad := abs(d)

	// Fade smoothly to 0 before reaching the outer quad boundary Pad.
	outFade := float(1)
	if d > 0 && Pad > 0.5 {
		f := clamp(1.0-d/Pad, 0, 1)
		outFade = f * f
	}
	if outFade <= 0.001 || ad > max(Pad+2.0, RimWidth*6.0) {
		return vec4(0)
	}

	themeScale := mix(0.72, 1.0, Dark)
	strength := clamp(Intensity, 0, 2.5)
	bloomScale := themeScale * strength

	coreBand := smoothstep(RimWidth*0.75+0.65, 0.0, ad)
	var bloomWide float
	var bloomTight float
	if Mode < 2.5 {
		r := ad/HaloSigma
		bloomWide = gaussianHalo(r*r)
		bloomTight = gaussianHalo(3.24*r*r)
	} else {
		bloomWide = exp(-ad/max(RimWidth*2.8, 2.5)) * outFade
		bloomTight = exp(-ad/max(RimWidth*1.3, 1.2)) * outFade
	}

	if Mode < 1.5 {
		// Mode 1: Glow (Gaussian halo and crisp core).
		bloomA := (bloomWide*0.18 + bloomTight*0.30) * bloomScale
		coreA := coreBand * min(1.0, 0.88*strength)
		coreCol := mix(PrimaryCol, vec3(1.0), 0.42)
		a := clamp(bloomA+coreA, 0, 0.96)
		rgb := PrimaryCol*bloomA + coreCol*coreA
		return clamp(vec4(rgb, a), 0, 1)
	}

	if Mode < 2.5 {
		// Mode 2: Sweep (continuous traveling beam around the perimeter).
		baseA := coreBand * mix(0.14, 0.20, Dark) * strength
		u := fract(atan2(p.y, p.x)/twoPi + 0.5)
		delta := fract(Phase - u)
		sp := max(Span, 0.05)
		var taper float
		if delta < sp {
			headRamp := smoothstep(0.0, min(0.025, sp*0.15), delta)
			tail := clamp(1.0-delta/sp, 0, 1)
			taper = tail * tail * headRamp
		}
		segCol := mix(SecondaryCol, PrimaryCol, clamp(1.0-delta/sp, 0, 1))
		bloomA := (bloomWide*0.20 + bloomTight*0.34) * taper * bloomScale
		coreA := coreBand * taper * min(1.0, 0.95*strength)
		coreCol := mix(segCol, vec3(1.0), taper*0.58)
		a := clamp(baseA+bloomA+coreA, 0, 0.98)
		rgb := PrimaryCol*baseA + segCol*bloomA + coreCol*coreA
		return clamp(vec4(rgb, a), 0, 1)
	}

	// Mode 3: Pointer (Gaussian edge reveal around the pointer position).
	baseA := coreBand * mix(0.12, 0.18, Dark) * strength
	var weight float
	if PointerStrength > 0.004 {
		diff := pos - PointerLocal
		sig := max(RevealSigma, 8.0)
		weight = exp(-dot(diff, diff)/(2.0*sig*sig)) * PointerStrength
	}
	bloomA := (bloomWide*0.22 + bloomTight*0.38) * weight * bloomScale
	coreA := coreBand * weight * min(1.0, 0.96*strength)
	coreCol := mix(PrimaryCol, vec3(1.0), weight*0.62)
	a := clamp(baseA+bloomA+coreA, 0, 0.98)
	rgb := PrimaryCol*baseA + PrimaryCol*bloomA + coreCol*coreA
	return clamp(vec4(rgb, a), 0, 1)
}
`)
