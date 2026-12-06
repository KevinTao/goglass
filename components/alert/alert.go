// Package alert draws Solid Glass's inline callout / alert block — a persistent
// glass banner for page- or form-level status, warnings, errors or tips — for
// mygo's native UI.
//
//	alert.New(c, "Storage almost full",
//		alert.Description("92% of your quota is used."),
//		alert.Warning,
//		alert.Action("Upgrade", app.upgrade),
//	)
package alert

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Variant selects an alert's semantic color and default icon.
type Variant int

const (
	Default Variant = iota
	Info
	Success
	Warning
	Destructive
)

// Variants lists every alert variant.
var Variants = []Variant{Default, Info, Success, Warning, Destructive}

func (v Variant) String() string {
	switch v {
	case Default:
		return "default"
	case Info:
		return "info"
	case Success:
		return "success"
	case Warning:
		return "warning"
	case Destructive:
		return "destructive"
	}
	return "variant(" + strconv.Itoa(int(v)) + ")"
}

func (v Variant) apply(cfg *config) { cfg.variant = v }

// Option configures an alert before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Description sets the body text below the alert's title.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// Icon overrides the variant's default leading icon.
func Icon(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.icon = icon; cfg.customIcon = true })
}

// Action adds an inline action button to the right of the alert.
func Action(label string, fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.actionLabel, cfg.onAction = label, fn })
}

// OnDismiss adds a close button and runs fn when clicked.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Solid draws the alert as the stylesheet's glass pane (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the alert on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the alert with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the alert with a caller-provided material.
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
	variant     Variant
	description string
	icon        *ui.SVG
	customIcon  bool
	actionLabel string
	onAction    func()
	onDismiss   func()
	skin        skin
	face        ui.Material
}

// Alert is a built inline alert element.
type Alert struct{ ui.Element }

var (
	infoIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>`))
	successIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>`))
	warnIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg>`))
	errorIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/></svg>`))
	closeIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)

// New builds an inline glass alert banner.
func New(c *ui.Context, title string, opts ...Option) Alert {
	cfg := config{variant: Default}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	radius := t.Radius
	role := ui.RoleStatus
	if cfg.variant == Warning || cfg.variant == Destructive {
		role = ui.RoleAlert
	}

	el := ui.Row(c).Padding(12, 14).Gap(10).Radius(radius).AlignItems(ui.Start).
		Role(role).TextColor(t.Foreground)
	if !el.Valid() {
		return Alert{Element: el}
	}
	if title != "" {
		el.Label(title)
	}
	if enter := motion.Enter(el, "gg:alert-in", motion.Pop); enter < 0.999 {
		el.Opacity(motion.Clamp01(enter)).Translate(0, (1-enter)*6)
	}

	accent, defIcon := variantStyle(t, cfg.variant)
	ico := defIcon
	if cfg.customIcon {
		ico = cfg.icon
	}

	mat := materialFor(cfg, accent)
	if mat != nil {
		el.Material(mat)
	} else {
		if t.ControlBlur > 0 {
			el.Material(glass.Blur{Radius: t.ControlBlur})
		}
		el.Border(t.Hairline, ui.Transparent)
		fill := t.Card
		edge := t.Edge
		rim := t.Rim
		if accent.A > 0 {
			pct := float32(10)
			if t.Dark {
				pct = 16
			}
			fill = theme.Solid(accent, pct)
			edge = theme.Mix(accent, t.Border, 45)
			rim = theme.Solid(accent, 30)
		}
		if t.ControlBlur <= 0 {
			fill = face.FlatFill(c, fill)
		}
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, radius, t.Hairline, fill, edge, []face.Line{{Y: t.Hairline, C: rim}}, 1)
		})
	}

	el.Children(func() {
		if ico != nil {
			color := t.Foreground
			if accent.A > 0 {
				color = accent
			}
			ui.Box(c).Margin(1, 0, 0, 0).Shrink(0).Children(func() {
				ui.Icon(c, ico).Size(16, 16).TextColor(color)
			})
		}
		ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
			if title != "" {
				titleColor := t.Foreground
				if cfg.variant == Destructive {
					titleColor = t.Destructive
				}
				ui.Text(c, title).FontSize(13.5).FontWeight(600).LineHeight(1.3).TextColor(titleColor)
			}
			if cfg.description != "" {
				ui.Text(c, cfg.description).FontSize(12.5).LineHeight(1.4).TextColor(t.MutedText)
			}
		})
		if cfg.actionLabel != "" {
			btn := ui.ButtonBase(c).Height(26).Padding(0, 10).Radius(7).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
				TextColor(t.Foreground).FocusRing(false).Label(cfg.actionLabel)
			hov := btn.AnimateTo("gg:alert-act-hov", motion.Bool(btn.Hovered()), motion.Color)
			sc := motion.PressScale(btn, "gg:alert-act-press", btn.Pressed(), 0.95)
			btn.Background(t.Secondary.MixOklab(t.Hover, hov))
			if sc != 1 {
				btn.Scale(sc, sc)
			}
			btn.Children(func() {
				ui.Text(c, cfg.actionLabel).FontSize(12).FontWeight(500).SingleLine()
			})
			if btn.Clicked() && cfg.onAction != nil {
				cfg.onAction()
			}
		}
		if cfg.onDismiss != nil {
			btn := ui.ButtonBase(c).Size(20, 20).Shrink(0).Radius(999).
				AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
				FocusRing(false).Label("Dismiss")
			hov := btn.AnimateTo("gg:alert-cls-hov", motion.Bool(btn.Hovered()), motion.Color)
			sc := motion.PressScale(btn, "gg:alert-cls-press", btn.Pressed(), 0.88)
			btn.TextColor(t.MutedText.MixOklab(t.Foreground, hov))
			if hov > 0.01 {
				btn.Background(t.Hover.Alpha(hov))
			}
			if sc != 1 {
				btn.Scale(sc, sc)
			}
			btn.Children(func() {
				ui.Icon(c, closeIcon).Size(12, 12)
			})
			if btn.Clicked() {
				cfg.onDismiss()
			}
		}
	})
	return Alert{Element: el}
}

func variantStyle(t theme.Theme, v Variant) (ui.Color, *ui.SVG) {
	switch v {
	case Info:
		return t.Progress, infoIcon
	case Success:
		if t.Dark {
			return ui.Oklch(0.72, 0.16, 150), successIcon
		}
		return ui.Oklch(0.55, 0.16, 150), successIcon
	case Warning:
		if t.Dark {
			return ui.Oklch(0.78, 0.15, 78), warnIcon
		}
		return ui.Oklch(0.62, 0.16, 75), warnIcon
	case Destructive:
		return t.Destructive, errorIcon
	default:
		return ui.Color{}, infoIcon
	}
}

func materialFor(cfg config, accent ui.Color) ui.Material {
	var tint ui.Color
	if accent.A > 0 {
		tint = accent.Alpha(0.12)
	}
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Tint: tint}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Tint: tint, Refraction: 28, Bezel: 14, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
