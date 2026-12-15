package liquid

import (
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
	Refraction          float32
	RefractionLimit     string
	Blur                float32
	RequestedDispersion float32
	Dispersion          float32
	DispersionSource    string
	Fresnel             float32
	Magnify             float32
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

	if m.lift > 0 || m.Magnify > 1.001 {
		res.Lifted = true
		lift := m.lift
		if lift <= 0 {
			lift = 1
		}
		bezel := m.Bezel
		bezelReason := "requested"
		if bezel <= 0 {
			bezel = max(1, 0.16*shortSide)
			bezelReason = "lifted default (16% short side)"
		}
		bezelCap := max(1, 0.18*shortSide)
		if bezel > bezelCap {
			bezel = bezelCap
			bezelReason = "lifted cap (18% short side)"
		}
		refraction := m.Refraction
		refractReason := "requested"
		if refraction <= 0 {
			refraction = max(1, 0.19*shortSide*lift)
			refractReason = "lifted default (19% short side)"
		}
		refractCap := max(1, 0.22*shortSide)
		if refraction > refractCap {
			refraction = refractCap
			refractReason = "lifted cap (22% short side)"
		}
		res.Bezel, res.BezelLimit = bezel, bezelReason
		res.Refraction, res.RefractionLimit = refraction, refractReason
	} else {
		bezel := m.Bezel
		bezelReason := "requested"
		if bezel <= 0 {
			bezel = 16
			bezelReason = "default (16 DIP)"
		}
		bezelCap := max(1, 0.22*shortSide)
		if bezel > bezelCap {
			bezel = bezelCap
			bezelReason = "short-side cap (22%)"
		}
		refraction := m.Refraction
		refractReason := "requested"
		if refraction <= 0 {
			refraction = 36
			refractReason = "default (36 DIP)"
		}
		refractCap := max(1, 0.28*shortSide)
		if refraction > refractCap {
			refraction = refractCap
			refractReason = "short-side cap (28%)"
		}
		res.Bezel, res.BezelLimit = bezel, bezelReason
		res.Refraction, res.RefractionLimit = refraction, refractReason
	}

	tone := optics.ToneFor(m.Style == Clear, dark)
	if m.lift > 0 {
		keep := max(1-m.lift, 0)
		tone.ShadowLift *= keep
		tone.Rolloff *= keep
		tone.TintWeight *= keep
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
		liftBoost := float32(0.16)
		if dark {
			liftBoost = 0.14
		}
		rim = min(rim+liftBoost*m.lift, 1)
	}

	adaptiveRim := m.AdaptiveRim
	nestedLift := float32(0)
	blur := float32(0)
	if m.Style == Regular {
		blur = frostBlur
	}
	if m.Nested {
		res.Bezel = max(4, res.Bezel*0.72)
		res.BezelLimit += " -> nested 0.72x"
		res.Refraction = max(4, res.Refraction*0.65)
		res.RefractionLimit += " -> nested 0.65x"
		blur *= 0.68
		if rim > 0 {
			boost := float32(0.12)
			if dark {
				boost = 0.08
			}
			rim = min(rim+boost, 1)
		}
		adaptiveRim = true
		nestedLift = 0.045
		if dark {
			nestedLift = 0.055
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
	lx, ly := optics.ResolveLight(m.LightAngle, fresnel)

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
