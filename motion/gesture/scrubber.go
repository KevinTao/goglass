// Package gesture provides interruptible, velocity-preserving gesture drivers
// for goglass animations and interactive page transitions, inspired by UIKit's
// UIViewPropertyAnimator and UIPercentDrivenInteractiveTransition.
package gesture

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
)

// VelocityTracker computes an exponentially smoothed 2D pointer velocity in
// DIPs per second for clean gesture-to-spring handoffs.
type VelocityTracker struct {
	last     ui.Point
	lastAt   time.Time
	vx, vy   float32
	hasPoint bool
}

// Reset clears previous samples and starts tracking from pt at timestamp now.
func (vt *VelocityTracker) Reset(pt ui.Point, now time.Time) {
	vt.last = pt
	vt.lastAt = now
	vt.vx, vt.vy = 0, 0
	vt.hasPoint = true
}

// Add records a new pointer sample and updates the smoothed velocity estimate.
func (vt *VelocityTracker) Add(pt ui.Point, now time.Time) {
	if !vt.hasPoint {
		vt.Reset(pt, now)
		return
	}
	dt := now.Sub(vt.lastAt).Seconds()
	if dt <= 0.0005 {
		return
	}
	// Drop stale velocity if the pointer paused for more than 120ms.
	if dt > 0.120 {
		vt.vx, vt.vy = 0, 0
		vt.last = pt
		vt.lastAt = now
		return
	}
	instX := (pt.X - vt.last.X) / float32(dt)
	instY := (pt.Y - vt.last.Y) / float32(dt)
	vt.vx = vt.vx*0.55 + instX*0.45
	vt.vy = vt.vy*0.55 + instY*0.45
	vt.last = pt
	vt.lastAt = now
}

// Release includes a final pointer displacement and clears stale momentum
// after a pause. A duplicate release sample should not damp a fresh fling.
func (vt *VelocityTracker) Release(pt ui.Point, now time.Time) (vx, vy float32) {
	if pt != vt.last || now.Sub(vt.lastAt) > 120*time.Millisecond {
		vt.Add(pt, now)
	}
	return vt.Velocity()
}

// Velocity returns the current smoothed velocity (vx, vy) in DIPs per second.
func (vt *VelocityTracker) Velocity() (vx, vy float32) {
	return vt.vx, vt.vy
}

// ScrubberOption configures a Scrubber created by NewScrubber.
type ScrubberOption interface{ applyScrubber(*scrubberConfig) }

type scrubberOptionFunc func(*scrubberConfig)

func (f scrubberOptionFunc) applyScrubber(c *scrubberConfig) { f(c) }

type scrubberConfig struct {
	initial    float32
	finishAnim ui.Animation
	cancelAnim ui.Animation
	rubber     float32
	threshold  float32
	decelRate  float32
	onFinish   func()
	onCancel   func()
}

// InitialProgress sets the scrubber's resting initial value (default 0).
func InitialProgress(p float32) ScrubberOption {
	return scrubberOptionFunc(func(c *scrubberConfig) { c.initial = p })
}

// FinishAnimation sets the spring used when finishing to 1.0 (default motion.Smooth).
func FinishAnimation(a ui.Animation) ScrubberOption {
	return scrubberOptionFunc(func(c *scrubberConfig) { c.finishAnim = a })
}

// CancelAnimation sets the spring used when cancelling back to 0.0 (default motion.Snappy).
func CancelAnimation(a ui.Animation) ScrubberOption {
	return scrubberOptionFunc(func(c *scrubberConfig) { c.cancelAnim = a })
}

// RubberBandLimit enables asymptotic rubber-banding past [0, 1] during Update
// with the given normalized limit (e.g. 0.15). Zero disables overscrubbing and
// hard-clamps Update to [0, 1].
func RubberBandLimit(limit float32) ScrubberOption {
	return scrubberOptionFunc(func(c *scrubberConfig) { c.rubber = max(0, limit) })
}

// DecideThreshold sets the projected progress midpoint used by Decide to choose
// Finish vs Cancel (default 0.5).
func DecideThreshold(threshold float32) ScrubberOption {
	return scrubberOptionFunc(func(c *scrubberConfig) { c.threshold = threshold })
}

// DecideDecelRate sets the per-millisecond deceleration rate used by Decide
// (default motion.DecelFast).
func DecideDecelRate(rate float32) ScrubberOption {
	return scrubberOptionFunc(func(c *scrubberConfig) { c.decelRate = rate })
}

// OnFinish invokes fn whenever a Finish transition settles at 1.0.
func OnFinish(fn func()) ScrubberOption {
	return scrubberOptionFunc(func(c *scrubberConfig) { c.onFinish = fn })
}

// OnCancel invokes fn whenever a Cancel transition settles at 0.0.
func OnCancel(fn func()) ScrubberOption {
	return scrubberOptionFunc(func(c *scrubberConfig) { c.onCancel = fn })
}

// Scrubber drives a normalized [0, 1] interactive transition progress that can
// be scrubbed 1:1 by a gesture, interrupted mid-flight, and handed off to a
// velocity-preserving spring on release.
type Scrubber struct {
	cfg       scrubberConfig
	val       *ui.Animated
	scrubbing *ui.Signal[bool]
	target    *ui.Signal[float32]
	revision  uint64
	pending   *ui.Signal[uint64]
}

// NewScrubber creates a Scrubber owned by the current reactive scope.
func NewScrubber(opts ...ScrubberOption) *Scrubber {
	cfg := scrubberConfig{
		finishAnim: motion.Smooth,
		cancelAnim: motion.Snappy,
		threshold:  0.5,
		decelRate:  motion.DecelFast,
	}
	for _, o := range opts {
		if o != nil {
			o.applyScrubber(&cfg)
		}
	}
	s := &Scrubber{
		cfg:       cfg,
		val:       ui.NewAnimated(cfg.initial, cfg.finishAnim),
		scrubbing: ui.NewSignal(false).OwnedWrite(),
		target:    ui.NewSignal(cfg.initial).OwnedWrite(),
	}

	if cfg.onFinish != nil || cfg.onCancel != nil {
		// A jump also settles Animated. Only a requested endpoint can
		// complete, and only if no new gesture has superseded it.
		s.pending = ui.NewSignal(uint64(0)).OwnedWrite()
		ui.Watch(func() uint64 {
			if !s.Settled() {
				return 0
			}
			return s.pending.Get()
		}, func(id, _ uint64) {
			if id == 0 || id != s.pending.Peek() {
				return
			}
			if s.target.Peek() == 1 {
				if cfg.onFinish != nil {
					cfg.onFinish()
				}
			} else if cfg.onCancel != nil {
				cfg.onCancel()
			}
		})
	}

	return s
}

// Progress reads the current normalized progress reactively.
func (s *Scrubber) Progress() float32 { return s.val.Get() }

// Peek returns the current progress without tracking reactive dependencies.
func (s *Scrubber) Peek() float32 { return s.val.Peek() }

// Scrubbing reports reactively whether a gesture is actively scrubbing.
func (s *Scrubber) Scrubbing() bool { return s.scrubbing.Get() }

// Target reads the current resting target (0 or 1) reactively.
func (s *Scrubber) Target() float32 { return s.target.Get() }

// Settled reports reactively whether the scrubber is not being dragged and its
// animation has come to rest.
func (s *Scrubber) Settled() bool { return !s.scrubbing.Get() && s.val.Settled() }

// Begin starts interactive scrubbing from the scrubber's current live position,
// interrupting any running spring immediately.
func (s *Scrubber) Begin() {
	if s.pending != nil {
		s.pending.Set(0)
	}
	s.scrubbing.Set(true)
	s.val.Stop()
}

// Update sets the live progress during an active gesture. Values outside [0, 1]
// are either clamped or cushioned with RubberBandLimit if configured.
func (s *Scrubber) Update(progress float32) {
	if s.cfg.rubber > 0 {
		progress = motion.ClampRubber(progress, 0, 1, s.cfg.rubber, motion.DefaultRubberCoeff)
	} else {
		progress = motion.Clamp01(progress)
	}
	if !s.scrubbing.Peek() {
		s.Begin()
	}
	s.val.Jump(progress)
}

// Finish ends scrubbing and animates to 1.0, handing off release velocity (in
// normalized progress units per second).
func (s *Scrubber) Finish(velocity float32) {
	s.settle(1, velocity, s.cfg.finishAnim)
}

// Cancel ends scrubbing and animates back to 0.0, handing off release velocity
// (in normalized progress units per second).
func (s *Scrubber) Cancel(velocity float32) {
	s.settle(0, velocity, s.cfg.cancelAnim)
}

func (s *Scrubber) settle(target, velocity float32, anim ui.Animation) {
	if s.scrubbing.Peek() && velocity == 0 {
		// Discard Jump's inferred velocity after a pause or system cancel.
		s.val.Stop()
	}
	s.target.Set(target)
	s.val.Animate(target, withVelocity(anim, velocity))
	s.scrubbing.Set(false)
	if s.pending != nil {
		s.revision++
		s.pending.Set(s.revision)
	}
}

// Decide projects the current progress forward using velocity (in normalized
// units per second) and DecideDecelRate, then calls Finish if the projected
// progress reaches DecideThreshold, or Cancel otherwise. Returns true when
// finishing.
func (s *Scrubber) Decide(velocity float32) bool {
	projected := motion.Project(s.val.Peek(), velocity, s.cfg.decelRate)
	if projected >= s.cfg.threshold {
		s.Finish(velocity)
		return true
	}
	s.Cancel(velocity)
	return false
}

// Set programmatically animates the scrubber to target (0 or 1) without a
// gesture.
func (s *Scrubber) Set(target float32) {
	if target >= 0.5 {
		s.Finish(0)
	} else {
		s.Cancel(0)
	}
}

// Jump immediately moves the scrubber to value at rest without firing
// completion callbacks.
func (s *Scrubber) Jump(value float32) {
	if s.pending != nil {
		s.pending.Set(0)
	}
	s.scrubbing.Set(false)
	s.target.Set(value)
	s.val.Jump(value)
	s.val.Stop()
}

func withVelocity(anim ui.Animation, vel float32) ui.Animation {
	if anim.Duration == 0 && vel != 0 {
		anim.Spring.Velocity = vel
	}
	return anim
}
