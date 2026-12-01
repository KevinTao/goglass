// Package popover draws Solid Glass's floating popover — a pane of the
// thickest glass anchored to any trigger element — for mygo's native UI.
//
//	btn := button.New(c, "Filter", button.Outline)
//	if btn.Clicked() { app.filterOpen = !app.filterOpen }
//	popover.New(c, btn.Element, &app.filterOpen, func() {
//		ui.Text(c, "Filter options…")
//	}, popover.Title("Filters"), popover.Width(260))
//
// Behaviour — anchoring, Escape and outside-click dismissal — comes from
// ui.PopoverBase.
package popover

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Placement controls where the popover attaches relative to its anchor.
type Placement int

const (
	BottomStart Placement = iota
	BottomEnd
	TopStart
	TopEnd
	RightStart
	LeftStart
)

func (p Placement) apply(cfg *config) { cfg.placement = p }

// Option configures a popover before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets an optional heading at the top of the popover.
func Title(title string) Option {
	return optionFunc(func(cfg *config) { cfg.title = title })
}

// Description sets an optional muted line below the title.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// Width sets an explicit width for the popover panel in DIPs.
func Width(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.width = dips })
}

// Padding sets the panel's inner padding in DIPs (14 by default).
func Padding(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.padding = dips })
}

// OnDismiss runs fn when the popover is closed via Escape or clicking outside.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Solid draws the popover as the stylesheet's thickest popover pane (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the popover on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the popover with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the popover with a caller-provided material.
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
	title       string
	description string
	width       float32
	padding     float32
	placement   Placement
	onDismiss   func()
	skin        skin
	face        ui.Material
}

// Popover is a built popover panel element (invalid while closed).
type Popover struct{ ui.Element }

type pane struct {
	blur glass.Blur
	fill ui.Color
}

func (m pane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	m.blur.PaintMaterial(p, r, radii)
	p.FillRadii(r, radii, m.fill)
}

// New shows a glass popover anchored to anchor while *open is true.
func New(c *ui.Context, anchor ui.Element, open *bool, content func(), opts ...Option) Popover {
	cfg := config{padding: 14, placement: BottomStart}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if open == nil || !anchor.Valid() {
		return Popover{}
	}

	t := theme.Resolve(c)
	radius := t.Radius

	panel := ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		switch cfg.placement {
		case BottomEnd:
			panel.AttachTo(anchor, ui.AnchorEnd, ui.AnchorEnd).Margin(6, 0, 0, 0)
		case TopStart:
			panel.AttachTo(anchor, ui.AnchorStart, ui.AnchorStart).Margin(0, 0, 6, 0)
		case TopEnd:
			panel.AttachTo(anchor, ui.AnchorEnd, ui.AnchorStart).Margin(0, 0, 6, 0)
		case RightStart:
			panel.AttachTo(anchor, ui.AnchorEnd, ui.AnchorStart).Margin(0, 0, 0, 6)
		case LeftStart:
			panel.AttachTo(anchor, ui.AnchorStart, ui.AnchorStart).Margin(0, 6, 0, 0)
		default: // BottomStart
			panel.AttachTo(anchor, ui.AnchorStart, ui.AnchorEnd).Margin(6, 0, 0, 0)
		}

		if cfg.width > 0 {
			panel.Width(cfg.width)
		}
		panel.Padding(cfg.padding).Gap(10).Radius(radius).TextColor(t.Foreground).FocusRing(false).
			Shadow(0, 24, 60, -18, t.Shade).Shadow(0, 6, 16, -6, t.Lift)
		if cfg.title != "" {
			panel.Label(cfg.title)
		}

		mat := materialFor(cfg)
		if mat != nil {
			panel.Material(mat)
		} else {
			if t.Blur > 0 {
				panel.Material(pane{blur: glass.Blur{Radius: t.Blur}, fill: t.Popover})
			} else {
				panel.Background(t.Popover)
			}
			panel.Draw(func(p *ui.Painter, r ui.Rect) {
				face.Draw(p, r, radius, 0, ui.Color{}, ui.Color{}, []face.Line{
					{Y: t.Hairline, C: t.Rim},
					{Y: -t.Hairline, C: t.PopoverUnder},
				}, 1)
				face.Ring(p, r, radius, t.Hairline, t.PopoverEdge)
			})
		}

		pop := motion.Enter(panel, "gg:popover-pop", motion.Pop)
		var dx, dy float32
		switch cfg.placement {
		case TopStart, TopEnd:
			dy = 5 * (1 - pop)
		case RightStart:
			dx = -5 * (1 - pop)
		case LeftStart:
			dx = 5 * (1 - pop)
		default:
			dy = -5 * (1 - pop)
		}
		panel.Opacity(motion.Clamp01(pop)).Translate(dx, dy).Scale(0.95+0.05*pop, 0.95+0.05*pop)

		panel.Children(func() {
			if cfg.title != "" || cfg.description != "" {
				ui.Column(c).Gap(2).Children(func() {
					if cfg.title != "" {
						ui.Text(c, cfg.title).FontSize(14).FontWeight(600).TextColor(t.Foreground).SingleLine()
					}
					if cfg.description != "" {
						ui.Text(c, cfg.description).FontSize(12.5).TextColor(t.MutedText)
					}
				})
			}
			if content != nil {
				content()
			}
		})
	})

	if panel.Dismissed() && cfg.onDismiss != nil {
		cfg.onDismiss()
	}
	return Popover{Element: panel}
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
