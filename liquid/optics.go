package liquid

import (
	"math"

	"github.com/kevintao/goglass/internal/optics"
)

// ResolvedOptics records both the requested and final effective optical
// parameters for a Liquid Glass surface at a given size and appearance, along
// with human-readable reasons whenever a value was defaulted or clamped.
type ResolvedOptics struct {
	RequestedBezel      float32
	Bezel               float32
	BezelLimit          string
	RequestedRefraction float32
	// For aspheric profiles, Refraction reports the central wavelength's
	// displacement at the rim, before the uniform magnification.
	Refraction          float32
	EdgeThickness       float32
	RefractionLimit     string
	Blur                float32
	RequestedDispersion float32
	Dispersion          float32
	DispersionSource    string
	Fresnel             float32
	Magnify             float32
	OpticalGap          float32
	Rim                 float32
	Shade               float32
	LightX, LightY      float32
	AdaptiveRim         bool
	NestedLift          float32
	Lifted              bool
	DelegatesToMaterial bool

	tone      optics.Tone
	tint      [4]float32
	specTint  [4]float32
	smoothing float32
}

// WithBackdropBlur sets the resting Regular pane's blur radius in DIPs.
// Zero removes the frost. Negative or non-finite values restore the default.
// Clear and lifted glass remain unblurred.
func (m Material) WithBackdropBlur(dips float32) Material {
	m.blurSet = dips >= 0 && !math.IsInf(float64(dips), 0)
	if m.blurSet {
		m.blur = dips
	} else {
		m.blur = 0
	}
	return m
}

// Frost is applied only below the content. Its radius follows the weight of
// the resting pane, so the overlay never blurs labels as it fades away.
func (m Material) backdropBlur() float32 {
	if m.Style != Regular || m.lift > 0 {
		return 0
	}
	blur := frostBlur
	if m.blurSet {
		blur = m.blur
	}
	blur *= 1 - m.fade
	if m.Nested {
		blur *= .68
	}
	return blur
}

// ResolveOptics resolves the final optical parameters for m at box size (w, h)
// and theme brightness dark. Both Material.paintLens and diagnostic panels read
// this single source of truth so displayed values match rendered pixels.
func (m Material) ResolveOptics(w, h float32, dark bool) ResolvedOptics {
	shortSide := min(w, h)
	res := ResolvedOptics{
		RequestedBezel:      m.Bezel,
		RequestedRefraction: m.Refraction,
		RequestedDispersion: m.Dispersion,
		smoothing:           m.smoothing(),
	}
	if shortSide <= 0 {
		res.BezelLimit = "empty box"
		res.RefractionLimit = "empty box"
		return res
	}

	restBezel := m.Bezel
	restBezelReason := "requested"
	if restBezel <= 0 {
		restBezel = 16
		restBezelReason = "default (16 DIP)"
	}
	if cap := max(1, 0.22*shortSide); restBezel > cap {
		restBezel = cap
		restBezelReason = "short-side cap (22%)"
	}
	restRefract := m.Refraction
	restRefractReason := "requested"
	if restRefract <= 0 {
		restRefract = 36
		restRefractReason = "default (36 DIP)"
	}
	if cap := max(1, 0.28*shortSide); restRefract > cap {
		restRefract = cap
		restRefractReason = "short-side cap (28%)"
	}

	switch {
	case m.lift > 0:
		res.Lifted = true
		lift := m.lift

		liftedBezel := max(1, 0.14*shortSide)
		bezelReason := "lifted default (14% short side)"
		if cap := max(1, 0.16*shortSide); liftedBezel > cap {
			liftedBezel = cap
			bezelReason = "lifted cap (16% short side)"
		}
		liftedRefract := max(1, 0.26*shortSide)
		refractReason := "lifted default (26% short side)"
		if cap := max(1, 0.28*shortSide); liftedRefract > cap {
			liftedRefract = cap
			refractReason = "lifted cap (28% short side)"
		}
		if m.liftBezel > 0 {
			liftedBezel = max(1, min(m.liftBezel, .22)*shortSide)
			bezelReason = "custom lift (up to 22% short side)"
		}
		if m.liftRefraction > 0 {
			liftedRefract = max(1, min(m.liftRefraction, .28)*shortSide)
			refractReason = "custom lift (up to 28% short side)"
		}
		// Blend continuously from resting bezel/refraction (lift=0) to lifted
		// lens proportions (lift=1) so the handoff back to the resting pane
		// at the end of a bloom/slide animation has zero optical discontinuity.
		res.Bezel = restBezel + (liftedBezel-restBezel)*lift
		res.BezelLimit = bezelReason
		res.Refraction = restRefract + (liftedRefract-restRefract)*lift
		res.RefractionLimit = refractReason
	case m.Magnify > 1.001:
		// Magnification alone is not a lift animation. Keep explicit optics.
		res.Lifted = true
		res.Bezel, res.BezelLimit = m.Bezel, "requested"
		res.Refraction, res.RefractionLimit = m.Refraction, "requested"
		if res.Bezel <= 0 {
			res.Bezel, res.BezelLimit = max(1, 0.16*shortSide), "lifted default (16% short side)"
		}
		if res.Refraction <= 0 {
			res.Refraction, res.RefractionLimit = max(1, 0.19*shortSide), "lifted default (19% short side)"
		}
		if cap := max(1, 0.18*shortSide); res.Bezel > cap {
			res.Bezel, res.BezelLimit = cap, "lifted cap (18% short side)"
		}
		if cap := max(1, 0.22*shortSide); res.Refraction > cap {
			res.Refraction, res.RefractionLimit = cap, "lifted cap (22% short side)"
		}
	default:
		res.Bezel, res.BezelLimit = restBezel, restBezelReason
		res.Refraction, res.RefractionLimit = restRefract, restRefractReason
	}

	tone := optics.ToneFor(m.Style == Clear, dark)
	keep := max(1-m.lift, 0)
	if m.lift > 0 {
		clearTone := optics.ToneFor(true, dark)
		tone.ShadowLift = (tone.ShadowLift + (clearTone.ShadowLift-tone.ShadowLift)*m.lift) * keep
		tone.Rolloff = (tone.Rolloff + (clearTone.Rolloff-tone.Rolloff)*m.lift) * keep
		tone.TintWeight = (tone.TintWeight + (clearTone.TintWeight-tone.TintWeight)*m.lift) * keep
		tone.Body = (tone.Body + (clearTone.Body-tone.Body)*m.lift) * (1 - 0.68*m.lift)
	}
	res.tone = tone

	rim, shade := m.baseRim(dark)
	if rim > 0 && m.hover > 0 {
		hoverBoost := float32(0.18)
		if dark {
			hoverBoost = 0.12
		}
		rim = min(rim+hoverBoost*m.hover, 1)
	}
	if rim > 0 && m.lift > 0 {
		liftBoost := float32(0.22)
		if dark {
			liftBoost = 0.18
		}
		rim = min(rim+liftBoost*m.lift, 1)
	}

	adaptiveRim := m.AdaptiveRim
	nestedLift := float32(0)
	blur := m.backdropBlur()
	if m.Nested {
		bezelScale := 1 - 0.28*keep
		refractScale := 1 - 0.35*keep
		res.Bezel = max(4, res.Bezel*bezelScale)
		res.BezelLimit += " -> nested 0.72x"
		res.Refraction = max(4, res.Refraction*refractScale)
		res.RefractionLimit += " -> nested 0.65x"
		// Secondary glass should not compete with the enclosing panel.
		// Return to full strength as the pane lifts out of its parent.
		rim *= 1 - .65*keep
		adaptiveRim = true
		nestedLift = 0.045 * keep
		if dark {
			nestedLift = 0.055 * keep
		}
	}

	res.Rim, res.Shade = rim, shade
	res.AdaptiveRim = adaptiveRim
	res.NestedLift = nestedLift
	res.Blur = blur

	tint := [4]float32{
		float32(m.Tint.R) / 255, float32(m.Tint.G) / 255,
		float32(m.Tint.B) / 255, float32(m.Tint.A) / 255,
	}
	if tint[3] > 0 {
		tint[3] = min(tint[3]*(1+0.1*m.hover), 1)
	}
	res.tint = tint

	fresnel := min(max(m.Fresnel, 0), 1)
	dispersion, dispReason := optics.ResolveDispersion(m.Dispersion, m.Style == Clear)
	lx, ly := optics.ResolveLight(m.LightAngle)

	res.Fresnel = fresnel
	res.Dispersion = dispersion
	res.DispersionSource = dispReason
	res.LightX, res.LightY = lx, ly
	res.specTint = [4]float32{
		float32(m.SpecularTint.R) / 255, float32(m.SpecularTint.G) / 255,
		float32(m.SpecularTint.B) / 255, float32(m.SpecularTint.A) / 255,
	}
	magnify := m.Magnify
	if magnify <= 0 {
		magnify = 1
	}
	res.Magnify = magnify
	// Limit the additional travel independently of the material's bezel.
	res.OpticalGap = min(max(m.OpticalGap, 0), shortSide*.25)
	if m.BezelProfile.aspheric() {
		// The thin strip keeps the tray line in view. Both profiles limit
		// edge thickness to avoid folding foreground ink into the rim.
		slope := 2.0
		res.EdgeThickness = .55 * min(shortSide, 32)
		if m.BezelProfile == BezelAsphericThin {
			slope = 1
			res.EdgeThickness = min(.14*shortSide, 17.6)
		}
		// Green ray at the rim, using the same slope and index as rayOffset.
		exitSin := 1.25 * slope / (math.Sqrt(1+1.25*(1+slope*slope)) + 1)
		res.Refraction = res.EdgeThickness*float32(exitSin/math.Sqrt(2.25-exitSin*exitSin)) +
			res.OpticalGap*float32(exitSin/math.Sqrt(1-exitSin*exitSin))
		res.RefractionLimit = "aspheric rim (Snell's law)"
	}
	return res
}

// ResolveOptics resolves the effective optical parameters for Morph m. When
// m is fully separated it delegates to Material.ResolveOptics; while joined it
// shares Material's base geometry, tone, blur and rim rules and records the
// bridge-attenuated Morph dispersion.
func (m Morph) ResolveOptics(dark bool) ResolvedOptics {
	merge := max(m.Merge, 0)
	anchorAlpha := clamp01(m.AnchorAlpha)
	hasFrom := m.From.W > 0 && m.From.H > 0 && (merge > 0.25 || (!m.ExcludeAnchor && anchorAlpha > 0.01) || (m.ExcludeAnchor && rectsOverlap(m.From, m.To)))
	if !hasFrom {
		res := m.Material.ResolveOptics(m.To.W, m.To.H, dark)
		res.DelegatesToMaterial = true
		return res
	}
	// Morph shares Material's base geometry, tone, blur and rim rules, while
	// keeping its own bridge-attenuated dispersion and vertical base light.
	baseMat := m.Material
	baseMat.Nested = false
	baseMat.lift = 0
	baseMat.Magnify = 0
	baseMat.OpticalGap = 0
	baseMat.Fresnel = 0
	baseMat.LightAngle = 0
	res := baseMat.ResolveOptics(m.To.W, m.To.H, dark)
	res.RequestedDispersion = m.Dispersion
	if m.Dispersion <= 0 {
		res.Dispersion = 0
		res.DispersionSource = "morph disabled (<=0)"
	} else {
		res.Dispersion = m.Dispersion * clamp01(merge/12)
		res.DispersionSource = "morph bridge scaled (merge/12)"
	}
	return res
}
