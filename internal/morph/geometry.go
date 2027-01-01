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
	Pull                      bool
}

func DefaultStyle() Style { return Style{Contraction: .366, Tail: 1, Bounce: .12} }

type Frame struct {
	Bounds, Body, Tail ui.Rect
	Radius, Merge      float32
	Source, Content    float32
	Growth             float32 // panel expansion, independent of label visibility and overshoot
	tailFade           float32 // live trigger visibility under the joined surface
	pull               float32 // fraction of the trigger drawn into the trailing capsule
}

// Resolve uses measured endpoints, including any window-edge adjustments
// from layout. The two paths share their endpoints but differ in between.
func (s Style) Resolve(from, to Endpoint, dir Direction, t float32, returning bool) Frame {
	if s.Curve != nil && t > 0 && t < 1 {
		t = min(1, max(0, s.Curve(t)))
	}
	if s.Pull {
		if returning {
			t = 1 - t
		}
		return s.resolvePull(from, to, dir, t)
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
	depthCurve, crossCurve := bounce(k.depth), bounce(k.cross)
	drop := min(a.W, b.W) * (1 - s.Contraction)
	span := mix(mix(a.W, drop, contract), b.W, grow)
	delta := (b.X + b.W/2) - (a.X + a.W/2)
	absDelta := max(delta, -delta)
	// A wide, offset toolbar can slide across the menu along its own long
	// edge before unfolding. Smaller, centered or sideways anchors keep the
	// same elastic rhythm, bounded so the drop stays plump and anchored.
	lead := min(1, max(0, a.W-a.H)/max(1, b.H-a.H, absDelta))
	// When a wide button opens sideways (Right/Left), its local depth a.H
	// exceeds its local span a.W. Pull its contraction toward a plump drop
	// instead of stretching into a narrow bar.
	plumpH := min(a.H, max(drop*1.25, min(a.H, a.W*1.35)*(1-s.Contraction)))
	pinch := mix(a.H, plumpH, contract)
	depthLead := mix(grow, depthCurve, .38)
	baseDepth := mix(pinch, b.H, depthLead)
	if cap := max(pinch*1.25, span*1.75); growth < 1 {
		baseDepth = mix(min(baseDepth, cap), baseDepth, smooth(.15, .65, growth))
	}
	depth := mix(baseDepth, mix(a.H, b.H, depthCurve), lead)
	span = max(span, .2*min(a.W, b.W))
	depth = max(depth, .2*min(a.H, b.H))
	earlyFloor := .25 * a.W / max(1, absDelta)
	if a.W != a.H {
		// Non-square buttons (including sideways pills and TopEnd/TopStart)
		// glide along the diagonal earlier, matching the top-right toolbar feel.
		earlyFloor = max(earlyFloor, min(.52, .45*max(a.W, a.H)/max(1, absDelta)))
	}
	earlyCross := min(1, max(lead, earlyFloor))
	whip := 1 + (crossCurve-1)*min(1, .35+.65*lead)
	crossProg := mix(mix(grow, crossCurve, earlyCross), whip, smooth(.08, .42, growth))
	if lead >= 1 {
		crossProg = crossCurve
	}
	center := a.X + a.W/2 + delta*crossProg
	dipGain := min(1, s.Bounce/.12)
	dipScale := min(max(0, b.H-a.H), mix(min(56, 1.1*min(a.W, a.H)+.35*max(a.W, a.H)), max(0, b.H-a.H), lead))
	nearBase := mix(a.Y+(a.H-pinch)/2, b.Y, depthLead) + k.dip*dipScale*dipGain
	nearLead := mix(a.Y, b.Y, min(1, max(0, k.depth))) + k.dip*max(0, b.H-a.H)*dipGain
	near := mix(nearBase, nearLead, lead)
	box := ui.Rect{X: center - span/2, Y: near, W: span, H: depth}
	radius := mix(from.Radius, to.Radius, growth)
	radius = min(min(span, depth)/2, mix(radius, min(span, depth)/2, k.round))
	f := Frame{Bounds: box, Body: box, Radius: radius, Source: k.source, Content: k.content, Growth: growth}

	// A wide, offset toolbar leaves part of its long edge behind. Other
	// shapes and directions trail a 2D directional liquid wake driven by the
	// same asymmetric opening/closing tail curve.
	side := min(1, 4*absDelta/max(1, a.W))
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
	wake := min(1, k.tail/.40)
	if axial*s.Tail*wake > 0 {
		f.wake(a, delta, wake, axial*s.Tail)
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

// wake trails a streamlined 2D liquid meniscus behind the advancing drop
// along the true anchor-to-drop vector, using the recorded asymmetric tail
// timing so opening snaps free cleanly and closing flows back into the trigger.
func (f *Frame) wake(a ui.Rect, delta, wake, weight float32) {
	box := f.Bounds
	unit := min(a.W, a.H)
	if unit <= 0 {
		return
	}
	cx, cy := a.X+a.W/2, a.Y+a.H/2
	skew := min(1, max(-1, delta/max(1, max(a.W, a.H))))
	extra := min(1.5*unit, max(0, a.H-unit))

	// Gently advance the liquid head along the true 2D opening vector so the
	// trailing wake forms a sleek tapered teardrop without an abrupt lurch.
	dx := skew * (.22*unit + .08*extra) * wake
	dy := (.24*unit + .08*extra) * wake
	body := ui.Rect{X: box.X + dx, Y: box.Y + dy, W: box.W, H: box.H}
	bx, by := body.X+body.W/2, body.Y+body.H/2
	radius := min(body.W, body.H) / 2

	// Keep the trailing meniscus visibly narrower than the plump head so the
	// silhouette tapers cleanly into a teardrop along the motion vector.
	r := min(.34*unit, radius*.78)
	tw := min(body.W*.84, 2*r+.24*max(0, a.W-unit)*wake)
	th := min(body.H*.84, 2*r+.20*extra*wake)

	// Anchor the tail back toward the trigger's center along the true 2D
	// displacement vector (bx-cx, by-cy), then clamp to a smooth metaball reach.
	tx := mix(bx, cx, .82*wake)
	behindY := body.Y + th/2 - max(.26*unit, .24*th)*wake
	ty := min(behindY, mix(by, cy, .82*wake))
	px := min(max(tx, body.X+radius), body.X+body.W-radius)
	py := min(max(ty, body.Y+radius), body.Y+body.H-radius)
	d := float32(math.Hypot(float64(tx-px), float64(ty-py)))
	reach := .92 * (radius + r)
	if d > reach {
		tx, ty = mix(px, tx, reach/d), mix(py, ty, reach/d)
	}
	// Guarantee overlap along both axes so the merged liquid bridge never detaches.
	if ty+th/2 <= body.Y+1 {
		ty = body.Y + 1 - th/2
	}
	if ty >= by-.5 {
		ty = by - .5
	}
	if tx+tw/2 <= body.X+1 {
		tx = body.X + 1 - tw/2
	}
	if tx-tw/2 >= body.X+body.W-1 {
		tx = body.X + body.W - 1 + tw/2
	}
	bar := ui.Rect{X: tx - tw/2, Y: ty - th/2, W: tw, H: th}
	if f.Merge == 0 {
		f.Tail = ui.Rect{X: f.Body.X + f.Body.W/2 - r, Y: f.Body.Y + f.Body.H/2 - r, W: 2 * r, H: 2 * r}
	}
	f.Body = mixRect(f.Body, body, weight)
	f.Tail = mixRect(f.Tail, bar, weight)
	f.pull = weight * wake
	f.Radius = mix(f.Radius, radius, f.pull)
	f.Merge = mix(f.Merge, min(.92*unit, 2.2*r)*wake, weight)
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
