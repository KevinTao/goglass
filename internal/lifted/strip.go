package lifted

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/theme"
)

// LiftGate tracks one pointer gesture's bloom lifecycle: quick taps under
// motion.BloomDelay do not bloom; once lifted (via hold or drag), the glass
// stays up after release until both a 180ms minimum hang and proximity to the
// target slot are satisfied, or a 280ms post-release timeout elapses.
type LiftGate struct {
	start, released time.Time
	raised          bool
}

// LiftInput describes the pointer and travel state for one frame of LiftGate.
type LiftInput struct {
	Down, Held, Up, Dragged, Near, Abort bool
}

// Reset clears any active gesture immediately.
func (g *LiftGate) Reset() { *g = LiftGate{} }

// Step advances the lift state machine for frame timestamp now and reports
// whether the glass should remain open and whether another frame is needed.
func (g *LiftGate) Step(now time.Time, in LiftInput) (open, waiting bool) {
	if in.Abort {
		*g = LiftGate{}
		return false, false
	}
	if in.Down {
		*g = LiftGate{start: now, raised: g.raised}
	}
	if g.start.IsZero() {
		return false, false
	}
	age := now.Sub(g.start)
	if in.Held {
		g.raised = g.raised || in.Dragged || age >= motion.BloomDelay
		return g.raised, !g.raised
	}
	if in.Up && g.released.IsZero() {
		g.released = now
		// A quick click on a different tab sends the lens traveling across the
		// bar as clear refractive glass (matching liquid-glass's GlassLens),
		// while a quick tap on the already-selected tab (in.Near) stays flat.
		if !g.raised && !in.Near {
			g.raised = true
		}
	}
	if !g.raised || g.released.IsZero() {
		*g = LiftGate{}
		return false, false
	}
	expired := now.Sub(g.released) >= 280*time.Millisecond
	if expired || (age >= 180*time.Millisecond && in.Near) {
		*g = LiftGate{}
		return false, false
	}
	return true, true
}

// NearSlot reports whether the indicator center is close enough to its target
// slot center for lifted glass to begin settling.
func NearSlot(center, target, width float32) bool {
	tolerance := min(float32(8), max(float32(3), 0.06*width))
	return math.Abs(float64(center-target)) <= float64(tolerance)
}

// Strip keeps a horizontal pane's label feedback in phase with the painted
// glass. Selection, pointer capture and keyboard focus stay on the native rows.
type Strip struct {
	*Feedback
	ctx       *ui.Context
	labels    []*ui.Signal[highlight]
	gate      LiftGate
	liftUntil time.Time
}

func NewStrip() *Strip {
	return &Strip{Feedback: NewFeedback(), ctx: ui.Current()}
}

// Animate starts one lift per pointer press. A tap entirely between frames
// still lifts the tray, while a selection commit never starts another pulse.
func (s *Strip) Animate(now time.Time, p *Pane, host ui.Element, rows []ui.Element, reduce bool) bool {
	return s.AnimateAt(now, p, host, rows, false, true, false, reduce)
}

// AnimateAt updates tray lift and bloom using LiftGate so an already-lifted
// glass lens waits until it nears its target slot (or times out) before
// settling, while quick taps under BloomDelay pass without blooming.
func (s *Strip) AnimateAt(now time.Time, p *Pane, host ui.Element, rows []ui.Element, dragged, near, abort, reduce bool) bool {
	if p.pressed {
		s.liftUntil = now.Add(motion.PressHold)
	}
	held := p.Held >= 0 && p.Held < len(rows)
	pulse := !p.Canceled && !abort && now.Before(s.liftUntil)
	open, waiting := s.gate.Step(now, LiftInput{
		Down:    p.pressed,
		Held:    held,
		Up:      p.released,
		Dragged: dragged,
		Near:    near,
		Abort:   reduce || abort || p.Canceled,
	})
	if host.Valid() {
		lb := host.LayoutBounds()
		if lb.W > 0 || lb.H > 0 {
			scale := 1.0
			if s.ctx != nil {
				scale = float64(ui.Untrack(s.ctx.Scale().Get) * ui.Untrack(s.ctx.Zoom))
				if scale < 1 {
					scale = 1
				}
			}
			// Use half-width and full height so both centered (Floating) and
			// edge-docked (Top/Bottom) scale origins stay within 0.02 physical px.
			radiusPx := math.Hypot(float64(lb.W)/2, float64(lb.H)) * scale
			s.LiftReturn = motion.TrayReturn(motion.BarLiftBack, radiusPx)
		}
	}
	s.Update(p, host, rows, !reduce && (held || pulse), !reduce && open, motion.StripScale)
	return s.Moving() || !reduce && (waiting || pulse)
}

type highlight struct {
	ink, zoom float32
	tracking  bool
}

// Label groups the icon, text and badge under one transform, so magnification
// changes neither the hit target nor the coordinates of a captured drag.
func (s *Strip) Label(row ui.Element, readTheme func() theme.Theme, disabled func() bool, active, stacked, hasIcon bool, gap float32, content func()) {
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
			// A cached column can retain a clipped icon when it first paints
			// across a scroll boundary. Keep the icon and caption live.
			group.Style(sty.Direction(sty.Vertical))
		} else if !hasIcon {
			// An SVG shares the painter's mask atlas with rounded surfaces.
			// Repaint it when changing the tray replaces those masks.
			group.Cache()
		}
		group.Children(content)
	})
}

// UpdateLabels uses the visible pane, including its stretch and edge braking. A
// separate color tween would lag behind the glass on a quick reversal.
func (s *Strip) UpdateLabels(rows []ui.Rect, pane ui.Rect, p *Pane) {
	tracking := p.Held >= 0 || !p.CX.Settled() || !p.CY.Settled() || !p.X.Settled() || !p.W.Settled()
	bloom := motion.Clamp01(s.Bloom.Peek())
	for i, row := range rows {
		ink := coverage(row, pane)
		// Scale only the content under the lens. Keep room for long labels.
		zoom := LabelZoom(row.W) * bloom * ink
		s.labels[i].Set(highlight{ink, zoom, tracking})
	}
}

// LabelZoom is the extra scale of a fully covered label at full lift.
func LabelZoom(width float32) float32 {
	return min(float32(.05), 6/max(1, width))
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
// Grow equally on all sides of the moving slot before applying drag stretch.
// Only the margin is bounded, so wider labels keep their full width.
func StripBox(bar ui.Rect, rows []ui.Rect, base ui.Rect, stretch, bloom, glass float32, held bool) ui.Rect {
	grow := 2 * min(max(9, base.H*.32), 14) * bloom
	w, h := motion.StretchSize(base.W+grow, base.H+grow, stretch*(1-.4*motion.Clamp01(bloom)))
	center := base.X + base.W/2
	edgeSlip := float32(6) * motion.Clamp01(glass)
	if len(rows) > 0 {
		first, last := rows[0], rows[len(rows)-1]
		a, b := first.X+first.W/2, last.X+last.W/2
		center = min(max(center, min(a, b)-edgeSlip), max(a, b)+edgeSlip)
	}
	box := ui.Rect{X: bar.X + center - w/2, Y: bar.Y + base.Y + (base.H-h)/2, W: w, H: h}
	// Let the remaining lift subside at the end stops. Clamping the full
	// width on pointer-up would kick the lens inward for one frame.
	if !held && bar.W > 0 {
		overhang := max(0, (w-base.W)/2)*motion.Clamp01(glass) + edgeSlip
		box.W = min(w, bar.W+2*overhang)
		box.X = min(max(box.X, bar.X-overhang), bar.X+bar.W+overhang-box.W)
	}
	return box
}
