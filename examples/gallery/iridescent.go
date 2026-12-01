package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/theme"
	"github.com/kevintao/goglass/components/toggle"
)

// iconSparkle is the 4-point star icon shown in the hero 3D Glass Card.
var iconSparkle = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor"><path d="M12 2C12.9 7.6 16.4 11.1 22 12C16.4 12.9 12.9 16.4 12 22C11.1 16.4 7.6 12.9 2 12C7.6 11.1 11.1 7.6 12 2Z"/></svg>`))

// iridescentState holds interactive tuning parameters for the 3D Glass Lab page.
type iridescentState struct {
	blur         float64 // backdrop blur sigma in DIPs (default 18)
	refraction   float64 // bezel lens displacement in DIPs (default 34)
	dispersion   float64 // RGB chromatic aberration split 0..1 (default 0.35)
	iridescence  float64 // iridescent rim & glow intensity 0..1 (default 0.92)
	innerGlow    float64 // inward glow intensity 0..1 (default 0.72)
	outerGlow    float64 // outward bloom intensity 0..1 (default 0.78)
	lightAngle   float64 // light phase angle in degrees (default -38)
	tilt3D       bool    // apply 3D perspective tilt to hero card
	pointerLight bool    // let mouse position drive light angle & tilt
	pointerX     float32 // normalized -1..1
	pointerY     float32 // normalized -1..1
	hasPointer   bool
}

func newIridescentState() iridescentState {
	return iridescentState{
		blur:         18,
		refraction:   34,
		dispersion:   0.35,
		iridescence:  0.92,
		innerGlow:    0.72,
		outerGlow:    0.78,
		lightAngle:   -38,
		tilt3D:       true,
		pointerLight: true,
	}
}

// iridescentMaterial is an experimental ui.Material that renders 3D iridescent
// glassmorphism: heavy frosted blur, chromatic-dispersion bezel refraction,
// multi-color iridescent rim with specular hotspots, soft inner glow, double
// 3D bevel highlight, diagonal surface sheen, and colored outer bloom.
type iridescentMaterial struct {
	Blur        float32 // BackdropBlur sigma in DIPs
	Bezel       float32 // lens bezel width in DIPs
	Refraction  float32 // max inward displacement in DIPs
	Dispersion  float32 // RGB chromatic split factor (0..1)
	Iridescence float32 // iridescent color strength (0..1)
	InnerGlow   float32 // inner glow strength (0..1)
	OuterGlow   float32 // outer bloom strength (0..1)
	FillAlpha   float32 // translucent white glass fill (0..0.4)
	LightAngle  float32 // light & spectrum rotation in radians
	Sheen       float32 // diagonal glass face reflection (0..1)
	BevelDouble float32 // secondary inner bevel line strength (0..1)
	Pad         float32 // outer quad expansion for bloom in DIPs
}

func (m iridescentMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	shortSide := min(box.W, box.H)
	bezel := m.Bezel
	if bezel <= 0 {
		bezel = 24
	}
	bezel = min(bezel, max(1, 0.28*shortSide))
	refraction := min(max(m.Refraction, 0), max(1, 0.30*shortSide))
	pad := m.Pad
	if pad <= 0 && m.OuterGlow > 0.01 {
		pad = 26
	}
	outer := ui.Rect{
		X: box.X - pad,
		Y: box.Y - pad,
		W: box.W + 2*pad,
		H: box.H + 2*pad,
	}
	fitted := corner.FitRadii(box.W, box.H, radii)
	iridescentGlassShader.Draw(p, outer, shader.Options{
		BackdropBlur: max(m.Blur, 0),
		Uniforms: map[string]any{
			"Pad":         pad,
			"Bezel":       bezel,
			"DepthInv":    1 / bezel,
			"Refraction":  refraction,
			"Dispersion":  m.Dispersion,
			"Radii":       fitted,
			"Smoothing":   float32(corner.DefaultSmoothing),
			"Iridescence": m.Iridescence,
			"InnerGlow":   m.InnerGlow,
			"OuterGlow":   m.OuterGlow,
			"FillAlpha":   m.FillAlpha,
			"LightAngle":  m.LightAngle,
			"Sheen":       m.Sheen,
			"BevelDouble": m.BevelDouble,
		},
	})
}

// iridescentGlassShader implements the 3D iridescent glass optical pipeline in
// a single Kage fragment pass:
//   - Outer bloom (d > 0) with semi-additive premultiplied glow
//   - Continuous-corner (squircle) SDF
//   - Chromatic-dispersion bezel refraction (R/G/B offset sampling)
//   - Translucent glass body fill + diagonal surface sheen
//   - Cyclic 5-stop iridescent spectrum + backdrop color pickup
//   - Soft exponential inner glow + double 3D bevel + specular rim hotspots
var iridescentGlassShader = shader.MustCompile(`package main

var Pad float
var Bezel float
var DepthInv float
var Refraction float
var Dispersion float
var Radii vec4
var Smoothing float
var Iridescence float
var InnerGlow float
var OuterGlow float
var FillAlpha float
var LightAngle float
var Sheen float
var BevelDouble float

const squircle = 0.8125
const halfPi = 1.5707963
const twoPi = 6.2831853

func transition(s, psi float) vec2 {
	pa := halfPi - 0.7853982*s
	span := halfPi + atan(s) - pa
	if s < 0.001 || psi <= pa {
		return vec2(1, 0)
	}
	u := clamp((psi-pa)/span, 0, 1)
	root := sqrt(1 + s*s)
	m1 := s * root * span
	s2 := s * s
	k1 := s2 * (-0.76417 + s*(0.00658+s*(1.63745-0.77474*s)))
	k2 := s2 * (0.29963 + s*(-0.15395+s*(0.60184+0.57503*s)))
	u2 := u * u
	v := 1 - u
	hermite := (2*u2*u - 3*u2 + 1) + (3*u2-2*u2*u)*root + (u2*u-u2)*m1
	dHermite := (6*u2 - 6*u) + (6*u-6*u2)*root + (3*u2-2*u)*m1
	bump := u2 * v * v
	dBump := 2*u*v*v - 2*u2*v
	value := hermite + k1*bump + k2*bump*u
	slope := dHermite + k1*dBump + k2*(dBump*u+bump)
	return vec2(value, slope/span)
}

func shapeField(rel, h vec2, radii vec4, smoothing, bezel float) vec3 {
	splitLeft := h.y * (2*radii.x/max(radii.x+radii.w, 0.001) - 1)
	splitRight := h.y * (2*radii.y/max(radii.y+radii.z, 0.001) - 1)
	splitY := splitRight
	if rel.x < 0 {
		splitY = splitLeft
	}
	top := rel.y < splitY

	splitTop := h.x * (2*radii.x/max(radii.x+radii.y, 0.001) - 1)
	splitBottom := h.x * (2*radii.w/max(radii.w+radii.z, 0.001) - 1)
	splitX := splitBottom
	if top {
		splitX = splitTop
	}
	left := rel.x < splitX

	r := radii.z
	if left {
		if top {
			r = radii.x
		} else {
			r = radii.w
		}
	} else if top {
		r = radii.y
	}

	shareY := h.y - splitRight
	if left {
		if top {
			shareY = splitLeft + h.y
		} else {
			shareY = h.y - splitLeft
		}
	} else if top {
		shareY = splitRight + h.y
	}

	shareX := h.x - splitBottom
	if top {
		if left {
			shareX = splitTop + h.x
		} else {
			shareX = h.x - splitTop
		}
	} else if left {
		shareX = splitBottom + h.x
	}

	r = min(r, min(shareX, shareY))
	most := squircle * clamp(smoothing, 0, 1)
	sTop := float(0)
	sSide := float(0)
	if r > 0.001 {
		sTop = clamp(shareX/r-1, 0, most)
		sSide = clamp(shareY/r-1, 0, most)
	}

	side := vec2(1, 1)
	if left {
		side.x = -1
	}
	if top {
		side.y = -1
	}
	q := rel*side - (h - vec2(r))
	edge := max(q.x, q.y) - r
	span := length(q)
	phi := atan2(q.y, q.x)
	if r > 0.001 && span > 0.0001 && phi >= -atan(sSide) && phi <= halfPi+atan(sTop) {
		u := q / span
		var shape vec2
		if phi > 0.7853982 {
			shape = transition(sTop, phi)
		} else {
			shape = transition(sSide, halfPi-phi) * vec2(1, -1)
		}
		rho := r * shape.x
		slope := shape.y / shape.x
		stretch := sqrt(1 + slope*slope)
		n := (u - slope*vec2(-u.y, u.x)) / stretch * side
		return vec3(n.x, n.y, max((span-rho)/stretch, edge))
	}
	var n vec2
	if max(q.x, q.y) > 0 {
		if q.x > q.y {
			n = vec2(1, 0) * side
		} else {
			n = vec2(0, 1) * side
		}
	} else {
		w := exp((q - vec2(max(q.x, q.y))) / max(bezel*0.35, 1))
		n = normalize(w * side)
	}
	return vec3(n.x, n.y, edge)
}

// iridescentPalette maps a cyclic phase t in [0, 1) to the reference card's
// signature neon-iridescent spectrum: ice cyan -> electric violet -> orchid
// magenta -> warm coral gold -> ice cyan.
func iridescentPalette(t float) vec3 {
	u := fract(t)
	c0 := vec3(0.35, 0.86, 1.00) // ice cyan (top-left)
	c1 := vec3(0.62, 0.45, 1.00) // electric violet (top)
	c2 := vec3(0.96, 0.46, 0.86) // orchid magenta (top-right)
	c3 := vec3(1.00, 0.66, 0.36) // warm amber-peach (bottom-right)
	c4 := vec3(0.55, 0.72, 1.00) // periwinkle-blue (bottom-left)

	if u < 0.22 {
		return mix(c0, c1, smoothstep(0.0, 0.22, u))
	}
	if u < 0.44 {
		return mix(c1, c2, smoothstep(0.22, 0.44, u))
	}
	if u < 0.68 {
		return mix(c2, c3, smoothstep(0.44, 0.68, u))
	}
	if u < 0.86 {
		return mix(c3, c4, smoothstep(0.68, 0.86, u))
	}
	return mix(c4, c0, smoothstep(0.86, 1.0, u))
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	center := size * 0.5
	cardHalf := max(center-vec2(Pad), vec2(1))
	p := pos - center

	field := shapeField(p, cardHalf, Radii, Smoothing, Bezel)
	d := field.z
	n := field.xy

	// Normalized perimeter angle mapped so top-left starts at cyan, sweeping
	// clockwise through violet, magenta, warm orange-gold, and blue.
	ang := atan2(p.y, p.x)
	phase := (ang+LightAngle)/twoPi + 0.62
	iri := iridescentPalette(phase)

	// Dual diagonal directional lighting (primary top-left, secondary bottom-right)
	// for crisp 3D corner specular peaks.
	l1 := vec2(cos(LightAngle-2.356), sin(LightAngle-2.356))
	l2 := -l1
	f1 := max(dot(n, l1), 0)
	f2 := max(dot(n, l2), 0)
	facing := max(f1, f2*0.92)
	specPeak := pow(facing, 2.4)
	cornerBoost := pow(abs(n.x*n.y)*2.0, 1.4)

	// Antialiased interior coverage.
	alpha := clamp(0.5-d*pixelScale(), 0, 1)

	// --- Outer Glow / Bloom (d > 0) ---
	var outer vec4
	if OuterGlow > 0.001 && d > -1.0 && Pad > 0.5 {
		od := max(d, 0)
		// Soft exponential bloom that fades cleanly to 0 at Pad so there is no
		// hard bounding-box edge.
		fade := clamp(1.0-od/Pad, 0, 1)
		fade = fade * fade
		glow := exp(-od/max(Pad*0.34, 4.0)) * fade * OuterGlow * (0.42 + 0.58*facing)
		bloomCol := mix(iri, vec3(1.0), specPeak*0.35)
		// Semi-additive premultiplied bloom: bright RGB with lighter alpha so
		// it radiates over dark backdrops instead of muddying them.
		outer = vec4(bloomCol*glow*0.85, glow*0.42)
	}

	if alpha <= 0.001 {
		return outer
	}

	// --- Interior Glass (d <= 0) ---
	t := max(-d, 0)
	depth := clamp(t*DepthInv, 0, 1)
	edge := 1.0 - sqrt((2.0-depth)*depth)

	// Chromatic-dispersion refraction near the curved bezel.
	disp := Refraction * edge
	split := Dispersion * 0.28
	qR := p - n*(disp*(1.0+split))
	qG := p - n*disp
	qB := p - n*(disp*(1.0-split))

	sR := backdropSample(qR + center)
	sG := backdropSample(qG + center)
	sB := backdropSample(qB + center)
	bg := vec3(
		sR.r/max(sR.a, 0.0001),
		sG.g/max(sG.a, 0.0001),
		sB.b/max(sB.a, 0.0001),
	)

	// Gentle tonal contrast + slight chroma boost so blurred neon lights glow
	// vividly near the edges while the glass center stays deep and legible.
	lum := dot(bg, vec3(0.2126, 0.7152, 0.0722))
	c := clamp(vec3(lum)+(bg-vec3(lum))*1.22, 0, 1)
	c = c*0.76 + vec3(0.018, 0.020, 0.044)

	// Translucent white glass fill (subtle frosted veil).
	c = mix(c, vec3(0.92, 0.96, 1.0), FillAlpha)

	// Subtle diagonal glass surface sheen (silky reflection across the face).
	if Sheen > 0.001 {
		u := p / max(cardHalf, vec2(1))
		diag := u.x*0.62 + u.y*0.78
		band1 := exp(-pow((diag+0.30)/0.32, 2.0)) * 0.095
		band2 := exp(-pow((diag-0.44)/0.20, 2.0)) * 0.045
		topLift := smoothstep(0.35, -1.0, u.y) * 0.04
		c = c + vec3(0.86, 0.93, 1.0)*(band1+band2+topLift)*Sheen
	}

	// Backdrop color pickup: amplify bright hues behind the edge so the rim
	// harmonizes with the scene behind it.
	bgSat := clamp(vec3(lum)+(bg-vec3(lum))*1.9, 0, 1)
	rimColor := mix(vec3(0.96, 0.98, 1.0), mix(iri, max(iri, bgSat), 0.38), Iridescence)

	// --- Soft Inner Glow (inward from perimeter, ~16-28 DIPs) ---
	if InnerGlow > 0.001 {
		inBand := exp(-t / 14.0)
		inWide := exp(-t / 30.0)
		inWeight := (0.45 + 0.55*facing) * InnerGlow
		// Saturated iridescent inner bleed + crisp white inner highlight near rim.
		c = c + rimColor*(inBand*0.44+inWide*0.14)*inWeight
		c = c + vec3(1.0)*exp(-t/4.5)*0.15*inWeight*(0.35+0.65*specPeak)
	}

	// --- 3D Double Bevel (secondary inner glass-slab edge ~4.5 DIPs in) ---
	if BevelDouble > 0.001 && t < 11.0 {
		bevel2 := exp(-pow((t-4.6)/1.25, 2.0)) * BevelDouble * (0.20 + 0.48*facing + 0.30*cornerBoost)
		c = c + mix(rimColor, vec3(1.0), 0.55)*bevel2*0.52
	}

	// --- Outer Crisp Iridescent Rim + Specular Hotspots ---
	rimWidth := 1.9
	if t < rimWidth+1.5 {
		rimBand := smoothstep(rimWidth+1.2, 0.0, t)
		// Base subtle white border all around + bright iridescent sweep.
		baseBorder := 0.26 + 0.58*Iridescence
		hot := pow(facing, 3.0)*0.95 + cornerBoost*0.48
		rimMix := clamp(rimBand*(baseBorder+hot*0.55), 0, 1)
		edgeCol := mix(rimColor, vec3(1.0), clamp(pow(facing, 2.8)*0.78+cornerBoost*0.28, 0, 1))
		c = mix(c, edgeCol, rimMix)
		// Extra additive sparkle at the very outer 1px edge on bright hotspots.
		c = c + edgeCol*smoothstep(1.2, 0.0, t)*hot*0.56
	}

	c = clamp(c, 0, 1)
	interior := vec4(c, 1.0) * alpha
	return interior + outer*(1.0-alpha)
}
`)

// iridescentLab builds the experimental 3D Glass Lab page in the demo gallery.
func (app *demo) iridescentLab(c *ui.Context, t theme.Theme) {
	st := &app.iridescent

	var labMat iridescentMaterial
	// Hero neon stage replicating the reference image's dark ambient lights and
	// 3D iridescent glass cards.
	section(c, t, app.note(t), "Iridescent Stage", "Kage shader: frost blur, RGB bezel dispersion, iridescent rim, inner glow & outer bloom. Move pointer to shift light.", func() {
		stage := ui.Column(c).FillWidth().MinHeight(390).Radius(20).Clip().
			Background(ui.Hex("#070811")).
			Draw(func(p *ui.Painter, r ui.Rect) {
				drawNeonStageBackdrop(p, r)
			})

		// Track pointer position inside the stage for interactive lighting.
		if st.pointerLight {
			if px, py, ok := stage.PointerPosition(); ok {
				b := stage.LayoutBounds()
				if b.W > 0 && b.H > 0 {
					st.pointerX = clampF32((px/b.W)*2-1, -1, 1)
					st.pointerY = clampF32((py/b.H)*2-1, -1, 1)
					st.hasPointer = true
				}
			}
		}

		angleRad := float32(st.lightAngle * math.Pi / 180)
		if st.pointerLight && st.hasPointer {
			angleRad = float32(math.Atan2(float64(st.pointerY), float64(st.pointerX)))
		}

		mat := iridescentMaterial{
			Blur:        float32(st.blur),
			Bezel:       24,
			Refraction:  float32(st.refraction),
			Dispersion:  float32(st.dispersion),
			Iridescence: float32(st.iridescence),
			InnerGlow:   float32(st.innerGlow),
			OuterGlow:   float32(st.outerGlow),
			FillAlpha:   0.075,
			LightAngle:  angleRad,
			Sheen:       0.85,
			BevelDouble: 0.90,
			Pad:         26,
		}
		labMat = mat

		stage.Padding(34, 32).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Row(c).Wrap().Gap(36).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				// 1. Hero 3D Glass Card (matching the reference poster).
				app.iridescentHeroCard(c, mat, st)

				// 2. Flat UI card preview (like Step 5 "Highlights" in the reference)
				// showing how the same lighting reads on a flat non-tilted card.
				app.iridescentFlatPreview(c, mat)
			})
		})
	})

	// Cyberpunk glass analytics dashboard with self-contained neon linechart.
	app.cyberAnalyticsShowcase(c, t, labMat)

	// Interactive lighting controls so every optical layer can be tuned live.
	section(c, t, app.note(t), "Lighting Controls", "Tune each optical layer in real time or reset to the reference preset.", func() {
		app.card(c,
			card.Title("Optical Parameters"),
			card.Action(func() {
				if app.button(c, "Reset Preset", button.Secondary, button.SM).Clicked() {
					*st = newIridescentState()
				}
			}),
			card.Content(func() {
				ui.Column(c).Gap(16).Children(func() {
					ui.Row(c).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
						toggle.New(c, &st.tilt3D, toggle.Label("3D Perspective Tilt"), toggle.SM)
						toggle.New(c, &st.pointerLight, toggle.Label("Pointer-Driven Light"), toggle.SM)
					})
					ui.Row(c).Wrap().Gap(20).AlignItems(ui.Start).Children(func() {
						labSlider(c, t, app.note(t), "Background Blur", &st.blur, 0, 30, 1, fmt.Sprintf("%.0f px", st.blur))
						labSlider(c, t, app.note(t), "Bezel Refraction", &st.refraction, 0, 56, 1, fmt.Sprintf("%.0f DIP", st.refraction))
						labSlider(c, t, app.note(t), "RGB Dispersion", &st.dispersion, 0, 1, 0.05, fmt.Sprintf("%.0f%%", st.dispersion*100))
						labSlider(c, t, app.note(t), "Iridescent Rim", &st.iridescence, 0, 1, 0.05, fmt.Sprintf("%.0f%%", st.iridescence*100))
						labSlider(c, t, app.note(t), "Inner Glow", &st.innerGlow, 0, 1.4, 0.05, fmt.Sprintf("%.0f%%", st.innerGlow*100))
						labSlider(c, t, app.note(t), "Outer Bloom", &st.outerGlow, 0, 1.4, 0.05, fmt.Sprintf("%.0f%%", st.outerGlow*100))
						labSlider(c, t, app.note(t), "Light Angle", &st.lightAngle, -180, 180, 1, fmt.Sprintf("%.0f°", st.lightAngle))
					})
				})
			}),
		)
	})
}

func (app *demo) iridescentHeroCard(c *ui.Context, mat iridescentMaterial, st *iridescentState) {
	el := ui.Column(c).Width(286).Height(296).Radius(28).
		Material(mat).
		Shadow(0, 22, 44, -6, ui.RGBA(0, 0, 0, 0.55)).
		Padding(22, 24, 20, 24).
		Justify(ui.SpaceBetween)

	if st.tilt3D {
		rx := float32(7)
		ry := float32(-9)
		if st.pointerLight && st.hasPointer {
			rx = -st.pointerY * 10
			ry = st.pointerX * 12
		}
		el.Perspective(900).RotateX(rx).RotateY(ry)
	}

	// Decorative translucent sine wave near the bottom of the card, like the reference.
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		var wave ui.Path
		baseY := r.Y + r.H*0.79
		amp := float32(13)
		steps := 36
		for i := 0; i <= steps; i++ {
			u := float32(i) / float32(steps)
			x := r.X + 10 + u*(r.W-20)
			y := baseY + float32(math.Sin(float64(u)*math.Pi*3.6-0.4))*amp*(0.65+0.35*u)
			if i == 0 {
				wave.MoveTo(x, y)
			} else {
				wave.LineTo(x, y)
			}
		}
		p.StrokePath(&wave, 1.25, ui.RGBA(255, 255, 255, 0.24))
	})

	el.Children(func() {
		// Top row: glowing glass icon tile + subtle three dots.
		ui.Row(c).FillWidth().AlignItems(ui.Start).Justify(ui.SpaceBetween).Children(func() {
			badgeMat := iridescentMaterial{
				Blur:        8,
				Bezel:       10,
				Refraction:  12,
				Dispersion:  mat.Dispersion * 0.6,
				Iridescence: mat.Iridescence * 0.55,
				InnerGlow:   0.55,
				OuterGlow:   0.25,
				FillAlpha:   0.18,
				LightAngle:  mat.LightAngle,
				Sheen:       0.6,
				BevelDouble: 0,
				Pad:         10,
			}
			ui.Column(c).Width(56).Height(56).Radius(16).
				Material(badgeMat).
				AlignItems(ui.Center).Justify(ui.Center).
				Children(func() {
					ui.Icon(c, iconSparkle).Size(28, 28).TextColor(ui.RGB(246, 250, 255))
				})
			ui.Text(c, "•••").FontSize(14).FontWeight(700).TextColor(ui.RGBA(255, 255, 255, 0.72))
		})

		// Middle: Title & subtitle.
		ui.Column(c).Gap(8).Children(func() {
			ui.Text(c, "Glass Card").FontSize(26).FontWeight(700).
				TextColor(ui.RGB(255, 255, 255)).
				TextShadow(0, 2, 10, ui.RGBA(0, 0, 0, 0.32))
			ui.Text(c, "A beautiful 3D glass card with iridescent edges and smooth blur.").
				FontSize(13.5).LineHeight(1.45).
				TextColor(ui.RGBA(232, 238, 255, 0.84))
		})

		// Bottom row: subtle "3D" pill tag on the right.
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			ui.Row(c).Padding(4, 11).Radius(9).
				Background(ui.RGBA(255, 255, 255, 0.12)).
				BorderWidth(1).BorderColor(ui.RGBA(255, 255, 255, 0.34)).
				Children(func() {
					ui.Text(c, "3D").FontSize(12).FontWeight(600).TextColor(ui.RGBA(255, 255, 255, 0.90))
				})
		})
	})
}

func (app *demo) iridescentFlatPreview(c *ui.Context, mat iridescentMaterial) {
	flatMat := mat
	flatMat.BevelDouble = 0.45
	flatMat.Pad = 22

	ui.Column(c).Gap(16).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Width(230).Height(132).Radius(22).
			Material(flatMat).
			Shadow(0, 14, 30, -6, ui.RGBA(0, 0, 0, 0.48)).
			Padding(18, 20).Justify(ui.SpaceBetween).
			Children(func() {
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Highlights").FontSize(15).FontWeight(600).TextColor(ui.RGB(255, 255, 255))
					ui.Text(c, "Flat UI").FontSize(11).FontWeight(600).TextColor(ui.RGBA(186, 224, 255, 0.9))
				})
				ui.Text(c, "Inner & outer iridescent glow without 3D tilt, ready for normal cards and panels.").
					FontSize(12).LineHeight(1.4).TextColor(ui.RGBA(225, 232, 252, 0.80))
			})

		// Compact pill bar showing how iridescent lighting scales to small controls.
		pillMat := mat
		pillMat.Bezel = 12
		pillMat.Refraction = min(mat.Refraction, 18)
		pillMat.Pad = 14
		pillMat.BevelDouble = 0
		ui.Row(c).Width(230).Height(44).Radius(22).
			Material(pillMat).
			Shadow(0, 10, 22, -4, ui.RGBA(0, 0, 0, 0.45)).
			Padding(0, 18).AlignItems(ui.Center).Justify(ui.SpaceBetween).
			Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, iconSparkle).Size(15, 15).TextColor(ui.RGB(145, 232, 255))
					ui.Text(c, "Iridescent Pill").FontSize(13).FontWeight(600).TextColor(ui.RGB(255, 255, 255))
				})
				ui.Text(c, "60fps").FontSize(11.5).TextColor(ui.RGBA(255, 212, 166, 0.92))
			})
	})
}

// drawNeonStageBackdrop paints the dark obsidian backdrop with glowing cyan,
// violet, magenta and warm coral-orange light orbs, matching the reference.
func drawNeonStageBackdrop(p *ui.Painter, r ui.Rect) {
	p.FillGradient(r, ui.LinearGradient{
		Angle: 145,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#060711"), At: 0},
			{Color: ui.Hex("#0B0C1D"), At: 0.52},
			{Color: ui.Hex("#070812"), At: 1},
		},
	}, 0)

	orb := func(c ui.Color, cx, cy, rad float32) {
		box := ui.Rect{X: r.X + cx - rad, Y: r.Y + cy - rad, W: 2 * rad, H: 2 * rad}
		p.FillRadialGradient(box, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: rad,
			Oklab:  true,
			Stops: []ui.GradientStop{
				{Color: c, At: 0},
				{Color: c.Alpha(0.45), At: 0.42},
				{Color: ui.Transparent, At: 1},
			},
		}, 0)
	}

	// Electric cyan-blue glow on the left & top-left rim.
	orb(ui.RGBA(48, 178, 255, 0.78), r.W*0.14, r.H*0.64, r.W*0.24)
	orb(ui.RGBA(74, 132, 255, 0.48), r.W*0.24, r.H*0.18, r.W*0.20)
	// Vivid violet/purple halo along the upper-right / bottom edge of the hero card.
	orb(ui.RGBA(138, 64, 255, 0.64), r.W*0.44, r.H*0.66, r.W*0.24)
	// Warm coral / magenta-orange flare blooming from the lower-right of the hero card.
	orb(ui.RGBA(255, 84, 126, 0.76), r.W*0.56, r.H*0.60, r.W*0.22)
	orb(ui.RGBA(255, 142, 66, 0.84), r.W*0.76, r.H*0.66, r.W*0.24)
	// Cool cyan accent behind the right preview cards.
	orb(ui.RGBA(62, 198, 255, 0.62), r.W*0.86, r.H*0.22, r.W*0.21)
}

func labSlider(c *ui.Context, t theme.Theme, noteColor ui.Color, label string, val *float64, lo, hi, step float64, readout string) {
	ui.Column(c).Width(185).Gap(6).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(t.Foreground)
			ui.Text(c, readout).FontSize(11.5).TextColor(noteColor)
		})
		slider.New(c, val, lo, hi, slider.Step(step), slider.SM, slider.Label(label))
	})
}

func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
