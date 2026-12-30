// Package motion provides goglass's Liquid Glass motion system: spring presets,
// physics utilities (deceleration projection, rubber-banding, detent snapping,
// soft-body velocity deformation), multi-phase animation, and rolling numeric
// transitions.
//
// The default feel blends iOS Fluid Interfaces (interruptible, velocity-preserving
// springs) with goglass's Liquid Glass tactile identity (supple press lift, soft
// surface-tension recoil, and ReduceMotion accessibility).
//
// Composable transitions live in motion/fx, interactive drivers in motion/gesture,
// and navigation, sheets and hero transitions in motion/page.
package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Core Liquid Glass & iOS-inspired spring and timing presets.
var (
	// Smooth settles calmly without overshoot, suited for containers, sheets,
	// and layout reflows.
	Smooth = ui.Animation{Spring: ui.SpringOptions{Duration: 380 * time.Millisecond}}

	// Snappy gives a crisp, lightly elastic settle for controls, pills, and
	// stateful indicators.
	Snappy = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.16}}

	// Bouncy delivers a lively, tactile liquid overshoot for emphasis, badges,
	// and playful feedback.
	Bouncy = ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.32}}

	// Interactive tracks active pointer or touch gestures with minimal lag and
	// no overshoot.
	Interactive = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond}}

	// Color cross-fades fills, borders, text, focus rings and hover highlights.
	// NonMotion is true so color feedback remains smooth under ReduceMotion.
	Color = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

	// FastFade handles quick opacity transitions such as backdrop scrims.
	FastFade = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

	// Press gives interactive glass controls a supple press feel; PressBack
	// springs back elastically on release.
	Press     = ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.36}}
	PressBack = ui.Animation{Spring: ui.SpringOptions{Duration: 390 * time.Millisecond, Bounce: 0.42}}

	// Toggle drives state indicators: checkmarks, radio dots, chevrons, sort
	// arrows, numeric counters, and active pills.
	Toggle = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.22}}

	// Pop drives modal, popover, menu, command palette and card entrances.
	Pop = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.14}}

	// Slide drives edge sheets (drawer) and toast notifications.
	Slide = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.10}}

	// Track follows a dragged pointer along a track or rail with a soft
	// liquid cushion.
	Track = ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.10}}

	// SlideSize adapts a sliding indicator's width/height smoothly without
	// edge ringing when switching between differently sized items.
	SlideSize = ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond}}

	// Bloom lifts a held sliding indicator into its magnified pose; BloomBack
	// returns it elastically on release.
	Bloom     = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}
	BloomBack = PressBack

	// BarLift lifts a navigation bar container under a press; BarLiftBack
	// settles it back with a gentle bounce.
	BarLift     = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.20}}
	BarLiftBack = ui.Animation{Spring: ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.42}}

	// Follow tracks pointer pull during a drag; FollowBack springs back like
	// gel on release.
	Follow     = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond}}
	FollowBack = ui.Animation{Spring: ui.SpringOptions{Duration: 480 * time.Millisecond, Bounce: 0.42}}

	// Jelly drives soft-body stretch deformation during pointer drags.
	Jelly = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.34}}

	// SurfaceTension drives the crisp underdamped droplet oscillation when a
	// liquid meniscus stretches past pinch-off and snaps free.
	SurfaceTension = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.54}}
)

const (
	// StripScale keeps a tray almost steady while the covered item grows.
	StripScale = 1.012

	// BloomDelay is how long a press is held before a sliding indicator or knob
	// blooms past its resting box, so quick taps pass cleanly without bloom.
	BloomDelay = 40 * time.Millisecond

	// PressHold is how long a bar holds its press lift after pointer down
	// so even a brief tap gives feedback.
	PressHold = 140 * time.Millisecond
)

// Spring builds a perceptual spring animation matching SwiftUI's
// Spring(duration:bounce:). Duration is the undamped period and bounce is in
// (-1, 1), where 0 settles without overshoot and positive values bounce.
func Spring(duration time.Duration, bounce float64) ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: duration, Bounce: bounce}}
}

// SpringWithVelocity builds a perceptual spring animation seeded with an
// initial velocity (in units per second) for gesture-to-spring handoff.
func SpringWithVelocity(duration time.Duration, bounce float64, velocity float32) ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: duration, Bounce: bounce, Velocity: velocity}}
}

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

// SlideSpring returns a distance-scaled spring with a fluid liquid-glass
// settle bounce (380–460ms, Bounce 0.24) for sliding selection indicators
// (tabs, segmented, sidebar, pagination).
func SlideSpring(distance float32) ui.Animation {
	if distance < 0 {
		distance = -distance
	}
	if distance > 320 {
		distance = 320
	}
	ms := 380 + 0.25*distance
	return ui.Animation{Spring: ui.SpringOptions{
		Duration: time.Duration(ms * float32(time.Millisecond)),
		Bounce:   0.24,
	}}
}

// ScalePrecision computes the spring settle precision for a scale channel so
// snapping to 1 moves the farthest visible corner by at most 0.02 physical px.
func ScalePrecision(radiusPx float64) float64 {
	return min(1e-3, 0.02/max(1.0, radiusPx))
}

// TrayReturn copies base with a scale-aware settle precision derived from the
// physical pixel distance between the scale origin and the farthest corner.
func TrayReturn(base ui.Animation, radiusPx float64) ui.Animation {
	base.Spring.Precision = ScalePrecision(radiusPx)
	return base
}

// Bool converts a boolean state to 0 or 1.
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

// ShortTurn returns the angle equivalent to to (in radians) that lies on the
// shortest rotational arc from from (e.g. 359° -> 1° targets 361°).
func ShortTurn(from, to float64) float64 {
	return from + math.Remainder(to-from, 2*math.Pi)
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

// PressBloom follows a press on a moving indicator, stopping forward velocity
// on release so it can shrink immediately even partway into the bloom.
func PressBloom(active func() bool) *ui.Animated {
	x := ui.NewAnimated(0, Bloom)
	ui.Watch(active, func(down, _ bool) {
		if down {
			x.Animate(1, Bloom)
		} else {
			if x.Velocity() > 0 {
				x.Stop()
			}
			x.Animate(0, BloomBack)
		}
	})
	return x
}

// BarScale applies a navigation bar's lift and release springs.
func BarScale(active func() bool, pressedScale float32) *ui.Animated {
	x := ui.NewAnimated(1, BarLift)
	ui.Watch(active, func(down, _ bool) {
		if down {
			x.Animate(pressedScale, BarLift)
		} else {
			x.Animate(1, BarLiftBack)
		}
	})
	return x
}
