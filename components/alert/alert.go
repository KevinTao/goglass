// Package alert draws Solid Glass's inline callout / alert block — a persistent
// glass banner for page- or form-level status, warnings, errors or tips — for
// mygo's native UI.
//
//	alert.New("Storage almost full",
//		alert.Description("92% of your quota is used."),
//		alert.Warning,
//		alert.Action("Upgrade", app.upgrade),
//	)
package alert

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
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Description[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.description = fn })
}

// Icon overrides the variant's default leading icon.
func Icon(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.icon = ic; cfg.iconSpec = icon.Spec{}; cfg.customIcon = true })
}

// IconSpec overrides the variant's default leading icon with a unified
// icon.Spec (SVG, SF Symbol, or animated PulsoIcon).
func IconSpec(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.iconSpec = spec; cfg.customIcon = true })
}

// Action adds an inline action button to the right of the alert.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Action[V ui.StringValue](label V, fn func()) Option {
	lbl := values.String(label)
	return optionFunc(func(cfg *config) { cfg.actionLabel, cfg.onAction = lbl, fn })
}

// OnDismiss adds a close button and runs fn when clicked.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Skin selects the alert surface skin (Solid, Liquid, or Lens) and updates in
// place without rebuilding the alert when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the alert as the stylesheet's glass pane (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the alert on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the alert with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the alert with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFn = nil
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

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy      face.SurfacePolicy
	variant     Variant
	description func() string
	icon        *ui.SVG
	iconSpec    icon.Spec
	customIcon  bool
	actionLabel func() string
	onAction    func()
	onDismiss   func()
	skin        skin
	skinFn      func() theme.Skin
	face        ui.Material
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.face != nil {
		return skinCustom
	}
	if cfg.skinFn != nil {
		switch cfg.skinFn() {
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
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string for title.
func New[V ui.StringValue](title V, opts ...Option) Alert {
	c := ui.Current()
	titleFn := values.String(title)

	cfg := config{variant: Default}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	role := ui.RoleStatus
	if cfg.variant == Warning || cfg.variant == Destructive {
		role = ui.RoleAlert
	}

	el := ui.Row().Style(sty.Padding(12, 14), sty.Gap(10), sty.Radius(func() float32 { return readTheme().Radius }), sty.Align(sty.Start)).
		Role(role).Style(sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	if !el.Valid() {
		return Alert{Element: el}
	}
	el.Label(titleFn)
	enter := motion.Enter(el, motion.Pop)
	el.Style(sty.Opacity(func() float32 { return motion.Clamp01(enter.Get()) }), sty.Y(func() float32 { return (1 - enter.Get()) * 6 }))

	_, defIcon := variantStyle(ui.Untrack(readTheme), cfg.variant)
	icoSpec := icon.SVG(defIcon)
	if cfg.customIcon {
		icoSpec = icon.Resolve(cfg.iconSpec, cfg.icon)
	}

	ui.Effect(func() {
		t := readTheme()
		sk := cfg.resolveSkin()
		accent, _ := variantStyle(t, cfg.variant)
		switch {
		case sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil):
			el.Material(materialFor(cfg, sk, accent))
		case t.ControlBlur > 0:
			el.Material(glass.Blur{Radius: t.ControlBlur})
		default:
			el.Material(nil)
		}
		el.Repaint()
	})
	el.Style(sty.Dynamic(func() sty.Attr {
		sk := cfg.resolveSkin()
		if sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil) {
			return sty.Attr{}
		}
		return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(sty.Transparent))
	}))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		sk := ui.Untrack(cfg.resolveSkin)
		if sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil) {
			return
		}
		t := ui.Untrack(readTheme)
		accent, _ := variantStyle(t, cfg.variant)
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
		if t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
			bg := p.Theme().Background
			bg.A = 255
			fill = fill.Over(bg)
		}
		face.Control(p, r, t.Radius, t.Hairline, fill, edge, []face.Line{{Y: t.Hairline, C: rim}}, t)
	})

	el.Children(func() {
		if icoSpec.IsSet() {
			ui.Box().Style(sty.Margin(1, 0, 0, 0), sty.Shrink(0)).Children(func() {
				icoSpec.Mount(icon.MountOptions{
					Size: 16,
					Color: func() sty.Color {
						t := readTheme()
						accent, _ := variantStyle(t, cfg.variant)
						if accent.A > 0 {
							return accent
						}
						return t.Foreground
					},
				})
			})
		}
		ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(2)).Children(func() {
			ui.Show(func() bool { return titleFn() != "" }, func() {
				ui.Text(titleFn).Style(sty.FontSize(13.5), sty.FontWeight(600), sty.LineHeight(1.3), sty.TextColor(func() sty.Color {
					t := readTheme()
					if cfg.variant == Destructive {
						return t.Destructive
					}
					return t.Foreground
				}))
			})
			if cfg.description != nil {
				ui.Show(func() bool { return cfg.description() != "" }, func() {
					ui.Text(cfg.description).Style(sty.FontSize(12.5), sty.LineHeight(1.4), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
				})
			}
		})
		if cfg.actionLabel != nil {
			ui.Show(func() bool { return cfg.actionLabel() != "" }, func() {
				btn := ui.ButtonBase().Style(sty.Height(26), sty.Padding(0, 10), sty.Radius(7), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer), sty.TextColor(func() sty.Color { return readTheme().Foreground })).FocusRing(false).Label(cfg.actionLabel)
				hover := ui.NewSignal(false)
				btn.OnHover(hover.Set)
				hov := ui.AnimateTo(func() float32 { return motion.Bool(hover.Get()) }, motion.Color)
				sc := motion.PressScale(btn, 0.95)
				btn.Style(sty.Scale(sc.Get), sty.Dynamic(func() sty.Attr {
					t := readTheme()
					h := hov.Get()
					return sty.Of(sty.Background(t.Secondary.MixOklab(t.Hover, h)))
				}))

				btn.Children(func() {
					ui.Text(cfg.actionLabel).Style(sty.FontSize(12), sty.FontWeight(500), sty.SingleLine(true))
				})
				if cfg.onAction != nil {
					btn.OnClick(cfg.onAction)
				}
			})
		}
		if cfg.onDismiss != nil {
			btn := ui.ButtonBase().Style(sty.Width(20), sty.Height(20), sty.Shrink(0), sty.Radius(999), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).
				FocusRing(false).Label("Dismiss")
			hover := ui.NewSignal(false)
			btn.OnHover(hover.Set)
			hov := ui.AnimateTo(func() float32 { return motion.Bool(hover.Get()) }, motion.Color)
			sc := motion.PressScale(btn, 0.88)
			btn.Style(sty.Scale(sc.Get), sty.Dynamic(func() sty.Attr {
				t := readTheme()
				h := hov.Get()
				return sty.Of(sty.TextColor(t.MutedText.MixOklab(t.Foreground, h)), sty.Background(t.Hover.Alpha(h)))
			}))

			btn.Children(func() {
				ui.Icon(closeIcon).Style(sty.Width(12), sty.Height(12))
			})
			btn.OnClick(cfg.onDismiss)
		}
	})
	return Alert{Element: el}
}

func variantStyle(t theme.Theme, v Variant) (sty.Color, *ui.SVG) {
	switch v {
	case Info:
		return t.Progress, infoIcon
	case Success:
		if t.Dark {
			return sty.Oklch(0.72, 0.16, 150), successIcon
		}
		return sty.Oklch(0.55, 0.16, 150), successIcon
	case Warning:
		if t.Dark {
			return sty.Oklch(0.78, 0.15, 78), warnIcon
		}
		return sty.Oklch(0.62, 0.16, 75), warnIcon
	case Destructive:
		return t.Destructive, errorIcon
	default:
		return sty.Color{}, infoIcon
	}
}

func materialFor(cfg config, sk skin, accent sty.Color) ui.Material {
	var tint sty.Color
	if accent.A > 0 {
		tint = accent.Alpha(0.12)
	}
	switch sk {
	case skinLiquid:
		return face.Liquid{Tint: tint}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Tint: tint, Refraction: 28, Bezel: 14, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
