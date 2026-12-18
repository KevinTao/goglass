// Package capsule draws a liquid-glass capsule meter for displaying remaining
// balance or quota percentages in mygo's native UI.
//
//	capsule.New(c, 0.83, capsule.Caption("T"), capsule.Liquid(true))
//	capsule.New(c, 0.18, capsule.Caption("Quota"), capsule.AutoTint(true))
//
// Each capsule is a vertical glass vessel with a gently undulating fill and
// a centered percentage readout. It supports Solid Glass's three faces: the
// default recessed well (Solid), mygo's glass plugin (Liquid), and goglass's
// Liquid Glass optics (Lens). LiquidWith accepts a custom shell material.
//
// A value from 0 to 1 fills that share of the capsule; values outside [0, 1]
// clamp safely, and NaN renders an empty capsule with unknown progress for
// assistive technology. Sizes are SM (44×76 DIPs), MD (54×94, default) and
// LG (66×114), or custom DIP dimensions via Dimensions.
package capsule

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a preset capsule dimension.
type Size int

const (
	// SM is 44×76 DIPs.
	SM Size = iota
	// MD is 54×94 DIPs: the default.
	MD
	// LG is 66×114 DIPs.
	LG
)

// Sizes lists the preset sizes of a capsule meter.
var Sizes = []Size{SM, MD, LG}

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case MD:
		return "md"
	case LG:
		return "lg"
	}
	return "size(" + strconv.Itoa(int(s)) + ")"
}

// apply makes Size an Option, matching progress and button.
func (s Size) apply(cfg *config) { cfg.size = s }

// Option configures a capsule meter before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Face builds a custom material for the capsule's outer glass shell.
// Returning nil leaves the shell to the default stylesheet finish.
type Face func(t theme.Theme) ui.Material

// Solid draws the capsule shell with Solid Glass's recessed smoky glass finish.
// It is the default.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the shell and wave with mygo's glass plugin.
func Liquid(on bool) Option {
	return optionFunc(func(cfg *config) {
		if on {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the shell and wave with goglass's own Liquid Glass optics.
func Lens(on bool) Option {
	return optionFunc(func(cfg *config) {
		if on {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the shell with a caller-supplied material. The wave
// follows a glass.Glass or liquid.Material shell and uses Solid otherwise.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = face
	})
}

// Dimensions overrides the capsule's width and height in DIPs. Corner radius is
// always min(w, h)/2 so the vessel keeps a full capsule silhouette.
func Dimensions(width, height float32) Option {
	return optionFunc(func(cfg *config) {
		if width > 0 {
			cfg.width = width
		}
		if height > 0 {
			cfg.height = height
		}
	})
}

// Caption sets the short visible label rendered centered below the capsule
// (for example "W", "T", or "Quota").
func Caption(text string) Option {
	return optionFunc(func(cfg *config) { cfg.caption = text })
}

// Label sets the accessible name announced by assistive technology. When empty,
// Caption is used.
func Label(name string) Option {
	return optionFunc(func(cfg *config) { cfg.label = name })
}

// ValueText overrides the centered readout inside the capsule (default is the
// rounded percentage such as "83%"). Pass "" to hide the centered readout.
func ValueText(text string) Option {
	return optionFunc(func(cfg *config) {
		cfg.valueText = text
		cfg.hasValue = true
	})
}

// Tint sets a custom liquid color. A Transparent tint keeps the theme's
// progress color.
func Tint(color ui.Color) Option {
	return optionFunc(func(cfg *config) {
		cfg.tint = color
		cfg.hasTint = color != ui.Transparent
	})
}

// AutoTint enables semantic quota coloring based on the remaining fraction:
// <= 5% uses theme.Destructive, <= 20% uses amber warning, and higher values
// keep the theme's progress color.
func AutoTint(enabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.autoTint = enabled })
}

// Phase sets the starting wave phase in radians, useful for staggering wave
// crests when several capsules sit side by side.
func Phase(rad float64) Option {
	return optionFunc(func(cfg *config) { cfg.phase = rad })
}

// Animated enables smooth liquid level transitions and gentle continuous wave
// motion (default true). Continuous motion respects ReduceMotion.
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
}

// Tooltip sets the hover tooltip text on the capsule container.
func Tooltip(text string) Option {
	return optionFunc(func(cfg *config) { cfg.tooltip = text })
}

type skin int

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	size      Size
	width     float32
	height    float32
	caption   string
	label     string
	valueText string
	hasValue  bool
	tint      ui.Color
	hasTint   bool
	autoTint  bool
	phase     float64
	animated  bool
	tooltip   string
	skin      skin
	face      Face
}

// Capsule is a built liquid-glass capsule meter. It embeds ui.Element so mygo
// layout modifiers apply to it directly.
type Capsule struct{ ui.Element }

func dimensionsFor(cfg config) (w, h float32) {
	switch cfg.size {
	case SM:
		w, h = 44, 76
	case LG:
		w, h = 66, 114
	default:
		w, h = 54, 94
	}
	if cfg.width > 0 {
		w = cfg.width
	}
	if cfg.height > 0 {
		h = cfg.height
	}
	return w, h
}

// levelSpring drives liquid level transitions with a subtle fluid overshoot.
var (
	levelSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 520 * time.Millisecond, Bounce: 0.16},
	}
	hoverSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.22},
	}
	sloshDecaySpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.20},
	}
)

// pointerState tracks pointer position and drag-induced liquid agitation across frames.
type pointerState struct {
	px, py float32
	hasPos bool
	slosh  float32
	tilt   float32
}

// New builds a liquid-glass capsule meter filled to value (0..1), with opts
// applied in order. Use c.Key(id) before construction when multiple capsules
// live in the same parent and need independent level animation states.
func New(c *ui.Context, value float64, opts ...Option) Capsule {
	cfg := config{size: MD, animated: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	w, h := dimensionsFor(cfg)
	radius := min(w, h) * 0.5
	known, frac := normalizeFraction(value)

	fontSize := max(float32(11), min(float32(18), w*0.265))

	col := ui.Column(c)
	if !col.Valid() {
		return Capsule{Element: col}
	}
	col.AlignItems(ui.Center).Gap(7).Shrink(0)
	if cfg.tooltip != "" {
		col.Tooltip(cfg.tooltip)
	}

	shellMat := shellMaterial(t, cfg, radius)

	col.Children(func() {
		// hoverBox carries the gentle hover lift and scale so follow.Apply can
		// independently drive press-to-grow and soft-body drag deformation on vessel.
		hoverBox := ui.Box(c).Shrink(0)
		var hovered bool
		hoverBox.Children(func() {
			vessel := ui.Box(c).Size(w, h).Radius(radius).Shrink(0).Role(ui.RoleProgress)
			a11yLabel := cfg.label
			if a11yLabel == "" {
				a11yLabel = cfg.caption
			}
			if a11yLabel != "" {
				vessel.Label(a11yLabel)
			}
			if known {
				vessel.Range(0, 1, frac)
			} else {
				vessel.Range(0, 1, -1)
			}
			if shellMat != nil {
				vessel.Material(shellMat)
			}

			hovered = vessel.Hovered()
			btn, held := vessel.PressedButton()
			held = held && btn == 0

			pressGlow, gx, gy := glow.Apply(vessel, held)
			hoverGlow := vessel.AnimateTo("gg:capsule-hover", motion.Bool(hovered), motion.Color)

			ps := ui.Local(vessel, "gg:capsule-ptr", func() pointerState { return pointerState{} })
			if ps != nil {
				if hovered || held {
					if px, py, ok := vessel.PointerPosition(); ok {
						ps.px, ps.py, ps.hasPos = px, py, true
					}
				}
				if held {
					if dx, dy, moved := vessel.Dragged(); moved {
						speed := float32(math.Hypot(float64(dx), float64(dy)))
						ps.slosh = min(float32(0.45), ps.slosh*0.85+speed*0.015)
						ps.tilt = max(float32(-1), min(float32(1), ps.tilt*0.75+dx*0.04))
					} else {
						ps.slosh *= 0.90
						ps.tilt *= 0.88
					}
				} else {
					ps.slosh = 0
					ps.tilt = 0
				}
			}

			dragSloshTarget, dragTiltTarget := float32(0), float32(0)
			if ps != nil {
				dragSloshTarget = ps.slosh
				dragTiltTarget = ps.tilt
			}
			dragSlosh := vessel.AnimateTo("gg:capsule-drag-slosh", dragSloshTarget, sloshDecaySpring)
			dragTilt := vessel.AnimateTo("gg:capsule-drag-tilt", dragTiltTarget, sloshDecaySpring)

			displayFrac := float32(frac)
			if cfg.animated && known {
				displayFrac = vessel.AnimateTo("gg:capsule-level", float32(frac), levelSpring)
				displayFrac = motion.Clamp01(displayFrac)
			}
			// Slosh energy spikes briefly while the spring is moving the liquid
			// level or while the user drags the capsule, then settles smoothly.
			levelDelta := math.Abs(float64(displayFrac) - frac)
			slosh := levelDelta + float64(max(float32(0), dragSlosh)) + float64(hoverGlow)*0.08

			tint := resolveTint(t, displayFrac, cfg)
			fillMat := fillMaterial(shellMat, tint)

			valueText := cfg.valueText
			if !cfg.hasValue {
				if known {
					shown := float64(displayFrac)
					if levelDelta < 0.005 {
						shown = frac
					}
					valueText = fmt.Sprintf("%d%%", int(math.Round(shown*100)))
				} else {
					valueText = "—"
				}
			}

			glowX, glowY := gx, gy
			if !held && ps != nil && ps.hasPos {
				glowX, glowY = ps.px, ps.py
			}
			glowStrength := max(pressGlow, hoverGlow*0.32)

			// If a custom shell material grows itself on press (Interactive: true),
			// expand the inner draw rect by the same margin so the liquid wave and
			// glow hug the grown glass border with no transparent gap.
			var growDX, growDY float32
			if gb, ok := shellMat.(glowBoxer); ok && !c.Preferences().ReduceTransparency {
				lb := vessel.LayoutBounds()
				if lb.W > 0 && lb.H > 0 {
					gbBox, _ := gb.GlowBox(vessel, lb, radius)
					if gbBox.W > lb.W {
						growDX = (gbBox.W - lb.W) * 0.5
					}
					if gbBox.H > lb.H {
						growDY = (gbBox.H - lb.H) * 0.5
					}
				}
			}

			vessel.Draw(func(p *ui.Painter, r ui.Rect) {
				lvl := float64(displayFrac)
				hasSurface := lvl > 0 && lvl < 1
				animateWave := cfg.animated && hasSurface && !p.Preferences().ReduceMotion
				phase := cfg.phase
				if animateWave {
					elapsed := float64(p.Now().UnixNano()) / 1e9
					phase += elapsed * 0.55
					p.AnimationFrameRate(60)
				}
				drawRect := r
				if (growDX > 0 || growDY > 0) && !p.Preferences().ReduceTransparency {
					drawRect = ui.Rect{
						X: r.X - growDX, Y: r.Y - growDY,
						W: r.W + 2*growDX, H: r.H + 2*growDY,
					}
				}
				drawCapsule(p, drawRect, t, lvl, phase, slosh, float64(dragTilt), hoverGlow,
					glowStrength, r.X+glowX, r.Y+glowY, tint, shellMat != nil, fillMat)
			})

			if valueText != "" {
				vessel.Children(func() {
					ui.Box(c).Fill().Center().Children(func() {
						ui.Text(c, valueText).
							FontSize(fontSize).
							FontWeight(600).
							LetterSpacing(-0.3).
							TextColor(t.Foreground).
							SingleLine()
					})
				})
			}

			// Press-to-grow and soft-body drag follow/deformation, matching
			// Solid Glass buttons and cards. If a custom material already grows
			// on press, disable follow's own grow to avoid double-scaling.
			follow.Apply(c, vessel, vessel, follow.Options{
				Max:    2.0,
				Deform: 0.09,
				NoGrow: isInteractiveMaterial(shellMat),
			})
		})

		if !c.Preferences().ReduceMotion {
			hoverLift := hoverBox.AnimateTo("gg:capsule-hover-lift", motion.Bool(hovered), hoverSpring)
			hoverBox.Translate(0, -2.5*hoverLift)
			s := 1 + 0.035*hoverLift
			hoverBox.Scale(s, s)
		}

		if cfg.caption != "" {
			ui.Text(c, cfg.caption).
				FontSize(12).
				FontWeight(500).
				TextColor(t.MutedText).
				SingleLine()
		}
	})

	return Capsule{Element: col}
}

func normalizeFraction(v float64) (known bool, frac float64) {
	if math.IsNaN(v) {
		return false, 0
	}
	if math.IsInf(v, -1) || v < 0 {
		return true, 0
	}
	if math.IsInf(v, 1) || v > 1 {
		return true, 1
	}
	return true, v
}

func resolveTint(t theme.Theme, frac float32, cfg config) ui.Color {
	if cfg.hasTint {
		return cfg.tint
	}
	if cfg.autoTint {
		switch {
		case frac <= 0.05:
			return t.Destructive
		case frac <= 0.20:
			return ui.Oklch(0.74, 0.16, 72)
		}
	}
	return t.Progress
}

func shellMaterial(t theme.Theme, cfg config, radius float32) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Tint: t.Muted}
	case skinLens:
		return liquid.Material{
			Style:      liquid.Clear,
			Refraction: min(radius*0.65, 18),
			Bezel:      min(radius*0.42, 12),
			Specular:   true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t)
		}
	}
	return nil
}

// Match the optics of a glass shell, including Lens's software rendering
// option on custom shells. Other custom materials leave the wave to Solid.
func fillMaterial(shell ui.Material, tint ui.Color) ui.Material {
	var softwareLens bool
	switch shell := shell.(type) {
	case glass.Glass, *glass.Glass:
		return glass.Glass{Style: glass.Clear, Tint: tint.Alpha(0.38)}
	case liquid.Material:
		softwareLens = shell.SoftwareLens
	case *liquid.Material:
		softwareLens = shell.SoftwareLens
	default:
		return nil
	}
	return liquid.Material{
		Style: liquid.Clear, Tint: tint.Alpha(0.38),
		Refraction: 8, Bezel: 5, SoftwareLens: softwareLens,
	}
}

type glowBoxer interface {
	GlowBox(el ui.Element, box ui.Rect, radius float32) (ui.Rect, float32)
}

func isInteractiveMaterial(m ui.Material) bool {
	switch v := m.(type) {
	case glass.Glass:
		return v.Interactive
	case *glass.Glass:
		return v != nil && v.Interactive
	case liquid.Material:
		return v.Interactive
	case *liquid.Material:
		return v != nil && v.Interactive
	}
	return false
}

func drawCapsule(
	p *ui.Painter, r ui.Rect, t theme.Theme,
	level, phase, slosh, dragTilt float64, hoverGlow float32,
	glowStrength, glowAbsX, glowAbsY float32,
	tint ui.Color, hasMaterial bool, fillMat ui.Material,
) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	radii := corner.Capsule(r.W, r.H)
	reduceTransparency := p.Preferences().ReduceTransparency
	if !hasMaterial || reduceTransparency {
		face.DrawRadii(p, r, radii, t.Hairline, t.Muted, t.Edge, []face.Line{
			{Y: t.Hairline, C: t.WellShade},
			{Y: -t.Hairline, C: t.WellRim},
		}, 1)
	}
	if level > 0 {
		// Leave a hairline of the well visible between the wave and the shell.
		inset := max(t.Hairline, 1/p.Scale())
		inset = min(inset, min(r.W, r.H)/4)
		inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
		innerRadii := corner.Capsule(inner.W, inner.H)

		corner.Clip(p, inner, innerRadii, func() {
			paintFill := func() {
				if fillMat != nil && !reduceTransparency {
					fillMat.PaintMaterial(p, inner, innerRadii)
					return
				}
				p.FillGradient(inner, ui.LinearGradient{
					From: tint.Alpha(0.32), To: tint.Alpha(0.42), Angle: 180,
				}, 0)
			}
			if level >= 1 {
				paintFill()
				return
			}

			area, crest := buildWavePaths(inner, level, phase, slosh, dragTilt)
			p.ClipPath(area, paintFill)

			// The wave picks up the same one-device-pixel light as the glass rim.
			light := theme.Mix(t.PrimaryRim, t.Inner, 65).Alpha(min(float32(1), 0.70+0.20*hoverGlow))
			p.StrokePath(crest, 1/p.Scale(), light)
		})
	}

	// Pointer-following radial glass glow on hover and press.
	if glowStrength > 0.004 {
		glow.DrawRadii(p, r, radii, glowAbsX, glowAbsY, glowStrength, t.Dark)
	}
}

func buildWavePaths(r ui.Rect, level, phase, slosh, dragTilt float64) (area, crest *ui.Path) {
	const steps = 32
	// Reduce the amplitude near the ends so the surface settles into the
	// rounded caps. A level change or drag briefly increases the wave's amplitude.
	taper := min(1, min(level, 1-level)/0.12)
	amp := float64(min(r.W*0.075, r.H*0.05)) * taper * (1 + min(slosh*3.2, 0.95))
	tiltAmp := float64(r.W) * 0.14 * dragTilt * taper
	baseY := float64(r.Y) + float64(r.H)*(1-level)
	x0 := r.X - 2
	span := r.W + 4
	bottom := r.Y + r.H + 2

	area = &ui.Path{}
	crest = (&ui.Path{}).Join(ui.RoundJoin)
	for i := 0; i <= steps; i++ {
		u := float64(i) / steps
		theta := u*math.Pi*1.45 + phase
		x := x0 + float32(u)*span
		y := float32(baseY + amp*(math.Sin(theta)+0.18*math.Sin(theta*1.75+0.8)) + (u-0.5)*tiltAmp)
		if i == 0 {
			area.MoveTo(x, y)
			crest.MoveTo(x, y)
		} else {
			area.LineTo(x, y)
			crest.LineTo(x, y)
		}
	}
	area.LineTo(x0+span, bottom)
	area.LineTo(x0, bottom)
	area.Close()
	return area, crest
}
