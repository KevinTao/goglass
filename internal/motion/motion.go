// Package motion defines Solid Glass's shared animation curves and timing
// helpers so every component moves with the same tactile rhythm and honours
// ReduceMotion consistently.
package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Shared animation presets used across goglass components.
var (
	// Color cross-fades fills, borders, text, focus rings and hover highlights.
	// NonMotion is true so color feedback remains smooth under ReduceMotion.
	Color = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

	// FastFade handles quick opacity transitions such as backdrop scrims.
	FastFade = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

	// Press gives interactive controls a crisp springy press feel; PressBack
	// adds a slight bounce when springing back to rest on release.
	Press     = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0.12}}
	PressBack = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.42}}

	// Toggle drives state indicators: checkmarks, radio dots, chevrons, sort
	// arrows and active pills.
	Toggle = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.18}}

	// Pop drives modal, popover, menu, command palette and card entrances.
	Pop = ui.Animation{Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: 0.07}}

	// Slide drives edge sheets (drawer) and toast notifications.
	Slide = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.04}}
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

// Enter animates an element's first appearance from 0 to 1 using anim.
// Subsequent frames stay settled at 1.
func Enter(el ui.Element, key string, anim ui.Animation) float32 {
	if !el.Valid() {
		return 1
	}
	entered := ui.Local(el, key+":init", func() bool { return false })
	if entered == nil {
		return 1
	}
	if !*entered {
		*entered = true
		el.Jump(key, 0)
	}
	return el.AnimateTo(key, 1, anim)
}

// PressScale animates el's scale toward pressedScale while pressed, returning
// the current scale factor (1.0 at rest).
func PressScale(el ui.Element, key string, pressed bool, pressedScale float32) float32 {
	if !el.Valid() {
		return 1
	}
	target := float32(1)
	anim := PressBack
	if pressed {
		target = pressedScale
		anim = Press
	}
	return el.AnimateTo(key, target, anim)
}

// BusyIndicator shows indeterminate work with a static ring under ReduceMotion.
func BusyIndicator(c *ui.Context) ui.Element {
	if !c.Preferences().ReduceMotion {
		return ui.Spinner(c).Label("Loading").Busy(true)
	}
	return ui.Box(c).Shrink(0).Role(ui.RoleProgress).Range(0, 1, -1).Label("Loading").Busy(true).
		Draw(func(p *ui.Painter, rect ui.Rect) {
			size := min(rect.W, rect.H)
			width := max(1, size*0.12)
			diameter := max(0, size-2*width)
			ring := ui.Rect{X: rect.X + (rect.W-diameter)/2, Y: rect.Y + (rect.H-diameter)/2, W: diameter, H: diameter}
			p.Stroke(ring, p.Theme().TextMuted, diameter/2, width)
		})
}
