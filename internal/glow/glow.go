// Package glow draws the highlight a glass component wears while it is pressed:
// a soft light at the pointer that follows it as the component is dragged, as
// the reference implementation's interactive glass does.
//
// A component asks for the light's strength and place each frame, then draws it
// over its face, under its content:
//
//	s, x, y := glow.Apply(el, held)
//	el.Draw(func(p *ui.Painter, r ui.Rect) {
//		glow.Draw(p, r, radius, r.X+x, r.Y+y, s, t.Dark)
//	})
package glow

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
)

// state is where the light last was, in the component's own DIPs.
type state struct {
	x, y float32
}

// Apply returns the highlight's eased strength and its center relative to el's
// box, while pressed is true. It reads the pointer each frame of the press, so
// the light follows a drag past the edge, and keeps its last place as it fades
// after the release.
func Apply(el ui.Element, pressed bool) (strength, x, y float32) {
	if !el.Valid() {
		return 0, 0, 0
	}
	s := ui.Local(el, "gg:glow", func() state { return state{} })
	if s == nil {
		return 0, 0, 0
	}
	if pressed {
		if px, py, ok := el.PointerPosition(); ok {
			s.x, s.y = px, py
		}
	}
	target := float32(0)
	if pressed {
		target = 1
	}
	strength = el.AnimateTo("gg:glow", target,
		ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})
	return strength, s.x, s.y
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
				{Color: ui.RGB(255, 255, 255).Alpha(a), At: 0},
				{Color: ui.RGB(255, 255, 255).Alpha(a * 0.5), At: 0.5},
				{Color: ui.Transparent, At: 1},
			},
		}, 0)
	})
}
