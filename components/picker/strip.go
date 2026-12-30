package picker

import (
	"math"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// The native rows keep focus and pointer capture even when a drag crosses
// other rows. The moving lens is paint only, never another hit target.
type strip struct {
	host                     ui.Element
	rows                     []ui.Element
	cfg                      config
	m                        metrics
	index                    func() int
	hover, press             *ui.Signal[int]
	pane                     *lifted.Pane
	fx                       *lifted.Strip
	flex                     motion.FlexTracker
	start, stretch           float32
	dragging, aborted, ready bool
	strength                 *ui.Signal[float32]
	visibility               *ui.Animated
}

func newStrip(host ui.Element, m metrics, index func() int, cfg config) *strip {
	return &strip{host: host, m: m, index: index, cfg: cfg, hover: ui.NewSignal(-1), press: ui.NewSignal(-1),
		pane: lifted.NewPane(), fx: lifted.NewStrip(), strength: ui.NewSignal(float32(0))}
}

func (s *strip) preview() int {
	if !s.cfg.disabled() {
		if i := s.press.Get(); i >= 0 {
			return i
		}
		if i := s.hover.Get(); i >= 0 {
			return i
		}
	}
	return s.index()
}

func (s *strip) item(i int, label string, glass func() bool) Item {
	active := func() bool { return s.preview() == i }
	highlight := ui.AnimateTo(func() float32 {
		if s.cfg.cumulative {
			return motion.Bool(i <= s.preview())
		}
		return motion.Bool(active())
	}, motion.Color)
	return Item{Index: i, Label: label, Size: s.m.icon, Glass: glass, Preview: s.preview,
		Selected: func() bool { return s.index() == i }, Active: active, Highlight: highlight.Get,
		Hovered: func() bool { return s.hover.Get() == i && !s.cfg.disabled() },
		Pressed: func() bool { return s.press.Get() == i && !s.cfg.disabled() },
		Lift: func() float32 {
			w := s.strength.Get()
			if w == 0 {
				return 0
			}
			d := (s.pane.CX.Get() - s.center(i)) / s.m.slot
			return w * max(0, 1-2*d*d)
		},
	}
}

func (s *strip) center(i int) float32 {
	return s.rows[i].LayoutBounds().Center().X - s.host.LayoutBounds().X
}

func (s *strip) nearest(x float32) int {
	if len(s.rows) < 2 {
		return 0
	}
	step := s.center(1) - s.center(0)
	if step == 0 {
		return 0
	}
	return min(len(s.rows)-1, max(0, int(math.Round(float64((x-s.center(0))/step)))))
}

func (s *strip) bind(row ui.Element, i int, commit func(int, bool)) {
	s.rows = append(s.rows, row)
	// Hover previews the content but leaves the committed marker in place.
	wash := ui.AnimateTo(func() float32 {
		return motion.Bool(s.hover.Get() == i && s.index() != i && !s.cfg.disabled())
	}, motion.Color)
	ui.Effect(func() { wash.Get(); feedback.Read(s.cfg.feedback); row.Repaint() })
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if a := wash.Peek(); a > 0 {
			res := feedback.Resolve(feedback.Read(s.cfg.feedback), feedback.Medium, feedback.Medium, true, p.Preferences())
			if res.Hover != feedback.None {
				t := theme.FromUI(p.Theme())
				box := centered(r.Center().X, r.Center().Y, r.W-6, r.H-6)
				p.Fill(box, t.Hover.Alpha(a), box.H/2)
			}
		}
	})
	row.OnHover(func(in bool) {
		if in && s.press.Peek() < 0 {
			s.hover.Set(i)
		} else if s.hover.Peek() == i {
			s.hover.Set(-1)
		}
	})
	row.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			s.start = ev.X
			s.dragging, s.aborted = false, false
			s.hover.Set(-1)
			s.press.Set(i)
		case ui.PointerCancel:
			s.press.Set(-1)
			s.hover.Set(-1)
			s.aborted = true
		case ui.PointerMove, ui.PointerRelease:
			if s.press.Peek() < 0 || s.aborted {
				return
			}
			if math.Abs(float64(ev.X-s.start)) > 4 {
				s.dragging = true
			}
			x := s.center(i) + ev.X - s.m.slot/2
			target := s.nearest(x)
			if ev.Kind == ui.PointerMove {
				s.press.Set(target)
				return
			}
			s.press.Set(-1)
			// MyGo delivers OnClick only inside the capturing row. A
			// cross-row release commits here, including a one-frame drag.
			r := s.rows[target].LayoutBounds()
			if target != i && ev.Y >= 0 && ev.Y < r.H && x >= s.center(target)-r.W/2 && x < s.center(target)+r.W/2 {
				s.rows[target].Focus()
				commit(target, false)
			}
		}
	})
	row.OnClick(func() {
		s.hover.Set(-1)
		if s.pane.Released() && s.aborted {
			return
		}
		commit(i, !s.pane.Released() || !s.dragging)
	})
	row.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || s.cfg.disabled() {
			return false
		}
		if s.press.Peek() >= 0 {
			if k.Key == ui.KeyEscape {
				s.aborted = true
				s.press.Set(-1)
				s.hover.Set(-1)
				return true
			}
			return false
		}
		next := i
		switch k.Key {
		case ui.KeyLeft, ui.KeyRight:
			right := k.Key == ui.KeyRight
			if len(s.rows) > 1 && s.center(0) > s.center(1) {
				right = !right
			}
			if right {
				next++
			} else {
				next--
			}
		case ui.KeyDown:
			next++
		case ui.KeyUp:
			next--
		case ui.KeyHome:
			next = 0
		case ui.KeyEnd:
			next = len(s.rows) - 1
		default:
			return false
		}
		s.hover.Set(-1)
		next = (next + len(s.rows)) % len(s.rows)
		s.rows[next].Focus(ui.FocusOptions{FocusVisible: true})
		commit(next, false)
		return true
	})
}

func (s *strip) mount(readTheme func() theme.Theme, hasTray func() bool) {
	c := ui.Current()
	s.visibility = ui.AnimateTo(func() float32 {
		return motion.Bool(s.index() >= 0 || s.press.Get() >= 0 && !s.cfg.disabled())
	}, motion.Color)
	solid := mountTray(s.host, s.cfg, readTheme, hasTray)
	s.host.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		if solid() {
			face.TrayEdge(p, r, corner.Uniform(r.H/2), t)
		}
		// One silhouette changes from flat ink beneath the item to clear
		// glass above it. The two passes share both geometry and opacity.
		alpha := s.visibility.Peek() * (1 - s.strength.Peek())
		if alpha <= 0 {
			return
		}
		box := s.indicator(r)
		prefs := p.Preferences()
		if prefs.ReduceTransparency || prefs.HighContrast {
			face.OpaqueSelection(p, box, corner.Uniform(box.H/2))
			return
		}
		opacity := float32(.13)
		if t.Dark {
			opacity = .19
		}
		p.Fill(box, t.Foreground.Alpha(opacity*alpha), box.H/2)
	})
	s.host.DrawOver(func(p *ui.Painter, r ui.Rect) {
		w := s.strength.Peek()
		if w <= 0 {
			return
		}
		box := s.indicator(r)
		lifted.PaintThinLens(p, box, corner.Uniform(box.H/2), liquid.Material{Style: liquid.Clear, Specular: true}, w, lifted.ShadowFor(p, ui.Untrack(readTheme).Shade))
	})
	s.pane.Mount(s.host, s.rows, func() {
		s.index()
		s.visibility.Get()
		s.press.Get()
		s.cfg.disabled()
		hasTray()
		feedback.Read(s.cfg.feedback)
	}, func(now time.Time) bool {
		prefs := c.Preferences()
		res := feedback.Resolve(feedback.Read(s.cfg.feedback), feedback.Medium, feedback.Medium, true, prefs)
		return s.update(now, res)
	}, nil)
}

// Keep the inset at rest and grow past the tray only while lifting. Use
// optical progress so the return spring cannot make the resting dot pulse.
func (s *strip) indicator(r ui.Rect) ui.Rect {
	w := s.strength.Peek()
	grow := 14*w - 6
	width, height := motion.StretchSize(s.m.slot+grow, s.m.height-2+grow, s.stretch*w)
	x := s.pane.CX.Peek()
	if !s.ready {
		x = s.center(max(0, s.index()))
	}
	return centered(r.X+x, r.Center().Y, width, height)
}

func (s *strip) update(now time.Time, res feedback.Result) bool {
	p := s.pane
	if s.rows[0].LayoutBounds().W <= 0 {
		return false
	}
	i := s.index()
	if held := s.press.Peek(); held >= 0 {
		i = held
	}
	abort := s.aborted || p.Canceled || s.cfg.disabled() || i < 0
	reduce := res.Static || res.Gain == 0
	// Clearing fades in place. Never send the outgoing lens to item zero.
	target := p.CX.Peek()
	if i >= 0 {
		target = s.center(i)
	}
	drag := p.Held >= 0 && s.dragging && !abort
	if drag {
		a, b := s.center(0), s.center(len(s.rows)-1)
		target = min(max(a, b), max(min(a, b), s.center(p.Held)+p.Point.X-s.m.slot/2))
	}
	// A bound signal can slide the resting fill without raising a lens.
	idle := p.Held < 0 && !p.Released() && s.fx.Glass.Target() == 0 && s.fx.Glass.Peek() == 0
	switch {
	case !s.ready || i < 0 || reduce || s.cfg.disabled():
		p.CX.Jump(target)
		s.flex.Reset(now)
	case drag || idle:
		p.CX.Animate(target, motion.Track)
	default:
		p.CX.Animate(target, motion.SlideSpring(s.m.slot))
	}
	s.ready = i >= 0 || s.visibility.Peek() > 0 || s.fx.Glass.Peek() > 0
	near := lifted.NearSlot(p.CX.Peek(), target, s.m.slot)
	more := s.fx.AnimateAt(now, p, s.host, s.rows, drag, near, abort, reduce)
	stretch, _ := s.flex.Step(now, p.CX.Velocity(), s.m.slot, motion.PaginationFlex, reduce || abort)
	s.stretch = stretch * res.Gain
	w := s.fx.Glass.Peek()
	if reduce || s.cfg.disabled() {
		w = 0
	}
	s.strength.Set(w)
	return more || !s.flex.Settled()
}

func centered(x, y, w, h float32) ui.Rect { return ui.Rect{X: x - w/2, Y: y - h/2, W: w, H: h} }

// Both layouts share a single surface. Individual choices are flat.
func mountTray(host ui.Element, cfg config, readTheme func() theme.Theme, hasTray func() bool) func() bool {
	var solid bool
	ui.Effect(func() {
		t := readTheme()
		solid = false
		var mat ui.Material
		if hasTray() {
			switch {
			case !t.FlatSurface && cfg.material != nil:
				mat = cfg.material
			case !t.FlatSurface && cfg.skin() == theme.SkinLiquid:
				mat = face.Liquid{Style: glass.Regular, Interactive: true}
			case !t.FlatSurface && cfg.skin() == theme.SkinLens:
				mat = liquid.Material{Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, Interactive: true}
			default:
				solid = true
				mat = face.Pane(t.ControlBlur, t.Control)
			}
		}
		host.Material(mat)
		host.Repaint()
	})

	return func() bool { return solid }
}
