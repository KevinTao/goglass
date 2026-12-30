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

func (s Pull) Bind(btn ui.Element, isDisabled func() bool, outward ui.Point) {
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
			// Give an outward drag enough travel to draw a filament. Keep
			// lateral drift and inward motion small so labels never collide.
			offset := func(d, axis float32) float32 {
				reach := limit
				if d*axis > 0 {
					reach += min(10, size*.24)
				}
				return reach * motion.Soft(d, pull) / pull
			}
			s.X.Animate(offset(e.Window.X-origin.X, outward.X), track)
			s.Y.Animate(offset(e.Window.Y-origin.Y, outward.Y), track)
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

// Recoil tracks the underdamped surface-tension oscillation of a glass droplet
// after its liquid bridge stretches past pinch-off or snaps free.
type Recoil struct {
	value          *ui.Signal[float32]
	loop           *ui.FrameLoop
	spring         motion.FlexSpring
	ready, snapped bool
	merge, restGap float32
}

func NewRecoil() *Recoil {
	r := &Recoil{value: ui.NewSignal(float32(0))}
	r.loop = ui.OnFrame(func(f ui.Frame) bool {
		if ui.Current().Preferences().ReduceMotion {
			r.spring.Reset()
		} else {
			r.step(f.Delta)
		}
		r.value.Set(r.spring.X)
		return !r.spring.Settled()
	})
	r.loop.Stop()
	return r
}

func (r *Recoil) step(dt time.Duration) {
	s := motion.SurfaceTension.Spring
	r.spring.Step(0, float32(2*math.Pi/s.Duration.Seconds()), float32(1-s.Bounce), float32(dt.Seconds()))
}

// Impulses add velocity, never displacement. Even a rapid reversal starts
// at the last painted position. Cap the energy of repeated crossings.
func (r *Recoil) impulse(strength float32) {
	r.spring.V = min(22, max(-22, r.spring.V+strength*22))
	r.loop.Start()
}

// UpdatePinch measures the unrecoiled pose, so a returning wave cannot
// trigger another snap. At the midpoint the polynomial smooth minimum is
// gap/2 - k/4. A small dead band keeps pointer jitter from retriggering it.
func (r *Recoil) UpdatePinch(k, gap, gain float32) {
	margin := k - 2*gap
	if !r.ready || gain <= 0 {
		r.ready, r.snapped = gain > 0, margin <= 0
		return
	}
	if !r.snapped && margin < -.25 {
		r.snapped = true
		r.impulse(.9)
	} else if r.snapped && margin > .25 {
		r.snapped = false
		r.impulse(-.48)
	}
}

func (r *Recoil) Track() float32 { return r.value.Get() }
func (r *Recoil) Peek() float32  { return r.value.Peek() }

// ApplyRecoil composes a volume-conserving surface-tension droplet oscillation
// onto an existing pose. axisSign is -1 for the leading lobe (left/top) and +1
// for the trailing lobe (right/bottom) so both droplets recoil away from the
// snapped meniscus in opposite directions.
func ApplyRecoil(tx, ty, sx, sy, recoil, axisSign, gain float32, vertical bool) (float32, float32, float32, float32) {
	v := recoil * gain
	if abs32(v) < 0.0005 {
		return tx, ty, sx, sy
	}
	// Longitudinal contraction & snap-back along the bridge axis paired with
	// transverse expansion so the droplet area stays nearly constant.
	alongScale := max(float32(0.88), 1-0.055*v)
	acrossScale := 1 / alongScale
	shift := axisSign * 1.8 * v
	if vertical {
		return tx, ty + shift, sx * acrossScale, sy * alongScale
	}
	return tx + shift, ty, sx * alongScale, sy * acrossScale
}

// Bridge adjusts the resting smooth-minimum radius for a live gap and press.
// Pulling lobes apart (delta < 0) applies Rayleigh-Plateau nonlinear neck
// thinning so the meniscus resists gently at small stretch and pinches off
// crisply once stretched past the neck limit.
func Bridge(merge, scale, delta, press float32) float32 {
	if merge <= 0 || scale <= 0 {
		return 0
	}
	base := merge * (1 + 0.14*press)
	if delta >= 0 {
		return max(0, (base+delta*0.65)*scale)
	}
	limit := max(base*0.72, 1)
	u := min(float32(1), (-delta)/limit)
	// Smooth neck thinning: gentle resistance at first, steep pinch-off near u=1.
	thin := (1 - u*u) * (1 - 0.28*u)
	return max(0, base*thin*scale)
}

// Join uses the same threshold for the silhouette and its recoil. Near
// separation the visible waist scales as sqrt(k-2*gap). Ease the excess
// quadratically through zero to keep the apparent speed finite.
func (r *Recoil) Join(merge, scale, restGap, pulledGap, paintedGap, press, gain float32) float32 {
	k := Bridge(merge, scale, restGap-pulledGap, press)
	// A change of layout or configuration establishes a new baseline.
	if merge != r.merge || abs32(restGap-r.restGap) > .01 {
		r.ready = false
		r.merge, r.restGap = merge, restGap
	}
	if merge <= 0 {
		gain = 0
	}
	r.UpdatePinch(k, pulledGap, gain)
	k = Bridge(merge, scale, restGap-paintedGap, press)
	margin := k - 2*paintedGap
	band := min(2, paintedGap*.5)
	if abs32(margin) < band {
		u := abs32(margin) / band
		return 2*paintedGap + margin*u*(2-u)
	}
	return k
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
