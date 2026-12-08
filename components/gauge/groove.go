package gauge

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/theme"
)

// drawGroove lights the recessed Classic gauge band in a single draw. The
// lip and its shadows follow the animated sweep without allocating a large
// path mask for each of the concentric strokes.
func drawGroove(p *ui.Painter, t theme.Theme, g dial, start, end float32, box ui.Rect) {
	if end <= start || g.bandOuter <= g.bandInner {
		return
	}
	sweep := min(end-start, 2*math.Pi)
	_, low, _, high := sectorBounds(1, 1, start, sweep)
	grooveLighting.Draw(p, box, shader.Options{Uniforms: map[string]any{
		"Band":      [2]float32{g.bandInner, g.bandOuter},
		"Angles":    [2]float32{start, sweep},
		"ArcY":      [2]float32{low, high},
		"Hairline":  max(t.Hairline, 0.5),
		"Shade":     t.Shade,
		"Rim":       t.Rim,
		"WellShade": t.WellShade,
		"WellRim":   t.WellRim,
		"Edge":      t.Edge,
	}})
}

var grooveLighting = shader.MustCompile(`package main

var Band vec2
var Angles vec2
var ArcY vec2
var Hairline float
var Shade vec4
var Rim vec4
var WellShade vec4
var WellRim vec4
var Edge vec4
` + sectorEdgeShader + `

func premul(c vec4, weight float) vec4 {
	a := c.a*weight
	return vec4(c.rgb*a, a)
}

func over(dst vec4, c vec4, weight float) vec4 {
	return premul(c, weight) + dst*(1.0-c.a*weight)
}

func bandMask(r, at, width, pixel float) float {
	d := abs(r-at)
	return clamp((width*0.5+pixel*0.5-d)/pixel, 0.0, min(1.0, width/pixel))
}

func vertical(y, radius, width, pixel float) float {
	y0 := ArcY.x*radius-width*0.5
	y1 := ArcY.y*radius+width*0.5
	return clamp((y-y0)/max(pixel, y1-y0), 0.0, 1.0)
}

func innerLight(y float) vec4 {
	if y < 0.18 {
		return mix(premul(Shade, 0.10), premul(Rim, 0.12), y/0.18)
	}
	if y < 0.30 {
		return premul(Rim, mix(0.12, 0.16, (y-0.18)/0.12))
	}
	if y < 0.55 {
		return premul(Rim, mix(0.16, 0.0, (y-0.30)/0.25))
	}
	return premul(WellRim, 0.10*((y-0.55)/0.45))
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	q := pos-size*0.5
	r := length(q)
	pixel := 1.0/pixelScale()
	if r < Band.x-Hairline || r > Band.y+Hairline {
		return vec4(0)
	}
	capCoverage := clamp(0.5+sectorEdge(q,r,Angles)/pixel, 0.0, 1.0)
	if capCoverage <= 0.0 {
		return vec4(0)
	}

	width := Band.y-Band.x
	center := (Band.x+Band.y)*0.5
	paint := innerLight(pos.y/size.y)*bandMask(r, center, width, pixel)
	for i := 0; i < 3; i++ {
		step := float(i)
		w := width*(0.50-0.17*step)
		at := Band.y-Hairline-w*0.5
		a := (0.14+0.08*step)*mix(1.0, 0.40, vertical(q.y, at, w, pixel))
		paint = over(paint, WellShade, a*bandMask(r, at, w, pixel))
	}
	for i := 0; i < 3; i++ {
		step := float(i)
		var widths = [3]float{0.34, 0.18, 0.09}
		w := width*widths[i]
		at := Band.x+Hairline+w*0.5
		a := (0.10+0.08*step)*mix(0.35, 1.0, vertical(q.y, at, w, pixel))
		paint = over(paint, WellRim, a*bandMask(r, at, w, pixel))
	}
	lip := max(0.8, width*0.08)
	at := Band.y-lip*0.5
	a := mix(0.62, 0.24, vertical(q.y, at, lip, pixel))
	paint = over(paint, Rim, a*bandMask(r, at, lip, pixel))
	paint = over(paint, Edge, 0.55*bandMask(r, Band.y, Hairline, pixel))
	paint = over(paint, Edge, 0.50*bandMask(r, Band.x, Hairline, pixel))
	return paint*capCoverage
}
`)
