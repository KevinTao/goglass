// Package breadcrumb draws Solid Glass's navigation breadcrumb trail —
// clickable ancestor crumbs separated by chevrons or custom dividers, with
// optional glass pill chrome — for mygo's native UI.
//
//	breadcrumb.New(c, breadcrumb.Labels("Workspace", "goglass", "Components"),
//		breadcrumb.OnSelect(func(i int) { navigate(i) }))
package breadcrumb

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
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
	Leading  *ui.SVG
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
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// OnSelect runs fn with the clicked ancestor index.
func OnSelect(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onSelect = fn })
}

// Pill wraps the breadcrumb trail in a glass pill container (true by default).
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// Solid draws the breadcrumb container as the stylesheet's glass pill (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the breadcrumb container on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the breadcrumb container with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the breadcrumb container with a caller-provided material.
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
	size      Size
	separator string
	name      string
	onSelect  func(int)
	pill      bool
	skin      skin
	face      ui.Material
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
func New(c *ui.Context, items []Item, opts ...Option) Breadcrumb {
	cfg := config{size: MD, name: "Breadcrumb", pill: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size)
	radius := m.height / 2

	el := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(m.gap).
		Role(ui.RoleNavigation).Label(cfg.name)
	if !el.Valid() {
		return Breadcrumb{Element: el}
	}

	if cfg.pill {
		el.Height(m.height).Padding(0, m.padX).Radius(radius)
		mat := materialFor(cfg, m)
		if mat != nil {
			el.Material(mat)
		} else {
			fill := t.Control
			if t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			} else {
				fill = face.FlatFill(c, fill)
			}
			el.Border(t.Hairline, ui.Transparent)
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				face.Draw(p, r, radius, t.Hairline, fill, t.Edge, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, 1)
			})
		}
	}

	el.Children(func() {
		for i, item := range items {
			if i > 0 {
				if cfg.separator != "" {
					ui.Text(c, cfg.separator).FontSize(m.font - 1).TextColor(t.MutedText).SingleLine()
				} else {
					ui.Icon(c, chevronIcon).Size(m.icon-1, m.icon-1).TextColor(t.MutedText)
				}
			}
			isCurrent := i == len(items)-1
			if isCurrent || item.Disabled {
				color := t.Foreground
				weight := 600
				if item.Disabled && !isCurrent {
					color = t.MutedText.Alpha(0.55)
					weight = 500
				}
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					if item.Leading != nil {
						ui.Icon(c, item.Leading).Size(m.icon, m.icon).TextColor(color)
					}
					ui.Text(c, item.Label).FontSize(m.font).FontWeight(weight).TextColor(color).SingleLine()
				})
				continue
			}

			idx := i
			it := item
			btn := ui.ButtonBase(c).Padding(2, 5).Gap(4).Radius(6).
				AlignItems(ui.Center).Justify(ui.Center).
				Cursor(ui.CursorPointer).FocusRing(false).Label(it.Label)
			hov := btn.AnimateTo("gg:crumb-hov", motion.Bool(btn.Hovered()), motion.Color)
			sc := motion.PressScale(btn, "gg:crumb-press", btn.Pressed(), 0.95)
			btn.TextColor(t.MutedText.MixOklab(t.Foreground, hov))
			if hov > 0.01 {
				btn.Background(t.HoverFaint.Alpha(hov))
			}
			if sc != 1 {
				btn.Scale(sc, sc)
			}
			btn.Children(func() {
				if it.Leading != nil {
					ui.Icon(c, it.Leading).Size(m.icon, m.icon)
				}
				ui.Text(c, it.Label).FontSize(m.font).FontWeight(500).SingleLine()
			})
			if btn.Clicked() {
				if it.OnClick != nil {
					it.OnClick()
				}
				if cfg.onSelect != nil {
					cfg.onSelect(idx)
				}
			}
		}
	})
	return Breadcrumb{Element: el}
}

func materialFor(cfg config, m metrics) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Refraction: m.height * 0.55, Bezel: m.height * 0.35, Specular: true,
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}
