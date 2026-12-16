package morph

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type Direction int

const (
	Down Direction = iota
	Up
	Right
	Left
)

// local maps a rectangle into cross-axis / outward-axis coordinates.
// Negating the far edge makes depth increase outward on all four sides.
func (d Direction) local(r ui.Rect) ui.Rect {
	if d == Left || d == Right {
		r = ui.Rect{X: r.Y, Y: r.X, W: r.H, H: r.W}
	}
	if d == Up || d == Left {
		r.Y = -r.Y - r.H
	}
	return r
}

func (d Direction) world(r ui.Rect) ui.Rect {
	if d == Up || d == Left {
		r.Y = -r.Y - r.H
	}
	if d == Left || d == Right {
		r = ui.Rect{X: r.Y, Y: r.X, W: r.H, H: r.W}
	}
	return r
}

type Endpoint struct {
	Bounds ui.Rect
	Radius float32
}

type Style struct {
	Contraction, Tail, Bounce float32
	Curve                     ui.Easing
}

func DefaultStyle() Style { return Style{Contraction: .366, Tail: 1, Bounce: .12} }

type Frame struct {
	Bounds, Body, Tail ui.Rect
	Radius, Merge      float32
	Source, Content    float32
	Growth             float32 // panel expansion, independent of label visibility and overshoot
	pull               float32 // fraction of the trigger drawn into the trailing capsule
}

// Resolve uses measured endpoints, including any window-edge adjustments
// from layout. The two paths share their endpoints but differ in between.
func (s Style) Resolve(from, to Endpoint, dir Direction, t float32, returning bool) Frame {
	if s.Curve != nil && t > 0 && t < 1 {
		t = min(1, max(0, s.Curve(t)))
	}
	k := sampleAt(t, returning)
	growth := min(1, max(0, k.grow))
	if t <= 0 || t >= 1 {
		end := from
		if (t >= 1) != returning {
			end = to
		}
		return Frame{Bounds: end.Bounds, Body: end.Bounds, Radius: end.Radius, Source: k.source, Content: k.content, Growth: growth}
	}
	a, b := dir.local(from.Bounds), dir.local(to.Bounds)
	// Scale only the overshooting portion, not the ordinary travel.
	bounce := func(v float32) float32 {
		base := min(1, max(0, v))
		return base + (v-base)*s.Bounce/.12
	}
	contract, grow := bounce(k.contract), bounce(k.grow)
	drop := min(a.W, b.W) * (1 - s.Contraction)
	span := mix(mix(a.W, drop, contract), b.W, grow)
	delta := (b.X + b.W/2) - (a.X + a.W/2)
	// The recording's wide toolbar can slide across the menu before its
	// leading edge unfolds. Limit this travel for small or centered anchors.
	lead := min(1, max(0, a.W-a.H)/max(1, b.H-a.H, 2*max(delta, -delta)))
	pinch := mix(a.H, min(a.H, drop*1.25), contract)
	depth := mix(mix(pinch, b.H, grow), mix(a.H, b.H, bounce(k.depth)), lead)
	span = max(span, .2*min(a.W, b.W))
	depth = max(depth, .2*min(a.H, b.H))
	center := a.X + a.W/2 + delta*mix(grow, bounce(k.cross), lead)
	near := mix(mix(a.Y+(a.H-pinch)/2, b.Y, grow),
		mix(a.Y, b.Y, min(1, max(0, k.depth)))+k.dip*max(0, b.H-a.H), lead)
	box := ui.Rect{X: center - span/2, Y: near, W: span, H: depth}
	radius := mix(from.Radius, to.Radius, growth)
	radius = min(min(span, depth)/2, mix(radius, min(span, depth)/2, k.round))
	f := Frame{Bounds: box, Body: box, Radius: radius, Source: k.source, Content: k.content, Growth: growth}

	// A wide, offset toolbar leaves part of its long edge behind. As
	// that edge runs out of room, pull the drop along the opening axis
	// instead. Both paths work in local space, including after a flip.
	side := min(1, 4*max(delta, -delta)/max(1, a.W))
	across := side * lead
	axial := 1 - smooth(.3, .65, across)
	tail := span * k.tail * s.Tail * across * (1 - axial)
	if tail > 0 {
		body, bar := box, box
		body.W -= tail
		bar.H = min(depth, body.W, max(.8*a.H, .955*a.H-(depth-a.H)*.4))
		bar.X += (body.W - bar.H) / 2
		join := min(1, tail/max(1, .36*a.H))
		bar.W -= bar.X - box.X + (1-join)*max(0, min(f.Radius, body.W/2)-bar.H/2)
		if delta > 0 {
			body.X += tail
			bar.X = box.X + span - (bar.X - box.X) - bar.W
		}
		f.Body, f.Tail = body, bar
		f.Merge = min(.82*a.H, bar.H) * join
	}
	pull := smooth(.10, .94, contract) * (1 - smooth(.18, .58, growth))
	if axial*s.Tail*pull > 0 {
		f.stretch(a, b, delta, pull, axial*s.Tail)
	}
	f.Bounds, f.Body = dir.world(f.Bounds), dir.world(f.Body)
	if f.Merge > 0 {
		f.Tail = dir.world(f.Tail)
	}
	return f
}

func smooth(lo, hi, x float32) float32 {
	u := min(1, max(0, (x-lo)/(hi-lo)))
	return u * u * (3 - 2*u)
}

// stretch advances the head while a smaller capsule lingers at the
// original button. Once the panel catches up, it swallows the capsule.
func (f *Frame) stretch(a, b ui.Rect, delta, pull, weight float32) {
	box := f.Bounds
	unit := min(a.W, a.H)
	if unit <= 0 {
		return
	}
	cx, cy := a.X+a.W/2, a.Y+a.H/2
	skew := min(1, max(-1, delta/unit))
	// A long button opening sideways needs to carry some of its length
	// into the head, rather than collapsing to the thickness of the button.
	extra := min(2*unit, a.H-unit)
	dx := skew * (.30*unit + .22*(a.W-unit) + .26*extra)
	dy := .56*unit + .30*extra + .35*min(unit, a.W-unit)
	x := mix(box.X+box.W/2, cx+delta*f.Growth+dx, pull)
	y := mix(box.Y+box.H/2, mix(cy, b.Y+b.H/2, f.Growth)+dy, pull)
	// On an icon, reserve more of the original area for the head so a
	// centered pull still has a visible waist.
	compact := max(0, 2*unit-max(a.W, a.H))
	w := box.W + (.34*extra+.16*compact)*pull
	h := box.H + (.30*extra+.05*compact)*pull
	body := ui.Rect{X: x - w/2, Y: y - h/2, W: w, H: h}
	radius := min(w, h) / 2
	// Follow the head back into its interior at both ends of the pull.
	// Bound the separation by the two inscribed radii so even an offset
	// panel or a very large gap cannot break the liquid connection.
	r := min(.34*unit-.10*compact, radius)
	tx, ty := mix(x, cx, pull), mix(y, cy, pull)
	px := min(max(tx, body.X+radius), body.X+w-radius)
	py := min(max(ty, body.Y+radius), body.Y+h-radius)
	d := float32(math.Hypot(float64(tx-px), float64(ty-py)))
	reach := .96 * (radius + r)
	if d > reach {
		tx, ty = mix(px, tx, reach/d), mix(py, ty, reach/d)
	}
	tw := 2*r + .27*(a.W-unit)*pull
	th := 2*r + .42*extra*pull
	bar := ui.Rect{X: tx - tw/2, Y: ty - th/2, W: tw, H: th}
	if f.Merge == 0 {
		f.Tail = ui.Rect{X: f.Body.X + f.Body.W/2 - r, Y: f.Body.Y + f.Body.H/2 - r, W: 2 * r, H: 2 * r}
	}
	f.Body = mixRect(f.Body, body, weight)
	f.Tail = mixRect(f.Tail, bar, weight)
	f.pull = weight * pull
	f.Radius = mix(f.Radius, radius, f.pull)
	f.Merge = mix(f.Merge, 2*r*pull, weight)
	x0, y0 := min(f.Body.X, f.Tail.X), min(f.Body.Y, f.Tail.Y)
	x1, y1 := max(f.Body.X+f.Body.W, f.Tail.X+f.Tail.W), max(f.Body.Y+f.Body.H, f.Tail.Y+f.Tail.H)
	f.Bounds = ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func mixRect(a, b ui.Rect, t float32) ui.Rect {
	return ui.Rect{X: mix(a.X, b.X, t), Y: mix(a.Y, b.Y, t), W: mix(a.W, b.W, t), H: mix(a.H, b.H, t)}
}

// TriggerClip follows the shrinking tail so that the button's original
// face cannot show through the space outside the curved waist.
func (f Frame) TriggerClip() (ui.Rect, float32) {
	if f.pull <= 0 {
		return f.Bounds, f.Radius
	}
	r := min(f.Tail.W, f.Tail.H) / 2
	blend := smooth(.05, .78, f.pull)
	return mixRect(f.Bounds, f.Tail, blend), mix(f.Radius, r, blend)
}
