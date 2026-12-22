// Package glow draws the highlight a glass component wears while it is pressed:
// a soft light at the pointer that follows it as the component is dragged, as
// the reference implementation's interactive glass does.
package glow

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
)

// Track captures the highlight on press and keeps the last position for
// the fade-out. The returned sampler is read by the element's Draw callback.
func Track(el ui.Element) func() (strength, x, y float32) {
	var position ui.Point
	intensity := ui.NewAnimated(0, ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			intensity.Set(1)
		case ui.PointerRelease, ui.PointerCancel:
			intensity.Set(0)
			return
		}
		position = ui.Point{X: ev.X, Y: ev.Y}
		el.Repaint()
	})
	ui.Effect(func() { intensity.Get(); el.Repaint() })
	return func() (float32, float32, float32) { return intensity.Peek(), position.X, position.Y }
}

// Draw paints the highlight over box r, rounded by radius (as continuous
// squircle corners), its center at x, y in the painter's coordinates and its
// strength from 0 to 1. It is a light white in daylight and a fainter one in
// the dark, as the reference's is.
func Draw(p *ui.Painter, r ui.Rect, radius, x, y, strength float32, dark bool) {
	if radius < 0 {
		return
	}
	DrawRadii(p, r, corner.Uniform(radius), x, y, strength, dark)
}

// DrawRadii paints the highlight over box r clipped to four independent
// continuous-corner radii (TL, TR, BR, BL).
func DrawRadii(p *ui.Painter, r ui.Rect, radii [4]float32, x, y, strength float32, dark bool) {
	if strength <= 0.004 || r.W <= 0 || r.H <= 0 {
		return
	}
	a := float32(0.30)
	if dark {
		a = 0.16
	}
	a *= min(strength, 1)
	size := max(36, min(180, max(r.W, r.H)*0.9))
	// A pointer dragged just past the edge still lights the rim it went
	// through; one dragged far away lights nothing inside.
	cx := min(max((x-r.X)/r.W, -0.15), 1.15)
	cy := min(max((y-r.Y)/r.H, -0.15), 1.15)
	corner.Clip(p, r, radii, func() {
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: cx, Y: cy},
			Radius: size,
			Stops: []ui.GradientStop{
				{Color: sty.RGB(255, 255, 255).Alpha(a), At: 0},
				{Color: sty.RGB(255, 255, 255).Alpha(a * 0.5), At: 0.5},
				{Color: sty.Transparent, At: 1},
			},
		}, 0)
	})
}
