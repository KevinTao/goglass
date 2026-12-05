// Package badge draws Solid Glass's badge / tag — a compact glass pill or chip
// for status, counts, or removable tags — for mygo's native UI.
//
//	badge.New(c, "Beta", badge.Primary, badge.SM)
//	badge.New(c, "Online", badge.Success, badge.Dot(true))
//	badge.New(c, "Go", badge.Outline, badge.OnDismiss(func() { removeTag("Go") }))
package badge

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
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
func Leading(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.leading = icon })
}

// Trailing puts an icon after the badge's label.
func Trailing(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.trailing = icon })
}

// Dot draws a small status indicator dot before the label.
func Dot(dot bool) Option {
	return optionFunc(func(cfg *config) { cfg.dot = dot })
}

// Tint overrides the badge's accent color.
func Tint(color ui.Color) Option {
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

// Solid draws the badge as the stylesheet does (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the badge on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the badge with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the badge with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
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

type config struct {
	variant   Variant
	size      Size
	leading   *ui.SVG
	trailing  *ui.SVG
	dot       bool
	tint      ui.Color
	pill      bool
	onDismiss func()
	skin      skin
	face      ui.Material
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
func New(c *ui.Context, label string, opts ...Option) Badge {
	cfg := config{variant: Default, size: MD, pill: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size)
	radius := m.height / 2
	if !cfg.pill {
		radius = t.ControlRadius * 0.55
	}

	fill, border, rim, text, accent := colorsFor(t, cfg)
	el := ui.Row(c).Shrink(0).Height(m.height).Padding(0, m.padX).Gap(m.gap).
		Radius(radius).AlignItems(ui.Center).Justify(ui.Center).TextColor(text)
	if !el.Valid() {
		return Badge{Element: el}
	}

	mat := materialFor(t, cfg, m, accent)
	if mat != nil {
		el.Material(mat)
	} else {
		if cfg.variant == Default || cfg.variant == Primary || cfg.variant == Outline {
			if t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			} else {
				fill = face.FlatFill(c, fill)
			}
		}
		el.Border(t.Hairline, ui.Transparent)
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			var insets []face.Line
			if rim.A > 0 {
				insets = []face.Line{{Y: t.Hairline, C: rim}}
			}
			face.Draw(p, r, radius, t.Hairline, fill, border, insets, 1)
		})
	}

	el.Children(func() {
		if cfg.dot {
			dotColor := accent
			if dotColor.A == 0 {
				dotColor = text
			}
			ui.Box(c).Size(m.dot, m.dot).Shrink(0).Radius(m.dot / 2).Background(dotColor)
		}
		if cfg.leading != nil {
			ui.Icon(c, cfg.leading).Size(m.icon, m.icon)
		}
		if label != "" {
			ui.Text(c, label).FontSize(m.font).FontWeight(500).SingleLine()
		}
		if cfg.trailing != nil {
			ui.Icon(c, cfg.trailing).Size(m.icon, m.icon)
		}
		if cfg.onDismiss != nil {
			btn := ui.ButtonBase(c).Size(m.icon+2, m.icon+2).Shrink(0).Radius(999).
				AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
				FocusRing(false).Label("Dismiss " + label)
			hov := btn.AnimateTo("gg:badge-hov", motion.Bool(btn.Hovered()), motion.Color)
			sc := motion.PressScale(btn, "gg:badge-press", btn.Pressed(), 0.88)
			btn.TextColor(text.Alpha(0.7 + 0.3*hov))
			if hov > 0.01 {
				btn.Background(text.Alpha(0.12 * hov))
			}
			if sc != 1 {
				btn.Scale(sc, sc)
			}
			btn.Children(func() {
				ui.Icon(c, closeIcon).Size(m.icon-2, m.icon-2)
			})
			if btn.Clicked() {
				cfg.onDismiss()
			}
		}
	})

	return Badge{Element: el}
}

func colorsFor(t theme.Theme, cfg config) (fill, border, rim, text, accent ui.Color) {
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
		green := ui.Oklch(0.55, 0.16, 150)
		if t.Dark {
			green = ui.Oklch(0.72, 0.16, 150)
		}
		solid := float32(12)
		if t.Dark {
			solid = 20
		}
		return theme.Solid(green, solid), theme.Mix(green, t.Border, 45),
			theme.Solid(green, 30), green, green
	case Warning:
		amber := ui.Oklch(0.62, 0.16, 75)
		if t.Dark {
			amber = ui.Oklch(0.78, 0.15, 78)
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

func materialFor(t theme.Theme, cfg config, m metrics, accent ui.Color) ui.Material {
	var tint ui.Color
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
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Tint: tint}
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
