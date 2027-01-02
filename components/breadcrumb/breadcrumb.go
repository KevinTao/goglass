// Package breadcrumb draws Solid Glass's navigation breadcrumb trail —
// clickable ancestor crumbs separated by chevrons or custom dividers, with
// optional glass pill chrome — for mygo's native UI.
//
//	breadcrumb.New(breadcrumb.Labels("Workspace", "goglass", "Components"),
//		breadcrumb.OnSelect(func(i int) { navigate(i) }))
package breadcrumb

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects breadcrumb typography and padding.
type Size int

const (
	SM Size = iota
	MD
	LG
)

// Sizes lists all breadcrumb sizes.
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

// Item is one segment of a breadcrumb trail.
type Item struct {
	Label    string
	Leading     *ui.SVG
	LeadingIcon icon.Spec
	OnClick  func()
	Disabled bool
}

// Labels creates breadcrumb items from label strings alone.
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, l := range labels {
		items[i].Label = l
	}
	return items
}

// Option configures a breadcrumb before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Separator overrides the default chevron separator with custom text (e.g. "/").
func Separator(sep string) Option {
	return optionFunc(func(cfg *config) { cfg.separator = sep })
}

// Name sets the accessible name of the navigation trail ("Breadcrumb" by default).
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Name[V ui.StringValue](name V) Option {
	fn := values.String(name)
	return optionFunc(func(cfg *config) { cfg.name = fn })
}

// OnSelect runs fn with the clicked ancestor index.
func OnSelect(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onSelect = fn })
}

// Pill wraps the breadcrumb trail in a glass pill container (true by default).
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// Skin selects the breadcrumb container surface skin (Solid, Liquid, or Lens)
// and updates in place without rebuilding the breadcrumb when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the breadcrumb container as the stylesheet's glass pill (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the breadcrumb container on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the breadcrumb container with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the breadcrumb container with a caller-provided material.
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

// Feedback configures decorative hover and press feedback intensity for
// clickable breadcrumb items.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	policy         face.SurfacePolicy
	feedbackSource feedback.Source
	size           Size
	separator string
	name      func() string
	onSelect  func(int)
	pill      bool
	skin      skin
	skinFn    func() theme.Skin
	face      ui.Material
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

// Breadcrumb is a built breadcrumb element.
type Breadcrumb struct{ ui.Element }

type metrics struct {
	height, padX, gap, font, icon float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{height: 26, padX: 9, gap: 4, font: 12, icon: 12}
	case LG:
		return metrics{height: 36, padX: 13, gap: 6, font: 14, icon: 15}
	default:
		return metrics{height: 30, padX: 11, gap: 5, font: 13, icon: 14}
	}
}

var chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))

// New builds a glass breadcrumb navigation trail.
func New(items []Item, opts ...Option) Breadcrumb {
	c := ui.Current()
	cfg := config{size: MD, name: func() string { return "Breadcrumb" }, pill: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	radius := m.height / 2

	el := ui.Row().Style(sty.Shrink(0), sty.Align(sty.Center), sty.Gap(m.gap)).
		Role(ui.RoleNavigation).Label(cfg.name)
	if !el.Valid() {
		return Breadcrumb{Element: el}
	}

	if cfg.pill {
		el.Style(sty.Height(m.height), sty.Padding(0, m.padX), sty.Radius(radius))
		ui.Effect(func() {
			t := readTheme()
			if mat := materialFor(cfg, cfg.resolveSkin(), m); mat != nil {
				el.Material(mat)
			} else if t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			} else {
				el.Material(nil)
			}
			el.Repaint()
		})
		el.Style(sty.Dynamic(func() sty.Attr {
			if materialFor(cfg, cfg.resolveSkin(), m) != nil {
				return sty.Attr{}
			}
			return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(sty.Transparent))
		}))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if materialFor(cfg, ui.Untrack(cfg.resolveSkin), m) != nil {
				return
			}
			t := ui.Untrack(readTheme)
			fill := t.Control
			if t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
				bg := p.Theme().Background
				bg.A = 255
				fill = fill.Over(bg)
			}
			face.Control(p, r, radius, t.Hairline, fill, t.Edge, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, t)
		})
	}

	el.Children(func() {
		for i, item := range items {
			if i > 0 {
				if cfg.separator != "" {
					ui.Text(cfg.separator).Style(sty.FontSize(m.font-1), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true))
				} else {
					ui.Icon(chevronIcon).Style(sty.Width(m.icon-1), sty.Height(m.icon-1), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
				}
			}
			isCurrent := i == len(items)-1
			if isCurrent || item.Disabled {
				disabled := item.Disabled && !isCurrent
				weight := 600
				if disabled {
					weight = 500
				}
				color := func() sty.Color {
					t := readTheme()
					if disabled {
						return t.MutedText.Alpha(0.55)
					}
					return t.Foreground
				}
				ui.Row().Style(sty.Gap(4), sty.Align(sty.Center)).Children(func() {
					if item.Leading != nil {
						ui.Icon(item.Leading).Style(sty.Width(m.icon), sty.Height(m.icon), sty.TextColor(color))
					}
					ui.Text(item.Label).Style(sty.FontSize(m.font), sty.FontWeight(weight), sty.TextColor(color), sty.SingleLine(true))
				})
				continue
			}

			idx := i
			it := item
			btn := ui.ButtonBase().Style(sty.Padding(2, 5), sty.Gap(4), sty.Radius(6), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).FocusRing(false).Label(it.Label)
			hover := ui.NewSignal(false)
			btn.OnHover(hover.Set)
			hov := ui.AnimateTo(func() float32 {
				res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences())
				if res.Hover == feedback.None {
					return 0
				}
				return motion.Bool(hover.Get())
			}, motion.Color)
			sc := motion.PressScale(btn, .95)
			btn.Style(
				sty.TextColor(func() sty.Color {
					t := readTheme()
					return t.MutedText.MixOklab(t.Foreground, hov.Get())
				}),
				sty.Background(func() sty.Color {
					res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences())
					if res.Hover < feedback.Medium {
						return sty.Transparent
					}
					return readTheme().HoverFaint.Alpha(hov.Get())
				}),
				sty.Scale(func() float32 {
					gain := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences()).Gain
					return 1 - (1-sc.Get())*gain
				}),
			)
			btn.Children(func() {
				if spec := icon.Resolve(it.LeadingIcon, it.Leading); spec.IsSet() {
					spec.Mount(icon.MountOptions{Size: m.icon, Within: btn})
				}
				ui.Text(it.Label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.SingleLine(true))
			})
			btn.OnClick(func() {
				if it.OnClick != nil {
					it.OnClick()
				}
				if cfg.onSelect != nil {
					cfg.onSelect(idx)
				}
			})
		}
	})
	return Breadcrumb{Element: el}
}

func materialFor(cfg config, sk skin, m metrics) ui.Material {
	switch sk {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Refraction: m.height * 0.55, Bezel: m.height * 0.35, Specular: true,
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}
