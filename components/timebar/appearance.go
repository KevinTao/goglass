package timebar

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// TickContext identifies a discrete date and the resolved resting stroke of
// its slot. MonthMark is false for a month boundary suppressed by thinning.
// Active is controlled by the caller, Previewing follows the pointer.
type TickContext struct {
	Tick                                   Tick
	Index                                  int
	Active, Previewing, Dragging, Disabled bool
	MonthMark                              bool
	Color                                  sty.Color
	Length                                 float32
}

// TickOverride changes the resting stroke before active tint and wave motion.
// Zero colors and nonpositive or nonfinite lengths inherit the defaults.
// Emphasis breaks ties in compressed slots. Marker adds a dot at the tip.
// Description supplements the active slider value for assistive technology.
type TickOverride struct {
	Color       sty.Color
	Length      float32
	Emphasis    int
	Marker      bool
	Description string
}

// TickAppearance customizes NewDiscrete without changing hit testing. A nil
// callback restores TickStyle. The callback is a pure reactive computation:
// once per ID when building the resting grid or when its dependencies change,
// then only for the active and preview IDs as interaction changes. Return all
// desired overrides for each call. A shared slot favors the active ID, then
// a retained month boundary, higher resting Emphasis, then input order.
func TickAppearance(fn func(TickContext) TickOverride) Option {
	return optionFunc(func(cfg *config) { cfg.appearance = fn })
}

type tickInteraction struct {
	active, preview int
	dragging        bool
}

type slotStyle struct {
	index int
	month bool
	style TickOverride
}

type tickStyles struct {
	slots             []slotStyle
	active, preview   int
	selected, hovered TickOverride
}

func (s tickStyles) at(slot int) TickOverride {
	switch slot {
	case s.active:
		return s.selected
	case s.preview:
		return s.hovered
	}
	return s.slots[slot].style
}

func slotOf(index, count, days int) int {
	return int(math.Round(float64(index) * float64(count-1) / float64(max(days-1, 1))))
}

func (b *TimeBar) bindAppearance(c *ui.Context) {
	d := b.st.discrete
	d.interaction = ui.NewSignal(tickInteraction{active: d.active, preview: -1})
	d.count = ui.NewSignal(0)
	marks := b.cfg.marks
	peak := peakLength(b.cfg.thicknessOf())
	// Resolve palette references in the rail's local theme, once per style
	// change, even when thousands of dates share the same two defaults.
	var palette func() *ui.Theme
	if marks.Color.A != 0 || marks.MonthColor.A != 0 {
		palette = theme.TrackUI(c)
	}
	type defaults struct{ day, month TickContext }
	base := ui.NewMemo(func() defaults {
		t := b.readTheme()
		color := func(ink sty.Color, share float32) sty.Color {
			if ink.A == 0 {
				return t.MutedText.Alpha(share)
			}
			return palette().Resolve(ink)
		}
		disabled := b.cfg.isDisabled()
		return defaults{
			day:   TickContext{Disabled: disabled, Length: min(marks.Length, peak), Color: color(marks.Color, dayShare)},
			month: TickContext{Disabled: disabled, MonthMark: true, Length: min(marks.MonthLength, peak), Color: color(marks.MonthColor, monthShare)},
		}
	})
	ctx := func(i int, month bool, styles defaults) TickContext {
		v := styles.day
		if month {
			v = styles.month
		}
		v.Tick, v.Index = d.items[i], i
		return v
	}
	// The grid depends on density and palette, never the animation clock.
	grid := ui.NewMemoFunc(func() []slotStyle {
		n := d.count.Get()
		if n == 0 {
			return nil
		}
		rest := base.Get()
		slots := make([]slotStyle, n)
		for k := range slots {
			slots[k].index = -1
		}
		for i, item := range d.items {
			k := slotOf(i, n, b.days)
			month := b.st.ticks[k].month && item.Level == TickMonth
			style := b.cfg.appearance(ctx(i, month, rest))
			old := slots[k]
			if old.index < 0 || month && !old.month || month == old.month && style.Emphasis > old.style.Emphasis {
				slots[k] = slotStyle{i, month, style}
			}
		}
		return slots
	}, nil)
	d.styles = ui.NewMemoFunc(func() tickStyles {
		s := tickStyles{slots: grid.Get(), active: -1, preview: -1}
		n := len(s.slots)
		if n == 0 {
			return s
		}
		state := d.interaction.Get()
		rest := base.Get()
		resolve := func(i, k int) TickOverride {
			v := ctx(i, s.slots[k].month, rest)
			v.Active, v.Previewing = i == state.active, i == state.preview
			v.Dragging = v.Previewing && state.dragging
			return b.cfg.appearance(v)
		}
		if i := state.active; i >= 0 {
			s.active = slotOf(i, n, b.days)
			s.selected = resolve(i, s.active)
		}
		if i := state.preview; i >= 0 {
			k := slotOf(i, n, b.days)
			if k != s.active && s.slots[k].index == i {
				s.preview = k
				s.hovered = resolve(i, k)
			}
		}
		return s
	}, nil)
	b.Description(func() string { return d.styles.Get().selected.Description })
	ui.Effect(func() { d.styles.Get(); b.Repaint() })
}
