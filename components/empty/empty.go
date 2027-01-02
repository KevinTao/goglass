// Package empty draws Solid Glass's empty-state placeholder — a centered icon,
// title, muted description, and optional action slot inside an optional glass
// frame — for mygo's native UI.
//
//	empty.New("No deployments yet",
//		empty.Description("Push a commit or trigger a manual run to see activity here."),
//		empty.Icon(rocketIcon),
//		empty.Action(func() {
//			button.New("Create deployment", button.Primary, button.SM, button.OnClick(create))
//		}),
//	)
package empty

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Option configures an empty state before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Description sets the muted helper text below the title.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Description[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.description = fn })
}

// Illustration replaces the entire icon badge, regardless of option order.
// Its children share a centered, width-constrained row and are decorative.
// The last Illustration wins. A nil builder restores Icon or the default.
func Illustration(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.illustration = build })
}

// TitleStyle overrides title typography after the regular or Small defaults.
func TitleStyle(attrs ...sty.Attr) Option {
	return optionFunc(func(cfg *config) { cfg.titleStyle = attrs })
}

// DescriptionStyle overrides the helper text style after the size defaults.
func DescriptionStyle(attrs ...sty.Attr) Option {
	return optionFunc(func(cfg *config) { cfg.descriptionStyle = attrs })
}

// Icon sets the icon above the title. A nil icon removes the badge.
func Icon(ic *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.icon = ic; cfg.iconSpec = icon.Spec{}; cfg.customIcon = true })
}

// IconSpec sets the icon above the title using a unified icon.Spec (SVG,
// SF Symbol, or animated PulsoIcon). An unset Spec removes the badge.
func IconSpec(spec icon.Spec) Option {
	return optionFunc(func(cfg *config) { cfg.iconSpec = spec; cfg.customIcon = true })
}

// Action builds an optional action row (e.g. primary/secondary buttons) below
// the description.
func Action(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.action = build })
}

// Small uses compact vertical padding and smaller typography.
func Small(small bool) Option {
	return optionFunc(func(cfg *config) { cfg.small = small })
}

// Framed draws the empty state inside a glass card frame (true by default).
func Framed(framed bool) Option {
	return optionFunc(func(cfg *config) { cfg.framed = framed })
}

// Skin selects the frame surface skin (Solid, Liquid, or Lens) and updates in
// place without rebuilding the empty state when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the frame as the stylesheet's glass card (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the frame on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the frame with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the frame with a caller-provided material.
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
	policy                       face.SurfacePolicy
	description                  func() string
	icon                         *ui.SVG
	iconSpec                     icon.Spec
	customIcon                   bool
	illustration                 func()
	titleStyle, descriptionStyle []sty.Attr
	action                       func()
	small                        bool
	framed                       bool
	skin                         skin
	skinFn                       func() theme.Skin
	face                         ui.Material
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

// Empty is a built empty-state placeholder element.
type Empty struct{ ui.Element }

var defaultIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/></svg>`))

// New builds an empty-state placeholder with title.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string for title.
func New[V ui.StringValue](title V, opts ...Option) Empty {
	c := ui.Current()
	titleFn := values.String(title)

	cfg := config{framed: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == skinCustom)
	radiusFor := func(t theme.Theme) float32 { return t.Radius * 1.2 }
	padY, padX, gap := float32(36), float32(28), float32(10)
	badgeSize, iconSize := float32(44), float32(22)
	titleSize, descSize := float32(15), float32(13)
	if cfg.small {
		padY, padX, gap = 22, 20, 8
		badgeSize, iconSize = 36, 18
		titleSize, descSize = 14, 12.5
	}

	el := cfg.policy.Column(func() bool { return cfg.framed && (cfg.resolveSkin() != skinSolid || readTheme().Blur > 0) }).Style(sty.Width(sty.Fill), sty.Padding(padY, padX), sty.Gap(gap), sty.Align(sty.Center), sty.Justify(sty.Center), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	enter := motion.Enter(el, motion.Pop)
	el.Style(sty.Opacity(func() float32 { return motion.Clamp01(enter.Get()) }), sty.Y(func() float32 { return (1 - enter.Get()) * 8 }))

	if cfg.framed {
		el.Style(sty.Radius(func() float32 { return radiusFor(readTheme()) }), sty.Overflow(sty.Clip))
		ui.Effect(func() {
			t := readTheme()
			if mat := materialFor(cfg, cfg.resolveSkin()); mat != nil {
				el.Material(mat)
			} else {
				el.Material(face.Pane(t.Blur, t.Card))
			}
			el.Repaint()
		})
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if materialFor(cfg, ui.Untrack(cfg.resolveSkin)) != nil {
				return
			}
			t := ui.Untrack(readTheme)
			face.FrameEdge(p, r, radiusFor(t), t)
		})
	}

	icSpec := icon.SVG(defaultIcon)
	if cfg.customIcon {
		icSpec = icon.Resolve(cfg.iconSpec, cfg.icon)
	}

	el.Children(func() {
		if cfg.illustration != nil {
			slot := ui.Row().AccessHidden(true).IgnoreInput(true).Style(sty.Width(sty.Fill), sty.MinWidth(0),
				sty.Align(sty.Center), sty.Justify(sty.Center), sty.Overflow(sty.Clip),
				sty.TextColor(func() sty.Color { return readTheme().MutedText }))
			slot.Children(func() {
				art := ui.Row().Style(sty.Shrink(0)).Children(cfg.illustration)
				available, natural := slot.Size(), art.Size()
				// Measure before transforms, so scaling never feeds back into
				// the intrinsic size. Reclaim the unused space on both axes.
				art.Style(sty.Dynamic(func() sty.Attr {
					w, size := available.Get().Width, natural.Get()
					if size.Width <= w || size.Width == 0 {
						return sty.Of(sty.Scale(1), sty.Margin(0))
					}
					k := w / size.Width
					return sty.Of(sty.Scale(k), sty.Margin((k-1)*size.Height/2, (w-size.Width)/2))
				}))
			})
		} else if icSpec.IsSet() {
			badge := ui.Row().Style(sty.Width(badgeSize), sty.Height(badgeSize), sty.Align(sty.Center), sty.Justify(sty.Center),
				sty.TextColor(func() sty.Color { return readTheme().MutedText }))
			face.ApplyMutedControl(badge, readTheme, func() bool { return cfg.resolveSkin() == skinSolid },
				func(t theme.Theme) (float32, sty.Color) { return badgeSize / 2, t.ControlRim })
			sc := motion.Enter(badge, motion.Toggle)
			badge.Style(sty.Scale(func() float32 { return .85 + .15*sc.Get() }))
			badge.Children(func() {
				icSpec.Mount(icon.MountOptions{Size: iconSize})
			})
		}
		ui.Show(func() bool { return titleFn() != "" }, func() {
			ui.Text(titleFn).Style(sty.Width(sty.Fill), sty.FontSize(titleSize), sty.FontWeight(600), sty.LineHeight(1.3), sty.TextAlign(sty.Center), sty.TextColor(func() sty.Color { return readTheme().Foreground })).Style(cfg.titleStyle...)
		})
		if cfg.description != nil {
			ui.Show(func() bool { return cfg.description() != "" }, func() {
				ui.Text(cfg.description).Style(sty.Width(sty.Fill), sty.FontSize(descSize), sty.LineHeight(1.45), sty.MaxWidth(360), sty.TextAlign(sty.Center), sty.TextColor(func() sty.Color { return readTheme().MutedText })).Style(cfg.descriptionStyle...)
			})
		}
		if cfg.action != nil {
			ui.Row().Style(sty.Margin(6, 0, 0, 0), sty.Gap(8), sty.Align(sty.Center), sty.Justify(sty.Center)).
				Children(cfg.action)
		}
	})

	return Empty{Element: el}
}

func materialFor(cfg config, sk skin) ui.Material {
	switch sk {
	case skinLiquid:
		return face.Liquid{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 36, Bezel: 18, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
