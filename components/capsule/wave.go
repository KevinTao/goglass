package capsule

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
)

// Use the same wave in the path and accelerated painters. A Unix-clock
// phase is too large for a float shader to retain sub-frame changes.
// Reduce the two frequencies independently to preserve their relative phase.
type wave struct {
	base, amplitude, tilt float64
	phase, harmonic       float64
}

func waveFor(r ui.Rect, level, phase, slosh, dragTilt float64) wave {
	taper := min(1, min(level, 1-level)/0.12)
	return wave{
		base:      float64(r.H) * (1 - level),
		amplitude: float64(min(r.W*0.075, r.H*0.05)) * taper * (1 + min(slosh*3.2, 0.95)),
		tilt:      float64(r.W) * 0.14 * dragTilt * taper,
		phase:     math.Remainder(phase, 2*math.Pi),
		harmonic:  math.Remainder(phase*1.75+0.8, 2*math.Pi),
	}
}

// Avoid intersecting a changing wave path mask with a second curved clip
// on the CPU. One fragment computes shell coverage, liquid and crest.
// Glass fills still use their own material inside the original path clip.
var waveShader = shader.MustCompile(`package main

var Wave vec4
var Harmonic float
var Top vec4
var Bottom vec4
var Crest vec4
` + corner.KageShapeField + `
func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	half := size * 0.5
	radius := min(half.x, half.y)
	field := shapeField(pos-half, half, vec4(radius), 1, 1)
	coverage := clamp(0.5-field.z*pixelScale(), 0, 1)
	if coverage <= 0 {
		return vec4(0)
	}
	u := (pos.x+2)/(size.x+4)
	a := u*4.55530935
	first := a+Wave.w
	second := a*1.75+Harmonic
	y := Wave.x+Wave.y*(sin(first)+0.18*sin(second))+(u-0.5)*Wave.z
	slope := (Wave.y*4.55530935*(cos(first)+0.315*cos(second))+Wave.z)/(size.x+4)
	d := (pos.y-y)*pixelScale()/sqrt(1+slope*slope)
	fill := mix(Top, Bottom, pos.y/size.y)
	alpha := fill.a*clamp(0.5+d, 0, 1)
	line := Crest.a*clamp(1-abs(d), 0, 1)
	return (vec4(Crest.rgb,1)*line + vec4(fill.rgb,1)*(alpha*(1-line)))*coverage
}
`)

var (
	waveShape    = waveShader.Uniform("Wave")
	waveHarmonic = waveShader.Uniform("Harmonic")
	waveTop      = waveShader.Uniform("Top")
	waveBottom   = waveShader.Uniform("Bottom")
	waveCrest    = waveShader.Uniform("Crest")
)

func (w wave) draw(p *ui.Painter, inner ui.Rect, top, bottom, light sty.Color) {
	v := waveShader.NewValues()
	v.Vec4(waveShape, float32(w.base), float32(w.amplitude), float32(w.tilt), float32(w.phase))
	v.Float(waveHarmonic, float32(w.harmonic))
	th := p.Theme()
	v.Color(waveTop, th.Resolve(top))
	v.Color(waveBottom, th.Resolve(bottom))
	v.Color(waveCrest, th.Resolve(light))
	waveShader.Draw(p, inner, shader.Options{Values: v})
}
