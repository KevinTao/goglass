package motion

import (
	"strconv"
	"unicode"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumericOption configures NumericText.
type NumericOption interface{ applyNumeric(*numericConfig) }

type numericOptionFunc func(*numericConfig)

func (f numericOptionFunc) applyNumeric(c *numericConfig) { f(c) }

type numericConfig struct {
	anim       ui.Animation
	format     func(int) string
	textStyle  sty.Attr
	hasStyle   bool
	countsDown *bool
	travel     float32
}

// NumericAnimation sets the spring or curve used to roll changing digits.
// Defaults to motion.Toggle (300ms, Bounce 0.22).
func NumericAnimation(anim ui.Animation) NumericOption {
	return numericOptionFunc(func(c *numericConfig) {
		c.anim = anim
	})
}

// NumericFormat formats the integer value into a display string (for example
// currency, percentages, or thousands separators). Only glyphs that differ
// between the previous and next formatted strings roll; unchanged digits and
// punctuation remain stationary.
func NumericFormat(fn func(int) string) NumericOption {
	return numericOptionFunc(func(c *numericConfig) { c.format = fn })
}

// NumericTextStyle applies a mygo style attribute to the rendered glyphs.
func NumericTextStyle(attr sty.Attr) NumericOption {
	return numericOptionFunc(func(c *numericConfig) {
		c.textStyle = attr
		c.hasStyle = true
	})
}

// NumericCountsDown forces the vertical rolling direction instead of inferring
// it from whether the numeric value increased or decreased.
func NumericCountsDown(down bool) NumericOption {
	return numericOptionFunc(func(c *numericConfig) {
		v := down
		c.countsDown = &v
	})
}

// NumericTravel sets the vertical roll travel distance in DIPs (defaults to 16).
func NumericTravel(dips float32) NumericOption {
	return numericOptionFunc(func(c *numericConfig) {
		if dips > 0 {
			c.travel = dips
		}
	})
}

// Numeric is a built rolling numeric text element.
type Numeric struct {
	ui.Element
	text func() string
}

// Text returns the currently formatted text reactively.
func (n Numeric) Text() string {
	if n.text == nil {
		return ""
	}
	return n.text()
}

type numericGlyph struct {
	prev, curr string
}

type numericSnap struct {
	prev, curr string
	dir        float32 // +1 counting up (new enters from below), -1 counting down
	glyphs     []numericGlyph
}

// Resolve the columns once per value change. Keep a common currency/sign
// prefix in place, then align the remaining digits from the right.
func numericColumns(prev, curr string, dir float32) *numericSnap {
	old, next := []rune(prev), []rune(curr)
	s := &numericSnap{prev: prev, curr: curr, dir: dir, glyphs: make([]numericGlyph, len(next))}
	prefix := 0
	for prefix < len(old) && prefix < len(next) && old[prefix] == next[prefix] && !unicode.IsDigit(next[prefix]) {
		prefix++
	}
	for i, r := range next {
		g := &s.glyphs[i]
		g.curr = string(r)
		if i < prefix {
			g.prev = g.curr
		} else if j := i + len(old) - len(next); j >= prefix {
			g.prev = string(old[j])
		}
	}
	return s
}

// An old slot may be read while DynamicOn is retiring a longer number.
func (s *numericSnap) glyph(i int) numericGlyph {
	if i >= len(s.glyphs) {
		return numericGlyph{}
	}
	return s.glyphs[i]
}

// NumericText renders an integer that smoothly rolls changing digits vertically
// on a spring, inspired by SwiftUI's .contentTransition(.numericText) and tuned
// to goglass's Liquid Glass rhythm. Under ReduceMotion, text updates in place
// without vertical displacement.
func NumericText(value func() int, opts ...NumericOption) Numeric {
	cfg := numericConfig{
		anim:   Toggle,
		format: strconv.Itoa,
		travel: 16,
	}
	for _, o := range opts {
		if o != nil {
			o.applyNumeric(&cfg)
		}
	}
	if cfg.format == nil {
		cfg.format = strconv.Itoa
	}

	readVal := func() int {
		if value == nil {
			return 0
		}
		return value()
	}

	initialVal := ui.Untrack(readVal)
	initialStr := cfg.format(initialVal)

	snap := ui.NewSignal(numericColumns(initialStr, initialStr, 1))
	text := func() string { return snap.Get().curr }
	roll := ui.NewAnimated(1, cfg.anim)
	ctx := ui.Current()

	first := true
	ui.Watch(readVal, func(next, prev int) {
		if first {
			first = false
			return
		}
		s := cfg.format(next)
		old := snap.Peek()
		if s == old.curr {
			return
		}
		dir := float32(1)
		if cfg.countsDown != nil {
			if *cfg.countsDown {
				dir = -1
			}
		} else if next < prev {
			dir = -1
		}
		nextSnap := numericColumns(old.curr, s, dir)
		snap.Set(nextSnap)
		if ctx.Preferences().ReduceMotion {
			roll.Jump(1)
			return
		}
		start := float32(0)
		// Swapping the two layers and reversing progress preserves the
		// displayed positions when the counter immediately changes back.
		if s == old.prev && dir == -old.dir && len(old.glyphs) == len(nextSnap.glyphs) {
			start = 1 - Clamp01(roll.Peek())
		}
		roll.Jump(start)
		roll.Stop() // a reset is not a drag, so discard Jump's velocity
		roll.Animate(1, cfg.anim)
	})

	root := ui.Row().
		Role(ui.RoleText).
		Label(text).
		Style(sty.Overflow(sty.Clip), sty.Align(sty.Center))

	root.Children(func() {
		ui.DynamicOn(func() int { return len(snap.Get().glyphs) }, func(n int) {
			for i := 0; i < n; i++ {
				idx := i
				slot := ui.Box().AccessHidden(true).Style(sty.Overflow(sty.Clip))
				slot.Children(func() {
					// Current (incoming / resting) glyph drives the slot's natural layout size.
					currEl := ui.Text(func() string {
						return snap.Get().glyph(idx).curr
					}).AccessHidden(true).Style(sty.Dynamic(func() sty.Attr {
						st := snap.Get()
						g := st.glyph(idx)
						if g.prev == g.curr || roll.Settled() || ctx.Preferences().ReduceMotion {
							return sty.Attr{}
						}
						p := roll.Get()
						return sty.Of(
							sty.Y(st.dir*cfg.travel*(1-p)),
							sty.Opacity(Clamp01(p)),
						)
					}))
					if cfg.hasStyle {
						currEl.Style(cfg.textStyle)
					}

					// Outgoing glyph overlaid while rolling.
					ui.Show(func() bool {
						g := snap.Get().glyph(idx)
						return g.prev != "" && g.prev != g.curr && !roll.Settled() && !ctx.Preferences().ReduceMotion
					}, func() {
						prevEl := ui.Text(func() string {
							return snap.Get().glyph(idx).prev
						}).AccessHidden(true).Style(
							sty.Position(sty.Absolute),
							sty.Top(0),
							sty.Left(0),
							sty.Dynamic(func() sty.Attr {
								st := snap.Get()
								p := roll.Get()
								return sty.Of(
									sty.Y(-st.dir*cfg.travel*p),
									sty.Opacity(Clamp01(1-p)),
								)
							}),
						)
						if cfg.hasStyle {
							prevEl.Style(cfg.textStyle)
						}
					})
				})
			}
		})
	})

	return Numeric{Element: root, text: text}
}
