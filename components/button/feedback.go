package button

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
)

var (
	btnHoverPosSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 140 * time.Millisecond}}
	// Out-of-phase dual-axis droplet springs matching liquid-glass's HOVER_X / HOVER_Y:
	// X (omega=17, zeta=0.42 -> 370ms / Bounce 0.58) leads Y (omega=12, zeta=0.34 -> 524ms / Bounce 0.66).
	btnHoverSwellX   = ui.Animation{Spring: ui.SpringOptions{Duration: 370 * time.Millisecond, Bounce: 0.58}}
	btnHoverSwellY   = ui.Animation{Spring: ui.SpringOptions{Duration: 524 * time.Millisecond, Bounce: 0.66}}
	btnHoverSwellOut = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.28}}
)

// Feedback configures the button's hover and decorative accent intensity from
// an application- or region-level feedback.Source (such as a signal's Get or
// feedback.With). Unset, the button uses its variant default (Strong for
// standalone buttons, Weak for Link).
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
}

func (cfg config) readFeedback() feedback.Policy {
	return feedback.Read(cfg.feedbackSource)
}

func (cfg config) isInteractive() bool {
	if cfg.disabled != nil && cfg.disabled() {
		return false
	}
	if cfg.loading != nil && cfg.loading() {
		return false
	}
	return true
}

func (cfg config) resolveFeedback(c *ui.Context, allowed bool) feedback.Result {
	normal, ceiling := feedback.Strong, feedback.Strong
	if cfg.variant == Link {
		normal, ceiling = feedback.Weak, feedback.Weak
	}
	return feedback.Resolve(cfg.readFeedback(), normal, ceiling, allowed, c.Preferences())
}

// trackButtonHover wires pointer-following localized hover light (merged with
// press glow via glow.MergeHoverLight) and 50ms dwell dual-axis hover swell
// for standalone pane buttons.
func (b *Button) trackButtonHover(el ui.Element, rawHover *ui.Signal[bool]) (
	getGlow func() glow.Sample,
	scaleX func() float32,
	scaleY func() float32,
) {
	c := b.c
	pressGlow := glow.TrackSample(el)
	pressed := ui.NewSignal(false)
	dwellReady := ui.NewSignal(false)
	var dwell motion.Dwell
	hoverAmt := ui.NewAnimated(0, ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})
	hoverX := ui.NewAnimated(0, btnHoverPosSpring)
	hoverY := ui.NewAnimated(0, btnHoverPosSpring)
	sx := ui.NewAnimated(1, btnHoverSwellX)
	sy := ui.NewAnimated(1, btnHoverSwellY)
	located := false
	lastRes := b.cfg.resolveFeedback(c, b.cfg.isInteractive())

	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressed.Set(true)
			dwell.Clear()
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
			if !rawHover.Peek() {
				dwellReady.Set(false)
			}
		}
	})
	el.OnPointerMove(func(x, y float32) {
		if !located {
			hoverX.Jump(x)
			hoverY.Jump(y)
			located = true
		} else {
			hoverX.Animate(x, btnHoverPosSpring)
			hoverY.Animate(y, btnHoverPosSpring)
		}
		el.Repaint()
	})
	ui.Watch(rawHover.Get, func(over, _ bool) {
		if !over {
			dwell.Clear()
			dwellReady.Set(false)
		}
	})
	ui.OnCleanup(dwell.Clear)

	// Effect 1: drive animation targets from input signals only (never reads
	// the animated outputs or mutates dwellReady synchronously).
	ui.Effect(func() {
		over := rawHover.Get()
		isDown := pressed.Get()
		res := b.cfg.resolveFeedback(c, b.cfg.isInteractive())
		if over {
			lastRes = res
		}
		if res.Hover == feedback.None || c.Preferences().ReduceMotion {
			dwell.Clear()
			hoverAmt.Jump(0)
		} else if over {
			if res.Static {
				hoverAmt.Jump(1)
			} else {
				hoverAmt.Animate(1, res.Fade(true, false))
			}
		} else {
			if lastRes.Static {
				hoverAmt.Jump(0)
			} else {
				hoverAmt.Animate(0, lastRes.Fade(false, false))
			}
		}

		eligible := over && !isDown && res.Hover == feedback.Strong && !res.Static && b.cfg.pressScale >= 1
		if eligible {
			lb := el.LayoutBounds()
			tx := float32(1.04)
			ty := float32(1.04)
			if lb.W > 0 {
				tx = 1 + min(lb.W*0.04, 8)/lb.W
			}
			if lb.H > 0 {
				ty = 1 + min(lb.H*0.04, 4)/lb.H
			}
			sx.Animate(tx, btnHoverSwellX)
			sy.Animate(ty, btnHoverSwellY)
		} else if res.Static {
			sx.Jump(1)
			sy.Jump(1)
		} else {
			sx.Animate(1, btnHoverSwellOut)
			sy.Animate(1, btnHoverSwellOut)
		}
	})

	// Effect 2: observe animated values and repaint only (never mutates signals
	// or animation targets).
	ui.Effect(func() {
		h := hoverAmt.Get()
		if h <= 0.004 && !rawHover.Peek() {
			located = false
		}
		hoverX.Get()
		hoverY.Get()
		el.Repaint()
	})

	getGlow = func() glow.Sample {
		over := rawHover.Peek()
		h := hoverAmt.Peek()
		res := lastRes
		if over {
			res = b.cfg.resolveFeedback(c, b.cfg.isInteractive())
		}
		pt := res.Paint(h, located)
		if b.cfg.variant == Glass {
			pt.Peak = 0
		}
		return glow.MergeHoverLight(hoverX.Peek(), hoverY.Peek(), pt.Peak, pressGlow())
	}
	return getGlow, sx.Get, sy.Get
}
