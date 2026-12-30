// Package liquid draws Liquid Glass in mygo's native UI with the optics of
// Glass-HQ's liquid-glass: a 20 DIP lens band, 60 DIP displacement, the
// reference's calibrated tone curves and its luminance-modulated tint.
//
// It is a ui.Material, so it fills any element that has a Radius:
//
//	ui.Row(c).Padding(8, 16).Radius(22).Material(liquid.Material{
//		Style:       liquid.Regular,
//		Refraction:  60,
//		Bezel:       20,
//		Specular:    true,
//		Interactive: true,
//	})
//
// The pane reads what the frame painted under it. Regular frosts it by 7.33
// DIPs and tones it; Clear skips the frost. On a software renderer the pane
// uses blur, tint and an outline to keep interactive frames inexpensive.
// SoftwareLens enables the full lens for offline snapshots.
//
// Its default rim has a sharp crest along the top and bottom, with a
// faint inward reflection. The sides retain the pane's contact shade.
//
// The material is a prototype of the reference implementation's optics, not a
// port of its WebGPU maps and SVG filters. Regular's second, wide fill blur is
// approximated (mygo reads one backdrop, not two), while the corner geometry
// uses the reference's continuous-corner (squircle) SDF (SQUIRCLE = 0.8125,
// default smoothing = 1.0).
package liquid

import (
	"math"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/optics"
)

// ConcentricRadii computes the four corner radii (TL, TR, BR, BL) of an inner
// rect nested inside a container of size (containerW, containerH) with
// containerRadii, mirroring Glass-HQ/liquid-glass's concentricRadii().
func ConcentricRadii(inner ui.Rect, containerW, containerH float32, containerRadii, own [4]float32) [4]float32 {
	return corner.ConcentricRadii(inner, containerW, containerH, containerRadii, own)
}

// LiftedLens returns a clear magnifying lens material tuned for a raised
// interactive pill (such as a pressed tab or sidebar pane), following
// Glass-HQ/liquid-glass's lensAt() proportions: only the outer ~12% bends with
// a ~15.5% rim displacement, keeping the center ~76% flat and legible with a
// subtle magnification and zero duplicated ghost text.
func LiftedLens(base ui.Material, lift float32) Material {
	if lift < 0 {
		lift = 0
	} else if lift > 1 {
		lift = 1
	}
	var m Material
	if g, ok := base.(interface{ NativeGlass() glass.Glass }); ok {
		base = g.NativeGlass()
	}
	switch b := base.(type) {
	case Material:
		m = b
	case glass.Glass:
		if b.Style == glass.Clear {
			m.Style = Clear
		} else {
			m.Style = Regular
			m.Nested = true
		}
		m.Tint = b.Tint
	case *glass.Glass:
		if b != nil {
			if b.Style == glass.Clear {
				m.Style = Clear
			} else {
				m.Style = Regular
				m.Nested = true
			}
			m.Tint = b.Tint
		} else {
			m.Style = Clear
		}
	default:
		m.Style = Clear
	}
	m.Specular = true
	if !m.BezelProfile.aspheric() {
		m.BezelProfile = BezelCircle
	}
	// Interpolate tint opacity continuously with lift: at lift=1 the lens is
	// ultra-transparent (10% tint) so labels beneath stay crystal clear; as
	// lift->0 it converges smoothly back to the resting pane's tint.
	if m.Tint.A > 0 {
		m.Tint.A = uint8(float32(m.Tint.A) * (1 - 0.90*lift))
	}
	if m.Magnify <= 0 {
		m.Magnify = 1 + 0.08*lift
	} else {
		m.Magnify *= 1 + 0.08*lift
	}
	if f := 0.78 * lift; m.Fresnel < f {
		m.Fresnel = f
	}
	if d := 0.85 * lift; m.Dispersion < d {
		m.Dispersion = d
	}
	m.AdaptiveRim = true
	m.lift = lift
	return m
}

// Enhanced returns m with goglass's calibrated optical defaults enabled:
// chromatic bezel dispersion (0.26) and smooth backdrop-luminance-adaptive rim
// contrast, while keeping the outer 1-device-pixel specular rim razor-sharp.
// Any field already set to a non-zero value on m is preserved.
func (m Material) Enhanced() Material {
	if m.Dispersion == 0 {
		m.Dispersion = 0.26
	}
	m.AdaptiveRim = true
	return m
}

// AsNested returns a copy of m marked as nested glass sitting inside a parent
// glass container, tightening bezel/refraction, reducing double-blur, adding a
// subtle surface lift, and softening the inner contour.
func (m Material) AsNested() Material {
	m.Nested = true
	return m
}

// Style is the glass's material.
type Style uint8

const (
	// Clear barely frosts what shows through: for glass over photos and video,
	// where the content on it brings its own contrast.
	Clear Style = iota
	// Regular frosts and tones what shows through so that content on it reads
	// over anything: for bars, buttons and panels.
	Regular
)

// BezelProfile selects the refractive cross-section curve across the glass
// bezel.
type BezelProfile uint8

const (
	// BezelCircle is the classic convex circular-arc lens profile (default),
	// pulling strongest right at the outer rim.
	BezelCircle BezelProfile = iota
	// BezelSoft is a gently eased S-curve bevel suited to large glass cards
	// and panels, reducing edge pinching near content.
	BezelSoft
	// BezelConcave bends light outward like a recessed glass groove or track
	// (such as slider rails and gauge channels).
	BezelConcave
	// BezelInset keeps the backdrop aligned at the outer contour, then
	// eases it inward before joining the lens's central magnification.
	BezelInset
	// BezelAspheric traces light through a convex cubic shoulder and a
	// flat back. Bezel sets the shoulder width, OpticalGap the air gap.
	// Refraction is ignored because both displacements follow Snell's law.
	BezelAspheric
	// BezelAsphericThin uses the same ray model with a thinner edge and
	// a shallow inflection that keeps tray boundaries visible under a strip.
	BezelAsphericThin
)

func (p BezelProfile) aspheric() bool {
	return p == BezelAspheric || p == BezelAsphericThin
}

// String names the bezel refraction profile.
func (p BezelProfile) String() string {
	switch p {
	case BezelSoft:
		return "Soft"
	case BezelConcave:
		return "Concave"
	case BezelInset:
		return "Inset"
	case BezelAspheric:
		return "Aspheric"
	case BezelAsphericThin:
		return "AsphericThin"
	default:
		return "Circle"
	}
}

// Material is a pane of Liquid Glass, a ui.Material.
type Material struct {
	// Style is Clear or Regular.
	Style Style
	// Tint colors the glass, its alpha blending the tint over the toned
	// backdrop as AppKit's does. A zero alpha draws no tint.
	Tint sty.Color
	// Refraction is how far, at most, the lens bends what shows through,
	// toward the pane's middle, in DIPs. Zero is the reference's 60; it is
	// clamped to 90% of the pane's shorter side.
	Refraction float32
	// Bezel is how deep the lens curves, in DIPs. Zero is the reference's 20;
	// it is clamped to half the pane's shorter side.
	Bezel float32
	// BezelProfile selects the refractive cross-section curve across Bezel
	// (BezelCircle by default, BezelSoft for gentle panel bevels, BezelConcave
	// for recessed grooves, BezelInset for a gradual inward bend,
	// BezelAspheric for a ray-traced convex edge, or
	// BezelAsphericThin for a thin lens over a tray).
	BezelProfile BezelProfile
	// Magnify scales what shows through the lens around its center, as a raised
	// tab or thumb lens does (e.g. 1.08 for an 8% magnification). Zero defaults
	// to 1 (no magnification).
	Magnify float32
	// OpticalGap is the distance in DIPs over which the exiting ray travels
	// to the backdrop. Aspheric profiles project along the transmitted ray.
	// The other profiles use a fitted outward slope near the rim.
	OpticalGap float32
	// Specular lights the top and bottom edges with a one-pixel crest
	// and a short inward reflection. It does not follow the pointer.
	Specular bool
	// Dispersion controls chromatic edge aberration in the curved bezel in
	// [0, 1]. Zero uses a calibrated optical default (0.22 for Clear, 0.18 for
	// Regular) so refracting edges exhibit natural prism color fringing; a
	// negative value explicitly disables chromatic dispersion.
	Dispersion float32
	// Fresnel adds smooth angle-dependent glass bevel reflectivity across the
	// bezel in [0, 1] (0 keeps just the shared rim profile). When
	// positive, Specular wraps smoothly around corners with an inward frosted
	// catch-light.
	Fresnel float32
	// LightAngle rotates the specular light direction in degrees (e.g. -135
	// for upper-left, -45 for upper-right). Zero lights both the top and
	// bottom even when Fresnel is enabled.
	LightAngle float32
	// SpecularTint optionally tints the specular/Fresnel edge highlight. Zero
	// alpha uses neutral white specular.
	SpecularTint sty.Color
	// AdaptiveRim modulates the edge highlight and contact shade against the
	// local sampled backdrop luminance so glass contours remain legible over
	// both bright white and dark backgrounds.
	AdaptiveRim bool
	// Nested marks glass sitting on top of another glass surface (such as an
	// active pill inside a glass tab bar or a control inside a glass card).
	// Nested panes tighten bezel and refraction, reduce double-blur, add a
	// subtle surface lift, and soften the rim so inner controls separate
	// cleanly from their parent glass.
	Nested bool
	// Interactive grows the pane a little while it is pressed and lights its
	// rim while the pointer rests on it, as AppKit's interactive glass does.
	Interactive bool
	// SoftwareLens enables full optical rendering on a software renderer for
	// offline snapshots. The default uses cheaper drawing primitives there.
	SoftwareLens bool
	// Smoothing controls continuous-corner (squircle) curvature in (0, 1],
	// matching Glass-HQ/liquid-glass's uSmoothing (SQUIRCLE = 0.8125).
	// Zero defaults to 1.0 (full Apple continuous corners). Set Circular to
	// true for standard circular arcs (smoothing = 0).
	Smoothing float32
	// Circular forces standard circular corner arcs instead of continuous
	// squircle corners.
	Circular bool
	// Etching optionally engraves, embosses, or watermarks a mask into the glass
	// surface in the full lens pass. High contrast, reduced transparency and
	// the fast software fallback omit the mask.
	Etching *Etching

	// hover, press and lift are the eased state of an interactive or raised pane.
	hover, press, lift        float32
	liftBezel, liftRefraction float32
	blur                      float32
	blurSet                   bool
	fade                      float32 // amount of this pass faded out during a glass handoff
	pointerX, pointerY        float32
	pointerStrength           float32
	pointerOverride           bool
	interaction               *interaction
}

// WithPointer sets an explicit local pointer position (in DIPs) and strength in
// [0, 1] for etching reveal and lighting, useful for snapshots and tests.
func (m Material) WithPointer(x, y, strength float32) Material {
	m.pointerX, m.pointerY = x, y
	m.pointerStrength = min(max(strength, 0), 1)
	m.pointerOverride = true
	return m
}

// UpdatePointer forwards local pointer coordinates and hover state to a
// material when the hosting element owns OnHover/OnPointerMove. It reports
// whether the element needs repainting.
func (m Material) UpdatePointer(x, y float32, over bool) bool {
	if !m.tracksEtching() || m.interaction == nil {
		return false
	}
	if over {
		m.interaction.ptrX, m.interaction.ptrY = x, y
	}
	m.interaction.ptrOver = over
	return true
}

// WithLiftGeometry sets the fully raised bezel width and refraction distance
// as fractions of the short side. Nonpositive values keep the usual geometry.
// The resting material and all other lenses are unaffected.
func (m Material) WithLiftGeometry(bezel, refraction float32) Material {
	m.liftBezel, m.liftRefraction = bezel, refraction
	return m
}

func (m Material) smoothing() float32 {
	if m.Circular {
		return 0
	}
	if m.Smoothing <= 0 {
		return corner.DefaultSmoothing
	}
	if m.Smoothing > 1 {
		return 1
	}
	return m.Smoothing
}

// Each attached material owns its animation independently, even if the
// application uses the same Material value in multiple places.
type interaction struct {
	press, hover spring
	ptrVis       spring
	ptrX, ptrY   float32
	ptrOver      bool
	ptrBound     bool
}
type spring struct {
	value, velocity, target float32
	lastTime                time.Time
}

func (s *spring) sample(p *ui.Painter, on bool, spec ui.SpringOptions) float32 {
	target := float32(0)
	if on {
		target = 1
	}
	now := p.Now()
	if p.Preferences().ReduceMotion || spec.Duration <= 0 {
		s.value, s.velocity, s.target, s.lastTime = target, 0, target, now
		return s.value
	}
	// Integrate toward the previous target up to now (at most once per frame)
	// so rapid press/release preserves velocity continuously without jumping.
	if !s.lastTime.IsZero() && now.After(s.lastTime) {
		dt := now.Sub(s.lastTime).Seconds()
		if dt > 0.25 {
			dt = 0.25
		}
		w := 2 * math.Pi / spec.Duration.Seconds()
		z := max(0.05, 1-spec.Bounce)
		d := float64(s.value - s.target)
		v := float64(s.velocity)
		if z >= 0.9995 {
			b := v + w*d
			e := math.Exp(-w * dt)
			s.value = s.target + float32((d+b*dt)*e)
			s.velocity = float32((v - w*b*dt) * e)
		} else {
			wd := w * math.Sqrt(1-z*z)
			b := (v + z*w*d) / wd
			e := math.Exp(-z * w * dt)
			cos, sin := math.Cos(wd*dt), math.Sin(wd*dt)
			x := (d*cos + b*sin) * e
			s.value = s.target + float32(x)
			s.velocity = float32(e*wd*(b*cos-d*sin) - z*w*x)
		}
	}
	s.lastTime = now
	s.target = target
	diff := s.value - s.target
	if diff > -5e-4 && diff < 5e-4 && s.velocity > -5e-3 && s.velocity < 5e-3 {
		s.value, s.velocity = s.target, 0
	} else {
		p.RepaintNext()
	}
	return s.value
}

func (m Material) needsInteraction() bool {
	return m.Interactive || m.tracksEtching()
}

// AttachMaterial allocates motion for this surface when MyGo mounts it.
func (m Material) AttachMaterial(el ui.Element) ui.Material {
	if m.needsInteraction() && m.interaction == nil {
		m.interaction = new(interaction)
	}
	if m.tracksEtching() && !m.interaction.ptrBound {
		st := m.interaction
		st.ptrBound = true
		el.OnHover(func(over bool) {
			st.ptrOver = over
			el.Repaint()
		})
		el.OnPointerMove(func(x, y float32) {
			st.ptrX, st.ptrY = x, y
			st.ptrOver = true
			el.Repaint()
		})
	}
	return m
}

// WithInteraction gives the material and a custom glow drawn over it the
// same motion. Use a separate value for each interactive element.
func (m Material) WithInteraction() Material {
	m.Interactive = true
	m.interaction = new(interaction)
	return m
}

// PreserveInteraction keeps the press/hover motion of prev when next is an
// interactive liquid.Material (or *liquid.Material), allocating one once on
// initial mount so replacing a custom material on theme changes does not reset
// ongoing animations.
func PreserveInteraction(next, prev ui.Material) ui.Material {
	prevState := interactionOf(prev)
	switch m := next.(type) {
	case Material:
		if !m.needsInteraction() {
			return next
		}
		if prevState != nil {
			m.interaction = prevState
		} else if m.interaction == nil {
			m.interaction = new(interaction)
		}
		return m
	case *Material:
		if m == nil || !m.needsInteraction() {
			return next
		}
		cp := *m
		if prevState != nil {
			cp.interaction = prevState
		} else if cp.interaction == nil {
			cp.interaction = new(interaction)
		}
		return &cp
	}
	return next
}

func interactionOf(m ui.Material) *interaction {
	switch v := m.(type) {
	case Material:
		return v.interaction
	case *Material:
		if v != nil {
			return v.interaction
		}
	}
	return nil
}

func (m Material) pose(p *ui.Painter) Material {
	if m.tracksEtching() && m.interaction != nil {
		m.pointerX = m.interaction.ptrX
		m.pointerY = m.interaction.ptrY
		m.pointerStrength = m.interaction.ptrVis.sample(p, m.interaction.ptrOver, ui.SpringOptions{Duration: 220 * time.Millisecond})
	}
	if !m.Interactive {
		return m
	}
	if m.interaction == nil {
		if p.Pressed() {
			m.press = 1
		}
		if p.Hovered() {
			m.hover = 1
		}
		return m
	}
	spec := ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: .42}
	if p.Pressed() {
		spec = ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: .2}
	}
	m.press = m.interaction.press.sample(p, p.Pressed(), spec)
	m.hover = m.interaction.hover.sample(p, p.Hovered(), ui.SpringOptions{Duration: 160 * time.Millisecond})
	return m
}

// PaintStrength draws a fraction of a pane during a transition between
// glass below content and a lifted lens above it. The foreground stays sharp.
func (m Material) PaintStrength(p *ui.Painter, box ui.Rect, radii [4]float32, strength float32) {
	if strength <= 0 {
		return
	}
	m.fade = 1 - min(1, strength)
	m.PaintMaterial(p, box, radii)
}

// PaintMaterial paints the glass over box, rounded by radii.
func (m Material) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	if p.Preferences().ReduceTransparency {
		m.paintOpaque(p, box, radii)
		return
	}

	// An interactive pane grows as it is pressed. The reference scales the
	// whole surface, text included; growing the glass alone keeps the text
	// sharp, as mygo's own glass plugin does.
	m = m.pose(p)
	box, radii = m.grown(box, radii)

	if !p.Accelerated() && !m.SoftwareLens {
		m.paintSoftware(p, box, radii)
		return
	}
	m.paintLens(p, box, radii)
}

// grown returns the box and corner radii the pane is painted with, expanded by
// the press of an interactive pane. The glass by itself grows, not the content
// over it, and by the same amount PaintMaterial paints it, so a caller drawing
// over the pane covers what it sees.
func (m Material) grown(box ui.Rect, radii [4]float32) (ui.Rect, [4]float32) {
	if !m.Interactive || m.press == 0 {
		return box, radii
	}
	g := min(0.045, 2.2/max(box.W, box.H)) * m.press
	dx, dy := box.W*g/2, box.H*g/2
	if box.W+2*dx <= 0 || box.H+2*dy <= 0 {
		return box, radii
	}
	box = ui.Rect{X: box.X - dx, Y: box.Y - dy, W: box.W + 2*dx, H: box.H + 2*dy}
	d := (dx + dy) / 2
	for i := range radii {
		if radii[i] > 0 {
			radii[i] = max(0, radii[i]+d)
		}
	}
	return box, radii
}

// GlowBox returns the box and corner radius the pane is painted at for the current frame,
// including the growth of an interactive press. A press highlight drawn over
// that box, rounded by that radius, reaches the grown pane's edge instead of
// stopping where the element's own box did.
func (m Material) GlowBox(p *ui.Painter, box ui.Rect, radius float32) (ui.Rect, float32) {
	if !m.Interactive {
		return box, radius
	}
	radii := [4]float32{radius, radius, radius, radius}
	m = m.pose(p)
	box, radii = m.grown(box, radii)
	return box, radii[0]
}

const frostBlur = optics.FrostBlur

func (m Material) paintLens(p *ui.Painter, box ui.Rect, radii [4]float32) {
	// The shader takes raw channels, unlike Painter fills which resolve
	// Palette and LightDark colors themselves.
	th := p.Theme()
	m.Tint = th.Resolve(m.Tint)
	m.SpecularTint = th.Resolve(m.SpecularTint)
	opt := m.ResolveOptics(box.W, box.H, th.Dark)
	if opt.Bezel <= 0 || opt.Refraction <= 0 {
		return
	}
	values := lensShader.NewValues()
	fitted := fitRadii(box, radii)
	values.Float(lensBezel, opt.Bezel)
	values.Float(lensBezelMode, float32(m.BezelProfile))
	values.Float(lensDepthInv, 1/opt.Bezel)
	values.Float(lensRefraction, opt.Refraction)
	values.Float(lensDispersion, opt.Dispersion)
	values.Float(lensFresnel, opt.Fresnel)
	values.Float(lensAdaptiveRim, boolFloat(opt.AdaptiveRim))
	values.Float(lensNestedLift, opt.NestedLift)
	values.Vec4(lensSpecTint, opt.specTint[0], opt.specTint[1], opt.specTint[2], opt.specTint[3])
	values.Float(lensStrength, 1-m.fade)
	values.Float(lensMagnify, opt.Magnify)
	values.Float(lensOpticalGap, opt.OpticalGap)
	values.Float(lensThickness, opt.EdgeThickness)
	values.Vec4(lensRadii, fitted[0], fitted[1], fitted[2], fitted[3])
	values.Float(lensSmoothing, opt.smoothing)
	values.Float(lensHighContrast, boolFloat(p.Preferences().HighContrast))
	values.Color(lensOutline, p.Theme().Text)
	values.Float(lensClear, boolFloat(m.Style == Clear))
	values.Float(lensToneA, opt.tone.A)
	values.Float(lensToneB, opt.tone.B)
	values.Float(lensToneQ, opt.tone.Q)
	values.Float(lensChroma, opt.tone.Chroma)
	values.Float(lensToneWeight, opt.tone.Weight)
	values.Float(lensShadowLift, opt.tone.ShadowLift)
	values.Float(lensRolloff, opt.tone.Rolloff)
	values.Float(lensTintWeight, opt.tone.TintWeight)
	values.Float(lensTintSlope, opt.tone.TintSlope)
	values.Float(lensTintIntercept, opt.tone.TintIntercept)
	values.Float(lensRim, opt.Rim)
	values.Float(lensShade, opt.Shade)
	values.Vec2(lensLight, opt.LightX, opt.LightY)
	values.Vec4(lensTint, opt.tint[0], opt.tint[1], opt.tint[2], opt.tint[3])
	values.Float(lensTintBody, opt.tone.Body)
	var images [4]*ui.Bitmap
	if m.Etching != nil && m.Etching.Mask != nil && !p.Preferences().HighContrast {
		images[0] = m.setEtching(values, th, box)
	}
	lensShader.Draw(p, box, shader.Options{BackdropBlur: opt.Blur, Values: values, Images: images})
}

// paintSoftware skips the full lens shader. The aspheric profile uses
// one ray per pixel without spectral dispersion or adaptive lighting.
// Blur reads premultiplied RGBA, including transparent parts of the backdrop.
func (m Material) paintSoftware(p *ui.Painter, box ui.Rect, radii [4]float32) {
	sm := m.smoothing()
	keep := max(1-m.lift, 0)
	strength := 1 - m.fade
	if blur := m.backdropBlur(); blur > 0 {
		if corner.HasRadius(radii) && sm > 0 {
			p.ClipPath(corner.Path(box, radii, sm), func() {
				glass.Blur{Radius: blur}.PaintMaterial(p, box, [4]float32{})
			})
		} else {
			glass.Blur{Radius: blur}.PaintMaterial(p, box, radii)
		}
	}
	if m.BezelProfile.aspheric() {
		opt := m.ResolveOptics(box.W, box.H, p.Theme().Dark)
		r := fitRadii(box, radii)
		v := asphericLens.NewValues()
		v.Vec4(asphericRadii, r[0], r[1], r[2], r[3])
		v.Float(asphericSmoothing, sm)
		v.Float(asphericBezel, opt.Bezel)
		v.Float(asphericGap, opt.OpticalGap)
		v.Float(asphericThickness, opt.EdgeThickness)
		v.Float(asphericMode, float32(m.BezelProfile))
		v.Float(asphericMagnify, opt.Magnify)
		v.Float(asphericDispersion, opt.Dispersion)
		v.Float(asphericStrength, strength)
		asphericLens.Draw(p, box, shader.Options{Values: v})
	}
	if m.lift > 0 {
		sheen := float32(0.18) * m.lift
		// Keep the top edge readable through the floating contour shadow.
		if m.OpticalGap > 0 {
			sheen = .26 * m.lift
		}
		if p.Theme().Dark {
			sheen = 0.14 * m.lift
		}
		sheen *= strength
		drawSheen := func() {
			p.FillGradient(box, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: sty.RGB(255, 255, 255).Alpha(sheen), At: 0},
					{Color: sty.RGB(255, 255, 255).Alpha(sheen * 0.22), At: 0.42},
					{Color: sty.Transparent, At: 0.85},
				},
			}, 0)
		}
		if corner.HasRadius(radii) && sm > 0 {
			p.ClipPath(corner.Path(box, radii, sm), drawSheen)
		} else {
			p.Clip(box, radii[0], drawSheen)
		}
	}
	if m.Nested && keep > 0.01 {
		lift := sty.RGB(255, 255, 255).Alpha(0.06 * keep * strength)
		if corner.HasRadius(radii) && sm > 0 {
			p.FillPath(corner.Path(box, radii, sm), lift)
		} else {
			p.FillRadii(box, radii, lift)
		}
	}
	if m.Tint.A != 0 {
		tint := m.Tint.Alpha((0.88 + 0.1*m.hover) * strength)
		if corner.HasRadius(radii) && sm > 0 {
			p.FillPath(corner.Path(box, radii, sm), tint)
		} else {
			p.FillRadii(box, radii, tint)
		}
	}
	// Match the dark clear shader's shadow lift on black backgrounds.
	if p.Theme().Dark && m.Style == Clear && m.Tint.A == 0 && keep > 0 && !p.Preferences().HighContrast {
		lift := sty.RGB(255, 255, 255).Alpha(optics.ToneFor(true, true).ShadowLift * keep * strength)
		p.FillPath(corner.Path(box, radii, sm), lift)
	}
	m.softwareRim(p, box, radii)
}

func (m Material) softwareRim(p *ui.Painter, box ui.Rect, radii [4]float32) {
	sm := m.smoothing()
	if p.Preferences().HighContrast {
		strokeRadii(p, box, radii, p.Theme().Text.Alpha(1-m.fade), 2, sm)
		return
	}
	if !m.Specular {
		return
	}
	opt := m.ResolveOptics(box.W, box.H, p.Theme().Dark)
	// Without per-pixel backdrop sampling, keep a faint contact line under
	// the highlights so light controls retain their sides on pale surfaces.
	if !p.Theme().Dark {
		strokeRadii(p, box, radii, sty.RGB(0, 0, 0).Alpha(.4*opt.Shade*(1-m.fade)), 1/p.Scale(), sm)
	}
	light := sty.RGB(255, 255, 255)
	if m.SpecularTint.A > 0 {
		light = m.SpecularTint.Over(light)
	}
	light = light.Alpha(opt.Rim * (1 - m.fade))
	optics.PaintRim(p, box, radii, sm, light, light, false)
}

// Fit adjacent corners to their shared side, keeping their proportions.
// An individual corner can extend past the center of the pane.
func fitRadii(box ui.Rect, r [4]float32) [4]float32 {
	return corner.FitRadii(box.W, box.H, r)
}

func strokeRadii(p *ui.Painter, box ui.Rect, radii [4]float32, c sty.Color, width, smoothing float32) {
	if !corner.HasRadius(radii) {
		p.Border(box, c, width, 0)
		return
	}
	if smoothing <= 0 && radii == [4]float32{radii[0], radii[0], radii[0], radii[0]} {
		p.Border(box, c, width, radii[0])
		return
	}
	if 2*width >= min(box.W, box.H) {
		if smoothing > 0 {
			p.FillPath(corner.Path(box, radii, smoothing), c)
		} else {
			p.FillRadii(box, radii, c)
		}
		return
	}
	// StrokePath is centered on its curve. Inset the centerline by half
	// the stroke width so even a square corner stays inside the pane.
	inset := width / 2
	inner := ui.Rect{
		X: box.X + inset,
		Y: box.Y + inset,
		W: box.W - 2*inset,
		H: box.H - 2*inset,
	}
	r := fitRadii(box, radii)
	for i := range r {
		r[i] = max(r[i]-inset, 0)
	}
	path := corner.Path(inner, r, smoothing)
	path.Join(ui.RoundJoin)
	p.StrokePath(path, width, c)
}

// paintOpaque paints the flat pane Reduce Transparency asks for: the theme's
// surface, or the page's color for Clear glass, made fully opaque. A theme's
// Surface may be translucent (goglass's Card is), and filling it as it is would
// let a black background show through one pane and a white one through another.
func (m Material) paintOpaque(p *ui.Painter, box ui.Rect, radii [4]float32) {
	c := p.Theme().Background
	c.A = 255
	if m.Style == Regular {
		c = p.Theme().Surface.Over(c)
	}
	if m.Tint.A > 0 {
		c = c.Mix(m.Tint, float32(m.Tint.A)/255*0.88)
	}
	c.A = 255
	sm := m.smoothing()
	if corner.HasRadius(radii) && sm > 0 {
		p.FillPath(corner.Path(box, radii, sm), c)
	} else {
		p.FillRadii(box, radii, c)
	}
	if p.Preferences().HighContrast {
		strokeRadii(p, box, radii, p.Theme().Text.Alpha(1-m.fade), 2, sm)
	}
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// baseRim provides the same resting light for a single pane and a morph.
func (m Material) baseRim(dark bool) (rim, shade float32) {
	return optics.BaseRim(m.Specular, dark)
}

const kageBaseRim = optics.KageRim + `
func baseRim(c, specCol vec3, n vec2, px, contactEdge float) vec3 {
	if Rim <= 0 || px > 4*pixelScale() || HighContrast > 0 {
		return c
	}
	band := rimProfile(px)
	facing := rimOrientation(n,Light)
	shadeWeight := ((1-facing)*Shade + contactEdge) * clamp(1.5-px,0,1)
	c = c * (1-clamp(shadeWeight,0,0.48))
	return mix(c,specCol,clamp(facing*Rim*band*(1-contactEdge*0.9),0,1))
}
`

// lensShader is the pane's fragment shader: the reference's lens, its
// per-channel tone, its tint and a one-device-pixel rim light along the top and
// bottom edges. It reads what the frame painted under the pane through
// backdropSample, blurred by Options.BackdropBlur.
var lensShader = shader.MustCompile(`package main

var Bezel float
var DepthInv float
var Refraction float
var Dispersion float
var Fresnel float
var AdaptiveRim float
var NestedLift float
var SpecTint vec4
var Strength float
var Magnify float
var OpticalGap float
var Radii vec4
var Smoothing float
var HighContrast float
var Outline vec4
var Clear float
var ToneA float
var ToneB float
var ToneQ float
var Chroma float
var ToneWeight float
var ShadowLift float
var Rolloff float
var TintWeight float
var TintSlope float
var TintIntercept float
var Rim float
var Shade float
var Light vec2
var Tint vec4
var TintBody float
var EtchMode float    // disabled, watermark, engraved, embossed
var EtchUV vec4       // origin in DIPs, inverse extent
var EtchChannel vec4  // premultiplied RGBA weights
var EtchParams vec4   // opacity, depth, roughness, refraction
var EtchLight vec4    // specular, light direction, fade
var EtchPlace vec4    // placement, reveal, follow light, dark theme
var EtchPointer vec4  // local position, strength, Gaussian falloff
var EtchColor vec4
` + kageAspheric + corner.KageShapeField + kageBaseRim + optics.KageToneFuncs + `

func etchMaskAt(u vec2) float {
	if u.x < 0 || u.x > 1 || u.y < 0 || u.y > 1 {
		return 0
	}
	return dot(image0Sample(u * image0Size()), EtchChannel)
}

func etchFalloff(u, size vec2, t float) float {
	// Skip the entire five-sample relief outside a small anchored motif.
	if u.x < 0 || u.x > 1 || u.y < 0 || u.y > 1 {
		return 0
	}
	place := EtchPlace.x
	fade := EtchLight.w
	if place == 4 {
		shortSide := min(size.x, size.y)
		band := shortSide * (0.16 + 0.24*(1-fade))
		return 1 - smoothstep(shortSide*0.04, max(band, 8), t)
	}
	if fade > 0.001 {
		if place == 1 {
			return smoothstep(0, fade*0.7, u.y)
		}
		if place == 2 {
			return smoothstep(0, fade*0.35, min(u.x, 1-u.y))
		}
	}
	return 1
}

func bezelEdge(depth, mode float) float {
	if mode > 1.5 {
		// BezelConcave: bends light outward like a recessed glass channel.
		return -(1 - sqrt((2-depth)*depth)) * 0.72
	}
	if mode > 0.5 {
		// BezelSoft: smoothly eased bevel concentrated near the outer rim so
		// large cards bend gently without stretching textures into ripples.
		u := 1 - depth
		return u * u * u
	}
	// BezelCircle: classic convex circular-arc lens profile.
	return 1 - sqrt((2-depth)*depth)
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	half := size * 0.5
	p := pos - half
	field := shapeField(p, half, Radii, Smoothing, Bezel)
	d := field.z
	n := field.xy
	// Antialias continuously across both straight edges and squircle corners so
	// subpixel layout bounds never cause a brightness step where a straight edge
	// meets a rounded corner. Unrounded rectangles keep crisp full coverage.
	alpha := float(1)
	if max(max(Radii.x, Radii.y), max(Radii.z, Radii.w)) > 0.001 {
		alpha = clamp(0.5-d*pixelScale(), 0, 1)
	}
	if alpha <= 0 {
		return vec4(0, 0, 0, 0)
	}
	t := max(-d, 0)
	depth := clamp(t*DepthInv, 0, 1)
	var edge float
	magnify := max(Magnify, 0.001)
	qBase := p / magnify
	aspheric := BezelMode == 4 || BezelMode == thinAspheric
	if BezelMode == 3 {
		// BezelInset starts both offsets at zero with zero slope. Applying
		// Magnify at the contour would still break a line crossing the rim.
		qBase = mix(p, qBase, smoothstep(0, 1, depth))
		edge = -0.22 * smoothstep(0, 0.48, depth) * (1-smoothstep(0.77, 1, depth))
	} else if !aspheric {
		edge = bezelEdge(depth, BezelMode)
	}
	if OpticalGap > 0 && !aspheric {
		// Extra travel in air = gap * tan(exit angle). This is a fitted
		// screen-space slope, independent of the in-glass displacement.
		// Keep a shallow shoulder at the bezel and a flat central field.
		shoulder := 1 - smoothstep(0.75, 1.25, t*DepthInv)
		if BezelMode > 2.5 {
			shoulder *= smoothstep(0, 0.48, depth)
		}
		slope := 0.23*shoulder + 0.77*max(edge, 0)
		qBase += n*(OpticalGap*slope)
	}
	var etchH float
	var etchGrad vec2
	var etchVis float
	var etchPtrBoost float
	var etchLightDir vec2
	if EtchMode > 0.5 {
		u := (pos-EtchUV.xy)*EtchUV.zw
		etchLightDir = EtchLight.yz
		var proximity float
		if EtchPointer.z > 0.001 {
			toPtr := EtchPointer.xy - pos
			dist2 := dot(toPtr, toPtr)
			proximity = exp(-dist2*EtchPointer.w) * EtchPointer.z
			etchPtrBoost = proximity * EtchPlace.z
			if EtchMode > 1.5 && dist2 > 1 && etchPtrBoost > 0.001 {
				dir := mix(etchLightDir, normalize(toPtr), etchPtrBoost*0.85)
				etchLightDir = dir / max(length(dir), 0.001)
			}
		}
		// Fade the whole relief together, including displacement and shadows.
		etchVis = mix(1+etchPtrBoost*0.7, proximity, EtchPlace.y) * EtchColor.a * etchFalloff(u, size, t)
		if etchVis > 0.001 {
			etchH = dot(image0Sample(u * image0Size()), EtchChannel)
			if EtchMode > 1.5 && (EtchLight.x > 0 || EtchParams.w > 0) {
				stepUV := EtchUV.zw * max(1.0/pixelScale(), 0.75)
				dx := vec2(stepUV.x, 0)
				dy := vec2(0, stepUV.y)
				etchGrad = vec2(etchMaskAt(u+dx)-etchMaskAt(u-dx), etchMaskAt(u+dy)-etchMaskAt(u-dy)) * EtchParams.y
				if EtchMode > 2.5 {
					etchGrad = -etchGrad
				}
				qBase += etchGrad * (EtchParams.w * etchVis)
			}
		}
	}
	var sample vec4
	var c vec3
	if t < Bezel {
		disp := Refraction * edge
		if aspheric {
			ray := asphericRay(t, Bezel)
			disp = rayOffset(ray, OpticalGap, 1.5) / magnify
		}
		if Dispersion > 0.001 {
			// 5-band spectral chromatic dispersion in the curved bezel:
			// wavelengths fan out along the bezel normal (Red -> Amber -> Green ->
			// Cyan -> Blue) proportionally to refraction displacement and grazing
			// rim curvature so curved edges produce vivid prism fringing while
			// uniform backdrops and the flat interior remain completely neutral.
			// For aspheric Snell-law refraction, blue (higher n) bends more than
			// red (lower n), so chroma flips sign to match physical dispersion.
			rimFocus := 0.72 + 0.52*(1-depth)*(1-depth)
			chroma := min(abs(disp)*0.34*rimFocus, 4.2) * Dispersion
			if aspheric {
				chroma = -chroma
			}
			s0 := backdropSample(qBase - n*(disp+chroma) + half)
			s1 := backdropSample(qBase - n*(disp+chroma*0.5) + half)
			s2 := backdropSample(qBase - n*disp + half)
			s3 := backdropSample(qBase - n*(disp-chroma*0.5) + half)
			s4 := backdropSample(qBase - n*(disp-chroma) + half)
			sample = s2
			c0 := s0.rgb / max(s0.a, 0.000001)
			c1 := s1.rgb / max(s1.a, 0.000001)
			c2 := s2.rgb / max(s2.a, 0.000001)
			c3 := s3.rgb / max(s3.a, 0.000001)
			c4 := s4.rgb / max(s4.a, 0.000001)
			c = vec3(
				c0.r*0.58+c1.r*0.42,
				c1.g*0.24+c2.g*0.52+c3.g*0.24,
				c3.b*0.42+c4.b*0.58,
			)
			// Amplify spectral saturation only where refracted wavelengths diverge,
			// keeping flat backgrounds completely achromatic.
			spread := abs(c0.r-c4.r) + abs(c0.g-c4.g) + abs(c0.b-c4.b)
			if spread > 0.001 {
				lum := dot(c, vec3(0.2126, 0.7152, 0.0722))
				boost := 1.0 + 0.55*Dispersion*clamp(spread*1.35, 0, 1)
				c = clamp(vec3(lum)+(c-vec3(lum))*boost, 0, 1)
			}
		} else {
			sample = backdropSample(qBase - n*disp + half)
			c = sample.rgb / max(sample.a, 0.000001)
		}
	} else {
		sample = backdropSample(qBase + half)
		c = sample.rgb / max(sample.a, 0.000001)
	}
	if Clear > 0.5 {
		c = vec3(clearTone(c.r), clearTone(c.g), clearTone(c.b))
	} else {
		c = vec3(regularTone(c.r), regularTone(c.g), regularTone(c.b))
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		c = clamp(vec3(l)+(c-vec3(l))*Chroma, 0, 1)
	}
	if NestedLift > 0.001 {
		c = mix(c, vec3(1), NestedLift)
	}
	if Tint.a > 0 {
		l := dot(c, vec3(0.2126, 0.7152, 0.0722))
		tinted := Tint.rgb * (TintBody + (1-TintBody)*l)
		c = mix(c, tinted, Tint.a)
	}
	if etchVis > 0.001 {
		op := EtchParams.x * etchVis
		isDark := EtchPlace.w
		if EtchMode < 1.5 {
			// Watermark: flat ultra-subtle translucent motif.
			c = mix(c, EtchColor.rgb, clamp(etchH*op, 0, 1))
		} else {
			// Etched / Embossed: localized frosted scatter + directional bevel highlight & shadow.
			frost := etchH * EtchParams.z * (0.22*etchVis + op*1.6)
			c = mix(c, mix(c, EtchColor.rgb, mix(0.45, 0.72, isDark)), clamp(frost, 0, 0.36))
			ndotl := dot(etchGrad, etchLightDir)
			hiCol := mix(vec3(1), EtchColor.rgb, isDark*0.45)
			hi := max(ndotl, 0) * EtchLight.x * (mix(0.55, 0.35, isDark)*etchVis + op*3.6) * (1 + etchPtrBoost*1.4)
			sh := max(-ndotl, 0) * EtchLight.x * (mix(0.36, 0.22, isDark)*etchVis + op*mix(2.6, 2.0, isDark))
			c = c * (1 - clamp(sh, 0, mix(0.38, 0.30, isDark)))
			c = mix(c, EtchColor.rgb, clamp(etchH*op*mix(0.38, 0.42, isDark), 0, 0.42))
			c = mix(c, hiCol, clamp(hi, 0, 0.62))
		}
	}
	// Specular rim lighting: razor-sharp 1-device-pixel outer rim with optional
	// tight Fresnel bevel sheen and smooth backdrop-adaptive contact contrast.
	px := t * pixelScale()
	specCol := mix(vec3(1), SpecTint.rgb, SpecTint.a)
	var contactEdge float
	if AdaptiveRim > 0.5 && px < 1.5 {
		// Average a small 3-point footprint along the tangent so Clear glass
		// over sharp textures never develops per-pixel rim ripples.
		tangent := vec2(-n.y, n.x) * 4.0
		bg0 := backdropSample(pos)
		bg1 := backdropSample(pos + tangent)
		bg2 := backdropSample(pos - tangent)
		rgb0 := bg0.rgb / max(bg0.a, 0.000001)
		rgb1 := bg1.rgb / max(bg1.a, 0.000001)
		rgb2 := bg2.rgb / max(bg2.a, 0.000001)
		smoothLum := dot((rgb0+rgb1+rgb2)/3.0, vec3(0.2126, 0.7152, 0.0722))
		contactEdge = smoothstep(0.76, 0.98, smoothLum) * 0.20
	}
	c = baseRim(c,specCol,n,px,contactEdge)
	if Rim > 0 && Fresnel > 0.001 && t < Bezel && HighContrast == 0 {
		// A lifted or explicitly beveled pane keeps its additional sheen.
		facing := rimOrientation(n,Light)
		bevel := pow(clamp(1-depth,0,1),4.5)*facing*Fresnel*Rim*0.15
		c = mix(c,specCol,clamp(bevel,0,0.36))
	}
	result := vec4(c*sample.a, sample.a)
	if HighContrast > 0 {
		ring := clamp((2-t)*pixelScale()+0.5, 0, 1) * Outline.a
		result = mix(result, vec4(Outline.rgb, 1), ring)
	}
	return result*(alpha*Strength)
}
`)

// Resolve the uniform handles once. Each pane sets its own Values before drawing.
var (
	lensStrength      = lensShader.Uniform("Strength")
	lensBezel         = lensShader.Uniform("Bezel")
	lensBezelMode     = lensShader.Uniform("BezelMode")
	lensDepthInv      = lensShader.Uniform("DepthInv")
	lensRefraction    = lensShader.Uniform("Refraction")
	lensDispersion    = lensShader.Uniform("Dispersion")
	lensFresnel       = lensShader.Uniform("Fresnel")
	lensAdaptiveRim   = lensShader.Uniform("AdaptiveRim")
	lensNestedLift    = lensShader.Uniform("NestedLift")
	lensSpecTint      = lensShader.Uniform("SpecTint")
	lensMagnify       = lensShader.Uniform("Magnify")
	lensOpticalGap    = lensShader.Uniform("OpticalGap")
	lensThickness     = lensShader.Uniform("EdgeThickness")
	lensRadii         = lensShader.Uniform("Radii")
	lensSmoothing     = lensShader.Uniform("Smoothing")
	lensHighContrast  = lensShader.Uniform("HighContrast")
	lensOutline       = lensShader.Uniform("Outline")
	lensClear         = lensShader.Uniform("Clear")
	lensToneA         = lensShader.Uniform("ToneA")
	lensToneB         = lensShader.Uniform("ToneB")
	lensToneQ         = lensShader.Uniform("ToneQ")
	lensChroma        = lensShader.Uniform("Chroma")
	lensToneWeight    = lensShader.Uniform("ToneWeight")
	lensShadowLift    = lensShader.Uniform("ShadowLift")
	lensRolloff       = lensShader.Uniform("Rolloff")
	lensTintWeight    = lensShader.Uniform("TintWeight")
	lensTintSlope     = lensShader.Uniform("TintSlope")
	lensTintIntercept = lensShader.Uniform("TintIntercept")
	lensRim           = lensShader.Uniform("Rim")
	lensShade         = lensShader.Uniform("Shade")
	lensLight         = lensShader.Uniform("Light")
	lensTint          = lensShader.Uniform("Tint")
	lensTintBody      = lensShader.Uniform("TintBody")
	lensEtchUV        = lensShader.Uniform("EtchUV")
	lensEtchChannel   = lensShader.Uniform("EtchChannel")
	lensEtchMode      = lensShader.Uniform("EtchMode")
	lensEtchParams    = lensShader.Uniform("EtchParams")
	lensEtchLight     = lensShader.Uniform("EtchLight")
	lensEtchPlace     = lensShader.Uniform("EtchPlace")
	lensEtchPointer   = lensShader.Uniform("EtchPointer")
	lensEtchColor     = lensShader.Uniform("EtchColor")
)
