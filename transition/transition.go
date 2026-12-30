// Package transition animates content in one window. The host owns the
// direction, focus policy and navigation. No popup or window is created.
//
//	open := ui.NewSignal(false)
//	transition.New(open, showAlbum, transition.Reveal,
//		transition.CrossFade(showCover), transition.Duration(240*time.Millisecond),
//		transition.OnEscape(func() { open.Set(false) }))
package transition

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
)

// Option configures New. Later options of the same kind win.
type Option interface{ apply(*config) }
type optionFunc func(*config)

func (f optionFunc) apply(c *config) { f(c) }

// Effect selects the destination's appearance. Unknown values use Fade.
type Effect uint8

const (
	// Fade changes opacity (default).
	Fade Effect = iota
	// ScaleFade grows from 96 percent while fading in.
	ScaleFade
	// Slide moves in from 16 DIPs to the right while fading in.
	Slide
	// Reveal opens a horizontal clip outwards from the center.
	Reveal
	// Collapse expands from zero to the content's measured height.
	Collapse
)

func (e Effect) apply(c *config) { c.effect = e }

type config struct {
	effect              Effect
	from                func()
	duration            time.Duration
	ease                ui.Easing
	complete, interrupt func(bool)
	escape              func()
	focus               func(bool) ui.Element
	shared              func(ui.Rect) (Photo, Photo)
	sharedID            string
}

// CrossFade mounts from while closed and fades it out behind the destination.
// Nil restores an empty closed state. For equal frames give New a fixed height.
func CrossFade(from func()) Option { return optionFunc(func(c *config) { c.from = from }) }

// Duration sets the full travel time. Zero or negative settles immediately.
// The default is motion.FastFade's 180 ms.
func Duration(d time.Duration) Option { return optionFunc(func(c *config) { c.duration = max(0, d) }) }

// Easing sets the curve used in both directions. Nil restores EaseOut.
// Results are clamped to [0,1], with linear fallback for NaN.
func Easing(e ui.Easing) Option { return optionFunc(func(c *config) { c.ease = e }) }

// OnComplete runs once on arrival at the requested endpoint, including
// immediate changes. Initial mount, interruption and disposal do not fire it.
func OnComplete(fn func(open bool)) Option { return optionFunc(func(c *config) { c.complete = fn }) }

// OnInterrupt receives the abandoned direction when the host reverses in flight.
func OnInterrupt(fn func(open bool)) Option { return optionFunc(func(c *config) { c.interrupt = fn }) }

// OnEscape requests dismissal while opening or open when focus is inside
// and a descendant has not consumed Escape. The host decides whether to close.
func OnEscape(fn func()) Option { return optionFunc(func(c *config) { c.escape = fn }) }

// FocusTarget optionally names a control to focus after a direction change.
// Return a zero element to leave focus alone. The host can return its external
// trigger on close. No focus is requested on initial mount.
func FocusTarget(fn func(open bool) ui.Element) Option {
	return optionFunc(func(c *config) { c.focus = fn })
}

// Transition holds the containing element and a single reversible timeline.
type Transition struct {
	ui.Element
	open     func() bool
	phase    *ui.Animated
	duration time.Duration
	ease     ui.Easing
}

// Open reads the requested direction, true towards the destination.
func (t Transition) Open() bool { return t.open() }

// Duration returns the configured full travel time.
func (t Transition) Duration() time.Duration { return t.duration }

// Easing returns the configured curve.
func (t Transition) Easing() ui.Easing { return t.ease }

// Settled reports reactively whether the requested endpoint was reached.
func (t Transition) Settled() bool {
	return t.phase.Settled() && t.phase.Get() == motion.Bool(t.Open())
}

// Progress reads eased progress reactively, from 0 (closed) to 1 (open).
func (t Transition) Progress() float32 {
	v := t.phase.Get()
	if v <= 0 || v >= 1 {
		return motion.Clamp01(v)
	}
	p := t.ease(v)
	if p != p {
		return v
	}
	return motion.Clamp01(p)
}

// New follows open without writing it. It starts settled. Reversals retrace
// the same curve at the same clock speed. ReduceMotion settles immediately.
// The outgoing subtree is inert and hidden from accessibility until released
// at rest. A nil build leaves the destination empty. Nil options are ignored.
func New[V ui.BoolValue](open V, build func(), opts ...Option) Transition {
	c := config{duration: motion.FastFade.Duration}
	for _, o := range opts {
		if o != nil {
			o.apply(&c)
		}
	}
	if c.ease == nil {
		c.ease = ui.EaseOut
	}
	read := ui.NewMemo(values.Bool(open)).Get
	initial := motion.Bool(ui.Untrack(read))
	root := ui.Column().Style(sty.Width(sty.Fill), sty.MinWidth(0))
	x := ui.NewAnimated(initial, motion.Timed(c.duration, ui.Linear))
	t := Transition{root, read, x, c.duration, c.ease}
	ctx := ui.Current()
	var revision uint64
	first := true
	ui.Watch(read, func(on, prev bool) {
		if first {
			first = false
			return
		}
		revision++
		interrupted := !ui.Untrack(x.Settled)
		target := motion.Bool(on)
		// Only the linear clock changes direction. Re-easing a partial
		// segment would restart its velocity on every reversal.
		d := time.Duration(float64(c.duration) * float64(max(target-x.Peek(), x.Peek()-target)))
		if d <= 0 {
			x.Jump(target)
		} else {
			x.Animate(target, motion.Timed(d, ui.Linear))
		}
		if c.focus != nil {
			id := revision
			ctx.Post(func() {
				if root.Valid() && id == revision && ui.Untrack(read) == on {
					c.focus(on).Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
		}
		if interrupted && c.interrupt != nil {
			c.interrupt(prev)
		}
	})
	if c.escape != nil {
		root.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEscape || !ui.Untrack(read) {
				return false
			}
			c.escape()
			return true
		})
	}
	root.Children(func() {
		t.layer(false, c.from, Fade)
		t.layer(true, build, c.effect)
		if c.shared != nil {
			t.shared(c.sharedID, c.shared)
		}
	})
	if c.complete != nil {
		type arrival struct{ open, settled bool }
		var delivered uint64
		ui.Watch(func() arrival { return arrival{read(), t.Settled()} }, func(a, _ arrival) {
			if a.settled && revision != delivered && a.open == ui.Untrack(read) {
				delivered = revision
				c.complete(a.open)
			}
		})
	}
	return t
}

func (t Transition) layer(destination bool, content func(), effect Effect) {
	if content == nil {
		return
	}
	inactive := func() bool { return t.Open() != destination }
	ui.Show(func() bool { return !inactive() || !t.Settled() }, func() {
		// IgnoreInput routes new hits through the outgoing layer. Disabled
		// also cancels a press that began before the direction changed.
		box := ui.Column().Style(sty.Width(sty.Fill), sty.Shrink(0)).
			IgnoreInput(inactive).Disabled(inactive).DimDisabled(false).AccessHidden(inactive)
		if !destination {
			box.Style(sty.Opacity(func() float32 { return 1 - t.Progress() }), sty.Dynamic(func() sty.Attr {
				if !t.Settled() {
					return sty.Of(sty.Position(sty.Absolute), sty.Top(0), sty.Left(0))
				}
				return sty.Attr{}
			})).Children(content)
			return
		}
		switch effect {
		case Reveal:
			box.Style(sty.ClipInset(func() sty.Inset {
				inset := 50 * (1 - t.Progress())
				return sty.Inset{Percent: true, Left: inset, Right: inset}
			}))
		case Collapse:
			box.Children(func() {
				inner := ui.Column().Style(sty.Width(sty.Fill), sty.Shrink(0)).Children(content)
				size := inner.Size()
				box.Style(sty.Overflow(sty.Clip), sty.Height(func() float32 { return size.Get().Height * t.Progress() }))
			})
			return
		default:
			box.Style(sty.Opacity(t.Progress))
			switch effect {
			case Slide:
				box.Style(sty.X(func() float32 { return 16 * (1 - t.Progress()) }))
			case ScaleFade:
				box.Style(sty.Scale(func() float32 { return .96 + .04*t.Progress() }))
			}
		}
		box.Children(content)
	})
}

// Stagger maps shared progress to one of a few ordered elements. Spread is
// the fraction of the timeline between first and last starts, clamped to
// [0,.95]. Index is clamped. Counts below two use the whole timeline.
func Stagger(progress float32, index, count int, spread float32) float32 {
	if count < 2 {
		return motion.Clamp01(progress)
	}
	spread = min(.95, max(0, spread))
	start := spread * float32(min(count-1, max(0, index))) / float32(count-1)
	return motion.Clamp01((progress - start) / (1 - spread))
}
