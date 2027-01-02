package fx

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
)

// TextSwapOption configures TextSwap.
type TextSwapOption interface{ applyTextSwap(*textSwapConfig) }

type textSwapOptionFunc func(*textSwapConfig)

func (f textSwapOptionFunc) applyTextSwap(c *textSwapConfig) { f(c) }

type textSwapConfig struct {
	anim      ui.Animation
	textStyle sty.Attr
	hasStyle  bool
	travel    float32
	blur      float32
	dir       float32 // +1 incoming rises from below, -1 enters from above
}

// TextSwapAnimation sets the spring or timing curve for text transitions
// (default motion.Snappy).
func TextSwapAnimation(anim ui.Animation) TextSwapOption {
	return textSwapOptionFunc(func(c *textSwapConfig) { c.anim = anim })
}

// TextSwapStyle applies a mygo style attribute to both incoming and outgoing
// text layers.
func TextSwapStyle(attr sty.Attr) TextSwapOption {
	return textSwapOptionFunc(func(c *textSwapConfig) {
		c.textStyle = attr
		c.hasStyle = true
	})
}

// TextSwapTravel sets the vertical travel distance in DIPs (default 12).
func TextSwapTravel(dips float32) TextSwapOption {
	return textSwapOptionFunc(func(c *textSwapConfig) {
		if dips >= 0 {
			c.travel = dips
		}
	})
}

// TextSwapBlur sets the peak defocus blur in DIPs during the swap (default 3).
func TextSwapBlur(radius float32) TextSwapOption {
	return textSwapOptionFunc(func(c *textSwapConfig) {
		c.blur = max(0, radius)
	})
}

// TextSwapDownward reverses the vertical direction so incoming text enters
// from above instead of rising from below.
func TextSwapDownward(down bool) TextSwapOption {
	return textSwapOptionFunc(func(c *textSwapConfig) {
		if down {
			c.dir = -1
		} else {
			c.dir = 1
		}
	})
}

type textSwapSnap struct {
	prev, curr string
}

// TextSwap transitions short status strings with a restrained vertical slide,
// opacity cross-fade, and subtle focus blur. Under ReduceMotion, text updates
// in place without vertical travel or blur.
func TextSwap(text func() string, opts ...TextSwapOption) ui.Element {
	cfg := textSwapConfig{
		anim:   motion.Snappy,
		travel: 12,
		blur:   3,
		dir:    1,
	}
	for _, o := range opts {
		if o != nil {
			o.applyTextSwap(&cfg)
		}
	}

	read := func() string {
		if text == nil {
			return ""
		}
		return text()
	}

	initStr := ui.Untrack(read)
	snap := ui.NewSignal(textSwapSnap{prev: initStr, curr: initStr})
	phase := ui.NewAnimated(1, cfg.anim)
	ctx := ui.Current()

	first := true
	ui.Watch(read, func(next, _ string) {
		if first {
			first = false
			return
		}
		old := snap.Peek()
		if next == old.curr {
			return
		}
		snap.Set(textSwapSnap{prev: old.curr, curr: next})
		if ctx != nil && ctx.Preferences().ReduceMotion {
			phase.Jump(1)
			return
		}
		phase.Jump(0)
		phase.Stop()
		phase.Animate(1, cfg.anim)
	})

	root := ui.Box().
		Role(ui.RoleText).
		Label(func() string { return snap.Get().curr }).
		Style(sty.Overflow(sty.Clip))

	root.Children(func() {
		currEl := ui.Text(func() string { return snap.Get().curr }).
			AccessHidden(true).
			Style(sty.Dynamic(func() sty.Attr {
				if phase.Settled() || (ctx != nil && ctx.Preferences().ReduceMotion) {
					return sty.Attr{}
				}
				p := phase.Get()
				inAlpha := motion.Clamp01((p - 0.12) / 0.88)
				var buf [3]sty.Attr
				attrs := buf[:0]
				attrs = append(attrs, sty.Y(cfg.dir*cfg.travel*(1-p)), sty.Opacity(inAlpha))
				if b := cfg.blur * (1 - motion.Clamp01(p)); b > 0.05 {
					attrs = append(attrs, sty.Blur(b))
				}
				return sty.Of(attrs...)
			}))
		if cfg.hasStyle {
			currEl.Style(cfg.textStyle)
		}

		ui.Show(func() bool {
			st := snap.Get()
			return st.prev != "" && st.prev != st.curr && !phase.Settled() && (ctx == nil || !ctx.Preferences().ReduceMotion)
		}, func() {
			prevEl := ui.Text(func() string { return snap.Get().prev }).
				AccessHidden(true).
				Style(
					sty.Position(sty.Absolute),
					sty.Top(0),
					sty.Left(0),
					sty.Dynamic(func() sty.Attr {
						p := motion.Clamp01(phase.Get())
						outAlpha := motion.Clamp01(1 - p/0.72)
						var buf [3]sty.Attr
						attrs := buf[:0]
						attrs = append(attrs, sty.Y(-cfg.dir*cfg.travel*p), sty.Opacity(outAlpha))
						if b := cfg.blur * p; b > 0.05 {
							attrs = append(attrs, sty.Blur(b))
						}
						return sty.Of(attrs...)
					}),
				)
			if cfg.hasStyle {
				prevEl.Style(cfg.textStyle)
			}
		})
	})

	return root
}
