// Package follow makes a glass control grow a little under a press, and, while
// it is held and moved, lean toward the pointer and stretch along the drag, as
// the interactive glass of the reference implementation does. Both carry the
// content with them, and both settle when the press is let go.
//
// It is how a component gets its reaction to a press that moves, without a
// drag source or a copy of the element:
//
//	follow.Apply(c, el, el, follow.Options{})
package follow

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
)

// Options tune the follow of one component.
type Options struct {
	// Max is the farthest, in DIPs, the component may move from its place. A
	// zero picks a distance from its size: 0.8 to 1.8 DIPs.
	Max float32
	// Deform is the most its width or height may stretch, as a fraction of
	// it. A zero picks one from its size: up to 11%, capped at 12 DIPs.
	Deform float32
	// NoGrow leaves the component's size to its own press feedback, for a
	// control that shrinks as it is pressed.
	NoGrow bool
	// NoGrowFunc, when set, dynamically decides on each press whether to skip
	// press growth (for controls whose material can change at runtime).
	NoGrowFunc func() bool
	// NoFollow disables the press-and-drag translation and soft-body stretch
	// while still allowing press growth unless NoGrow is also set.
	NoFollow bool
	// OffsetY and Scale compose the control's press feedback into the drag pose.
	OffsetY func() float32
	Scale   func() float32
}

// The springs of a follow: one while the pointer moves, one as it settles.
var (
	trackSpring = motion.Follow
	backSpring  = motion.FollowBack
	// growAnimation lifts the whole component, content included, under a
	// press; growBackSpring lets it settle back with a slight bounce.
	growAnimation  = motion.Press
	growBackSpring = motion.FollowBack
)

// Apply installs one gesture and one reactive pose on the target. The
// distance is measured in window space, independent of the target's motion.
func Apply(c *ui.Context, target, pressed ui.Element, o Options) {
	if !target.Valid() || !pressed.Valid() || o.NoFollow && o.NoGrow && o.NoGrowFunc == nil && o.OffsetY == nil && o.Scale == nil {
		return
	}
	xAnim := ui.NewAnimated(0, trackSpring)
	yAnim := ui.NewAnimated(0, trackSpring)
	lift := ui.NewAnimated(0, growAnimation)
	var origin ui.Point
	var active bool
	pressed.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			if e.Button != 0 {
				return
			}
			origin, active = e.Window, true
			noGrow := o.NoGrow
			if o.NoGrowFunc != nil {
				noGrow = o.NoGrowFunc()
			}
			if !noGrow {
				lift.Animate(1, growAnimation)
			}
		case ui.PointerMove:
			if !active || o.NoFollow {
				return
			}
			r := target.LayoutBounds()
			limit, _, pull := parameters(o, max(r.W, r.H))
			xAnim.Animate(limit*motion.Soft(e.Window.X-origin.X, pull)/pull, trackSpring)
			yAnim.Animate(limit*motion.Soft(e.Window.Y-origin.Y, pull)/pull, trackSpring)
		case ui.PointerRelease, ui.PointerCancel:
			active = false
			xAnim.Animate(0, backSpring)
			yAnim.Animate(0, backSpring)
			if lift.Velocity() > 0 {
				lift.Stop()
			}
			lift.Animate(0, growBackSpring)
		}
	})
	target.Style(sty.Dynamic(func() sty.Attr {
		if c.Preferences().ReduceMotion {
			return sty.Attr{}
		}
		x, y, grow := xAnim.Get(), yAnim.Get(), lift.Get()
		offset, scale := float32(0), float32(1)
		if o.OffsetY != nil {
			offset = o.OffsetY()
		}
		if o.Scale != nil {
			scale = o.Scale()
		}
		if x == 0 && y == 0 && grow == 0 && offset == 0 && scale == 1 {
			return sty.Attr{}
		}
		b := target.LayoutBounds()
		if b.W <= 0 || b.H <= 0 {
			return sty.Attr{}
		}
		limit, deform, _ := parameters(o, max(b.W, b.H))
		ox := strain(x, xAnim.Velocity(), limit, deform)
		oy := strain(y, yAnim.Velocity(), limit, deform)
		sx := (1 + ox) / float32(math.Sqrt(float64(1+oy)))
		sy := (1 + oy) / float32(math.Sqrt(float64(1+ox)))

		// Anchor the stretch at the farthest (opposite) edge from the drag
		// direction so the pulled edge extends toward the pointer while the
		// opposite edge stays put (rather than expanding symmetrically both ways).
		// Perpendicular thinning stays centered around the midline.
		eps := 0.15 * limit
		anchorX := (x / max(abs(x), eps)) * max(0, sx-1) * b.W * 0.5
		anchorY := (y / max(abs(y), eps)) * max(0, sy-1) * b.H * 0.5

		g := 1 + min(.045, 4.4/(b.W+b.H))*grow
		return sty.Of(sty.Translate(x+anchorX, y+anchorY+offset), sty.ScaleX(sx*g*scale), sty.ScaleY(sy*g*scale))
	}))
}

// Only outward motion adds stretch. Using absolute velocity on the
// return stroke makes a second bulge just as the user lets go.
func strain(offset, velocity, limit, deform float32) float32 {
	pull := min(abs(offset)/limit, 1)
	outward := max(0, velocity*offset/max(abs(offset), .15*limit))
	kick := motion.Soft(.04*outward/limit, 1)
	return deform * (pull + (1-pull)*kick)
}

func parameters(o Options, size float32) (float32, float32, float32) {
	limit := o.Max
	if limit <= 0 {
		limit = min(1.8, .8+.02*size)
	}
	deform := o.Deform
	if deform <= 0 {
		// Blend compact controls into panels without a step at 72 DIPs.
		// A wide card should move only a few DIPs even on a long drag.
		deform = min(.11-.04*motion.Clamp01((size-60)/40), 12/max(size, 1))
	}

	// Both displacement and soft-body deformation are driven by the same
	// normalized pull curve u = Soft(d, pullScale) / pullScale so they
	// progress and saturate in lockstep across a long drag without hitting
	// a sudden wall.
	pullScale := min(float32(100), max(float32(48), 0.65*size))

	return limit, deform, pullScale
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
