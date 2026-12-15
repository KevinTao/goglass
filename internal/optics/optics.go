// Package optics holds shared optical math, tone tables, dispersion rules,
// and Kage shader snippets reused across liquid.Material, liquid.Morph, and
// internal/callout without creating import cycles.
package optics

import "math"

// FrostBlur is the standard Regular Liquid Glass backdrop blur radius in DIPs.
const FrostBlur float32 = 7.33

// Tone holds the calibrated per-channel tone curve parameters for a given
// glass style (Clear vs Regular) and appearance (light vs dark).
type Tone struct {
	A, B, Q, Chroma, Weight  float32
	ShadowLift, Rolloff      float32
	TintWeight               float32
	TintSlope, TintIntercept float32
	Body                     float32
}

// ToneFor returns the reference's calibrated tone parameters for style and
// appearance.
func ToneFor(clear, dark bool) Tone {
	if !clear {
		if dark {
			return Tone{A: 0.105, B: 0.83, Q: -0.2091, Chroma: 1.0648, Weight: 0.9, Body: 0.78}
		}
		return Tone{A: 0.36, B: 0.67, Q: -0.1113, Chroma: 1.1031, Weight: 0.8, Body: 0.78}
	}
	t := Tone{Body: 0.68}
	if dark {
		t.ShadowLift, t.Rolloff = 0.15, 0.2
		t.TintWeight, t.TintSlope, t.TintIntercept = 0.14, 0.38, 0.2
	} else {
		t.ShadowLift = 0.18
		t.TintWeight, t.TintSlope, t.TintIntercept = 0.06, 0.78, 0.26
	}
	return t
}

// BaseRim returns the unboosted specular rim and side-shade coefficients for a
// glass surface.
func BaseRim(specular, dark bool) (rim, shade float32) {
	if !specular {
		return 0, 0
	}
	if dark {
		return 0.36, 0.24
	}
	return 0.55, 0.30
}

// ResolveDispersion resolves a requested Dispersion field into its effective
// [0, 1] strength and a human-readable source/limit reason.
//   - requested < 0: explicitly disabled (0)
//   - requested == 0: calibrated default (0.40 for Clear, 0.32 for Regular)
//   - requested > 1: clamped to 1
func ResolveDispersion(requested float32, clear bool) (float32, string) {
	switch {
	case requested < 0:
		return 0, "disabled (<0)"
	case requested == 0:
		if clear {
			return 0.40, "default (clear)"
		}
		return 0.32, "default (regular)"
	case requested > 1:
		return 1, "clamped to 1.0"
	default:
		return requested, "requested"
	}
}

// ResolveLight returns the unit light vector (lx, ly) for the given LightAngle
// in degrees and Fresnel strength. When angleDeg is zero, Fresnel==0 keeps the
// classic vertical top/bottom rim light (0, -1), while Fresnel>0 defaults to
// -135° upper-left.
func ResolveLight(angleDeg, fresnel float32) (lx, ly float32) {
	if angleDeg != 0 {
		rad := float64(angleDeg) * math.Pi / 180
		return float32(math.Cos(rad)), float32(math.Sin(rad))
	}
	if fresnel > 0 {
		rad := -135.0 * math.Pi / 180
		return float32(math.Cos(rad)), float32(math.Sin(rad))
	}
	return 0, -1
}

// KageToneFuncs defines the shared regularTone and clearTone Kage helper
// functions. Shaders including this snippet must declare ToneA, ToneB, ToneQ,
// ToneWeight, ShadowLift, Rolloff, TintWeight, TintSlope, and TintIntercept.
const KageToneFuncs = `
func regularTone(v float) float {
	return clamp(mix(v, ToneA+ToneB*v+ToneQ*v*v, ToneWeight), 0, 1)
}

func clearTone(v float) float {
	tone := v + ShadowLift*pow(max(1-v, 0), 3) - Rolloff*v*v*v
	tinted := TintSlope*v + TintIntercept
	return clamp(mix(tone, tinted, TintWeight), 0, 1)
}
`
