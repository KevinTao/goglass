package morph

import "github.com/egoist/mygo/ui"

// resolvePull uses the trigger's height for the pull distance, independently
// of its width and the number of rows. Reverse the same path on dismissal.
func (s Style) resolvePull(from, to Endpoint, dir Direction, t float32) Frame {
	a, b := dir.local(from.Bounds), dir.local(to.Bounds)
	if t >= 1 {
		return Frame{Bounds: to.Bounds, Body: to.Bounds, Radius: to.Radius, Growth: 1, Content: 1}
	}
	if t <= 0 || min(a.W, a.H, b.W, b.H) <= 0 {
		return Frame{Bounds: from.Bounds, Body: from.Bounds, Tail: from.Bounds, Radius: from.Radius, Source: 1}
	}

	// The bar gives up volume as the drop pulls away. Its lip stays
	// embedded in the drop, including on the frames before the rebound.
	pull := smooth(0, .46, t)
	lip := a.Y + a.H*(1+.06*pull)
	bar := ui.Rect{W: a.W * (1 - s.Contraction*pull), H: a.H * (1 - .38*pull)}
	bar.X, bar.Y = a.X+(a.W-bar.W)/2, lip-bar.H

	// The far edge leads. After the panel fills out below the bar, the
	// near edge catches up and rebounds past the shared edge.
	growth := smooth(0, .56, t)
	rebound := smooth(.34, .64, t)
	spring := s.Bounce * (smooth(.4, .66, t) - smooth(.66, 1, t))
	span := mix(min(a.W*.28, 3*a.H), b.W, smooth(0, .62, t)) + min(a.H, b.W)*spring*2
	center := mix(a.X+a.W/2, b.X+b.W/2, growth)
	near := mix(lip-.1*a.H, b.Y, rebound) - a.H*spring
	// A short panel may end inside a custom-height bar. Keep the drop
	// below the lip until its near edge springs back over the bar.
	end := b.Y + b.H
	far := mix(a.Y+a.H, end, growth) + max(0, a.Y+a.H-end)*(growth-rebound) + a.H*spring
	body := ui.Rect{X: center - span/2, Y: near, W: span, H: far - near}
	radius := mix(min(body.W, body.H)/2, to.Radius, smooth(.22, .74, t))
	panel := dir.world(body)
	f := Frame{
		Bounds: panel, Body: panel, Radius: radius, Growth: growth,
		Source: 1 - smooth(0, .43, t), Content: smooth(.18, .64, t),
	}
	// Release the second lobe only after it is inside the panel.
	f.Merge = .95 * min(a.H, a.W) * (1 - smooth(.37, .575, t))
	if f.Merge > 0 {
		// Draw the last of the bar into the body, even for a narrower or
		// window-clamped panel. The live controls have faded by this point.
		absorb := smooth(.5, .575, t)
		bar = mixRect(bar, ui.Rect{X: center - span/4, Y: near + body.H/4, W: span / 2, H: body.H / 2}, absorb)
		f.Tail = dir.world(bar)
		f.tailFade = f.Source
		x, y := min(body.X, bar.X), min(body.Y, bar.Y)
		f.Bounds = dir.world(ui.Rect{X: x, Y: y, W: max(body.X+body.W, bar.X+bar.W) - x, H: max(far, bar.Y+bar.H) - y})
	}
	return f
}
