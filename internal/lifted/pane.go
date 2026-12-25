package lifted

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
)

// Pane animates a selection in the host's own coordinates. Only the spring
// targets change while dragging. Labels, focus and pointer capture belong to
// retained native elements.
type Pane struct {
	X, Y, W, H *ui.Animated
	CX, CY     *ui.Animated
	Focus      *ui.Animated
	Held       int
	pressed    bool // pointer down since the last frame, even if already released
	released   bool // pointer released since the last frame
	Canceled   bool
	Point      ui.Point
	overlay    ui.Element
	loop       *ui.FrameLoop
}

func NewPane() *Pane {
	channel := func() *ui.Animated { return ui.NewAnimated(0, ui.Animation{}) }
	return &Pane{
		X: channel(), Y: channel(), W: channel(), H: channel(),
		CX: channel(), CY: channel(),
		Focus: channel(), Held: -1,
	}
}

func (p *Pane) Jump(r ui.Rect) {
	p.X.Jump(r.X)
	p.Y.Jump(r.Y)
	p.W.Jump(r.W)
	p.H.Jump(r.H)
	p.CX.Jump(r.X + r.W/2)
	p.CY.Jump(r.Y + r.H/2)
}

// JumpRect places the center-based pane at r with zero velocity.
func (p *Pane) JumpRect(r ui.Rect) {
	p.Jump(r)
	p.CX.Stop()
	p.CY.Stop()
	p.W.Stop()
	p.H.Stop()
}

func (p *Pane) Move(r ui.Rect, a ui.Animation) {
	p.X.Animate(r.X, a)
	p.Y.Animate(r.Y, a)
	p.W.Animate(r.W, a)
	p.H.Animate(r.H, a)
}

// MoveRect animates the pane's center with travel and its size with size so
// asymmetric-width transitions travel identically in both directions.
func (p *Pane) MoveRect(r ui.Rect, travel, size ui.Animation) {
	p.CX.Animate(r.X+r.W/2, travel)
	p.CY.Animate(r.Y+r.H/2, travel)
	p.W.Animate(r.W, size)
	p.H.Animate(r.H, size)
}

func (p *Pane) Bounds() (x, y, w, h float32) {
	return p.X.Peek(), p.Y.Peek(), p.W.Peek(), p.H.Peek()
}

// RectBounds returns the top-left rectangle derived from the center-based
// CX, CY, W, H channels.
func (p *Pane) RectBounds() (x, y, w, h float32) {
	w, h = max(float32(0), p.W.Peek()), max(float32(0), p.H.Peek())
	return p.CX.Peek() - w/2, p.CY.Peek() - h/2, w, h
}

// Released reports whether a pointer release occurred since the previous frame.
func (p *Pane) Released() bool { return p.released }

// Pressed reports whether a pointer press occurred since the previous frame.
func (p *Pane) Pressed() bool { return p.pressed }

// Mount drives only the moving pane. Changes to selection, keyboard focus
// and size wake the frame loop. An idle bar requests no further frames.
func (p *Pane) Mount(host ui.Element, rows []ui.Element, observe func(), update func(time.Time) bool, overlay func(*ui.Painter)) {
	if overlay != nil {
		ui.Overlay(func() {
			p.overlay = overlayCanvas().Draw(func(painter *ui.Painter, _ ui.Rect) { overlay(painter) })
		})
	}
	p.loop = ui.OnFrame(func(frame ui.Frame) bool {
		if !host.Valid() {
			return false
		}
		more := update(frame.Now)
		p.pressed = false
		p.released = false
		host.Repaint()
		if p.overlay.Valid() {
			p.overlay.Repaint()
		}
		return more || !p.X.Settled() || !p.Y.Settled() || !p.CX.Settled() || !p.CY.Settled() || !p.H.Settled() || !p.W.Settled() || !p.Focus.Settled()
	})
	for i, row := range rows {
		row.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				p.Held = i
				p.pressed = true
				p.released = false
				p.Canceled = false
			case ui.PointerCancel, ui.PointerRelease:
				if p.Held != i {
					return
				}
				p.Held = -1
				p.Canceled = ev.Kind == ui.PointerCancel
				p.released = ev.Kind == ui.PointerRelease
			case ui.PointerMove:
				if p.Held != i {
					return
				}
			}
			p.Point = ui.Point{X: ev.X, Y: ev.Y}
			p.loop.Start()
		})
	}
	size := host.Size()
	sizes := make([]ui.Reader[ui.Size], len(rows))
	for i, row := range rows {
		sizes[i] = row.Size()
	}
	c := ui.Current()
	ui.Effect(func() {
		observe()
		c.Preferences()
		size.Get()
		for i, row := range rows {
			sizes[i].Get()
			row.FocusVisible()
		}
		p.loop.Start()
	})
}

// Feedback drives the bar lift, delayed selection bloom and press light.
type Feedback struct {
	Lift, Bloom, Glow *ui.Animated
	// Glass and Light are optical weights. Only geometry uses the springs,
	// whose positive second lobe would otherwise bring the overlay back.
	Glass, Light *ui.Animated
	// LiftReturn optionally overrides motion.BarLiftBack when settling the tray
	// scale back to 1 (e.g., with display-scale-aware precision).
	LiftReturn ui.Animation
	X, Y       float32
}

func NewFeedback() *Feedback {
	return &Feedback{
		Lift:  ui.NewAnimated(1, motion.BarLift),
		Bloom: ui.NewAnimated(0, motion.Bloom),
		Glass: ui.NewAnimated(0, motion.Bloom),
		Light: ui.NewAnimated(0, motion.Color),
		Glow:  ui.NewAnimated(0, ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}),
	}
}

func (f *Feedback) Update(p *Pane, host ui.Element, elems []ui.Element, lift, bloom bool, scale float32) {
	f.Light.Set(motion.Bool(lift))
	if lift {
		f.Lift.Animate(scale, motion.BarLift)
	} else {
		back := f.LiftReturn
		if back.Duration == 0 && back.Spring.Duration == 0 {
			back = motion.BarLiftBack
		}
		f.Lift.Animate(1, back)
	}
	if bloom {
		f.Bloom.Animate(1, motion.Bloom)
		f.Glass.Animate(1, motion.Bloom)
	} else {
		if f.Bloom.Velocity() > 0 && f.Bloom.Target() == 1 {
			f.Bloom.Stop()
		}
		f.Bloom.Animate(0, motion.BloomBack)
		f.Glass.Animate(0, motion.Timed(motion.Bloom.Duration, ui.EaseOut))
	}
	if p.Held >= 0 && p.Held < len(elems) {
		wx, wy := elems[p.Held].LocalToWindow(p.Point.X, p.Point.Y)
		f.X, f.Y, _ = host.WindowToLocal(wx, wy)
	}
	f.Glow.Set(motion.Bool(p.Held >= 0))
}

func (f *Feedback) Moving() bool {
	return !f.Lift.Settled() || !f.Bloom.Settled() || !f.Glow.Settled() || !f.Glass.Settled() || !f.Light.Settled()
}
