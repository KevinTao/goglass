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
)

// Options tune the follow of one component.
type Options struct {
	// Max is the farthest, in DIPs, the component may move from its place. A
	// zero picks a distance from its size: 4 to 14 DIPs for a control, at
	// most 10 for a card.
	Max float32
	// Deform is the most its width or height may stretch, as a fraction of
	// it. A zero picks one from its size: 18% for a control, 10% for a pane.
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
	trackSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 160 * time.Millisecond}}
	backSpring  = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.38}}
	// growAnimation lifts the whole component, content included, under a
	// press; growBackSpring lets it settle back with a slight bounce.
	growAnimation  = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	growBackSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.42}}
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
				limit = min(14, 4+0.15*size)
			} else {
				limit = min(10, 3+0.04*size)
			}
		}
		if limit <= 0 {
			limit = 8
		}
		deform := o.Deform
		if deform <= 0 {
			if size <= 72 {
				deform = 0.18
			} else {
				deform = 0.10
			}
		}

		spring := backSpring
		targetX, targetY := float32(0), float32(0)
		if s.held {
			spring = trackSpring
			targetX = soft(s.dx, limit)
			targetY = soft(s.dy, limit)
		}
		x := target.AnimateTo("gg:follow-x", targetX, spring)
		y := target.AnimateTo("gg:follow-y", targetY, spring)
		target.Translate(x, y)
		if b.W <= 0 || b.H <= 0 {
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
		// would: the whole component follows the pointer rather than sliding.
		ox := min(deform, 0.5*abs(x)/b.W+0.0002*abs(vx))
		oy := min(deform, 0.5*abs(y)/b.H+0.0002*abs(vy))
		sx = (1 + ox) / float32(math.Sqrt(float64(1+oy)))
		sy = (1 + oy) / float32(math.Sqrt(float64(1+ox)))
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
		e := min(0.16, max(0.03, 8/size)) * grow
		sx *= 1 + e
		sy *= 1 + e
	}
	target.Scale(sx, sy)
}

// soft clamps v toward limit, easing into it as the reference's glass does: a
// small movement follows almost one for one, and a large one approaches the
// limit without reaching it.
func soft(v, limit float32) float32 {
	if v == 0 || limit <= 0 {
		return 0
	}
	sign := float32(1)
	if v < 0 {
		sign, v = -1, -v
	}
	return sign * limit * (1 - 1/(v*0.55/limit+1))
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
