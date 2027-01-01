// Package capsule draws a liquid-glass capsule meter for displaying remaining
// balance or quota percentages in mygo's native UI.
//
//	capsule.New(0.83, capsule.Caption("T"), capsule.Liquid(true))
//	capsule.New(0.18, capsule.Caption("Quota"), capsule.AutoTint(true))
//
// Each capsule is a vertical glass vessel with a gently undulating fill and
// a centered percentage readout. It supports Solid Glass's three faces: the
// default smoky glass (Solid), mygo's glass plugin (Liquid), and goglass's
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
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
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

// Solid draws the capsule shell with Solid Glass's smoky fill and reflective rim.
// It is the default. Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the shell with mygo's glass plugin. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](on V) Option {
	read := values.Bool(on)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the shell with goglass's own Liquid Glass optics.
// Supports reactive ui.BoolValue.
func Lens[V ui.BoolValue](on V) Option {
	read := values.Bool(on)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// HighlightMode is shared with other GoGlass controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat draws the wave fill without reading the backdrop.
	Flat = theme.HighlightFlat
	// Glass gives the wave fill its own glass material.
	Glass = theme.HighlightGlass
)

// Highlight changes the wave fill in place. Liquid and Lens default
// to Flat. Omitting this option preserves Solid and custom styling.
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlightMode = read })
}

// Skin selects the capsule's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the shell with a caller-supplied material. The wave
// follows a glass.Glass or liquid.Material shell and uses Solid otherwise.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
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
// (for example "W", "T", or "Quota"). Supports reactive ui.StringValue.
func Caption[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.caption = values.String(text) })
}

// Label sets the accessible name announced by assistive technology. When empty,
// Caption is used. Supports reactive ui.StringValue.
func Label[V ui.StringValue](name V) Option {
	return optionFunc(func(cfg *config) { cfg.label = values.String(name) })
}

// ValueText overrides the centered readout inside the capsule (default is the
// rounded percentage such as "83%"). Pass "" to hide the centered readout.
// Supports reactive ui.StringValue.
func ValueText[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) {
		cfg.valueText = values.String(text)
		cfg.hasValue = true
	})
}

// Tint sets a custom liquid color. A Transparent tint keeps the theme's
// progress color.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) {
		cfg.tint = color
		cfg.hasTint = color.A != 0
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
func Tooltip[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.tooltip = values.String(text) })
}

type skin int

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

// Feedback configures the capsule's hover lift and decorative press/drag gain.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy         face.SurfacePolicy
	highlightMode  func() theme.HighlightMode
	size           Size
	width          float32
	height         float32
	caption        func() string
	label          func() string
	valueText      func() string
	hasValue       bool
	tint           sty.Color
	hasTint        bool
	autoTint       bool
	phase          float64
	animated       bool
	tooltip        func() string
	skin           skin
	skinFunc       func() theme.Skin
	face           Face
	feedbackSource feedback.Source
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
		case theme.SkinLiquid:
			return skinLiquid
		case theme.SkinLens:
			return skinLens
		default:
			return skinSolid
		}
	}
	return cfg.skin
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

// New builds a liquid-glass capsule meter filled to value (0..1), with opts
// applied in order.
func New[V ui.FloatValue](value V, opts ...Option) Capsule {
	c := ui.Current()

	cfg := config{size: MD, animated: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	w, h := dimensionsFor(cfg)
	radius := min(w, h) * 0.5
	read := values.Float(value)

	fontSize := max(float32(11), min(float32(18), w*0.265))

	col := ui.Column()
	if !col.Valid() {
		return Capsule{Element: col}
	}
	col.Style(sty.Align(sty.Center), sty.Gap(7), sty.Shrink(0))
	if cfg.tooltip != nil {
		col.Tooltip(cfg.tooltip)
	}

	var interactiveLens *liquid.Material
	initialShell := ui.Untrack(func() ui.Material { return shellMaterial(readTheme(), cfg, radius) })
	if mat, ok := initialShell.(liquid.Material); ok && mat.Interactive {
		m := mat.WithInteraction()
		interactiveLens = &m
		initialShell = m
	}
	shellMat := initialShell

	col.Children(func() {
		// hoverBox carries the gentle hover lift and scale so follow.Apply can
		// independently drive press-to-grow and soft-body drag deformation on vessel.
		hoverBox := ui.Box().Style(sty.Shrink(0))
		hovered := ui.NewSignal(false)
		hoverBox.Children(func() {
			vessel := ui.Box().Style(sty.Width(w), sty.Height(h), sty.Radius(radius), sty.Shrink(0)).Role(ui.RoleProgress)
			if cfg.label != nil || cfg.caption != nil {
				vessel.Label(func() string {
					if cfg.label != nil {
						if s := cfg.label(); s != "" {
							return s
						}
					}
					if cfg.caption != nil {
						return cfg.caption()
					}
					return ""
				})
			}
			vessel.Range(0, 1, func() float64 {
				known, f := normalizeFraction(read())
				if !known {
					return -1
				}
				return f
			})
			ui.Effect(func() {
				t := readTheme()
				next := shellMaterial(t, cfg, radius)
				if mat, ok := next.(liquid.Material); ok && mat.Interactive {
					if interactiveLens != nil {
						m := *interactiveLens
						m.Tint = mat.Tint
						next = m
					} else {
						m := mat.WithInteraction()
						interactiveLens = &m
						next = m
					}
				}
				shellMat = next
				vessel.Material(shellMat)
				vessel.Repaint()
			})

			vessel.OnHover(hovered.Set)
			response := ui.NewMemo(func() feedback.Result {
				return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Strong, feedback.Strong, true, c.Preferences())
			})
			hover := ui.AnimateTo(func() float32 {
				return motion.Bool(hovered.Get() && response.Get().Hover != feedback.None)
			}, motion.Color)
			glowAt := glow.TrackFeedback(vessel, cfg.feedbackSource)
			drag := ui.NewAnimated(0, sloshDecaySpring)
			tilt := ui.NewAnimated(0, sloshDecaySpring)
			var last ui.Point
			var pointer ui.Point
			var held bool
			vessel.OnPointerMove(func(x, y float32) { pointer = ui.Point{X: x, Y: y}; vessel.Repaint() })
			vessel.OnPointer(func(ev ui.PointerEvent) {
				if ev.Button != 0 {
					return
				}
				switch ev.Kind {
				case ui.PointerPress:
					held = true
				case ui.PointerRelease, ui.PointerCancel:
					held = false
				case ui.PointerMove:
					if held {
						dx, dy := ev.Window.X-last.X, ev.Window.Y-last.Y
						speed := float32(math.Hypot(float64(dx), float64(dy)))
						drag.Jump(min(.45, drag.Peek()*.85+speed*.015))
						tilt.Jump(max(-1, min(1, tilt.Peek()*.75+dx*.04)))
						drag.Set(0)
						tilt.Set(0)
					}
				}
				last = ev.Window
			})
			fraction := func() float32 { _, f := normalizeFraction(read()); return float32(f) }
			level := fraction
			if cfg.animated && values.Dynamic(value) {
				display := ui.AnimateTo(fraction, levelSpring)
				level = func() float32 { return motion.Clamp01(display.Get()) }
			}
			var mode HighlightMode
			ui.Effect(func() {
				sk := cfg.resolveSkin()
				mode = values.RestingHighlight(cfg.highlightMode, sk == skinLiquid || sk == skinLens)
				level()
				read()
				hover.Get()
				response.Get()
				drag.Get()
				tilt.Get()
				vessel.Repaint()
			})
			vessel.Draw(func(p *ui.Painter, r ui.Rect) {
				t := ui.Untrack(readTheme)
				_, frac := normalizeFraction(read())
				displayFrac := level()
				gain := response.Peek().Gain
				hoverGlow, dragTilt := hover.Peek(), tilt.Peek()*gain
				pressGlow, glowX, glowY := glowAt()
				if !held {
					glowX, glowY = pointer.X, pointer.Y
				}
				glowStrength := max(pressGlow, hoverGlow*.32)
				slosh := math.Abs(float64(displayFrac)-frac) + float64(max(0, drag.Peek())*gain) + float64(hoverGlow)*.08

				tint := resolveTint(t, displayFrac, cfg)
				var fillMat ui.Material
				if mode != Flat {
					fillMat = fillMaterial(shellMat, tint)
					if mode == Glass && fillMat == nil {
						fillMat = face.Liquid{Style: glass.Clear, Tint: tint.Alpha(.38)}
					}
				}

				// If a custom shell material grows itself on press (Interactive: true),
				// expand the inner draw rect by the same margin so the liquid wave and
				// glow hug the grown glass border with no transparent gap.
				var growDX, growDY float32
				if gb, ok := shellMat.(glowBoxer); ok && !p.Preferences().ReduceTransparency {
					lb := r
					if lb.W > 0 && lb.H > 0 {
						gbBox, _ := gb.GlowBox(p, lb, radius)
						if gbBox.W > lb.W {
							growDX = (gbBox.W - lb.W) * 0.5
						}
						if gbBox.H > lb.H {
							growDY = (gbBox.H - lb.H) * 0.5
						}
					}
				}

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
					glowStrength, r.X+glowX, r.Y+glowY, tint, shellMat != nil, mode, fillMat)
			})

			valueText := func() string {
				if cfg.hasValue && cfg.valueText != nil {
					return cfg.valueText()
				}
				known, frac := normalizeFraction(read())
				if !known {
					return "—"
				}
				shown := float64(level())
				if math.Abs(shown-frac) < .005 {
					shown = frac
				}
				return fmt.Sprintf("%d%%", int(math.Round(shown*100)))
			}
			vessel.Children(func() {
				ui.Show(func() bool { return !cfg.hasValue || valueText() != "" }, func() {
					ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						ui.Text(valueText).Style(sty.FontSize(fontSize), sty.FontWeight(600), sty.LetterSpacing(-0.3), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
					})
				})
			})

			// Press-to-grow and soft-body drag follow/deformation, matching
			// Solid Glass buttons and cards. If a custom material already grows
			// on press, disable follow's own grow to avoid double-scaling.
			follow.Apply(c, vessel, vessel, follow.Options{
				Max:        2.0,
				Deform:     0.09,
				NoGrowFunc: func() bool { return isInteractiveMaterial(shellMat) },
				Gain: func() float32 {
					return response.Get().Gain
				},
			})
		})

		lift := ui.AnimateTo(func() float32 {
			r := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Strong, feedback.Strong, true, c.Preferences())
			if r.Hover == feedback.None || r.Static {
				return 0
			}
			return motion.Bool(hovered.Get())
		}, hoverSpring)
		hoverBox.Style(sty.Dynamic(func() sty.Attr {
			if c.Preferences().ReduceMotion {
				return sty.Attr{}
			}
			v := lift.Get()
			return sty.Of(sty.Translate(0, -2.5*v), sty.Scale(1+.035*v))
		}))

		if cfg.caption != nil {
			ui.Show(func() bool { return cfg.caption() != "" }, func() {
				ui.Text(cfg.caption).Style(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true))
			})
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

func resolveTint(t theme.Theme, frac float32, cfg config) sty.Color {
	if cfg.hasTint {
		return cfg.tint
	}
	if cfg.autoTint {
		switch {
		case frac <= 0.05:
			return t.Destructive
		case frac <= 0.20:
			return sty.Oklch(0.74, 0.16, 72)
		}
	}
	return t.Progress
}

func shellMaterial(t theme.Theme, cfg config, radius float32) ui.Material {
	switch cfg.resolveSkin() {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: t.Muted}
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
func fillMaterial(shell ui.Material, tint sty.Color) ui.Material {
	var softwareLens bool
	switch shell := shell.(type) {
	case glass.Glass, *glass.Glass, face.Liquid:
		return face.Liquid{Style: glass.Clear, Tint: tint.Alpha(0.38)}
	case liquid.Material:
		softwareLens = shell.SoftwareLens
	case *liquid.Material:
		softwareLens = shell.SoftwareLens
	default:
		return nil
	}
	return liquid.Material{
		Style: liquid.Clear, Tint: tint.Alpha(0.38),
		Refraction: 8, Bezel: 5, Specular: true, Nested: true, SoftwareLens: softwareLens,
	}
}

type glowBoxer interface {
	GlowBox(p *ui.Painter, box ui.Rect, radius float32) (ui.Rect, float32)
}

func isInteractiveMaterial(m ui.Material) bool {
	if g, ok := face.GlassValue(m); ok {
		return g.Interactive
	}
	switch v := m.(type) {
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
	tint sty.Color, hasMaterial bool, mode HighlightMode, fillMat ui.Material,
) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	radii := corner.Capsule(r.W, r.H)
	prefs := p.Preferences()
	reflect := !hasMaterial && face.SolidRimEnabled(t, prefs)
	if reflect {
		// Use the control's pixel-aligned inset for both the base and the rim.
		face.ControlRadii(p, r, radii, t.Hairline, t.Muted, sty.Transparent, nil, t)
	} else if !hasMaterial || prefs.ReduceTransparency {
		face.ControlRadii(p, r, radii, t.Hairline, t.Muted, t.Edge, []face.Line{
			{Y: t.Hairline, C: t.WellShade},
			{Y: -t.Hairline, C: t.WellRim},
		}, t)
	}
	if level > 0 {
		// Leave a hairline of the well visible between the wave and the shell.
		inset := max(t.Hairline, 1/p.Scale())
		inset = min(inset, min(r.W, r.H)/4)
		inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
		innerRadii := corner.Capsule(inner.W, inner.H)

		flat := mode == Flat || mode == Glass && (prefs.HighContrast || prefs.ReduceTransparency)
		top, bottom := tint.Alpha(.32), tint.Alpha(.42)
		if flat {
			top = tint.Alpha(.38)
			if prefs.HighContrast || prefs.ReduceTransparency {
				top = p.Theme().Resolve(top).Over(p.Theme().Background)
				top.A = 255
			}
			bottom = top
		}
		light := theme.Mix(t.PrimaryRim, t.Inner, 65).Alpha(min(float32(1), 0.70+0.20*hoverGlow))
		if level < 1 && p.Accelerated() && (flat || fillMat == nil) {
			waveFor(inner, level, phase, slosh, dragTilt).draw(p, inner, top, bottom, light)
		} else {
			corner.Clip(p, inner, innerRadii, func() {
				paintFill := func() {
					if flat {
						p.Fill(inner, top, 0)
					} else if fillMat != nil && !prefs.ReduceTransparency {
						fillMat.PaintMaterial(p, inner, innerRadii)
					} else {
						p.FillGradient(inner, ui.LinearGradient{From: top, To: bottom, Angle: 180}, 0)
					}
				}
				if level >= 1 {
					paintFill()
					return
				}

				area, crest := buildWavePaths(inner, level, phase, slosh, dragTilt)
				p.ClipPath(area, paintFill)

				// The wave carries its own one-device-pixel highlight.
				p.StrokePath(crest, 1/p.Scale(), light)
			})
		}
	}

	// Pointer-following radial glass glow on hover and press.
	if glowStrength > 0.004 {
		glow.DrawRadii(p, r, radii, glowAbsX, glowAbsY, glowStrength, t.Dark)
	}
	if reflect {
		// Finish the shell above the liquid so even a full vessel catches
		// the same light at both ends as other Solid controls.
		face.ControlRadii(p, r, radii, t.Hairline, sty.Transparent, t.Edge, []face.Line{
			{Y: t.Hairline, C: t.Rim},
		}, t)
	}
}

func buildWavePaths(r ui.Rect, level, phase, slosh, dragTilt float64) (area, crest *ui.Path) {
	const steps = 32
	w := waveFor(r, level, phase, slosh, dragTilt)
	x0 := r.X - 2
	span := r.W + 4
	bottom := r.Y + r.H + 2

	area = &ui.Path{}
	crest = (&ui.Path{}).Join(ui.RoundJoin)
	for i := 0; i <= steps; i++ {
		u := float64(i) / steps
		theta := u * math.Pi * 1.45
		x := x0 + float32(u)*span
		y := float32(float64(r.Y) + w.base + w.amplitude*(math.Sin(theta+w.phase)+0.18*math.Sin(theta*1.75+w.harmonic)) + (u-0.5)*w.tilt)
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
