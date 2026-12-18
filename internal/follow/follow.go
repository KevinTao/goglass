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

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
)

// Options tune the follow of one component.
type Options struct {
	// Max is the farthest, in DIPs, the component may move from its place. A
	// zero picks a distance from its size: 0.8 to 2 DIPs for a control, at
	// most 1.8 for a card.
	Max float32
	// Deform is the most its width or height may stretch, as a fraction of
	// it. A zero picks one from its size: 11% for a control, 7% for a pane.
	Deform float32
	// NoGrow leaves the component's size to its own press feedback, for a
	// control that shrinks as it is pressed.
	NoGrow bool
	// NoFollow disables the press-and-drag translation and soft-body stretch
	// while still allowing press growth unless NoGrow is also set.
	NoFollow bool
}

// The springs of a follow: one while the pointer moves, one as it settles.
var (
	trackSpring = motion.Follow
	backSpring  = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.38}}
	// growAnimation lifts the whole component, content included, under a
	// press; growBackSpring lets it settle back with a slight bounce.
	growAnimation  = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	growBackSpring = motion.BarLiftBack
)

// state is what a component remembers between frames: whether a press is
// held, how far the pointer moved, and where the follow last was.
type state struct {
	held     bool
	dx, dy   float32
	lastTime time.Time
	lastX    float32
	lastY    float32
}

// Apply makes target follow the pointer while pressed is held. pressed is the
// element that took the press: target itself for a control, or a part of it.
// Call it once in target's build, after the component's own transforms.
func Apply(c *ui.Context, target, pressed ui.Element, o Options) {
	if !target.Valid() || !pressed.Valid() {
		return
	}
	s := ui.Local(target, "gg:follow", func() state { return state{} })
	if s == nil {
		return
	}
	if c.Preferences().ReduceMotion || (o.NoFollow && o.NoGrow) {
		// Less motion asks for still glass: no follow, no deformation.
		s.held, s.dx, s.dy = false, 0, 0
		target.Translate(0, 0)
		target.Scale(1, 1)
		return
	}

	now := c.Now()
	button, held := pressed.PressedButton()
	held = held && button == 0
	started := false
	if held {
		if !s.held {
			s.held = true
			s.dx, s.dy = 0, 0
			s.lastX, s.lastY = 0, 0
			s.lastTime = now
			started = true
		}
		// The pointer's movement since the frame before, wherever it goes:
		// Dragged follows a press past the edge of the element.
		if !o.NoFollow {
			if dx, dy, moved := pressed.Dragged(); moved {
				s.dx += dx
				s.dy += dy
			}
		}
	} else if s.held {
		s.held = false
	}

	b := target.LayoutBounds()
	size := max(b.W, b.H)
	sx, sy := float32(1), float32(1)
	if o.NoFollow {
		s.dx, s.dy, s.lastX, s.lastY = 0, 0, 0, 0
		s.lastTime = now
		target.Translate(0, 0)
		if b.W <= 0 || b.H <= 0 {
			return
		}
	} else {
		limit := o.Max
		if limit <= 0 {
			if size <= 72 {
				limit = min(2.0, 0.8+0.02*size)
			} else {
				limit = min(1.8, 0.6+0.006*size)
			}
		}
		if limit <= 0 {
			limit = 1.5
		}
		deform := o.Deform
		if deform <= 0 {
			if size <= 72 {
				deform = 0.11
			} else {
				deform = 0.07
			}
		}

		// Both displacement and soft-body deformation are driven by the same
		// normalized pull curve u = Soft(d, pullScale) / pullScale so they
		// progress and saturate in lockstep across a long drag without hitting
		// a sudden wall.
		pullScale := min(float32(100), max(float32(48), 0.65*size))
		spring := backSpring
		targetX, targetY := float32(0), float32(0)
		if s.held {
			spring = trackSpring
			targetX = limit * (motion.Soft(s.dx, pullScale) / pullScale)
			targetY = limit * (motion.Soft(s.dy, pullScale) / pullScale)
		}
		x := target.AnimateTo("gg:follow-x", targetX, spring)
		y := target.AnimateTo("gg:follow-y", targetY, spring)
		if b.W <= 0 || b.H <= 0 {
			target.Translate(x, y)
			return
		}

		// How fast the follow is moving now adds to the stretch; it fades as the
		// pointer stops and the spring settles.
		vx, vy := float32(0), float32(0)
		if !started {
			if dt := now.Sub(s.lastTime).Seconds(); dt > 0 {
				vx = (x - s.lastX) / float32(dt)
				vy = (y - s.lastY) / float32(dt)
			}
		}
		s.lastX, s.lastY, s.lastTime = x, y, now

		// Moving one way stretches that way and thins the other, as a soft body
		// would: derive deformation directly from the coupled pull ratio x/limit,
		// blending the velocity kick smoothly into the remaining headroom so it
		// never slams into a hard cap.
		ux, uy := min(abs(x)/limit, 1), min(abs(y)/limit, 1)
		vux := motion.Soft(0.04*abs(vx)/limit, 1)
		vuy := motion.Soft(0.04*abs(vy)/limit, 1)
		ox := deform * (ux + (1-ux)*vux)
		oy := deform * (uy + (1-uy)*vuy)
		sx = (1 + ox) / float32(math.Sqrt(float64(1+oy)))
		sy = (1 + oy) / float32(math.Sqrt(float64(1+ox)))

		// Anchor the stretch at the farthest (opposite) edge from the drag
		// direction so the pulled edge extends toward the pointer while the
		// opposite edge stays put (rather than expanding symmetrically both ways).
		// Perpendicular thinning stays centered around the midline.
		eps := 0.15 * limit
		anchorX := (x / max(abs(x), eps)) * max(0, sx-1) * b.W * 0.5
		anchorY := (y / max(abs(y), eps)) * max(0, sy-1) * b.H * 0.5
		target.Translate(x+anchorX, y+anchorY)
	}
	if !o.NoGrow {
		// Pressed, the component itself grows by a step that follows its
		// size, as the reference's interactive glass does: a button grows
		// clearly, a card or a bar a little. The scale carries the label,
		// the icons and the content with it.
		growTarget := float32(0)
		growAnim := growBackSpring
		if s.held {
			growTarget = 1
			growAnim = growAnimation
		}
		grow := target.AnimateTo("gg:follow-grow", growTarget, growAnim)
		e := min(0.045, max(0.01, 2.2/size)) * grow
		sx *= 1 + e
		sy *= 1 + e
	}
	target.Scale(sx, sy)
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
