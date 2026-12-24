package optics

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
)

// KageRim uses device pixels for the sharp crest and DIPs for the faint
// inward falloff. Callers supply distance inside the actual silhouette.
// Both poles catch light; the vertical walls carry only contact shade.
const KageRim = `
func rimProfile(px float) float {
	if px > 4*pixelScale() {
		return 0
	}
	crest := clamp(1.5-px,0,1)
	shoulder := max(0,1-abs(px-1.5))
	tail := max(0,1-px/(4*pixelScale()))
	return min(1,crest+0.43*shoulder+0.25*tail*tail)
}

func rimOrientation(n, light vec2) float {
	f := abs(dot(n,light))
	return f*f
}
`

// VerticalRim approximates the normal's vertical component along a rounded
// contour. Straight sections keep a constant brightness regardless of width.
func VerticalRim(top, bottom sty.Color, shoulder float32) ui.LinearGradient {
	d := min(.5, max(.06, shoulder))
	return ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{At: 0, Color: top}, {At: d * .10, Color: top},
		{At: d * .5, Color: top.Alpha(.30)}, {At: d, Color: top.Alpha(0)},
		{At: 1 - d, Color: bottom.Alpha(0)}, {At: 1 - d*.5, Color: bottom.Alpha(.30)},
		{At: 1 - d*.10, Color: bottom}, {At: 1, Color: bottom},
	}}
}

// PaintRim draws the vector counterpart of rimProfile. A native glass
// material supplies its own crest, so only the inner bands are added there.
func PaintRim(p *ui.Painter, box ui.Rect, radii [4]float32, smoothing float32, top, bottom sty.Color, native bool) {
	if (top.A == 0 && bottom.A == 0) || min(box.W, box.H) <= 0 {
		return
	}
	radii = corner.FitRadii(box.W, box.H, radii)
	px := 1 / p.Scale()
	short := min(box.W, box.H)
	band := func(start, width, gain float32) {
		if short <= 2*(start+width) {
			return
		}
		d := start + width/2
		r := ui.Rect{X: box.X + d, Y: box.Y + d, W: box.W - 2*d, H: box.H - 2*d}
		curves := radii
		for i := range curves {
			curves[i] = max(0, curves[i]-d)
		}
		path := corner.Path(r, curves, smoothing)
		path.Join(ui.RoundJoin)
		shoulder := max(curves[0], curves[1], curves[2], curves[3]) / r.H
		p.StrokePathGradient(path, width, VerticalRim(top.Alpha(gain), bottom.Alpha(gain), shoulder))
	}
	if !native {
		band(0, px, 1)
	}
	// Reserve an unobstructed center on tracks, ticks and tiny status marks.
	if short < 8 {
		return
	}
	gain := float32(.55)
	if native {
		gain = .38
	}
	band(px, px, gain)
	if short >= 12 {
		band(2*px, 1, .13)
		band(2*px+1, 1, .055)
	}
}
