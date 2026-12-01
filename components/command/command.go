// Package command draws Solid Glass's ⌘K command palette — a centered glass
// modal with real-time search filtering, grouped commands, shortcut hints, and
// keyboard navigation — for mygo's native UI.
//
//	command.New(c, &app.cmdOpen, items,
//		command.Placeholder("Type a command or search…"),
//		command.OnSelect(func(i int) { ... }),
//	)
package command

import (
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Item describes one executable command in the palette.
type Item struct {
	Label       string
	Description string
	Group       string
	Leading     *ui.SVG
	Shortcut    string
	Disabled    bool
	OnSelect    func()
}

// Option configures a command palette before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Placeholder sets the search input's placeholder text.
func Placeholder(text string) Option {
	return optionFunc(func(cfg *config) { cfg.placeholder = text })
}

// EmptyText sets the message shown when no commands match the current query.
func EmptyText(text string) Option {
	return optionFunc(func(cfg *config) { cfg.emptyText = text })
}

// Width sets the palette panel's target width in DIPs (500 by default).
func Width(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.width = dips })
}

// MaxHeight sets the maximum height of the scrollable results list in DIPs
// (320 by default).
func MaxHeight(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.maxHeight = dips })
}

// OnSelect runs fn with the chosen item's original index in items.
func OnSelect(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onSelect = fn })
}

// OnDismiss runs fn whenever the palette is dismissed.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Solid draws the palette as the stylesheet's thickest popover pane (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the palette on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the palette with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the palette with a caller-provided material.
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
	placeholder string
	emptyText   string
	width       float32
	maxHeight   float32
	onSelect    func(int)
	onDismiss   func()
	skin        skin
	face        ui.Material
}

// Command is a built command palette. It embeds the panel ui.Element (invalid
// while closed).
type Command struct {
	ui.Element
	selected  int
	dismissed bool
}

// Selected returns the original index of the item activated in this frame, or
// -1 if none was selected.
func (cmd Command) Selected() int { return cmd.selected }

// Dismissed reports whether the palette was dismissed in this frame.
func (cmd Command) Dismissed() bool {
	return cmd.dismissed || cmd.Element.Dismissed()
}

var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

type pane struct {
	blur glass.Blur
	fill ui.Color
}

func (m pane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	m.blur.PaintMaterial(p, r, radii)
	p.FillRadii(r, radii, m.fill)
}

type paletteState struct {
	entered   bool
	focused   bool
	query     string
	lastQuery string
	active    int
}

// New shows a glass ⌘K command palette while *open is true.
func New(c *ui.Context, open *bool, items []Item, opts ...Option) Command {
	cfg := config{
		placeholder: "Type a command or search…",
		emptyText:   "No matching commands",
		width:       500,
		maxHeight:   320,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if open == nil {
		return Command{selected: -1}
	}

	t := theme.Resolve(c)
	radius := t.Radius * 1.4
	chosen := -1
	closed := false

	panel := ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		winW, _ := c.Size()
		w := cfg.width
		if winW > 0 {
			w = min(w, max(winW-40, 260))
		}

		scrim := ui.RGB(0, 0, 0).Alpha(0.30)
		if t.Dark {
			scrim = ui.RGB(0, 0, 0).Alpha(0.48)
		}
		scrimFade := motion.Enter(backdrop, "gg:cmd-scrim", motion.FastFade)
		backdrop.Background(scrim.Alpha(motion.Clamp01(scrimFade))).AlignItems(ui.Start).Justify(ui.Center).Padding(72, 20, 20, 20)

		panel.Width(w).Radius(radius).Clip().Role(ui.RoleDialog).Label("Command Palette").
			TextColor(t.Foreground).
			Shadow(0, 24, 60, -18, t.Shade).Shadow(0, 6, 16, -6, t.Lift)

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

		st := ui.Local(panel, "gg:cmd-state", func() paletteState { return paletteState{} })
		if st == nil {
			fallback := paletteState{}
			st = &fallback
		}

		pop := motion.Enter(panel, "gg:cmd-pop", motion.Pop)
		panel.Opacity(motion.Clamp01(pop)).Translate(0, -8*(1-pop)).Scale(0.97+0.03*pop, 0.97+0.03*pop)

		// Filter matching items in original order.
		q := strings.ToLower(strings.TrimSpace(st.query))
		filtered := make([]int, 0, len(items))
		for i, it := range items {
			if q == "" || matches(it, q) {
				filtered = append(filtered, i)
			}
		}

		if st.query != st.lastQuery {
			st.lastQuery = st.query
			st.active = firstEnabled(items, filtered)
		} else if st.active < 0 || st.active >= len(filtered) || (len(filtered) > 0 && items[filtered[st.active]].Disabled) {
			st.active = firstEnabled(items, filtered)
		}

		activate := func(origIdx int) {
			if origIdx < 0 || origIdx >= len(items) || items[origIdx].Disabled {
				return
			}
			chosen = origIdx
			*open = false
			closed = true
			if items[origIdx].OnSelect != nil {
				items[origIdx].OnSelect()
			}
			if cfg.onSelect != nil {
				cfg.onSelect(origIdx)
			}
		}

		panel.Children(func() {
			// Search header
			var field ui.Element
			ui.Row(c).Height(48).Padding(0, 16).Gap(10).AlignItems(ui.Center).
				BorderWidth(0, 0, t.Hairline, 0).BorderColor(t.Border).Children(func() {
				ui.Icon(c, searchIcon).Size(16, 16).TextColor(t.MutedText).Shrink(0)
				field = ui.TextInputBase(c, &st.query)
				if field.Valid() {
					field.Grow(1).FillHeight().Background(ui.Transparent).Border(0, ui.Transparent).
						FocusRing(false).FontSize(14.5).TextColor(t.Foreground).
						Placeholder(cfg.placeholder).PlaceholderColor(t.MutedText).
						Label("Search commands")
					if !st.focused {
						st.focused = true
						field.Focus()
					}
				}
				// Subtle ESC keycap hint
				ui.Row(c).Padding(2, 6).Radius(5).Background(t.Muted).
					BorderWidth(t.Hairline).BorderColor(t.Border).Shrink(0).Children(func() {
					ui.Text(c, "ESC").FontSize(10.5).FontWeight(600).TextColor(t.MutedText)
				})
			})

			// Keyboard navigation on search field or panel
			if field.Valid() {
				switch {
				case field.Shortcut(0, ui.KeyDown) || panel.Shortcut(0, ui.KeyDown):
					st.active = stepEnabled(items, filtered, st.active, 1)
				case field.Shortcut(0, ui.KeyUp) || panel.Shortcut(0, ui.KeyUp):
					st.active = stepEnabled(items, filtered, st.active, -1)
				case field.Submitted() || panel.Shortcut(0, ui.KeyEnter):
					if st.active >= 0 && st.active < len(filtered) {
						activate(filtered[st.active])
					}
				}
			}

			// Results list
			if len(filtered) == 0 {
				ui.Row(c).FillWidth().Padding(32, 16).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, cfg.emptyText).FontSize(13.5).TextColor(t.MutedText)
				})
				return
			}

			ui.Scroll(c).FillWidth().MaxHeight(cfg.maxHeight).ScrollbarAxes(false, true).Children(func() {
				ui.Column(c).FillWidth().Padding(6).Gap(2).Children(func() {
					pb := panel.LayoutBounds()
					panelRadii := corner.Uniform(radius)
					ownRadii := corner.Uniform(t.ControlRadius)
					lastGroup := ""
					for fi, origIdx := range filtered {
						it := items[origIdx]
						if it.Group != "" && it.Group != lastGroup {
							lastGroup = it.Group
							head := ui.Text(c, it.Group).FontSize(11).FontWeight(600).
								TextColor(t.MutedText).Padding(6, 10, 2, 10)
							if fi > 0 {
								head.Margin(4, 0, 0, 0)
							}
						}

						active := fi == st.active
						row := ui.ButtonBase(c).FillWidth().MinHeight(36).Padding(6, 10).Gap(10).
							AlignItems(ui.Center).
							FocusRing(false).DimDisabled(false).Label(it.Label)
						rowRadii := ownRadii
						if rb := row.LayoutBounds(); pb.W > 0 && pb.H > 0 && rb.W > 0 && rb.H > 0 {
							inner := ui.Rect{X: rb.X - pb.X, Y: rb.Y - pb.Y, W: rb.W, H: rb.H}
							rowRadii = corner.ConcentricRadii(inner, pb.W, pb.H, panelRadii, ownRadii)
						}
						row.Radius(rowRadii[:]...)
						if it.Disabled {
							row.Disabled(true).Opacity(0.45)
						} else {
							row.Cursor(ui.CursorPointer)
							if row.Hovered() {
								st.active = fi
								active = true
							}
							hi := row.AnimateTo("gg:cmd-hi", motion.Bool(active), motion.Color)
							if hi > 0.01 {
								bg := t.Accent.Alpha(0.16 * hi)
								rr := rowRadii
								row.Draw(func(p *ui.Painter, r ui.Rect) {
									corner.Fill(p, r, rr, bg)
								})
							}
						}

						row.Children(func() {
							if it.Leading != nil {
								icColor := t.MutedText
								if active {
									icColor = t.Accent
								}
								ui.Icon(c, it.Leading).Size(15, 15).TextColor(icColor).Shrink(0)
							}
							ui.Column(c).Grow(1).Shrink(1).Gap(1).Children(func() {
								ui.Text(c, it.Label).FontSize(13.5).FontWeight(500).TextColor(t.Foreground)
								if it.Description != "" {
									ui.Text(c, it.Description).FontSize(12).TextColor(t.MutedText)
								}
							})
							if it.Shortcut != "" {
								ui.Row(c).Padding(2, 6).Radius(5).Background(t.Muted).
									BorderWidth(t.Hairline).BorderColor(t.Border).Shrink(0).Children(func() {
									ui.Text(c, it.Shortcut).FontSize(11).FontWeight(500).TextColor(t.MutedText)
								})
							}
						})

						if !it.Disabled && row.Clicked() {
							activate(origIdx)
						}
					}
				})
			})
		})
	})

	cmd := Command{Element: panel, selected: chosen, dismissed: closed}
	if cmd.Dismissed() && cfg.onDismiss != nil {
		cfg.onDismiss()
	}
	return cmd
}

func matches(it Item, q string) bool {
	return strings.Contains(strings.ToLower(it.Label), q) ||
		strings.Contains(strings.ToLower(it.Description), q) ||
		strings.Contains(strings.ToLower(it.Group), q)
}

func firstEnabled(items []Item, filtered []int) int {
	for i, orig := range filtered {
		if !items[orig].Disabled {
			return i
		}
	}
	return -1
}

func stepEnabled(items []Item, filtered []int, cur, dir int) int {
	n := len(filtered)
	if n == 0 {
		return -1
	}
	for step := 1; step <= n; step++ {
		idx := (cur + dir*step) % n
		if idx < 0 {
			idx += n
		}
		if !items[filtered[idx]].Disabled {
			return idx
		}
	}
	return cur
}

func materialFor(cfg config) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 44, Bezel: 20, Specular: true}
	case skinCustom:
		return cfg.face
	}
	return nil
}
