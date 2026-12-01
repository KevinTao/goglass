// Package radio draws Solid Glass's radio group — circular glass rings with a
// spring-animated selection dot — for mygo's native UI.
//
//	plan := 0
//	radio.New(c, &plan, radio.Labels("Starter", "Pro", "Enterprise"), radio.Name("Plan"))
//
// Behaviour — clicking, arrow keys inside one stop of Tab, Space, and assistive
// technology's radio group role — builds on ui.RadioBase.
package radio

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a radio button's circle and label dimensions.
type Size int

const (
	// SM is a 14 DIP ring with 12.8 DIP text.
	SM Size = iota
	// MD is a 16 DIP ring with 14 DIP text: the default.
	MD
	// LG is a 20 DIP ring with 14 DIP text.
	LG
)

// Sizes lists the sizes of a radio group.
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

// Item is one option of a radio group.
type Item struct {
	Label       string
	Description string
	Name        string
	Disabled    bool
}

// Labels creates items from label strings alone.
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, l := range labels {
		items[i].Label = l
	}
	return items
}

// Option configures a radio group before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Horizontal lays out the radio items in a row instead of a column.
func Horizontal(horizontal bool) Option {
	return optionFunc(func(cfg *config) { cfg.horizontal = horizontal })
}

// Name sets the accessible name of the radio group ("Options" by default).
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Tint sets the active ring/dot color (theme.Progress by default).
func Tint(color ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Disabled disables the entire radio group.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// Solid draws the radio rings as the stylesheet does (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the radio rings on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the radio rings with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Face builds a custom material for a radio ring.
type Face func(t theme.Theme, chosen bool) ui.Material

// LiquidWith draws the radio rings with a caller-provided material.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = face
	})
}

// OnChange runs fn with the selected index whenever the user changes selection.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	size       Size
	horizontal bool
	name       string
	tint       ui.Color
	disabled   bool
	skin       skin
	face       Face
	onChange   func(int)
}

// Group is a built radio group.
type Group struct {
	ui.Element
	selected *int
}

// Selected returns the currently chosen index.
func (g Group) Selected() int {
	if g.selected == nil {
		return -1
	}
	return *g.selected
}

type metrics struct {
	ring, dot, font, gap, itemGap float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{ring: 14, dot: 6, font: 12.8, gap: 7, itemGap: 8}
	case LG:
		return metrics{ring: 20, dot: 9, font: 14, gap: 10, itemGap: 12}
	default:
		return metrics{ring: 16, dot: 7, font: 14, gap: 8, itemGap: 10}
	}
}

// New builds a radio group selecting an index in items into *selected.
func New(c *ui.Context, selected *int, items []Item, opts ...Option) Group {
	cfg := config{size: MD, name: "Options"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selected == nil {
		return Group{}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size)
	tint := cfg.tint
	if tint == ui.Transparent {
		tint = t.Progress
	}

	var group ui.Element
	if cfg.horizontal {
		group = ui.Row(c).Wrap().Gap(m.itemGap * 1.5).AlignItems(ui.Start).FocusGroup(ui.Horizontal)
	} else {
		group = ui.Column(c).Gap(m.itemGap).AlignItems(ui.Start).FocusGroup(ui.Vertical)
	}
	if !group.Valid() {
		return Group{Element: group, selected: selected}
	}
	group.Role(ui.RoleRadioGroup).Label(cfg.name)

	changed := false
	group.Children(func() {
		for i, item := range items {
			disabled := cfg.disabled || item.Disabled
			row := ui.RadioBase(c, selected, i)
			if !row.Valid() {
				continue
			}
			align := ui.Center
			if item.Description != "" {
				align = ui.Start
			}
			row.Shrink(0).
				Gap(m.gap).
				AlignItems(align).
				FocusRing(false).
				DimDisabled(false).
				Disabled(disabled).
				Cursor(ui.CursorPointer)
			accName := item.Label
			if accName == "" {
				accName = item.Name
			}
			if accName != "" {
				row.Label(accName)
			}

			enabled := row.AnimateTo("gg:rad-on", boolFloat(!disabled), motion.Color)
			if enabled < 1 {
				row.Opacity(0.5 + 0.5*enabled)
			}

			chosen := *selected == i
			mix := row.AnimateTo("gg:rad-chosen", boolFloat(chosen), motion.Color)
			dotScale := row.AnimateTo("gg:rad-dot", boolFloat(chosen), motion.Toggle)
			focus := row.AnimateTo("gg:rad-focus", boolFloat(row.FocusVisible() && !disabled), motion.Color)
			hovered := row.Hovered() && !disabled
			ringScale := motion.PressScale(row, "gg:rad-press", row.Pressed() && !disabled, 0.92)
			mat := ringMaterial(t, cfg, m, tint, chosen)

			row.Children(func() {
				circle := ui.Box(c).Size(m.ring, m.ring).Shrink(0).Radius(m.ring / 2).
					AlignItems(ui.Center).Justify(ui.Center)
				if ringScale != 1 {
					circle.Scale(ringScale, ringScale)
				}
				if item.Description != "" {
					circle.Margin(2, 0, 0, 0)
				}
				if mat != nil {
					circle.Material(mat)
				}
				circle.Draw(func(p *ui.Painter, r ui.Rect) {
					rad := m.ring / 2
					if mat == nil || p.Preferences().ReduceTransparency {
						offFill := t.Field
						if hovered && !chosen {
							offFill = t.Hover
						}
						onFill := tint.Alpha(t.PrimarySolid)
						fill := offFill.MixOklab(onFill, clamp(mix, 0, 1))
						edge := t.FieldEdge.MixOklab(theme.Mix(tint, t.PrimaryEdge, 55), clamp(mix, 0, 1))
						top := t.FieldRim.MixOklab(t.PrimaryRim, clamp(mix, 0, 1))
						face.Draw(p, r, rad, t.Hairline, fill, edge, []face.Line{{Y: t.Hairline, C: top}}, 1)
					}
					if dotScale > 0.05 {
						d := m.dot * dotScale
						p.Fill(ui.Rect{
							X: r.X + (r.W-d)/2,
							Y: r.Y + (r.H-d)/2,
							W: d, H: d,
						}, t.PrimaryText.Alpha(clamp(dotScale, 0, 1)), d/2)
					}
				})
				if focus > 0.01 {
					circle.DrawOver(func(p *ui.Painter, r ui.Rect) {
						off, w := float32(1), float32(2)
						rad := m.ring / 2
						p.Stroke(ui.Rect{X: r.X - off - w, Y: r.Y - off - w, W: r.W + 2*(off+w), H: r.H + 2*(off+w)},
							t.FocusLine.Alpha(focus), rad+off+w, w)
						p.Stroke(ui.Rect{X: r.X - off, Y: r.Y - off, W: r.W + 2*off, H: r.H + 2*off},
							t.Background.Alpha(focus), rad+off, off)
					})
				}
				if item.Label != "" || item.Description != "" {
					ui.Column(c).Gap(2).Children(func() {
						if item.Label != "" {
							ui.Text(c, item.Label).FontSize(m.font).FontWeight(500).TextColor(t.Foreground).SingleLine()
						}
						if item.Description != "" {
							ui.Text(c, item.Description).FontSize(max(m.font-1.5, 11.5)).TextColor(t.MutedText)
						}
					})
				}
			})
			if row.Changed() {
				changed = true
			}
		}
	})

	if changed {
		group.SetChanged()
		if cfg.onChange != nil {
			cfg.onChange(*selected)
		}
	}
	return Group{Element: group, selected: selected}
}

func ringMaterial(t theme.Theme, cfg config, m metrics, tint ui.Color, chosen bool) ui.Material {
	var matTint ui.Color
	if chosen {
		matTint = tint
	}
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Tint: matTint, Interactive: true}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Tint: matTint,
			Refraction: m.ring * 0.6, Bezel: m.ring * 0.35, Specular: true, Interactive: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t, chosen)
		}
	}
	return nil
}

func clamp(v, lo, hi float32) float32 { return min(max(v, lo), hi) }

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
