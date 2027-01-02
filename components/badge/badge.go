// Package badge draws Solid Glass's badge / tag — a compact glass pill or chip
// for status, counts, or removable tags — for mygo's native UI.
//
//	badge.New("Beta", badge.Primary, badge.SM)
//	badge.New("Online", badge.Success, badge.Dot(true))
//	badge.New("Go", badge.Outline, badge.OnDismiss(func() { removeTag("Go") }))
package badge

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Variant selects a badge's semantic look.
type Variant int

const (
	// Default is a clear glass chip.
	Default Variant = iota
	// Primary is the solid ink pane.
	Primary
	// Secondary is a quiet neutral tint.
	Secondary
	// Outline is a crisp hairline border.
	Outline
	// Destructive is tinted the theme's failure color.
	Destructive
	// Success is tinted emerald green.
	Success
	// Warning is tinted warm amber.
	Warning
)

// Variants lists every badge variant.
var Variants = []Variant{Default, Primary, Secondary, Outline, Destructive, Success, Warning}

func (v Variant) String() string {
	switch v {
	case Default:
		return "default"
	case Primary:
		return "primary"
	case Secondary:
		return "secondary"
	case Outline:
		return "outline"
	case Destructive:
		return "destructive"
	case Success:
		return "success"
	case Warning:
		return "warning"
	}
	return "variant(" + strconv.Itoa(int(v)) + ")"
}

func (v Variant) apply(cfg *config) { cfg.variant = v }

// Size selects a badge's height, type and padding.
type Size int

const (
	// SM is 20 DIPs tall with 11 DIP text.
	SM Size = iota
	// MD is 24 DIPs tall with 12 DIP text: the default.
	MD
	// LG is 28 DIPs tall with 13 DIP text.
	LG
)

// Sizes lists the sizes of a badge.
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

func (s Size) apply(cfg *config) { cfg.size = s }

// Option configures a badge before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Leading puts an icon before the badge's label.
func Leading(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.leading = ic; cfg.leadingSpec = icon.Spec{} })
}

// LeadingIcon puts a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
// before the badge's label.
func LeadingIcon(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.leadingSpec = spec })
}

// Trailing puts an icon after the badge's label.
func Trailing(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.trailing = ic; cfg.trailingSpec = icon.Spec{} })
}

// TrailingIcon puts a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
// after the badge's label.
func TrailingIcon(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.trailingSpec = spec })
}

// Dot draws a small status indicator dot before the label. Supports reactive
// ui.BoolValue.
func Dot[V ui.BoolValue](dot V) Option {
	return optionFunc(func(cfg *config) { cfg.dot = values.Bool(dot) })
}

// Tint overrides the badge's accent color.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Pill controls whether the badge is rounded into a full pill (true by default)
// or a softer rounded rectangle (false).
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// OnDismiss adds a compact dismiss button to the badge and runs fn when clicked.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Solid draws the badge as the stylesheet does (default). Supports reactive
// ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the badge on mygo's glass plugin. Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the badge with goglass's Liquid Glass. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the badge's surface material family (Solid, Liquid, or Lens) and
// updates it in place without rebuilding the badge when given a reactive
// theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the badge with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = m
	})
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy    face.SurfacePolicy
	variant   Variant
	size      Size
	leading      *ui.SVG
	trailing     *ui.SVG
	leadingSpec  icon.Spec
	trailingSpec icon.Spec
	dot       func() bool
	tint      sty.Color
	pill      bool
	onDismiss func()
	skin      skin
	skinFunc  func() theme.Skin
	face      ui.Material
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

// Badge is a built badge element.
type Badge struct {
	ui.Element
}

type metrics struct {
	height, padX, gap, font, icon, dot float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{height: 20, padX: 7, gap: 4, font: 11, icon: 11, dot: 5}
	case LG:
		return metrics{height: 28, padX: 11, gap: 6, font: 13, icon: 14, dot: 7}
	default:
		return metrics{height: 24, padX: 9, gap: 5, font: 12, icon: 12, dot: 6}
	}
}

var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))

// New builds a badge showing label.
func New[V ui.StringValue](caption V, opts ...Option) Badge {
	label := values.String(caption)
	c := ui.Current()

	cfg := config{variant: Default, size: MD, pill: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	radiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return m.height / 2
		}
		return t.ControlRadius * 0.55
	}

	el := ui.Row().Style(
		sty.Shrink(0),
		sty.Height(m.height),
		sty.Padding(0, m.padX),
		sty.Gap(m.gap),
		sty.Radius(func() float32 { return radiusFor(readTheme()) }),
		sty.Align(sty.Center),
		sty.Justify(sty.Center),
		sty.TextColor(func() sty.Color {
			_, _, _, text, _ := colorsFor(readTheme(), cfg)
			return text
		}),
	)
	if !el.Valid() {
		return Badge{Element: el}
	}

	blurVariant := cfg.variant == Default || cfg.variant == Primary || cfg.variant == Outline
	var drawSolid bool
	var prevMat ui.Material
	ui.Effect(func() {
		t := readTheme()
		sk := cfg.resolveSkin()
		hasMat := sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil)
		if hasMat {
			drawSolid = false
			_, _, _, _, accent := colorsFor(t, cfg)
			mat := liquid.PreserveInteraction(materialFor(t, cfg, sk, m, accent), prevMat)
			prevMat = mat
			el.Material(mat)
		} else {
			drawSolid = true
			prevMat = nil
			if blurVariant && t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			} else {
				el.Material(nil)
			}
		}
		el.Repaint()
	})
	el.Style(sty.Dynamic(func() sty.Attr {
		sk := cfg.resolveSkin()
		if sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil) {
			return sty.Of(sty.BorderWidth(0), sty.BorderColor(sty.Transparent))
		}
		return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(sty.Transparent))
	}))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if !drawSolid {
			return
		}
		t := ui.Untrack(readTheme)
		fill, border, rim, _, _ := colorsFor(t, cfg)
		if blurVariant && t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
			bg := p.Theme().Background
			bg.A = 255
			fill = fill.Over(bg)
		}
		var insets []face.Line
		if rim.A > 0 {
			insets = []face.Line{{Y: t.Hairline, C: rim}}
		}
		face.Control(p, r, radiusFor(t), t.Hairline, fill, border, insets, t)
	})

	iconColor := func() sty.Color {
		_, _, _, text, _ := colorsFor(readTheme(), cfg)
		return text
	}
	el.Children(func() {
		if cfg.dot != nil {
			ui.Show(cfg.dot, func() {
				ui.Box().Style(sty.Width(m.dot), sty.Height(m.dot), sty.Shrink(0), sty.Radius(m.dot/2), sty.Background(func() sty.Color {
					_, _, _, text, accent := colorsFor(readTheme(), cfg)
					if accent.A == 0 {
						return text
					}
					return accent
				}))
			})
		}
		if spec := icon.Resolve(cfg.leadingSpec, cfg.leading); spec.IsSet() {
			spec.Mount(icon.MountOptions{Size: m.icon, Color: iconColor})
		}
		ui.Show(func() bool { return label() != "" }, func() {
			ui.Text(label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.SingleLine(true))
		})
		if spec := icon.Resolve(cfg.trailingSpec, cfg.trailing); spec.IsSet() {
			spec.Mount(icon.MountOptions{Size: m.icon, Color: iconColor})
		}
		if cfg.onDismiss != nil {
			btn := ui.ButtonBase().Style(sty.Width(m.icon+2), sty.Height(m.icon+2), sty.Shrink(0), sty.Radius(999), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).
				FocusRing(false).Label(func() string { return "Dismiss " + label() })
			hover := ui.NewSignal(false)
			btn.OnHover(hover.Set)
			hov := ui.AnimateTo(func() float32 { return motion.Bool(hover.Get()) }, motion.Color)
			sc := motion.PressScale(btn, 0.88)
			btn.Style(sty.Scale(sc.Get), sty.Dynamic(func() sty.Attr {
				_, _, _, text, _ := colorsFor(readTheme(), cfg)
				h := hov.Get()
				return sty.Of(sty.TextColor(text.Alpha(.7+.3*h)), sty.Background(text.Alpha(.12*h)))
			}))

			btn.Children(func() {
				ui.Icon(closeIcon).Style(sty.Width(m.icon-2), sty.Height(m.icon-2))
			})
			btn.OnClick(cfg.onDismiss)
		}
	})

	return Badge{Element: el}
}

func colorsFor(t theme.Theme, cfg config) (fill, border, rim, text, accent sty.Color) {
	if cfg.tint.A > 0 {
		solid := float32(14)
		if t.Dark {
			solid = 22
		}
		return theme.Solid(cfg.tint, solid), theme.Mix(cfg.tint, t.Border, 45),
			theme.Solid(cfg.tint, 30), cfg.tint, cfg.tint
	}
	switch cfg.variant {
	case Primary:
		return t.Primary.Alpha(t.PrimarySolid), t.PrimaryHairline(), t.PrimaryRim, t.PrimaryText, t.Primary
	case Secondary:
		return t.Secondary, t.Edge, t.ControlRim, t.SecondaryText, t.Foreground
	case Outline:
		return t.Control.Alpha(0.5), t.Border, t.ControlRim, t.Foreground, t.Foreground
	case Destructive:
		solid := float32(12)
		if t.Dark {
			solid = 22
		}
		return theme.Solid(t.Destructive, solid), theme.Mix(t.Destructive, t.Border, 45),
			theme.Solid(t.Destructive, 30), t.Destructive, t.Destructive
	case Success:
		green := sty.Oklch(0.55, 0.16, 150)
		if t.Dark {
			green = sty.Oklch(0.72, 0.16, 150)
		}
		solid := float32(12)
		if t.Dark {
			solid = 20
		}
		return theme.Solid(green, solid), theme.Mix(green, t.Border, 45),
			theme.Solid(green, 30), green, green
	case Warning:
		amber := sty.Oklch(0.62, 0.16, 75)
		if t.Dark {
			amber = sty.Oklch(0.78, 0.15, 78)
		}
		solid := float32(14)
		if t.Dark {
			solid = 20
		}
		return theme.Solid(amber, solid), theme.Mix(amber, t.Border, 45),
			theme.Solid(amber, 30), amber, amber
	default: // Default
		return t.Control, t.Edge, t.ControlRim, t.Foreground, t.Progress
	}
}

func materialFor(t theme.Theme, cfg config, sk skin, m metrics, accent sty.Color) ui.Material {
	var tint sty.Color
	switch cfg.variant {
	case Primary:
		tint = t.Primary
	case Destructive, Success, Warning:
		tint = accent.Alpha(0.14)
	default:
		if cfg.tint.A > 0 {
			tint = cfg.tint.Alpha(0.14)
		}
	}
	switch sk {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: tint}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Tint: tint,
			Refraction: m.height * 0.6, Bezel: m.height * 0.38, Specular: true,
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}
