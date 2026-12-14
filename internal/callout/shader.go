package callout

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func paintShader(p *ui.Painter, t theme.Theme, side Side, fr Frame, opts SurfaceOptions, alpha float32) bool {
	if fr.Body.W <= 1 || fr.Body.H <= 1 {
		return false
	}

	mat := resolveMaterial(t, opts)
	shortSide := min(fr.Body.W, fr.Body.H)

	bezel := mat.Bezel
	if bezel <= 0 {
		bezel = 16
	}
	bezel = min(bezel, max(2, 0.22*shortSide))

	refraction := mat.Refraction
	if refraction <= 0 {
		refraction = 32
	}
	refraction = min(refraction, max(1, 0.24*shortSide))

	blur := float32(14)
	if mat.Style == liquid.Clear {
		blur = 0
	}
	if opts.Skin == SkinSolid {
		blur = t.Blur
		refraction = 4
		bezel = min(8, max(2, 0.14*shortSide))
	} else if opts.Skin == SkinLiquid {
		blur = 18
		refraction = min(refraction, 16)
	}

	// Build outer bounding box encompassing body + protruding arrow + AA pad.
	pad := float32(3)
	outer := ui.Rect{
		X: fr.Body.X - pad,
		Y: fr.Body.Y - pad,
		W: fr.Body.W + 2*pad,
		H: fr.Body.H + 2*pad,
	}
	arrowSide := float32(0)
	var arrowBaseX, arrowBaseY float32
	if fr.ArrowW > 0.5 && fr.ArrowH > 0.5 {
		switch side {
		case SideTop:
			arrowSide = 1
			outer.H += fr.ArrowH + 2
			arrowBaseX = fr.TipPos - outer.X
			arrowBaseY = (fr.Body.Y + fr.Body.H) - outer.Y
		case SideBottom:
			arrowSide = 2
			outer.Y -= fr.ArrowH + 2
			outer.H += fr.ArrowH + 2
			arrowBaseX = fr.TipPos - outer.X
			arrowBaseY = fr.Body.Y - outer.Y
		case SideLeft:
			arrowSide = 3
			outer.W += fr.ArrowH + 2
			arrowBaseX = (fr.Body.X + fr.Body.W) - outer.X
			arrowBaseY = fr.TipPos - outer.Y
		case SideRight:
			arrowSide = 4
			outer.X -= fr.ArrowH + 2
			outer.W += fr.ArrowH + 2
			arrowBaseX = fr.Body.X - outer.X
			arrowBaseY = fr.TipPos - outer.Y
		}
	}

	bodyCenterX := (fr.Body.X - outer.X) + fr.Body.W/2
	bodyCenterY := (fr.Body.Y - outer.Y) + fr.Body.H/2
	bodyHalfX := fr.Body.W / 2
	bodyHalfY := fr.Body.H / 2
	radii := corner.FitRadii(fr.Body.W, fr.Body.H, corner.Uniform(fr.Radius))

	dark := t.Dark
	tone := calloutTone(mat.Style, dark, opts.Skin == SkinSolid)

	rim, shade := float32(0.55), float32(0.30)
	if dark {
		rim, shade = 0.42, 0.28
	}
	if !mat.Specular && opts.Skin != SkinSolid {
		rim, shade = 0, 0
	}

	fresnel := min(max(mat.Fresnel, 0), 1)
	dispersion := min(max(mat.Dispersion, 0), 1)
	if opts.Skin == SkinSolid {
		fresnel = 0.25
		dispersion = 0
	}

	rad := -135.0 * math.Pi / 180
	if mat.LightAngle != 0 {
		rad = float64(mat.LightAngle) * math.Pi / 180
	}
	lx, ly := float32(math.Cos(rad)), float32(math.Sin(rad))

	tintCol := mat.Tint
	if opts.Tint.A > 0 {
		tintCol = opts.Tint
	}
	tint := [4]float32{
		float32(tintCol.R) / 255, float32(tintCol.G) / 255,
		float32(tintCol.B) / 255, float32(tintCol.A) / 255,
	}
	// For Solid skin, tint slightly with the theme's Popover surface so it reads
	// as thick smoky glass matching Solid Glass's popover finish.
	solidFill := [4]float32{}
	if opts.Skin == SkinSolid {
		sf := t.Popover
		solidFill = [4]float32{
			float32(sf.R) / 255, float32(sf.G) / 255,
			float32(sf.B) / 255, float32(sf.A) / 255,
		}
	}

	arrowRound := min(float32(2.4), fr.ArrowH*0.28)
	arrowSmooth := min(float32(4.2), fr.ArrowW*0.22)

	calloutShader.Draw(p, outer, shader.Options{
		BackdropBlur: blur,
		Uniforms: map[string]any{
			"BodyCenter":    []float32{bodyCenterX, bodyCenterY},
			"BodyHalf":      []float32{bodyHalfX, bodyHalfY},
			"Radii":         radii,
			"Smoothing":     float32(corner.DefaultSmoothing),
			"ArrowSide":     arrowSide,
			"ArrowBase":     []float32{arrowBaseX, arrowBaseY},
			"ArrowHalfW":    fr.ArrowW / 2,
			"ArrowH":        fr.ArrowH,
			"ArrowRound":    arrowRound,
			"ArrowSmooth":   arrowSmooth,
			"Bezel":         bezel,
			"DepthInv":      1 / bezel,
			"Refraction":    refraction,
			"Dispersion":    dispersion,
			"Fresnel":       fresnel,
			"Clear":         boolFloat(mat.Style == liquid.Clear),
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
			"TintBody":      tone.body,
			"Rim":           rim,
			"Shade":         shade,
			"Light":         []float32{lx, ly},
			"Tint":          tint,
			"SolidFill":     solidFill,
			"MasterAlpha":   alpha,
			"HighContrast":  boolFloat(p.Preferences().HighContrast),
			"Outline":       p.Theme().Text,
		},
	})
	return true
}

func resolveMaterial(t theme.Theme, opts SurfaceOptions) liquid.Material {
	if opts.Skin == SkinCustom && opts.HasCustomMat {
		return opts.CustomMat
	}
	switch opts.Skin {
	case SkinLiquid:
		return liquid.Material{
			Style:        liquid.Regular,
			Refraction:   20,
			Bezel:        14,
			BezelProfile: liquid.BezelSoft,
			Specular:     true,
			Fresnel:      0.45,
			Dispersion:   0.32,
			AdaptiveRim:  true,
		}
	case SkinSolid:
		return liquid.Material{
			Style:        liquid.Regular,
			Refraction:   4,
			Bezel:        8,
			BezelProfile: liquid.BezelSoft,
			Specular:     true,
		}
	default: // SkinLens
		return liquid.Material{
			Style:        liquid.Regular,
			Refraction:   34,
			Bezel:        16,
			BezelProfile: liquid.BezelSoft,
			Specular:     true,
			Fresnel:      0.65,
			Dispersion:   0.48,
			AdaptiveRim:  true,
		}
	}
}

type toneParams struct {
	a, b, q, chroma, weight  float32
	shadowLift, rolloff      float32
	tintWeight               float32
	tintSlope, tintIntercept float32
	body                     float32
}

func calloutTone(style liquid.Style, dark, solid bool) toneParams {
	if style == liquid.Regular {
		if dark {
			return toneParams{a: 0.105, b: 0.83, q: -0.2091, chroma: 1.0648, weight: 0.9, body: 0.78}
		}
		return toneParams{a: 0.36, b: 0.67, q: -0.1113, chroma: 1.1031, weight: 0.8, body: 0.78}
	}
	t := toneParams{body: 0.68}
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

// calloutShader renders a unified rounded-rectangle + smooth rounded pointer
// triangle as one seamless liquid-glass / frosted-glass surface.
var calloutShader = shader.MustCompile(`package main

var BodyCenter vec2
var BodyHalf vec2
var Radii vec4
var Smoothing float
var ArrowSide float
var ArrowBase vec2
var ArrowHalfW float
var ArrowH float
var ArrowRound float
var ArrowSmooth float
var Bezel float
var DepthInv float
var Refraction float
var Dispersion float
var Fresnel float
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
var TintBody float
var Rim float
var Shade float
var Light vec2
var Tint vec4
var SolidFill vec4
var MasterAlpha float
var HighContrast float
var Outline vec4
` + corner.KageShapeField + `

func sdTriangleIsosceles(p vec2, q vec2) float {
	px := abs(p.x)
	a := vec2(px, p.y) - q*clamp(dot(vec2(px, p.y), q)/max(dot(q, q), 0.0001), 0, 1)
	b := vec2(px, p.y) - q*vec2(clamp(px/max(q.x, 0.0001), 0, 1), 1)
	k := float(1)
	if q.y < 0 {
		k = -1
	}
	d := min(dot(a, a), dot(b, b))
	s := max(k*(px*q.y-p.y*q.x), k*(p.y-q.y))
	if s > 0 {
		return sqrt(d)
	}
	return -sqrt(d)
}

func smin(a, b, k float) float {
	if k <= 0.001 {
		return min(a, b)
	}
	h := max(k-abs(a-b), 0) / k
	return min(a, b) - h*h*k*0.25
}

func calloutDist(pos vec2) float {
	dBody := shapeField(pos-BodyCenter, BodyHalf, Radii, Smoothing, Bezel).z
	if ArrowSide < 0.5 || ArrowH <= 0.5 || ArrowHalfW <= 0.5 {
		return dBody
	}
	var q vec2
	if ArrowSide < 1.5 {
		// SideTop: arrow on bottom edge pointing down (+Y).
		q = vec2(pos.x-ArrowBase.x, pos.y-ArrowBase.y)
	} else if ArrowSide < 2.5 {
		// SideBottom: arrow on top edge pointing up (-Y).
		q = vec2(pos.x-ArrowBase.x, ArrowBase.y-pos.y)
	} else if ArrowSide < 3.5 {
		// SideLeft: arrow on right edge pointing right (+X).
		q = vec2(pos.y-ArrowBase.y, pos.x-ArrowBase.x)
	} else {
		// SideRight: arrow on left edge pointing left (-X).
		q = vec2(pos.y-ArrowBase.y, ArrowBase.x-pos.x)
	}
	embed := float(4.0)
	tipY := max(ArrowH-ArrowRound, 0.5)
	triH := tipY + embed
	triW := max(ArrowHalfW-ArrowRound*0.75, 1.0)
	tp := vec2(q.x, tipY-q.y)
	dTri := sdTriangleIsosceles(tp, vec2(triW, triH)) - ArrowRound
	return smin(dBody, dTri, ArrowSmooth)
}

func calloutNormal(pos vec2) vec2 {
	e := float(0.6)
	gx := calloutDist(pos+vec2(e, 0)) - calloutDist(pos-vec2(e, 0))
	gy := calloutDist(pos+vec2(0, e)) - calloutDist(pos-vec2(0, e))
	g := vec2(gx, gy)
	l := length(g)
	if l < 0.0001 {
		return vec2(0, -1)
	}
	return g / l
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
	d := calloutDist(pos)
	alpha := clamp(0.5-d*pixelScale(), 0, 1) * MasterAlpha
	if alpha <= 0.001 {
		return vec4(0, 0, 0, 0)
	}
	n := calloutNormal(pos)
	t := max(-d, 0)
	depth := clamp(t*DepthInv, 0, 1)
	u := 1 - depth
	edge := u * u * u

	var sample vec4
	var c vec3
	if t < Bezel && Dispersion > 0.001 {
		disp := Refraction * edge
		chroma := min(abs(disp)*0.28, 3.0) * Dispersion
		s0 := backdropSample(pos - n*(disp+chroma))
		s1 := backdropSample(pos - n*(disp+chroma*0.5))
		s2 := backdropSample(pos - n*disp)
		s3 := backdropSample(pos - n*(disp-chroma*0.5))
		s4 := backdropSample(pos - n*(disp-chroma))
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
		spread := abs(c0.r-c4.r) + abs(c0.g-c4.g) + abs(c0.b-c4.b)
		if spread > 0.001 {
			lum := dot(c, vec3(0.2126, 0.7152, 0.0722))
			boost := 1.0 + 0.40*Dispersion*clamp(spread*1.2, 0, 1)
			c = clamp(vec3(lum)+(c-vec3(lum))*boost, 0, 1)
		}
	} else {
		q := pos
		if t < Bezel {
			q = pos - n*(Refraction*edge)
		}
		sample = backdropSample(q)
		c = sample.rgb / max(sample.a, 0.000001)
	}

	if Clear > 0.5 {
		c = vec3(clearTone(c.r), clearTone(c.g), clearTone(c.b))
	} else {
		c = vec3(regularTone(c.r), regularTone(c.g), regularTone(c.b))
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		c = clamp(vec3(l)+(c-vec3(l))*Chroma, 0, 1)
	}

	if SolidFill.a > 0.001 {
		c = mix(c, SolidFill.rgb, SolidFill.a*0.72)
	}

	if Tint.a > 0.001 {
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		tinted := Tint.rgb * (TintBody + (1-TintBody)*l)
		c = mix(c, tinted, Tint.a)
	}

	px := t * pixelScale()
	if Rim > 0 {
		f1 := max(dot(n, Light), 0)
		f2 := max(dot(n, -Light), 0)
		facing := max(f1, f2*0.62)

		if Fresnel > 0.001 && t < Bezel && px >= 1.5 {
			fresnelCurve := pow(clamp(1-depth, 0, 1), 4.5)
			bevelWeight := fresnelCurve * (0.14 + 0.86*facing) * Fresnel * Rim * 0.22
			c = mix(c, vec3(1), clamp(bevelWeight, 0, 0.34))
		}
		if px < 1.5 {
			band := smoothstep(1.5, 0.25, px)
			shadeWeight := (1 - facing) * Shade * 0.65 * band
			c = c * (1 - clamp(shadeWeight, 0, 0.45))
			spec := pow(clamp((facing-0.06)/0.84, 0, 1), 1.2)
			rimMix := clamp((0.24+0.76*spec)*Rim*band, 0, 0.94)
			c = mix(c, vec3(1), rimMix)
		}
	}

	outA := max(sample.a, SolidFill.a)
	result := vec4(c*outA, outA)
	if HighContrast > 0 {
		ring := clamp((2-t)*pixelScale()+0.5, 0, 1) * Outline.a
		result = mix(result, vec4(Outline.rgb, 1), ring)
	}
	return result * alpha
}
`)
