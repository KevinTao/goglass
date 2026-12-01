// Package empty draws Solid Glass's empty-state placeholder — a centered icon,
// title, muted description, and optional action slot inside an optional glass
// frame — for mygo's native UI.
//
//	empty.New(c, "No deployments yet",
//		empty.Description("Push a commit or trigger a manual run to see activity here."),
//		empty.Icon(rocketIcon),
//		empty.Action(func() {
//			if button.New(c, "Create deployment", button.Primary, button.SM).Clicked() { ... }
//		}),
//	)
package empty

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Option configures an empty state before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Description sets the muted helper text below the title.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// Icon sets a custom icon shown above the title.
func Icon(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.icon = icon; cfg.customIcon = true })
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

// Solid draws the frame as the stylesheet's glass card (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the frame on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the frame with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the frame with a caller-provided material.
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
	description string
	icon        *ui.SVG
	customIcon  bool
	action      func()
	small       bool
	framed      bool
	skin        skin
	face        ui.Material
}

// Empty is a built empty-state placeholder element.
type Empty struct{ ui.Element }

var defaultIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/></svg>`))

type pane struct {
	blur glass.Blur
	fill ui.Color
}

func (m pane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	m.blur.PaintMaterial(p, r, radii)
	p.FillRadii(r, radii, m.fill)
}

// New builds an empty-state placeholder with title.
func New(c *ui.Context, title string, opts ...Option) Empty {
	cfg := config{framed: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	radius := t.Radius * 1.2
	padY, padX, gap := float32(36), float32(28), float32(10)
	badgeSize, iconSize := float32(44), float32(22)
	titleSize, descSize := float32(15), float32(13)
	if cfg.small {
		padY, padX, gap = 22, 20, 8
		badgeSize, iconSize = 36, 18
		titleSize, descSize = 14, 12.5
	}

	el := ui.Column(c).FillWidth().Padding(padY, padX).Gap(gap).
		AlignItems(ui.Center).Justify(ui.Center).
		TextColor(t.Foreground)
	if enter := motion.Enter(el, "gg:empty-in", motion.Pop); enter < 0.999 {
		el.Opacity(motion.Clamp01(enter)).Translate(0, (1-enter)*8)
	}

	if cfg.framed {
		el.Radius(radius).Clip()
		mat := materialFor(cfg)
		if mat != nil {
			el.Material(mat)
		} else {
			if t.Blur > 0 {
				el.Material(pane{blur: glass.Blur{Radius: t.Blur}, fill: t.Card})
			} else {
				el.Background(t.Card)
			}
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				face.Draw(p, r, radius, t.Hairline, ui.Color{}, t.Border, []face.Line{
					{Y: t.Hairline, C: t.Rim},
				}, 1)
			})
		}
	}

	ic := defaultIcon
	if cfg.customIcon {
		ic = cfg.icon
	}

	el.Children(func() {
		if ic != nil {
			badge := ui.Row(c).Size(badgeSize, badgeSize).Radius(999).
				AlignItems(ui.Center).Justify(ui.Center).
				Background(t.Muted).BorderWidth(t.Hairline).BorderColor(t.Border).
				TextColor(t.MutedText)
			if sc := motion.Enter(badge, "gg:empty-ic", motion.Toggle); sc < 0.999 {
				badge.Scale(0.85+0.15*sc, 0.85+0.15*sc)
			}
			badge.Children(func() {
				ui.Icon(c, ic).Size(iconSize, iconSize)
			})
		}
		if title != "" {
			ui.Text(c, title).FontSize(titleSize).FontWeight(600).LineHeight(1.3).
				TextAlign(ui.Center).TextColor(t.Foreground)
		}
		if cfg.description != "" {
			ui.Text(c, cfg.description).FontSize(descSize).LineHeight(1.45).
				MaxWidth(360).TextAlign(ui.Center).TextColor(t.MutedText)
		}
		if cfg.action != nil {
			ui.Row(c).Margin(6, 0, 0, 0).Gap(8).AlignItems(ui.Center).Justify(ui.Center).
				Children(cfg.action)
		}
	})

	return Empty{Element: el}
}

func materialFor(cfg config) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 36, Bezel: 18, Specular: true}
	case skinCustom:
		return cfg.face
	}
	return nil
}
