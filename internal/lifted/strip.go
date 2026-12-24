package lifted

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/theme"
)

// Strip keeps a horizontal pane's label feedback in phase with the painted
// glass. Selection, pointer capture and keyboard focus stay on the native rows.
type Strip struct {
	*Feedback
	labels             []*ui.Signal[highlight]
	bloomAt, liftUntil time.Time
}

func NewStrip() *Strip {
	return &Strip{Feedback: NewFeedback()}
}

// Animate starts one lift per pointer press. A tap entirely between frames
// still lifts the tray, while a selection commit never starts another pulse.
func (s *Strip) Animate(now time.Time, p *Pane, host ui.Element, rows []ui.Element, reduce bool) bool {
	if p.pressed {
		s.bloomAt = now.Add(motion.BloomDelay)
		s.liftUntil = now.Add(motion.PressHold)
	}
	held := p.Held >= 0 && p.Held < len(rows)
	pulse := !p.Canceled && now.Before(s.liftUntil)
	waiting := held && now.Before(s.bloomAt)
	s.Feedback.Update(p, host, rows, !reduce && (held || pulse), !reduce && held && !waiting, motion.StripScale)
	return s.Moving() || !reduce && (waiting || pulse)
}

type highlight struct {
	ink, zoom float32
	tracking  bool
}

// Label groups the icon, text and badge on one cached layer, so magnification
// changes neither the hit target nor the coordinates of a captured drag.
func (s *Strip) Label(row ui.Element, readTheme func() theme.Theme, disabled func() bool, active, stacked bool, gap float32, content func()) {
	pose := ui.NewSignal(highlight{ink: motion.Bool(active)})
	s.labels = append(s.labels, pose)
	hover := ui.NewAnimated(0, motion.Color)
	row.OnHover(func(over bool) { hover.Set(motion.Bool(over)) })
	row.Style(sty.TextColor(func() sty.Color {
		v := pose.Get()
		ink := v.ink
		if disabled() {
			ink = 0
		} else if !v.tracking {
			ink = max(ink, .65*hover.Get())
		}
		return readTheme().Foreground.Alpha(.6 + .4*ink)
	}))
	row.Children(func() {
		group := ui.Row().Style(sty.Gap(gap), sty.Scale(func() float32 {
			if disabled() {
				return 1
			}
			return 1 + pose.Get().zoom
		}))
		if stacked {
			group.Style(sty.Direction(sty.Vertical))
		}
		group.Cache().Children(content)
	})
}

// UpdateLabels uses the visible pane, including its stretch and edge braking. A
// separate color tween would lag behind the glass on a quick reversal.
func (s *Strip) UpdateLabels(rows []ui.Rect, pane ui.Rect, p *Pane) {
	tracking := p.Held >= 0 || !p.X.Settled() || !p.W.Settled()
	bloom := motion.Clamp01(s.Bloom.Peek())
	for i, row := range rows {
		ink := coverage(row, pane)
		// Scale only the content under the lens. Keep room for long labels.
		zoom := min(float32(.085), 6/max(1, row.W)) * bloom * ink
		s.labels[i].Set(highlight{ink, zoom, tracking})
	}
}

// Measure the central two thirds of a row. Crossing just the padding
// shouldn't light the next item. Ease the two ends of the handoff.
func coverage(row, pane ui.Rect) float32 {
	if row.W <= 0 || pane.W <= 0 {
		return 0
	}
	inset := row.W / 6
	left := max(row.X+inset, pane.X)
	right := min(row.X+row.W-inset, pane.X+pane.W)
	v := motion.Clamp01((right - left) / (row.W - 2*inset))
	return v * v * (3 - 2*v)
}

// StripBox is shared by the underlay, the refractive overlay and the labels.
// A lifted pane is already wide, so reserve less horizontal stretch for speed.
func StripBox(bar ui.Rect, rows []ui.Rect, base ui.Rect, stretch, bloom, glass float32, held bool) ui.Rect {
	grow := 2 * min(max(6, base.H*.2), 9) * bloom
	w, h := motion.StretchSize(base.W+grow, base.H+grow, stretch*(1-.4*motion.Clamp01(bloom)))
	center := base.X + base.W/2
	if len(rows) > 0 {
		first, last := rows[0], rows[len(rows)-1]
		a, b := first.X+first.W/2, last.X+last.W/2
		center = min(max(center, min(a, b)), max(a, b))
	}
	box := ui.Rect{X: bar.X + center - w/2, Y: bar.Y + base.Y + (base.H-h)/2, W: w, H: h}
	// Let the remaining lift subside at the end stops. Clamping the full
	// width on pointer-up would kick the lens inward for one frame.
	if !held && bar.W > 0 {
		overhang := max(0, (w-base.W)/2) * motion.Clamp01(glass)
		box.W = min(w, bar.W+2*overhang)
		box.X = min(max(box.X, bar.X-overhang), bar.X+bar.W+overhang-box.W)
	}
	return box
}
