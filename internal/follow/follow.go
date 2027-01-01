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
	"time"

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
	// ScaleX and ScaleY optionally compose independent dual-axis scaling (such
	// as Strong-tier hover swell) without conflicting with follow transforms.
	OffsetY func() float32
	Scale   func() float32
	ScaleX  func() float32
	ScaleY  func() float32
	// Gain optionally scales decorative translation, deformation, and press
	// growth in [0, 1] (nil defaults to 1). Use this rather than Max=0 to
	// attenuate or disable decorative follow under feedback.Accent.
	Gain func() float32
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
	if !target.Valid() || !pressed.Valid() || o.NoFollow && o.NoGrow && o.NoGrowFunc == nil && o.OffsetY == nil && o.Scale == nil && o.ScaleX == nil && o.ScaleY == nil {
		return
	}
	xAnim := ui.NewAnimated(0, trackSpring)
	yAnim := ui.NewAnimated(0, trackSpring)
	lift := ui.NewAnimated(0, growAnimation)
	var origin ui.Point
	var loX, hiX, loY, hiY, pressSize float32
	var pressTrack ui.Animation
	var active bool
	pressed.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			if e.Button != 0 {
				return
			}
			origin, active = e.Window, true
			r := target.LayoutBounds()
			pressSize = max(r.W, r.H)
			wx0, wy0 := target.LocalToWindow(0, 0)
			wx1, wy1 := target.LocalToWindow(r.W, r.H)
			loX, hiX = min(wx0, wx1), max(wx0, wx1)
			loY, hiY = min(wy0, wy1), max(wy0, wy1)
			pressTrack = ui.Animation{Spring: ui.SpringOptions{
				Duration: time.Duration((180 + min(float32(80), 0.5*pressSize)) * float32(time.Millisecond)),
			}}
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
			if o.Max > 0 {
				limit, _, pull := parameters(o, pressSize)
				xAnim.Animate(limit*motion.Soft(e.Window.X-origin.X, pull)/pull, pressTrack)
				yAnim.Animate(limit*motion.Soft(e.Window.Y-origin.Y, pull)/pull, pressTrack)
			} else {
				xAnim.Animate(pullAxis(e.Window.X, origin.X, loX, hiX, pressSize), pressTrack)
				yAnim.Animate(pullAxis(e.Window.Y, origin.Y, loY, hiY, pressSize), pressTrack)
			}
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
		gain := float32(1)
		if o.Gain != nil {
			gain = motion.Clamp01(o.Gain())
		}
		x *= gain
		y *= gain
		grow *= gain
		offset, scale, scaleX, scaleY := float32(0), float32(1), float32(1), float32(1)
		if o.OffsetY != nil {
			offset = o.OffsetY() * gain
		}
		if o.Scale != nil {
			scale = 1 + (o.Scale()-1)*gain
		}
		if o.ScaleX != nil {
			scaleX = o.ScaleX()
		}
		if o.ScaleY != nil {
			scaleY = o.ScaleY()
		}
		if x == 0 && y == 0 && grow == 0 && offset == 0 && scale == 1 && scaleX == 1 && scaleY == 1 {
			return sty.Attr{}
		}
		b := target.LayoutBounds()
		if b.W <= 0 || b.H <= 0 {
			return sty.Attr{}
		}
		limit, deform, _ := parameters(o, max(b.W, b.H))
		ox := strain(x, xAnim.Velocity()*gain, limit, deform)
		oy := strain(y, yAnim.Velocity()*gain, limit, deform)
		sx := (1 + ox) / float32(math.Sqrt(float64(1+oy)))
		sy := (1 + oy) / float32(math.Sqrt(float64(1+ox)))

		// Anchor the stretch at the farthest (opposite) edge from the drag
		// direction so the pulled edge extends toward the pointer while the
		// opposite edge stays put (rather than expanding symmetrically both ways).
		// Perpendicular thinning stays centered around the midline.
		eps := 0.15 * limit
		anchorX := (x / max(abs(x), eps)) * max(0, sx-1) * b.W * 0.5
		anchorY := (y / max(abs(y), eps)) * max(0, sy-1) * b.H * 0.5

		g := 1 + min(.07, 8.0/(b.W+b.H))*grow
		return sty.Of(sty.Translate(x+anchorX, y+anchorY+offset), sty.ScaleX(sx*g*scale*scaleX), sty.ScaleY(sy*g*scale*scaleY))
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

// pullAxis computes size-aware rubber-band displacement along one axis:
// small controls (<=60 DIP) follow from the press origin, large controls
// (>=100 DIP) only pull once the pointer crosses the resting edge, with a
// smoothstep transition in between and a 6 DIP cap.
func pullAxis(now, down, lo, hi, size float32) float32 {
	t := min(float32(1), max(float32(0), (size-60)/40))
	t = t * t * (3 - 2*t)
	outside := now - min(hi, max(lo, now))
	d := (1-t)*(now-down) + t*outside
	limit := min(float32(6), 2+size*(0.06-0.04*t))
	return limit * d * 0.55 / (limit + 0.55*abs(d))
}

func parameters(o Options, size float32) (float32, float32, float32) {
	t := motion.Clamp01((size - 60) / 40)
	t = t * t * (3 - 2*t)
	limit := o.Max
	if limit <= 0 {
		limit = min(float32(6), 2+size*(0.06-0.04*t))
	}
	deform := o.Deform
	if deform <= 0 {
		// Small buttons up to 8%, wide buttons up to 5%, capped at 8 DIP.
		deform = min(0.08-0.03*t, 8/max(size, 1))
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
