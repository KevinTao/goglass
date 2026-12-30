package lifted

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
)

// causticShader projects a physically-inspired optical caustic shadow beneath
// a floating convex/aspheric lens: light deflected inward by the curved bezel
// creates a soft outer penumbra while converging into a luminous caustic arc
// inside the projected footprint, brightest along curved corners and the
// downward-facing rim.
var causticShader = shader.MustCompile(`package main

var ShapeSize vec2
var Radii vec4
var Smoothing float
var Blur float
var ShadowAlpha float
var CausticAlpha float
var Gap float
var Dark float

` + corner.KageShapeField + `

func Fragment(dst vec4, pos vec2) vec4 {
	half := ShapeSize * 0.5
	p := pos - rectSize()*0.5
	shortSide := min(ShapeSize.x, ShapeSize.y)
	bezel := max(2.0, shortSide*0.20)
	field := shapeField(p, half, Radii, Smoothing, bezel)
	d := field.z
	n := field.xy

	// 1. Soft Gaussian-like penumbra concentrated at the outer rim (a real
	// shadow blur of radius B has sigma ~ 0.5*B and peaks at 0.5*alpha at the
	// boundary, keeping the interior crystal clear for labels and press glow).
	blur := max(Blur, 1.5)
	outerFade := 0.48 * exp(-pow(max(d, 0)/(blur*0.50), 1.8))
	innerDark := 0.28 * exp(-pow(max(-d, 0)/(blur*0.36), 1.8))
	ringShadow := outerFade
	if d < 0 {
		ringShadow = innerDark
	}

	// 2. Converged caustic light band just inside the projected lens contour.
	// Rays bent by the curved bezel focus at an inset proportional to the
	// bezel and optical gap, with stronger convergence along the lower arc
	// (top-down lighting) and around curved end-caps/corners.
	caustic := float(0)
	prism := float(0)
	if d < blur*0.35 && CausticAlpha > 0.001 {
		t := -d
		focal := clamp(bezel*0.42+Gap*0.45, 2.0, shortSide*0.30)
		bandW := max(1.8, blur*0.46)
		// Primary focused caustic arc (no broad interior haze so dark trays and
		// foreground labels stay crisp through the clear lens).
		ring := exp(-pow((t-focal)/bandW, 2.0))

		// Top-down light (0, -1) converges through the convex lens onto the
		// lower crescent (n.y > 0) and lower curved corners, leaving the upper
		// rim clean and unobstructed.
		lowerFocus := smoothstep(-0.15, 0.75, n.y)
		cornerFocus := 1.0 + 0.30*(abs(n.x)*max(n.y, 0)*2.0)
		mask := smoothstep(-blur*0.25, 0.8, t)
		caustic = ring * lowerFocus * cornerFocus * mask
		// Signed offset across the focal peak for subtle prismatic caustic tint.
		prism = clamp((t-focal)/bandW, -1, 1) * caustic
	}

	// Attenuate the dark shadow where focused caustic light illuminates the surface.
	darkA := ShadowAlpha * ringShadow * (1.0 - clamp(caustic*0.62, 0, 0.62))
	lightA := CausticAlpha * clamp(caustic, 0, 1.15)

	// Subtle warm-inner / cool-outer spectral tint in the caustic ring.
	tintStrength := 0.07
	if Dark > 0.5 {
		tintStrength = 0.045
	}
	causticCol := clamp(vec3(1.0+tintStrength*prism, 1.0+0.01*prism, 1.0-tintStrength*prism), 0, 1)

	// Composite premultiplied caustic highlight over dark penumbra shadow.
	// Using standard source-over: out = light + dark*(1 - lightA).
	outRGB := causticCol * lightA
	outA := lightA + darkA*(1.0-lightA)
	return vec4(outRGB, clamp(outA, 0, 1))
}
`)

var (
	causticShapeSize = causticShader.Uniform("ShapeSize")
	causticRadii     = causticShader.Uniform("Radii")
	causticSmoothing = causticShader.Uniform("Smoothing")
	causticBlur      = causticShader.Uniform("Blur")
	causticShadowA   = causticShader.Uniform("ShadowAlpha")
	causticLightA    = causticShader.Uniform("CausticAlpha")
	causticGap       = causticShader.Uniform("Gap")
	causticDark      = causticShader.Uniform("Dark")
)

// paintCausticShadow draws the optical caustic + soft penumbra shadow for a
// floating lens at box (already shifted by the light offset).
func paintCausticShadow(p *ui.Painter, box ui.Rect, radii [4]float32, shade sty.Color, lift, gap float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	eased := lift * lift
	blur := (2 + 4*lift) + .65*gap
	baseAlpha := float32(shade.A) / 255 * .42 * eased

	dark := p.Theme().Dark
	causticAlpha := float32(0.26) * eased
	if dark {
		causticAlpha = 0.16 * eased
	}

	pad := float32(math.Ceil(float64(blur*2.2 + 2)))
	expanded := ui.Rect{
		X: box.X - pad,
		Y: box.Y - pad,
		W: box.W + 2*pad,
		H: box.H + 2*pad,
	}
	fitted := corner.FitRadii(box.W, box.H, radii)
	values := causticShader.NewValues()
	values.Vec2(causticShapeSize, box.W, box.H)
	values.Vec4(causticRadii, fitted[0], fitted[1], fitted[2], fitted[3])
	values.Float(causticSmoothing, corner.DefaultSmoothing)
	values.Float(causticBlur, blur)
	values.Float(causticShadowA, baseAlpha)
	values.Float(causticLightA, causticAlpha)
	values.Float(causticGap, gap)
	if dark {
		values.Float(causticDark, 1)
	} else {
		values.Float(causticDark, 0)
	}
	causticShader.Draw(p, expanded, shader.Options{Values: values})
}
