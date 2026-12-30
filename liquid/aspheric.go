package liquid

import (
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
)

// The front surface is a cubic shoulder above a plane back. The height
// and its inward derivative give the glass path depth and the slope of
// the normal in the cross-section perpendicular to the outline.
const kageAspheric = `
var BezelMode float
var EdgeThickness float
const thinAspheric = 5

func asphericRay(t, width float) vec2 {
	u := max(0, 1-t/width)
	height := (2.0/3.0)*(1-u*u*u)
	slope := 2*u*u
	if BezelMode == thinAspheric {
		// The inner half turns outward slightly. Differentiate the
		// same surface used for the path length to obtain its normal.
		height -= 0.5*(1-u*u)
		slope -= u
	}
	return vec2(EdgeThickness + width*height, slope)
}

// For normal viewing, theta = atan(slope) is the incidence angle.
// The ray turns inward by g = theta - asin(sin(theta)/index).
// At the flat back sin(exit) = index*sin(g). Rationalizing this
// expression avoids inverse trig. Slope <= 2 and index <= 1.515
// keep the ray below the critical angle.
func rayOffset(ray vec2, gap, index float) float {
	s := ray.y
	k := index*index - 1
	e := k*s / (sqrt(1 + k*(1+s*s)) + 1)
	return ray.x*e/sqrt(index*index-e*e) + gap*e/sqrt(1-e*e)
}
`

var asphericLens = shader.MustCompile(`package main
var Radii vec4
var Smoothing float
var Bezel float
var OpticalGap float
var Magnify float
var Dispersion float
var Strength float
` + corner.KageShapeField + kageAspheric + `
func Fragment(dst vec4, pos vec2) vec4 {
	half := rectSize()*0.5
	p := pos - half
	field := shapeField(p, half, Radii, Smoothing, Bezel)
	alpha := clamp(0.5-field.z*pixelScale(), 0, 1)
	if alpha <= 0 {
		return vec4(0)
	}
	magnify := max(Magnify, 0.001)
	qBase := p / magnify
	t := max(0, -field.z)
	if t < Bezel {
		ray := asphericRay(t, Bezel)
		disp := rayOffset(ray, OpticalGap, 1.5) / magnify
		if Dispersion > 0.001 {
			n := field.xy
			depth := clamp(t/max(Bezel, 0.001), 0, 1)
			rimFocus := 0.72 + 0.52*(1-depth)*(1-depth)
			chroma := -min(abs(disp)*0.34*rimFocus, 4.2) * Dispersion
			s0 := backdropSample(half + qBase - n*(disp+chroma))
			s1 := backdropSample(half + qBase - n*(disp+chroma*0.5))
			s2 := backdropSample(half + qBase - n*disp)
			s3 := backdropSample(half + qBase - n*(disp-chroma*0.5))
			s4 := backdropSample(half + qBase - n*(disp-chroma))
			c0 := s0.rgb / max(s0.a, 0.000001)
			c1 := s1.rgb / max(s1.a, 0.000001)
			c2 := s2.rgb / max(s2.a, 0.000001)
			c3 := s3.rgb / max(s3.a, 0.000001)
			c4 := s4.rgb / max(s4.a, 0.000001)
			c := vec3(
				c0.r*0.58+c1.r*0.42,
				c1.g*0.24+c2.g*0.52+c3.g*0.24,
				c3.b*0.42+c4.b*0.58,
			)
			spread := abs(c0.r-c4.r) + abs(c0.g-c4.g) + abs(c0.b-c4.b)
			if spread > 0.001 {
				lum := dot(c, vec3(0.2126, 0.7152, 0.0722))
				boost := 1.0 + 0.55*Dispersion*clamp(spread*1.35, 0, 1)
				c = clamp(vec3(lum)+(c-vec3(lum))*boost, 0, 1)
			}
			a := s2.a * (alpha * Strength)
			return vec4(c*a, a)
		}
		qBase -= field.xy * disp
	}
	return backdropSample(half+qBase)*(alpha*Strength)
}
`)

var (
	asphericRadii      = asphericLens.Uniform("Radii")
	asphericSmoothing  = asphericLens.Uniform("Smoothing")
	asphericBezel      = asphericLens.Uniform("Bezel")
	asphericThickness  = asphericLens.Uniform("EdgeThickness")
	asphericMode       = asphericLens.Uniform("BezelMode")
	asphericGap        = asphericLens.Uniform("OpticalGap")
	asphericMagnify    = asphericLens.Uniform("Magnify")
	asphericDispersion = asphericLens.Uniform("Dispersion")
	asphericStrength   = asphericLens.Uniform("Strength")
)
