package gauge

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/theme"
)

type pointerState struct {
	fraction float32
	active   bool
}

type dialFeedback struct {
	fraction float32
	visible  float32
	pressed  float32
}

var dialFollow = ui.Animation{Duration: 95 * time.Millisecond, Ease: ui.EaseOut}

func trackDialPointer(el ui.Element, st *pointerState, fraction float32, active, held, animate bool) dialFeedback {
	visible, pressed := motion.Bool(active), motion.Bool(active && held)
	if !animate || st == nil {
		if st != nil {
			st.active = false
		}
		return dialFeedback{fraction: fraction, visible: visible, pressed: pressed}
	}

	if active {
		// Land where the pointer enters. A jump across the wrap point of a
		// full dial must not send the highlight the long way around.
		if !st.active || math.Abs(float64(fraction-st.fraction)) > 0.5 {
			el.Jump("gg:gauge-pointer-position", fraction)
		}
		st.fraction = fraction
	}
	st.active = active
	return dialFeedback{
		fraction: el.AnimateTo("gg:gauge-pointer-position", st.fraction, dialFollow),
		visible:  el.AnimateTo("gg:gauge-pointer-opacity", visible, motion.Color),
		pressed:  el.AnimateTo("gg:gauge-pointer-press", pressed, motion.Press),
	}
}

// drawDialPointer lights a small curved patch of the scale. The draw follows
// the pointer without making an atlas mask each time its angle changes.
func drawDialPointer(p *ui.Painter, t theme.Theme, cx, cy, radius, width, start, sweep float32, tint ui.Color, feedback dialFeedback) {
	if feedback.visible <= 0.001 || radius <= 0 || width <= 0 || sweep <= 0 {
		return
	}
	angle := start + sweep*clamp(feedback.fraction, 0, 1)
	x, y := pointOn(cx, cy, radius, angle)
	press := clamp(feedback.pressed, 0, 1)
	coreRadius := clamp(width*0.19, 1.15, 2.25) + 0.45*press
	coreHalf := clamp(width*0.19, 1.3, 3) + 0.9*press
	radialSigma := clamp(width*0.42, 2, 4.5) + 0.4*press
	angularSigma := clamp(radius*0.073, 4, 8) + 1.25*press
	ink := tint.MixOklab(t.Foreground, 0.38)
	glow := (0.44 + 0.31*press) * feedback.visible
	prefs := p.Preferences()
	if prefs.ReduceTransparency || prefs.HighContrast {
		glow = 0
		ink = t.Foreground
	}
	pad := 4*max(radialSigma, angularSigma) + 1
	if glow == 0 {
		pad = coreRadius + coreHalf + 2
	}
	box := ui.Rect{X: x - pad, Y: y - pad, W: 2 * pad, H: 2 * pad}
	dialPointerShader.Draw(p, box, shader.Options{Uniforms: map[string]any{
		"DialCenter": [2]float32{cx - box.X, cy - box.Y},
		"DialAngles": [2]float32{start, sweep},
		"Radius":     radius,
		"Target":     angle,
		"Spread":     [2]float32{angularSigma, radialSigma},
		"Core":       [2]float32{coreHalf, coreRadius},
		"Glow":       glow,
		"Strength":   (0.78 + 0.22*press) * feedback.visible,
		"Tint":       tint,
		"Ink":        ink,
	}})
}

var dialPointerShader = shader.MustCompile(`package main

var DialCenter vec2
var DialAngles vec2
var Radius float
var Target float
var Spread vec2
var Core vec2
var Glow float
var Strength float
var Tint vec4
var Ink vec4
` + sectorEdgeShader + `
func Fragment(dst vec4, pos vec2) vec4 {
	q := pos-DialCenter
	r := length(q)
	pixel := 1.0/pixelScale()
	const turn = 6.2831853
	angle := atan2(q.y,q.x)
	tangent := (fract((angle-Target)/turn+0.5)-0.5)*turn*Radius
	radial := r-Radius
	d := length(vec2(max(abs(tangent)-Core.x,0.0),radial))
	core := clamp(0.5+(Core.y-d)/pixel,0.0,1.0)*Strength*Ink.a
	var halo float
	if Glow > 0.0 {
		u := vec2(tangent,radial)/Spread
		d2 := dot(u,u)
		cap := clamp(0.5+sectorEdge(q,r,DialAngles)/pixel,0.0,1.0)
		halo = exp(-0.5*d2)*(1.0-smoothstep(9.0,16.0,d2))*cap*Glow*Tint.a*(1.0-core)
	}
	return vec4(Ink.rgb*core+Tint.rgb*halo,core+halo)
}
`)
