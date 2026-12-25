// Package feedback defines GoGlass's application-configurable motion and hover
// feedback intensity policy. Components accept an optional feedback.Source
// (typically backed by a *ui.Signal[feedback.Policy]) so windows, regions, and
// individual controls can tune decorative hover and press feedback at runtime
// without altering business semantics, hit areas, or accessibility.
package feedback

import "github.com/egoist/mygo/ui"

// Level selects the decorative feedback intensity of a channel.
type Level uint8

const (
	// Auto inherits from a parent policy or falls back to the component default.
	Auto Level = iota
	// None disables decorative feedback on the channel.
	None
	// Weak limits feedback to subtle ink, icon, or underline changes.
	Weak
	// Medium enables surface tinting, border brightening, or subtle local glow.
	Medium
	// Strong enables full tactile swell, elastic deformation, and pointer light.
	Strong
)

func (l Level) String() string {
	switch l {
	case Auto:
		return "auto"
	case None:
		return "none"
	case Weak:
		return "weak"
	case Medium:
		return "medium"
	case Strong:
		return "strong"
	default:
		return "auto"
	}
}

// Policy configures hover feedback and non-hover decorative accent intensity
// independently. Zero-value fields inherit via Auto.
type Policy struct {
	Hover  Level
	Accent Level
}

// Common preset policies for quick application-level or per-control tuning.
var (
	// Off disables all decorative hover and accent animations while preserving
	// functional state, focus rings, hit targets, and accessibility.
	Off = Policy{Hover: None, Accent: None}
	// Subtle limits hover to ink/underline cues and keeps accents gentle (35%).
	Subtle = Policy{Hover: Weak, Accent: Weak}
	// Balanced uses medium hover washes and moderate accents (65%).
	Balanced = Policy{Hover: Medium, Accent: Medium}
	// Full enables strong hover swell/light and full accent physics (100%).
	Full = Policy{Hover: Strong, Accent: Strong}
)

// Source returns the current Policy inside a reactive scope (such as
// signal.Get or feedback.With).
type Source func() Policy

// Static wraps a constant Policy as a Source.
func Static(p Policy) Source {
	return func() Policy { return p }
}

// Toggle builds a reactive Source controlled by an animation on/off switch:
// when enabled() is true it returns on (defaulting to Full when zero), and
// when false it returns Off.
func Toggle(enabled func() bool, on Policy) Source {
	if on == (Policy{}) {
		on = Full
	}
	return func() Policy {
		if enabled != nil && !enabled() {
			return Off
		}
		return on
	}
}

// Read safely invokes src, returning the zero Policy when src is nil.
func Read(src Source) Policy {
	if src == nil {
		return Policy{}
	}
	return src()
}

func chooseLevel(value, fallback Level) Level {
	if value < None || value > Strong {
		return fallback
	}
	return value
}

// With merges local non-Auto overrides on top of parent. Passing a nil parent
// creates a standalone static Source from local.
func With(parent Source, local Policy) Source {
	return func() Policy {
		var p Policy
		if parent != nil {
			p = parent()
		}
		return Policy{
			Hover:  chooseLevel(local.Hover, p.Hover),
			Accent: chooseLevel(local.Accent, p.Accent),
		}
	}
}

// Result is the resolved effective feedback for one component region under the
// current policy, region ceiling, availability, and system preferences.
type Result struct {
	Hover  Level
	Gain   float32
	Static bool
}

var accentGains = [...]float32{0, 0, 0.35, 0.65, 1}

// Resolve computes effective hover level, decorative accent gain (0..1), and
// whether decorative hover must stay static under system accessibility settings.
func Resolve(p Policy, normal, ceiling Level, allowed bool, prefs ui.Preferences) Result {
	level := chooseLevel(p.Hover, chooseLevel(normal, None))
	level = min(level, chooseLevel(ceiling, None))
	if !allowed {
		level = None
	}
	gain := accentGains[chooseLevel(p.Accent, Strong)]
	if prefs.ReduceMotion {
		gain = 0
	}
	static := prefs.ReduceMotion || prefs.HighContrast || prefs.ReduceTransparency
	if static {
		level = min(level, Weak)
	}
	return Result{Hover: level, Gain: gain, Static: static}
}
