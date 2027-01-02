// Package fx provides composable, spring-driven element transitions for
// goglass, inspired by SwiftUI's AnyTransition and tuned to Liquid Glass
// physics.
//
// Transitions are built from immutable Spec primitives that compose with
// Combine and Asymmetric, preserve velocity across mid-flight reversals, and
// automatically degrade spatial motion to an in-place fade under ReduceMotion:
//
//	fx.Show(open, renderPanel,
//		fx.With(fx.Asymmetric(
//			fx.LiquidPop(),
//			fx.Combine(fx.Opacity(), fx.Scale(0.97)),
//		)),
//		fx.Animation(motion.Pop),
//		fx.ExitAnimation(motion.FastFade),
//	)
package fx

import (
	"slices"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
)

// Edge selects a directional side for Move and Clip transitions.
type Edge uint8

const (
	Top Edge = iota
	Bottom
	Leading
	Trailing
)

// Spec describes how a layer enters and exits. Specs are immutable values that
// compose with Combine and Asymmetric.
type Spec struct {
	enter *poseSpec
	exit  *poseSpec
}

type poseSpec struct {
	opacity  bool
	hasScale bool
	scale    float32
	hasOrig  bool
	origX    float32
	origY    float32
	dx, dy   float32
	rotate   float32
	hasClip  bool
	clipEdge Edge
	blur     float32
}

func (p *poseSpec) clone() *poseSpec {
	if p == nil {
		return &poseSpec{}
	}
	cp := *p
	return &cp
}

func (p *poseSpec) merge(other *poseSpec) *poseSpec {
	out := p.clone()
	if other == nil {
		return out
	}
	if other.opacity {
		out.opacity = true
	}
	if other.hasScale {
		if out.hasScale {
			out.scale *= other.scale
		} else {
			out.hasScale = true
			out.scale = other.scale
		}
	}
	if other.hasOrig {
		out.hasOrig = true
		out.origX, out.origY = other.origX, other.origY
	}
	out.dx += other.dx
	out.dy += other.dy
	out.rotate += other.rotate
	if other.hasClip {
		out.hasClip = true
		out.clipEdge = other.clipEdge
	}
	if other.blur > out.blur {
		out.blur = other.blur
	}
	return out
}

func (p *poseSpec) isSpatial() bool {
	if p == nil {
		return false
	}
	return p.hasScale || p.dx != 0 || p.dy != 0 || p.rotate != 0 || p.hasClip
}

// styleAt evaluates the visual style for progress t (0 = hidden/away, 1 = rest).
// Spatial transforms intentionally accept spring overshoot (t > 1 or t < 0),
// while opacity and clip insets are clamped to [0, 1].
func (p *poseSpec) styleAt(t float32, reduceMotion bool) sty.Attr {
	if p == nil {
		return sty.Attr{}
	}
	if reduceMotion {
		if p.opacity || p.isSpatial() || p.blur > 0 {
			return sty.Opacity(motion.Clamp01(t))
		}
		return sty.Attr{}
	}
	var buf [8]sty.Attr
	attrs := buf[:0]
	if p.opacity {
		attrs = append(attrs, sty.Opacity(motion.Clamp01(t)))
	}
	inv := 1 - t
	if p.hasScale {
		s := p.scale + (1-p.scale)*t
		if s < 0.01 {
			s = 0.01
		}
		if p.hasOrig {
			attrs = append(attrs, sty.Origin(p.origX, p.origY))
		}
		attrs = append(attrs, sty.Scale(s))
	}
	if p.dx != 0 {
		attrs = append(attrs, sty.X(p.dx*inv))
	}
	if p.dy != 0 {
		attrs = append(attrs, sty.Y(p.dy*inv))
	}
	if p.rotate != 0 {
		attrs = append(attrs, sty.Rotate(p.rotate*inv))
	}
	if p.hasClip {
		pct := 100 * (1 - motion.Clamp01(t))
		var inset sty.Inset
		inset.Percent = true
		switch p.clipEdge {
		case Top:
			inset.Bottom = pct
		case Bottom:
			inset.Top = pct
		case Leading:
			inset.Right = pct
		case Trailing:
			inset.Left = pct
		}
		attrs = append(attrs, sty.ClipInset(inset))
	}
	if p.blur > 0 {
		b := p.blur * (1 - motion.Clamp01(t))
		if b > 0.05 {
			attrs = append(attrs, sty.Blur(b))
		}
	}
	if len(attrs) == 0 {
		return sty.Attr{}
	}
	return sty.Of(attrs...)
}

func symmetric(p *poseSpec) Spec {
	return Spec{enter: p, exit: p}
}

// Identity leaves the element visually unchanged during transitions.
func Identity() Spec { return Spec{} }

// Opacity fades the element between 0 and 1.
func Opacity() Spec { return symmetric(&poseSpec{opacity: true}) }

// Scale scales the element from from to 1 around its center.
func Scale(from float32) Spec {
	return symmetric(&poseSpec{hasScale: true, scale: from})
}

// ScaleFrom scales the element from from to 1 around normalized origin
// (originX, originY) in [0, 1] (e.g. (0.5, 0) for top-center).
func ScaleFrom(from, originX, originY float32) Spec {
	return symmetric(&poseSpec{
		hasScale: true,
		scale:    from,
		hasOrig:  true,
		origX:    originX,
		origY:    originY,
	})
}

// Offset translates the element from (x, y) DIPs to (0, 0).
func Offset(x, y float32) Spec {
	return symmetric(&poseSpec{dx: x, dy: y})
}

// Move slides the element in from edge by distance DIPs.
func Move(edge Edge, distance float32) Spec {
	var dx, dy float32
	switch edge {
	case Top:
		dy = -distance
	case Bottom:
		dy = distance
	case Leading:
		dx = -distance
	case Trailing:
		dx = distance
	}
	return symmetric(&poseSpec{dx: dx, dy: dy})
}

// Rotate rotates the element from degrees to 0.
func Rotate(degrees float32) Spec {
	return symmetric(&poseSpec{rotate: degrees})
}

// Clip reveals the element with a directional clip-inset wipe from edge.
func Clip(edge Edge) Spec {
	return symmetric(&poseSpec{hasClip: true, clipEdge: edge})
}

// Blur softens the element from radius DIPs at rest-hidden to sharp (0) when
// settled. Under ReduceMotion it degrades cleanly to an in-place opacity fade.
func Blur(radius float32) Spec {
	return symmetric(&poseSpec{blur: max(0, radius)})
}

// BlurFade combines opacity, soft defocus blur, and a gentle vertical rise,
// suited for glass disclosures, status swaps, and calm content reveals.
func BlurFade() Spec {
	return Combine(Opacity(), Blur(6), Offset(0, 6))
}

// LiquidPop is goglass's signature surface entrance: a subtle upward rise and
// scale-in paired with opacity fade.
func LiquidPop() Spec {
	return Combine(Opacity(), Scale(0.94), Offset(0, 8))
}

// LiquidBloom is goglass's elastic bloom entrance for compact badges, pills,
// and glass controls.
func LiquidBloom() Spec {
	return Combine(Opacity(), Scale(0.88))
}

// Combine merges multiple transition specs so all their visual effects run
// simultaneously.
func Combine(specs ...Spec) Spec {
	var enter, exit *poseSpec
	for _, s := range specs {
		if s.enter != nil {
			enter = enter.merge(s.enter)
		}
		if s.exit != nil {
			exit = exit.merge(s.exit)
		}
	}
	return Spec{enter: enter, exit: exit}
}

// Asymmetric uses enter when inserting an element and exit when removing it.
func Asymmetric(enter, exit Spec) Spec {
	return Spec{enter: enter.enter, exit: exit.exit}
}

// Option configures Show and Switch.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

type config struct {
	spec       Spec
	anim       ui.Animation
	exitAnim   ui.Animation
	hasExit    bool
	onComplete func(open bool)
	onInt      func(open bool)
}

// With selects the transition Spec (defaults to LiquidPop).
func With(spec Spec) Option {
	return optionFunc(func(c *config) {
		c.spec = spec
	})
}

// Animation sets the spring or timing curve for entering (and for exiting
// unless ExitAnimation is also provided). Defaults to motion.Pop.
func Animation(a ui.Animation) Option {
	return optionFunc(func(c *config) {
		c.anim = a
	})
}

// ExitAnimation sets a distinct spring or curve for the exit direction
// (for example, a crisper motion.FastFade on dismissal).
func ExitAnimation(a ui.Animation) Option {
	return optionFunc(func(c *config) {
		c.exitAnim = a
		c.hasExit = true
	})
}

// OnComplete runs once each time Show settles at a newly requested endpoint.
func OnComplete(fn func(open bool)) Option {
	return optionFunc(func(c *config) { c.onComplete = fn })
}

// OnInterrupt runs when Show reverses direction before settling.
func OnInterrupt(fn func(open bool)) Option {
	return optionFunc(func(c *config) { c.onInt = fn })
}

// Transition is the element returned by Show.
type Transition struct {
	ui.Element
	open  func() bool
	phase *ui.Animated
}

// Open reads the requested open state reactively.
func (t Transition) Open() bool { return t.open() }

// Progress reads the current spring progress reactively (0 = closed, 1 = open,
// may briefly overshoot on underdamped springs).
func (t Transition) Progress() float32 { return t.phase.Get() }

// Settled reports reactively whether the transition has come to rest at its
// requested endpoint.
func (t Transition) Settled() bool {
	return t.phase.Settled() && t.phase.Get() == motion.Bool(t.Open())
}

// Show mounts and unmounts build with a composable, interruptible spring
// transition following open. It starts settled at open's initial value.
// Outgoing subtrees are inert and hidden from accessibility until unmounted.
func Show[V ui.BoolValue](open V, build func(), opts ...Option) Transition {
	cfg := defaultConfig(opts)
	read := ui.NewMemo(boolValue(open)).Get
	initial := motion.Bool(ui.Untrack(read))
	x := ui.NewAnimated(initial, cfg.anim)
	ctx := ui.Current()
	root := ui.Column().Style(sty.Width(sty.Fill), sty.MinWidth(0))
	tr := Transition{Element: root, open: read, phase: x}

	pose := ui.NewSignal(cfg.spec.enter)
	var revision uint64
	first := true
	ui.Watch(read, func(on, prev bool) {
		if first {
			first = false
			return
		}
		revision++
		interrupted := !ui.Untrack(x.Settled)
		// Reverse along the live path. Switching asymmetric poses midway
		// would teleport the element to the opposite side.
		if !interrupted {
			if on {
				pose.Set(cfg.spec.enter)
			} else {
				pose.Set(cfg.spec.exit)
			}
		}
		anim := cfg.anim
		if !on {
			anim = cfg.exitAnim
		}
		x.Animate(motion.Bool(on), anim)
		if interrupted && cfg.onInt != nil {
			cfg.onInt(prev)
		}
	})

	if build != nil {
		root.Children(func() {
			inactive := func() bool { return !tr.Open() }
			ui.Show(func() bool { return tr.Open() || !tr.Settled() }, func() {
				box := ui.Column().Style(sty.Width(sty.Fill), sty.Shrink(0)).
					IgnoreInput(inactive).Disabled(inactive).DimDisabled(false).AccessHidden(inactive).
					Style(sty.Dynamic(func() sty.Attr {
						if tr.Settled() && tr.Open() {
							return sty.Attr{}
						}
						reduce := ctx != nil && ctx.Preferences().ReduceMotion
						return pose.Get().styleAt(x.Get(), reduce)
					}))
				box.Children(build)
			})
		})
	}

	if cfg.onComplete != nil {
		type arrival struct{ open, settled bool }
		var delivered uint64
		ui.Watch(func() arrival { return arrival{read(), tr.Settled()} }, func(a, _ arrival) {
			if a.settled && revision != delivered && a.open == ui.Untrack(read) {
				delivered = revision
				cfg.onComplete(a.open)
			}
		})
	}

	return tr
}

type switchEntry[K comparable] struct {
	id      uint64
	key     K
	initial bool
}

// Switch animates between keyed views whenever key returns a new value. The
// outgoing view plays the exit Spec in an inert, accessibility-hidden overlay
// while the incoming view enters simultaneously.
func Switch[K comparable](key func() K, build func(K), opts ...Option) ui.Element {
	cfg := defaultConfig(opts)
	ctx := ui.Current()
	root := ui.Box().Style(sty.Width(sty.Fill), sty.MinWidth(0))
	if key == nil || build == nil {
		return root
	}

	readKey := ui.NewMemo(key).Get
	initKey := ui.Untrack(readKey)
	var nextID uint64 = 1

	entries := []switchEntry[K]{{
		id:      nextID,
		key:     initKey,
		initial: true,
	}}
	ver := ui.NewSignal(uint64(0))
	getEntries := func() []switchEntry[K] {
		ver.Get()
		return entries
	}

	removeEntry := func(id uint64) {
		for i, e := range entries {
			if e.id == id {
				entries = slices.Delete(entries, i, i+1)
				ver.Set(ver.Peek() + 1)
				return
			}
		}
	}

	first := true
	ui.Watch(readKey, func(next, prev K) {
		if first {
			first = false
			return
		}
		if next == prev {
			return
		}
		// Keep the row immutable. Changing an item in ui.For rebuilds its
		// subtree, discarding local state and the live animation on exit.
		nextID++
		entries = append(entries, switchEntry[K]{id: nextID, key: next})
		ver.Set(ver.Peek() + 1)
	})

	root.Children(func() {
		ui.For(getEntries, func(e switchEntry[K]) uint64 { return e.id }, func(e switchEntry[K]) {
			entryID := e.id
			entryKey := e.key

			// Own the Animated value inside the item's reactive scope so its
			// frame loop lives until this item is pruned from ui.For.
			var phase *ui.Animated
			if e.initial {
				phase = ui.NewAnimated(1, cfg.anim)
			} else {
				phase = ui.NewAnimated(0, cfg.anim)
				phase.Animate(1, cfg.anim)
			}

			isEntering := func() bool {
				ver.Get()
				return entryID == nextID
			}
			inactive := func() bool { return !isEntering() }

			pose := ui.NewSignal(cfg.spec.enter)
			ui.Watch(isEntering, func(on, _ bool) {
				if !on {
					if phase.Settled() {
						pose.Set(cfg.spec.exit)
					}
					phase.Animate(0, cfg.exitAnim)
				}
			})

			// Prune exited layers once their exit animation settles at 0.
			ui.Watch(func() bool {
				return !isEntering() && phase.Settled() && phase.Get() == 0
			}, func(done, _ bool) {
				if done {
					ctx.Post(func() { removeEntry(entryID) })
				}
			})

			layer := ui.Column().Style(sty.Width(sty.Fill), sty.Shrink(0)).
				IgnoreInput(inactive).Disabled(inactive).DimDisabled(false).AccessHidden(inactive).
				Style(sty.Dynamic(func() sty.Attr {
					entering := isEntering()
					t := phase.Get()
					reduce := ctx != nil && ctx.Preferences().ReduceMotion
					var base sty.Attr
					if !entering {
						base = sty.Of(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0))
					} else if phase.Settled() && t >= 0.999 {
						return sty.Attr{}
					}
					fxAttr := pose.Get().styleAt(t, reduce)
					if !entering {
						return sty.Of(base, fxAttr)
					}
					return fxAttr
				}))
			layer.Children(func() { build(entryKey) })
		})
	})

	return root
}

func defaultConfig(opts []Option) config {
	cfg := config{
		spec:     LiquidPop(),
		anim:     motion.Pop,
		exitAnim: motion.Pop,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if !cfg.hasExit {
		cfg.exitAnim = cfg.anim
	}
	return cfg
}

func boolValue[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		if x == nil {
			return func() bool { return false }
		}
		return x
	case *ui.Signal[bool]:
		if x == nil {
			return func() bool { return false }
		}
		return x.Get
	case *ui.Memo[bool]:
		if x == nil {
			return func() bool { return false }
		}
		return x.Get
	default:
		return func() bool { return false }
	}
}
