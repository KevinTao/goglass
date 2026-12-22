package gauge

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

type bandPaint struct {
	base, border           sty.Color
	borderWidth            float32
	start, mid, extra, end sty.Color
	midAt, extraAt, angle  float32
}

// paintBand fills and outlines a circular sector without a path mask. In
// particular its bounds can change with the needle without using atlas space.
func paintBand(p *ui.Painter, box ui.Rect, inner, outer, start, end float32, paint bandPaint) {
	if end <= start || outer <= inner {
		return
	}
	sweep := min(end-start, 2*math.Pi)
	if pad := max(0, outer+paint.borderWidth*0.5+1-box.W*0.5); pad > 0 {
		box = ui.Rect{X: box.X - pad, Y: box.Y - pad, W: box.W + 2*pad, H: box.H + 2*pad}
	}
	angle := float64(paint.angle) * math.Pi / 180
	// Match a gradient across the sector's axis-aligned bounds.
	minX, minY, maxX, maxY := sectorBounds(inner, outer, start, sweep)
	gradient := [4]float32{minX, minY, maxX, maxY}
	bandShader.Draw(p, box, shader.Options{Uniforms: map[string]any{
		"Band":        [2]float32{inner, outer},
		"Angles":      [2]float32{start, sweep},
		"GradientBox": gradient,
		"Direction":   [2]float32{float32(math.Sin(angle)), float32(-math.Cos(angle))},
		"Base":        paint.base,
		"Border":      paint.border,
		"BorderWidth": paint.borderWidth,
		"StartTint":   paint.start,
		"MidTint":     paint.mid,
		"ExtraTint":   paint.extra,
		"EndTint":     paint.end,
		"MidAt":       paint.midAt,
		"ExtraAt":     paint.extraAt,
	}})
}

func sectorBounds(inner, outer, start, sweep float32) (minX, minY, maxX, maxY float32) {
	c := float32(math.Cos(float64(start)))
	s := float32(math.Sin(float64(start)))
	minX, maxX = min(c*inner, c*outer), max(c*inner, c*outer)
	minY, maxY = min(s*inner, s*outer), max(s*inner, s*outer)
	include := func(angle float32) {
		c, s := float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))
		minX, maxX = min(minX, c*inner, c*outer), max(maxX, c*inner, c*outer)
		minY, maxY = min(minY, s*inner, s*outer), max(maxY, s*inner, s*outer)
	}
	include(start + sweep)
	for i := 0; i < 4; i++ {
		angle := float32(i) * (math.Pi / 2)
		delta := math.Mod(float64(angle-start), 2*math.Pi)
		if delta < 0 {
			delta += 2 * math.Pi
		}
		if delta <= float64(sweep) {
			include(angle)
		}
	}
	return minX, minY, maxX, maxY
}

// The angular signed distance is measured in DIPs along the band. The full
// circle has no cap, including at the atan2 wrap point.
const sectorEdgeShader = `
func sectorEdge(q vec2, r float, angles vec2) float {
	const turn = 6.2831853
	if angles.y >= turn {
		return 1000000.0
	}
	delta := fract((atan2(q.y, q.x)-angles.x)/turn)*turn
	if delta > angles.y {
		return -min(delta-angles.y, turn-delta)*r
	}
	return min(delta, angles.y-delta)*r
}
`

var bandShader = shader.MustCompile(`package main

var Band vec2
var Angles vec2
var GradientBox vec4
var Direction vec2
var StartTint vec4
var MidTint vec4
var ExtraTint vec4
var EndTint vec4
var MidAt float
var ExtraAt float
var Base vec4
var Border vec4
var BorderWidth float
` + sectorEdgeShader + `
func premul(c vec4) vec4 {
	return vec4(c.rgb*c.a, c.a)
}

func Fragment(dst vec4, pos vec2) vec4 {
	q := pos-rectSize()*0.5
	r := length(q)
	pixel := 1.0/pixelScale()
	pad := (BorderWidth+pixel)*0.5
	if r < Band.x-pad || r > Band.y+pad {
		return vec4(0)
	}
	edge := min(min(r-Band.x, Band.y-r), sectorEdge(q,r,Angles))
	if edge <= -pad {
		return vec4(0)
	}
	coverage := clamp(0.5+edge/pixel, 0.0, 1.0)
	var c vec4
	if MidAt > 0.0 && MidAt < 1.0 {
		span := dot(GradientBox.zw-GradientBox.xy, abs(Direction))
		origin := (GradientBox.xy+GradientBox.zw)*0.5
		f := clamp(0.5+dot(q-origin, Direction)/max(span, pixel), 0.0, 1.0)
		if f < MidAt {
			c = mix(StartTint, MidTint, f/MidAt)
		} else if ExtraAt > MidAt && f < ExtraAt {
			c = mix(MidTint, ExtraTint, (f-MidAt)/(ExtraAt-MidAt))
		} else if ExtraAt > MidAt {
			c = mix(ExtraTint, EndTint, (f-ExtraAt)/(1.0-ExtraAt))
		} else {
			c = mix(MidTint, EndTint, (f-MidAt)/(1.0-MidAt))
		}
	}
	fill := (premul(c)+premul(Base)*(1.0-c.a))*coverage
	stroke := premul(Border)*clamp(0.5+(BorderWidth*0.5-abs(edge))/pixel, 0.0, min(1.0, BorderWidth/pixel))
	return stroke + fill*(1.0-stroke.a)
}
`)
