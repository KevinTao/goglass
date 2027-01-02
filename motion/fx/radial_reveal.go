package fx

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/curve"
	"github.com/kevintao/goglass/motion"
)

// RadialRevealOption configures RadialReveal.
type RadialRevealOption interface{ applyRadialReveal(*radialRevealConfig) }

type radialRevealOptionFunc func(*radialRevealConfig)

func (f radialRevealOptionFunc) applyRadialReveal(c *radialRevealConfig) { f(c) }

type radialRevealConfig struct {
	anim ui.Animation
}

// RadialRevealAnimation sets the timing or spring curve for the expanding
// circular clip (default 460ms EaseOutCubic).
func RadialRevealAnimation(anim ui.Animation) RadialRevealOption {
	return radialRevealOptionFunc(func(c *radialRevealConfig) { c.anim = anim })
}

type revealEvent[K comparable] struct {
	rev    uint64
	from   K
	to     K
	origin ui.Point
	center bool
}

// RadialRevealController drives circular view or theme transitions from a
// trigger point.
type RadialRevealController[K comparable] struct {
	state *ui.Signal[revealEvent[K]]
}

// NewRadialReveal creates a controller settled at initial.
func NewRadialReveal[K comparable](initial K) *RadialRevealController[K] {
	return &RadialRevealController[K]{
		state: ui.NewSignal(revealEvent[K]{from: initial, to: initial, center: true}),
	}
}

// Current reads the active target value reactively.
func (c *RadialRevealController[K]) Current() K {
	return c.state.Get().to
}

// Peek reads the active target value without subscribing.
func (c *RadialRevealController[K]) Peek() K {
	return c.state.Peek().to
}

// Transition reveals next in a circle expanding from origin (in container-local
// DIPs). If next equals the current value, Transition is a no-op.
func (c *RadialRevealController[K]) Transition(next K, origin ui.Point) {
	cur := c.state.Peek()
	if cur.to == next {
		return
	}
	c.state.Set(revealEvent[K]{
		rev:    cur.rev + 1,
		from:   cur.to,
		to:     next,
		origin: origin,
	})
}

// TransitionCenter reveals next in a circle expanding from the container's
// center.
func (c *RadialRevealController[K]) TransitionCenter(next K) {
	cur := c.state.Peek()
	if cur.to == next {
		return
	}
	c.state.Set(revealEvent[K]{
		rev:    cur.rev + 1,
		from:   cur.to,
		to:     next,
		center: true,
	})
}

// RadialReveal renders build(key) and, whenever ctrl transitions to a new
// value, expands the incoming view inside a circular clip growing from the
// trigger point (ideal for Light/Dark theme toggles and mode switches). Under
// ReduceMotion it swaps immediately without spatial expansion.
func RadialReveal[K comparable](ctrl *RadialRevealController[K], build func(K), opts ...RadialRevealOption) ui.Element {
	cfg := radialRevealConfig{
		anim: motion.Timed(460*time.Millisecond, curve.EaseOutCubic.Easing()),
	}
	for _, o := range opts {
		if o != nil {
			o.applyRadialReveal(&cfg)
		}
	}

	root := ui.Box().Style(sty.Overflow(sty.Clip))
	if ctrl == nil || build == nil {
		return root
	}

	ctx := ui.Current()
	progress := ui.NewAnimated(1, cfg.anim)
	animating := ui.NewSignal(false)

	first := true
	ui.Watch(ctrl.state.Get, func(ev, _ revealEvent[K]) {
		if first {
			first = false
			return
		}
		if ctx != nil && ctx.Preferences().ReduceMotion {
			progress.Jump(1)
			animating.Set(false)
			return
		}
		animating.Set(true)
		progress.Jump(0)
		progress.Stop()
		progress.Animate(1, cfg.anim)
	})

	ui.Watch(func() bool { return progress.Settled() && progress.Get() >= 0.999 }, func(done, _ bool) {
		if done && animating.Peek() {
			animating.Set(false)
		}
	})

	rootSize := root.Size()

	root.Children(func() {
		// Base layer: shows outgoing view during reveal, or current view at rest.
		baseKey := ui.NewMemo(func() K {
			ev := ctrl.state.Get()
			if animating.Get() {
				return ev.from
			}
			return ev.to
		}).Get

		ui.DynamicOn(baseKey, func(k K) {
			build(k)
		})

		// Expanding circular reveal overlay mounted only while transitioning.
		ui.Show(animating.Get, func() {
			clipCircle := ui.Box().
				IgnoreInput(true).
				AccessHidden(true).
				Style(
					sty.Position(sty.Absolute),
					sty.Overflow(sty.Clip),
					sty.Dynamic(func() sty.Attr {
						ev := ctrl.state.Get()
						sz := rootSize.Get()
						w, h := sz.Width, sz.Height
						if w <= 0 || h <= 0 {
							return sty.Opacity(0)
						}
						ox, oy := ev.origin.X, ev.origin.Y
						if ev.center {
							ox, oy = w*0.5, h*0.5
						}
						maxX := max(ox, w-ox)
						maxY := max(oy, h-oy)
						maxR := float32(math.Hypot(float64(maxX), float64(maxY))) + 4
						r := max(1, maxR*motion.Clamp01(progress.Get()))
						return sty.Of(
							sty.Left(ox-r),
							sty.Top(oy-r),
							sty.Width(r*2),
							sty.Height(r*2),
							sty.Radius(r),
						)
					}),
				)

			clipCircle.Children(func() {
				inner := ui.Box().Style(
					sty.Position(sty.Absolute),
					sty.Dynamic(func() sty.Attr {
						ev := ctrl.state.Get()
						sz := rootSize.Get()
						w, h := sz.Width, sz.Height
						if w <= 0 || h <= 0 {
							return sty.Attr{}
						}
						ox, oy := ev.origin.X, ev.origin.Y
						if ev.center {
							ox, oy = w*0.5, h*0.5
						}
						maxX := max(ox, w-ox)
						maxY := max(oy, h-oy)
						maxR := float32(math.Hypot(float64(maxX), float64(maxY))) + 4
						r := max(1, maxR*motion.Clamp01(progress.Get()))
						return sty.Of(
							sty.Left(r-ox),
							sty.Top(r-oy),
							sty.Width(w),
							sty.Height(h),
						)
					}),
				)
				inner.Children(func() {
					ui.DynamicOn(func() K { return ctrl.state.Get().to }, func(k K) {
						build(k)
					})
				})
			})
		})
	})

	return root
}
