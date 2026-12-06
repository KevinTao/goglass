// Package accordion draws Solid Glass's collapsible accordion — stacked glass
// sections that expand and collapse with spring-rotated chevrons — for mygo's
// native UI.
//
//	accordion.New(c, []accordion.Item{
//		{Title: "Reasoning", DefaultOpen: true, Body: func() { ui.Text(c, "…") }},
//		{Title: "Tool calls", Badge: "3", Body: func() { ui.Text(c, "…") }},
//	})
package accordion

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/itemstate"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Item is one collapsible section of an accordion.
type Item struct {
	Title       string
	Subtitle    string
	Leading     *ui.SVG
	Badge       string
	Body        func()
	DefaultOpen bool
	// Open optionally controls this item's expanded state externally.
	Open     *bool
	Disabled bool
}

// Option configures an accordion before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Multiple allows more than one item to stay open at the same time (false by
// default, so opening one closes the others).
func Multiple(multiple bool) Option {
	return optionFunc(func(cfg *config) { cfg.multiple = multiple })
}

// Small tightens padding and header typography.
func Small(small bool) Option {
	return optionFunc(func(cfg *config) { cfg.small = small })
}

// OnToggle runs fn when the user toggles an item.
func OnToggle(fn func(index int, open bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onToggle = fn })
}

// ItemIDs keeps expanded state and header identity with each item across
// reorders. IDs follow item order. Missing, empty, or repeated IDs after the
// first occurrence use the item's index.
func ItemIDs(ids []string) Option {
	return optionFunc(func(cfg *config) { cfg.itemIDs = ids })
}

// Solid draws the accordion on the card's glass pane (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the accordion on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the accordion with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the accordion with a caller-provided material.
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
	multiple bool
	small    bool
	onToggle func(int, bool)
	skin     skin
	face     ui.Material
	itemIDs  []string
}

// Accordion is a built accordion element.
type Accordion struct{ ui.Element }

var chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// New builds a glass accordion of items.
func New(c *ui.Context, items []Item, opts ...Option) Accordion {
	cfg := config{}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	t := theme.Resolve(c)
	radius := t.Radius
	padX, padY, font := float32(16), float32(12), float32(14)
	if cfg.small {
		padX, padY, font = 12, 9, 13
	}

	el := ui.Column(c).Shrink(0).Radius(radius).Clip().TextColor(t.Foreground)
	if !el.Valid() {
		return Accordion{Element: el}
	}

	switch cfg.skin {
	case skinLiquid:
		el.Material(glass.Glass{})
	case skinLens:
		el.Material(liquid.Material{Style: liquid.Regular, Refraction: 36, Bezel: 18, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced())
	case skinCustom:
		if cfg.face != nil {
			el.Material(cfg.face)
		} else {
			el.Material(glass.Glass{})
		}
	default:
		face.ApplyPane(c, el, t.Blur, t.Card)
		el.Draw(card.Edge(t, radius))
	}
	el.Shadow(0, 1, 2, 0, t.Contact).Shadow(0, 10, 28, -14, t.Shade)

	states := itemstate.Flags(c, el, items, cfg.itemIDs, func(item Item) bool { return item.DefaultOpen })
	for i, item := range items {
		if item.Open != nil {
			*states[i].Value = *item.Open
		}
	}
	isOpen := func(i int) bool { return *states[i].Value }
	setOpen := func(i int, v bool) {
		if items[i].Open != nil {
			*items[i].Open = v
		}
		*states[i].Value = v
	}

	toggledIdx, toggledVal := -1, false
	el.Children(func() {
		for i, item := range items {
			open := isOpen(i)
			if i > 0 {
				ui.Box(c).Height(t.Hairline).FillWidth().Background(t.Border)
			}
			hdr := ui.ButtonBase(c.Key(states[i].Key)).
				FillWidth().
				Padding(padY, padX).
				Gap(10).
				AlignItems(ui.Center).
				Justify(ui.Start).
				FocusRing(false).
				Disabled(item.Disabled).
				Expanded(open).
				Cursor(ui.CursorPointer)
			if item.Title != "" {
				hdr.Label(item.Title)
			}
			face.FocusInset(hdr, t.FocusLine, t.ControlRadius)
			hov := hdr.AnimateTo("gg:acc-hov", motion.Bool(hdr.Hovered() && !item.Disabled), motion.Color)
			if hov > 0.01 {
				hdr.Background(t.HoverFaint.Alpha(hov))
			}
			hdr.Children(func() {
				if item.Leading != nil {
					ui.Icon(c, item.Leading).Size(16, 16).TextColor(t.MutedText)
				}
				ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
					if item.Title != "" {
						ui.Text(c, item.Title).FontSize(font).FontWeight(500).TextColor(t.Foreground).SingleLine()
					}
					if item.Subtitle != "" {
						ui.Text(c, item.Subtitle).FontSize(font - 2).TextColor(t.MutedText).SingleLine()
					}
				})
				if item.Badge != "" {
					ui.Box(c).Padding(1, 6).Radius(999).Background(t.Secondary).Shrink(0).
						AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						ui.Text(c, item.Badge).FontSize(11).FontWeight(600).TextColor(t.Foreground).SingleLine()
					})
				}
				turn := float32(0)
				if open {
					turn = 180
				}
				angle := hdr.AnimateTo("gg:acc-chev", turn, motion.Toggle)
				ui.Box(c).Size(16, 16).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Icon(c, chevronIcon).Size(14, 14).Rotate(angle).TextColor(t.MutedText)
				})
			})

			if hdr.Clicked() && !item.Disabled {
				next := !open
				if next && !cfg.multiple {
					for j := range items {
						if j != i {
							setOpen(j, false)
						}
					}
				}
				setOpen(i, next)
				toggledIdx, toggledVal = i, next
				c.AnimationFrame()
			}

			show := hdr.AnimateTo("gg:acc-body", motion.Bool(isOpen(i)), motion.Color)
			if isOpen(i) && item.Body != nil {
				body := ui.Column(c).Padding(0, padX, padY+2, padX).Gap(8).Opacity(show)
				if show < 0.999 && !c.Preferences().ReduceMotion {
					body.Translate(0, -4*(1-show))
				}
				body.Children(item.Body)
			}
		}
	})

	if toggledIdx >= 0 && cfg.onToggle != nil {
		cfg.onToggle(toggledIdx, toggledVal)
	}
	return Accordion{Element: el}
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
