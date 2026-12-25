// Package motion defines Solid Glass's shared animation curves and timing
// helpers so every component moves with the same tactile rhythm and honours
// ReduceMotion consistently.
package motion

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shared animation presets used across goglass components.
var (
	// Color cross-fades fills, borders, text, focus rings and hover highlights.
	// NonMotion is true so color feedback remains smooth under ReduceMotion.
	Color = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

	// FastFade handles quick opacity transitions such as backdrop scrims.
	FastFade = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

	// Press gives interactive controls a supple liquid press feel; PressBack
	// springs back elastically on release (matching liquid-glass's PRESS).
	Press     = ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.36}}
	PressBack = ui.Animation{Spring: ui.SpringOptions{Duration: 390 * time.Millisecond, Bounce: 0.42}}

	// Toggle drives state indicators: checkmarks, radio dots, chevrons, sort
	// arrows and active pills.
	Toggle = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.22}}

	// Pop drives modal, popover, menu, command palette and card entrances.
	Pop = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.14}}

	// Slide drives edge sheets (drawer) and toast notifications.
	Slide = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.10}}
)

// Timed builds a timed ui.Animation using duration d and easing curve ease
// (for example, curve.EaseOutCubic.Easing()).
func Timed(d time.Duration, ease ui.Easing) ui.Animation {
	return ui.Animation{Duration: d, Ease: ease}
}

// TimedNonMotion builds a timed ui.Animation that still runs smoothly under
// ReduceMotion (suitable for color, opacity, and scrim fades).
func TimedNonMotion(d time.Duration, ease ui.Easing) ui.Animation {
	return ui.Animation{Duration: d, Ease: ease, NonMotion: true}
}

// WithCurve returns a copy of anim using ease as its timing curve. If anim was
// spring-driven, its spring is cleared and its Duration falls back to the
// spring's duration (or 220ms) so the timing curve takes effect.
func WithCurve(anim ui.Animation, ease ui.Easing) ui.Animation {
	if ease == nil {
		return anim
	}
	if anim.Duration == 0 {
		if anim.Spring.Duration > 0 {
			anim.Duration = anim.Spring.Duration
		} else {
			anim.Duration = 220 * time.Millisecond
		}
	}
	anim.Spring = ui.SpringOptions{}
	anim.Ease = ease
	return anim
}

// Bool converts a boolean state to 0 or 1 for Element.AnimateTo.
func Bool(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// Clamp01 clamps v to [0, 1] for opacity or color mixing.
func Clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// Enter starts a single appearance transition when an element mounts.
func Enter(el ui.Element, anim ui.Animation) *ui.Animated {
	x := ui.NewAnimated(0, anim)
	x.Set(1)
	ui.Effect(func() { x.Get(); el.Repaint() })
	return x
}

// PressScale follows both pointer and keyboard presses.
func PressScale(el ui.Element, pressedScale float32) *ui.Animated {
	x := ui.NewAnimated(1, Press)
	el.OnPress(func(down bool) {
		if down {
			x.Animate(pressedScale, Press)
		} else {
			x.Animate(1, PressBack)
		}
	})
	return x
}

// BusyIndicator keeps the same accessibility node when motion preferences change.
func BusyIndicator(c *ui.Context) ui.Element {
	return ui.Box().Style(sty.Shrink(0)).Role(ui.RoleProgress).Range(0, 1, -1).Label("Loading").Busy(true).
		Children(func() {
			ui.Show(func() bool { return !c.Preferences().ReduceMotion }, func() {
				ui.Spinner().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).AccessHidden(true)
			}, func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					size := min(r.W, r.H)
					width := max(1, size*.12)
					d := max(0, size-2*width)
					p.Border(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, p.Theme().TextMuted, width, d/2)
				})
			})
		})
}
