package timebar

import (
	"math"

	sty "github.com/egoist/mygo/style"
)

// TickStyle sets the lengths, stroke widths and inks of the rail's marks.
// Pass it directly to New or NewDiscrete. Dimensions are in DIPs. Nonpositive
// dimensions and zero colors retain the rail's defaults. Tint still controls
// the active ink. MinGap controls thinning at rest (4 DIPs by default,
// increased for wider marks). Hidden ticks remain selectable.
type TickStyle struct {
	Length, MonthLength, ActiveLength float32
	Width, ActiveWidth, MinGap        float32
	Color, MonthColor, TodayColor     sty.Color
}

func (s TickStyle) apply(cfg *config) { cfg.marks = s }

func (s TickStyle) resolve(compact bool) TickStyle {
	normal, month, active := float32(tickLen), float32(monthLen), float32(dayLen)
	if compact {
		normal, month, active = 4, 7, 12
	}
	positive := func(v, fallback float32) float32 {
		if v > 0 && !math.IsInf(float64(v), 0) {
			return v
		}
		return fallback
	}
	s.Length = positive(s.Length, normal)
	s.MonthLength = positive(s.MonthLength, month)
	s.ActiveLength = positive(s.ActiveLength, active)
	s.Width = positive(s.Width, tickWidth)
	s.ActiveWidth = positive(s.ActiveWidth, liveWidth)
	s.MinGap = max(positive(s.MinGap, minGap), s.Width+1, s.ActiveWidth+1)
	return s
}
