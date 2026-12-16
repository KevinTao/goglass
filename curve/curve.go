// Package curve provides reusable animation timing (easing) functions ported
// from liquid_glass_widgets (LGW) and liquidum (Flutter Curves & custom curves)
// so any goglass or mygo/ui animation can select a timing curve uniformly.
//
// Every curve produces a ui.Easing (func(t float32) float32) that plugs
// directly into ui.Animation{Duration: ..., Ease: ...}, Element.AnimateWith,
// ui.ElementTransition, or manual frame interpolation:
//
//	anim := curve.EaseOutCubic.Animation(260 * time.Millisecond)
//	v := el.AnimateTo("open", 1, anim)
//
//	// Or compose sub-intervals and flipped reverse curves:
//	fadeIn := curve.Interval(0.0, 0.5, curve.EaseOutCubic.Easing())
//	collapse := curve.EaseInOutCubic.Flipped()
package curve

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// Kind identifies a built-in timing curve from liquid_glass_widgets and
// liquidum. It can be stored in state, listed in UI selectors via All, and
// converted to a ui.Easing or ui.Animation.
type Kind int

const (
	// Linear maps time unchanged: f(t) = t.
	Linear Kind = iota
	// Ease matches Flutter Curves.ease: cubic-bezier(0.25, 0.1, 0.25, 1.0).
	Ease
	// EaseIn matches Flutter Curves.easeIn: cubic-bezier(0.42, 0.0, 1.0, 1.0).
	EaseIn
	// EaseOut matches Flutter Curves.easeOut: cubic-bezier(0.0, 0.0, 0.58, 1.0).
	EaseOut
	// EaseInOut matches Flutter Curves.easeInOut: cubic-bezier(0.42, 0.0, 0.58, 1.0).
	EaseInOut
	// EaseInCubic matches Flutter Curves.easeInCubic: cubic-bezier(0.55, 0.055, 0.675, 0.19).
	EaseInCubic
	// EaseOutCubic matches Flutter Curves.easeOutCubic: cubic-bezier(0.215, 0.61, 0.355, 1.0).
	EaseOutCubic
	// EaseInOutCubic matches Flutter Curves.easeInOutCubic: cubic-bezier(0.645, 0.045, 0.355, 1.0).
	EaseInOutCubic
	// EaseInOutQuad matches Flutter Curves.easeInOutQuad: cubic-bezier(0.455, 0.03, 0.515, 0.955).
	EaseInOutQuad
	// EaseOutCirc matches Flutter Curves.easeOutCirc: cubic-bezier(0.075, 0.82, 0.165, 1.0).
	EaseOutCirc
	// EaseOutBack matches Flutter Curves.easeOutBack: cubic-bezier(0.175, 0.885, 0.32, 1.275).
	EaseOutBack
	// LinearToEaseOut matches Flutter Curves.linearToEaseOut: cubic-bezier(0.35, 0.91, 0.33, 0.97).
	LinearToEaseOut
	// Decelerate matches Flutter Curves.decelerate: 1 - (1 - t)^2.
	Decelerate
	// Smoothstep is the Hermite S-curve: t^2 * (3 - 2t).
	Smoothstep
	// Smootherstep is Ken Perlin's quintic S-curve: t^3 * (6t^2 - 15t + 10).
	Smootherstep
)

// All lists every built-in timing curve in definition order.
var All = []Kind{
	Linear,
	Ease,
	EaseIn,
	EaseOut,
	EaseInOut,
	EaseInCubic,
	EaseOutCubic,
	EaseInOutCubic,
	EaseInOutQuad,
	EaseOutCirc,
	EaseOutBack,
	LinearToEaseOut,
	Decelerate,
	Smoothstep,
	Smootherstep,
}

var (
	easeFunc            = ui.CubicBezier(0.25, 0.1, 0.25, 1.0)
	easeInFunc          = ui.CubicBezier(0.42, 0.0, 1.0, 1.0)
	easeOutFunc         = ui.CubicBezier(0.0, 0.0, 0.58, 1.0)
	easeInOutFunc       = ui.CubicBezier(0.42, 0.0, 0.58, 1.0)
	easeInCubicFunc     = ui.CubicBezier(0.55, 0.055, 0.675, 0.19)
	easeOutCubicFunc    = ui.CubicBezier(0.215, 0.61, 0.355, 1.0)
	easeInOutCubicFunc  = ui.CubicBezier(0.645, 0.045, 0.355, 1.0)
	easeInOutQuadFunc   = ui.CubicBezier(0.455, 0.03, 0.515, 0.955)
	easeOutCircFunc     = ui.CubicBezier(0.075, 0.82, 0.165, 1.0)
	easeOutBackFunc     = ui.CubicBezier(0.175, 0.885, 0.32, 1.275)
	linearToEaseOutFunc = ui.CubicBezier(0.35, 0.91, 0.33, 0.97)
)

// String returns the canonical name of k.
func (k Kind) String() string {
	switch k {
	case Linear:
		return "Linear"
	case Ease:
		return "Ease"
	case EaseIn:
		return "EaseIn"
	case EaseOut:
		return "EaseOut"
	case EaseInOut:
		return "EaseInOut"
	case EaseInCubic:
		return "EaseInCubic"
	case EaseOutCubic:
		return "EaseOutCubic"
	case EaseInOutCubic:
		return "EaseInOutCubic"
	case EaseInOutQuad:
		return "EaseInOutQuad"
	case EaseOutCirc:
		return "EaseOutCirc"
	case EaseOutBack:
		return "EaseOutBack"
	case LinearToEaseOut:
		return "LinearToEaseOut"
	case Decelerate:
		return "Decelerate"
	case Smoothstep:
		return "Smoothstep"
	case Smootherstep:
		return "Smootherstep"
	default:
		return "Kind(" + strconv.Itoa(int(k)) + ")"
	}
}

// Easing returns the ui.Easing function for k (falling back to Linear for
// unknown values).
func (k Kind) Easing() ui.Easing {
	switch k {
	case Linear:
		return ui.Linear
	case Ease:
		return easeFunc
	case EaseIn:
		return easeInFunc
	case EaseOut:
		return easeOutFunc
	case EaseInOut:
		return easeInOutFunc
	case EaseInCubic:
		return easeInCubicFunc
	case EaseOutCubic:
		return easeOutCubicFunc
	case EaseInOutCubic:
		return easeInOutCubicFunc
	case EaseInOutQuad:
		return easeInOutQuadFunc
	case EaseOutCirc:
		return easeOutCircFunc
	case EaseOutBack:
		return easeOutBackFunc
	case LinearToEaseOut:
		return linearToEaseOutFunc
	case Decelerate:
		return decelerate
	case Smoothstep:
		return smoothstep
	case Smootherstep:
		return smootherstep
	default:
		return ui.Linear
	}
}

// Eval evaluates k at normalized time t (clamped to [0, 1]).
func (k Kind) Eval(t float32) float32 {
	return Eval(k.Easing(), t)
}

// Animation builds a timed ui.Animation using duration d and curve k.
func (k Kind) Animation(d time.Duration) ui.Animation {
	return ui.Animation{Duration: d, Ease: k.Easing()}
}

// NonMotionAnimation builds a timed ui.Animation that remains smooth under
// ReduceMotion (suitable for opacity, color, or scrim fades).
func (k Kind) NonMotionAnimation(d time.Duration) ui.Animation {
	return ui.Animation{Duration: d, Ease: k.Easing(), NonMotion: true}
}

// Flipped returns the time-reversed mirror of k: 1 - k(1 - t).
func (k Kind) Flipped() ui.Easing {
	return Flipped(k.Easing())
}

// Interval restricts k to the sub-interval [begin, end] of [0, 1].
func (k Kind) Interval(begin, end float32) ui.Easing {
	return Interval(begin, end, k.Easing())
}

// Eval evaluates ease at normalized time t clamped to [0, 1]. A nil ease
// evaluates as Linear.
func Eval(ease ui.Easing, t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	if ease == nil {
		return t
	}
	return ease(t)
}

// CubicBezier constructs a custom cubic Bézier easing matching CSS
// cubic-bezier(x1, y1, x2, y2) and Flutter Cubic(x1, y1, x2, y2).
func CubicBezier(x1, y1, x2, y2 float32) ui.Easing {
	return ui.CubicBezier(x1, y1, x2, y2)
}

// BackOut returns the parametric overshoot curve from liquid_glass_widgets's
// _BackOutCurve: (t-1)^2 * ((a+1)*(t-1) + a) + 1. Larger amplitude produces a
// stronger overshoot past 1.0 before settling at 1.0.
func BackOut(amplitude float32) ui.Easing {
	return func(t float32) float32 {
		if t <= 0 {
			return 0
		}
		if t >= 1 {
			return 1
		}
		s := t - 1
		return s*s*((amplitude+1)*s+amplitude) + 1
	}
}

// Flipped returns the mirrored curve 1 - ease(1 - t), matching Flutter's
// Curve.flipped (used for symmetric reverse animations).
func Flipped(ease ui.Easing) ui.Easing {
	if ease == nil {
		return ui.Linear
	}
	return func(t float32) float32 {
		if t <= 0 {
			return 0
		}
		if t >= 1 {
			return 1
		}
		return 1 - ease(1-t)
	}
}

// Interval maps normalized time t onto [begin, end] and evaluates ease within
// that window, returning 0 before begin and 1 after end (matching Flutter's
// Interval(begin, end, curve: ...)).
func Interval(begin, end float32, ease ui.Easing) ui.Easing {
	return func(t float32) float32 {
		if t <= begin {
			return 0
		}
		if t >= end || end <= begin {
			return 1
		}
		u := (t - begin) / (end - begin)
		if ease == nil {
			return u
		}
		return ease(u)
	}
}

func decelerate(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	inv := 1 - t
	return 1 - inv*inv
}

func smoothstep(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

func smootherstep(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	t3 := float64(t) * float64(t) * float64(t)
	return float32(math.Min(1, math.Max(0, t3*(float64(t)*(float64(t)*6-15)+10))))
}
