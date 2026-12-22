package light

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// strokeShape describes a line segment or a circular arc. A zero-length line
// is useful for the radial halo around a sweep tip.
type strokeShape struct {
	a, b         pt
	center       pt
	arcRadius    float32
	start, sweep float32
}

func (s strokeShape) portion(lo, hi float32) strokeShape {
	if s.arcRadius > 0 {
		s.start += s.sweep * lo
		s.sweep *= hi - lo
		return s
	}
	dx, dy := s.b.x-s.a.x, s.b.y-s.a.y
	return strokeShape{
		a: pt{s.a.x + dx*lo, s.a.y + dy*lo},
		b: pt{s.a.x + dx*hi, s.a.y + dy*hi},
	}
}

func (s strokeShape) shaderInputs(pad float32) (ui.Rect, map[string]any) {
	if s.arcRadius > 0 {
		half := s.arcRadius + pad
		r := ui.Rect{X: s.center.x - half, Y: s.center.y - half, W: 2 * half, H: 2 * half}
		return r, map[string]any{
			"Arc": [4]float32{half, half, s.arcRadius, s.sweep}, "ArcStart": s.start,
		}
	}
	x, y := min(s.a.x, s.b.x)-pad, min(s.a.y, s.b.y)-pad
	r := ui.Rect{X: x, Y: y, W: max(s.a.x, s.b.x) + pad - x, H: max(s.a.y, s.b.y) + pad - y}
	return r, map[string]any{
		"Start":   [2]float32{s.a.x - r.X, s.a.y - r.Y},
		"Segment": [2]float32{s.b.x - s.a.x, s.b.y - s.a.y},
	}
}

func drawGaussianStroke(p *ui.Painter, shape strokeShape, sigma float32, start, end sty.Color) {
	r, uniforms := shape.shaderInputs(4 * sigma)
	uniforms["Sigma"] = sigma
	uniforms["StartTint"] = start
	uniforms["EndTint"] = end
	gaussianStrokeShader.Draw(p, r, shader.Options{Uniforms: uniforms})
}

// strokeSample returns the offset from the nearest point on a stroke and that
// point's normalized position along the stroke.
const kageStrokeSample = `
var Start vec2
var Segment vec2
var Arc vec4
var ArcStart float

func strokeSample(pos vec2) vec3 {
	if Arc.z > 0.0 {
		q := pos - Arc.xy
		span := abs(Arc.w)
		const turn = 6.2831853
		delta := (atan2(q.y, q.x)-ArcStart)*sign(Arc.w)
		delta = fract(delta/turn)*turn
		u := min(delta/max(span, 0.000001), 1.0)
		// Beyond the arc, the nearest point is one of its two caps.
		if delta > span && turn-delta < delta-span {
			u = 0.0
		}
		a := ArcStart + u*Arc.w
		return vec3(q-vec2(cos(a), sin(a))*Arc.z, u)
	}
	q := pos - Start
	u := clamp(dot(q, Segment)/max(dot(Segment, Segment), 0.000001), 0, 1)
	return vec3(q-Segment*u, u)
}
`

const kageGaussianHalo = `
func gaussianHalo(r2 float) float {
	// Taper the faint tail to zero between three and four sigma.
	return exp(-0.5*r2) * (1.0-smoothstep(9.0, 16.0, r2))
}
`

const kageSchlick = `
func schlick(cosTheta float) float {
	// Air and glass have indices 1.0 and 1.5, giving F0 = 0.04.
	return 0.04 + 0.96*pow(1.0-clamp(cosTheta, 0.0, 1.0), 5.0)
}
`

var gaussianStrokeShader = shader.MustCompile(`package main

var Sigma float
var StartTint vec4
var EndTint vec4
` + kageStrokeSample + kageGaussianHalo + `
func Fragment(dst vec4, pos vec2) vec4 {
	if Arc.z > 0.0 && abs(length(pos-Arc.xy)-Arc.z) >= 4.0*Sigma {
		return vec4(0)
	}
	stroke := strokeSample(pos)
	d := stroke.xy / Sigma
	tint := mix(StartTint, EndTint, stroke.z)
	alpha := tint.a * gaussianHalo(dot(d, d))
	return vec4(tint.rgb*alpha, alpha)
}
`)

func drawFresnelStroke(p *ui.Painter, shape strokeShape, w float32, spec Spec) {
	tint := lineSpecularTint(spec.Color)
	secondary := spec.Secondary
	if secondary.A == 0 {
		secondary = tint
	}
	radius := w * 0.95
	frostRadius := clampF32(spec.resolvedSpread(6)*0.5, radius, w*2.5)
	rimOnly := restrictTransparency(p)
	if rimOnly {
		frostRadius = radius
	}
	pixel := float32(1)
	if scale := p.Scale(); scale > 0 {
		pixel = 1 / scale
	}
	r, uniforms := shape.shaderInputs(max(frostRadius, radius+pixel))
	uniforms["Radius"] = radius
	uniforms["FrostRadius"] = frostRadius
	uniforms["LightDir"] = spec.incidentLightDirection(spec.Angle)
	uniforms["RimOnly"] = rimOnly
	uniforms["Center"] = lineSpecularCenter(spec)
	uniforms["Strength"] = min(spec.resolvedIntensity(), 2) * spec.bloomScale()
	uniforms["Primary"] = tint
	uniforms["Secondary"] = secondary
	fresnelStrokeShader.Draw(p, r, shader.Options{Uniforms: uniforms})
}

var fresnelStrokeShader = shader.MustCompile(`package main

var Radius float
var FrostRadius float
var LightDir vec3
var RimOnly bool
var Center float
var Strength float
var Primary vec4
var Secondary vec4
` + kageStrokeSample + kageSchlick + `
func Fragment(dst vec4, pos vec2) vec4 {
	pixel := 0.5/pixelScale()
	if Arc.z > 0.0 && abs(length(pos-Arc.xy)-Arc.z) >= max(FrostRadius, Radius+pixel) {
		return vec4(0)
	}
	stroke := strokeSample(pos)
	d := length(stroke.xy)
	u := stroke.z
	taper := smoothstep(0.0, Center, u) * (1.0-smoothstep(Center, 1.0, u))
	if Arc.z > 0.0 {
		// Keep the progress arc readable up to its caps.
		taper = mix(0.38, 1.0, taper)
	}
	tint := mix(Primary, Secondary, smoothstep(Center, 1.0, u))

	// A rounded bevel with steep flanks keeps the grazing reflection visible
	// on a hairline. The view direction points straight out of the screen.
	uBevel := min(d/Radius, 1.0)
	cosTheta := 1.0-uBevel*uBevel
	cosTheta *= cosTheta
	slope := sqrt(max(0.0, 1.0-cosTheta*cosTheta))
	normal := vec3(stroke.xy * (slope/max(d, 0.0001)), cosTheta)
	facing := clamp(dot(normal, LightDir), 0.0, 1.0)
	illuminated := smoothstep(0.0, 0.15, facing)
	fresnel := schlick(facing)
	coverage := 1.0-smoothstep(Radius-pixel, Radius+pixel, d)
	sheen := 0.17*(1.0-smoothstep(0.0, FrostRadius, d))
	if Arc.z > 0.0 {
		// Preserve a tinted progress core while incidence changes the reflection.
		sheen += 0.25*(1.0-smoothstep(Radius*0.42, Radius*0.60, d))
	}
	if RimOnly {
		// A compact, higher-contrast core replaces the diffuse skirt.
		sheen = coverage * 0.42
	}
	reflected := coverage * fresnel * mix(0.25, 1.0, facing) * illuminated * 1.15
	alpha := min(1.0, (sheen + reflected) * tint.a * taper * Strength)
	color := mix(tint.rgb, vec3(1), fresnel*0.48)
	return vec4(color*alpha, alpha)
}
`)
