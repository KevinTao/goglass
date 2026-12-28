// Package glassgroup shares the spring motion and optical treatment of
// neighbouring controls connected by liquid bridges.
package glassgroup

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
)

const (
	DefaultGap   = 5
	DefaultMerge = 14
)

// Pull tracks a button press independently of its layout and hit target.
type Pull struct {
	Pressed    *ui.Signal[bool]
	Lift, X, Y *ui.Animated
}

func NewPull() Pull {
	return Pull{ui.NewSignal(false), ui.NewAnimated(0, motion.Press), ui.NewAnimated(0, motion.Follow), ui.NewAnimated(0, motion.Follow)}
}

func (s Pull) Bind(btn ui.Element, isDisabled func() bool) {
	var dragging bool
	var origin ui.Point
	var size float32
	btn.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			if e.Button != 0 || ui.Untrack(isDisabled) {
				return
			}
			s.Pressed.Set(true)
			dragging = true
			origin = e.Window
			r := btn.LayoutBounds()
			size = max(r.W, r.H)
			s.Lift.Animate(1, motion.Press)
		case ui.PointerMove:
			if !dragging {
				return
			}
			limit := min(float32(5.5), 2.2+size*0.035)
			pull := min(float32(84), max(float32(42), 0.65*size))
			track := ui.Animation{Spring: ui.SpringOptions{
				Duration: time.Duration((180 + min(float32(60), 0.4*size)) * float32(time.Millisecond)),
			}}
			s.X.Animate(limit*motion.Soft(e.Window.X-origin.X, pull)/pull, track)
			s.Y.Animate(limit*motion.Soft(e.Window.Y-origin.Y, pull)/pull, track)
		case ui.PointerRelease, ui.PointerCancel:
			dragging = false
			s.Pressed.Set(false)
			s.X.Animate(0, motion.FollowBack)
			s.Y.Animate(0, motion.FollowBack)
			if s.Lift.Velocity() > 0 {
				s.Lift.Stop()
			}
			s.Lift.Animate(0, motion.FollowBack)
		}
	})
}

func (s Pull) Track() {
	s.Lift.Get()
	s.X.Get()
	s.Y.Get()
	s.Pressed.Get()
}

// Pose applies the press, drag and sympathetic pull from adjacent controls.
func Pose(b ui.Rect, dx, dy, lift, odx, ody, mergeVal, gain float32) (tx, ty, sx, sy float32) {
	// Sympathetic pull through the liquid bridge.
	couple := float32(0)
	if mergeVal > 0.5 {
		couple = min(float32(0.22), 0.14+mergeVal*0.003)
	}
	tx = (dx + odx*couple) * gain
	ty = (dy + ody*couple) * gain
	lift *= gain

	if b.W <= 0 || b.H <= 0 {
		return tx, ty, 1, 1
	}

	grow := 1 + min(float32(0.055), 5.5/(b.W+b.H))*lift
	stretchX := min(float32(0.06), abs32(dx*gain)/max(b.W, 24)*0.35)
	stretchY := min(float32(0.06), abs32(dy*gain)/max(b.H, 24)*0.35)
	sx = grow * (1 + stretchX) / float32(math.Sqrt(float64(1+stretchY)))
	sy = grow * (1 + stretchY) / float32(math.Sqrt(float64(1+stretchX)))
	return tx, ty, sx, sy
}

// Bridge adjusts the resting smooth-minimum radius for a live gap and press.
func Bridge(merge, scale, delta, press float32) float32 {
	if merge <= 0 || scale <= 0 {
		return 0
	}
	return max(0, (merge*(1+0.14*press)+delta*0.65)*scale)
}

func LocalBounds(e, of ui.Element) (ui.Rect, bool) {
	b, o := e.LayoutBounds(), of.LayoutBounds()
	if b.W <= 0 || b.H <= 0 || o.W <= 0 || o.H <= 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: b.X - o.X, Y: b.Y - o.Y, W: b.W, H: b.H}, true
}

func ShiftRect(r ui.Rect, dx, dy float32) ui.Rect {
	return ui.Rect{X: r.X + dx, Y: r.Y + dy, W: r.W, H: r.H}
}

func TransformRect(r ui.Rect, tx, ty, sx, sy float32) ui.Rect {
	cx := r.X + r.W/2 + tx
	cy := r.Y + r.H/2 + ty
	w := r.W * sx
	h := r.H * sy
	return ui.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
