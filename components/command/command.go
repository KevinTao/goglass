// Package command draws Solid Glass's ⌘K command palette — a centered glass
// modal with real-time search filtering, grouped commands, shortcut hints, and
// keyboard navigation — for mygo's native UI.
//
//	command.New(app.cmdOpen, items,
//		command.Placeholder("Type a command or search…"),
//		command.OnSelect(func(i int) { ... }),
//	)
package command

import (
	"strings"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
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
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Placeholder[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.placeholder = fn })
}

// EmptyText sets the message shown when no commands match the current query.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func EmptyText[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.emptyText = fn })
}

// Width sets the palette panel's target width in DIPs (500 by default).
// Accepts a static float32, *ui.Signal[float32], *ui.Memo[float32], or func() float32.
func Width[V values.Float32Value](dips V) Option {
	fn := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.width = fn })
}

// MaxHeight sets the maximum height of the scrollable results list in DIPs
// (320 by default).
// Accepts a static float32, *ui.Signal[float32], *ui.Memo[float32], or func() float32.
func MaxHeight[V values.Float32Value](dips V) Option {
	fn := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.maxHeight = fn })
}

// OnSelect runs fn with the chosen item's original index in items.
func OnSelect(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onSelect = fn })
}

// OnDismiss runs fn whenever the palette is dismissed.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Skin selects the palette surface skin (Solid, Liquid, or Lens) and updates
// in place without rebuilding the palette when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the palette as the stylesheet's thickest popover pane (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the palette on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the palette with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the palette with a caller-provided material.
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

type config struct {
	placeholder func() string
	emptyText   func() string
	width       func() float32
	maxHeight   func() float32
	onSelect    func(int)
	onDismiss   func()
	skin        skin
	skinFn      func() theme.Skin
	face        ui.Material
}

func (cfg config) resolveSkin() skin {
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

// Command is a built command palette. It embeds the panel ui.Element (invalid
// while closed).
type Command struct {
	ui.Element
	selected *ui.Signal[int]
}

// Selected returns the last activated index, or -1 until the user selects
// an item in the current session.
func (cmd Command) Selected() int {
	if cmd.selected == nil {
		return -1
	}
	return cmd.selected.Get()
}

var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// New shows a glass ⌘K command palette while open is true.
func New(open *ui.Signal[bool], items []Item, opts ...Option) *Command {
	c := ui.Current()

	cfg := config{
		placeholder: func() string { return "Type a command or search…" },
		emptyText:   func() string { return "No matching commands" },
		width:       func() float32 { return 500 },
		maxHeight:   func() float32 { return 320 },
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if open == nil {
		return &Command{}
	}

	readTheme := theme.Track(c)
	radius := func() float32 { return readTheme().Radius * 1.4 }
	view := &Command{selected: ui.NewSignal(-1)}
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			view.selected.Set(-1)
		}
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		view.Element = panel
		window := c.Size()
		width := func() float32 { return min(cfg.width(), max(window.Get().Width-40, 260)) }

		scrimFade := motion.Enter(backdrop, motion.FastFade)
		backdrop.Style(sty.Background(func() sty.Color {
			scrim := sty.RGB(0, 0, 0).Alpha(0.30)
			if readTheme().Dark {
				scrim = sty.RGB(0, 0, 0).Alpha(0.48)
			}
			return scrim.Alpha(motion.Clamp01(scrimFade.Get()))
		}), sty.Align(sty.Start), sty.Justify(sty.Center), sty.Padding(72, 20, 20, 20))

		panel.Style(sty.Width(width), sty.Radius(radius), sty.Overflow(sty.Clip)).Role(ui.RoleDialog).Label("Command Palette").Style(
			sty.TextColor(func() sty.Color { return readTheme().Foreground }),
			sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Shadow(sty.BoxShadow{X: 0, Y: 24, Blur: 60, Spread: -18, Color: t.Shade}, sty.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: -6, Color: t.Lift})
			}),
		)

		ui.Effect(func() {
			t := readTheme()
			if mat := materialFor(cfg, cfg.resolveSkin()); mat != nil {
				panel.Material(mat)
			} else {
				panel.Material(face.Pane(t.Blur, t.Popover))
			}
			panel.Repaint()
		})
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			if materialFor(cfg, ui.Untrack(cfg.resolveSkin)) != nil {
				return
			}
			t := ui.Untrack(readTheme)
			rad := t.Radius * 1.4
			face.PopoverEdge(p, r, rad, t, t.PopoverEdge)
		})

		pop := motion.Enter(panel, motion.Pop)
		panel.Style(sty.Dynamic(func() sty.Attr {
			v := pop.Get()
			return sty.Of(sty.Opacity(motion.Clamp01(v)), sty.Translate(0, -8*(1-v)), sty.Scale(.97+.03*v))
		}))
		query := ui.NewSignal("")
		current := ui.NewSignal(-1)
		var filtered []int
		ui.Watch(query.Get, func(text, _ string) {
			// Filter matching items in original order.
			q := strings.ToLower(strings.TrimSpace(text))
			filtered = make([]int, 0, len(items))
			for i, it := range items {
				if q == "" || matches(it, q) {
					filtered = append(filtered, i)
				}
			}

			current.Set(firstEnabled(items, filtered))
		})
		activate := func(origIdx int) {
			if origIdx < 0 || origIdx >= len(items) || items[origIdx].Disabled {
				return
			}
			view.selected.Set(origIdx)
			open.Set(false)
			if items[origIdx].OnSelect != nil {
				items[origIdx].OnSelect()
			}
			if cfg.onSelect != nil {
				cfg.onSelect(origIdx)
			}
		}

		keycap := func(label string, size float32, weight int) {
			key := ui.Row().Style(sty.Padding(2, 6), sty.Shrink(0))
			face.ApplyMutedControl(key, readTheme, func() bool { return cfg.resolveSkin() == skinSolid },
				func(t theme.Theme) (float32, sty.Color) { return 5, t.ControlRim.Alpha(.65) })
			key.Children(func() {
				ui.Text(label).Style(sty.FontSize(size), sty.FontWeight(weight), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
			})
		}

		panel.Children(func() {
			// Search header

			ui.Row().Style(sty.Height(48), sty.Padding(0, 16), sty.Gap(10), sty.Align(sty.Center), sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Of(sty.BorderWidth(0, 0, t.Hairline, 0), sty.BorderColor(t.Border))
			})).Children(func() {
				ui.Icon(searchIcon).Style(sty.Width(16), sty.Height(16), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.Shrink(0))
				field := ui.TextInputBase(query)
				field.Placeholder(cfg.placeholder).OnSubmit(func() {
					if i := current.Peek(); i >= 0 && i < len(filtered) {
						activate(filtered[i])
					}
				})
				field.Element.Style(
					sty.Grow(1),
					sty.Height(sty.Fill),
					sty.Background(sty.Transparent),
					sty.BorderWidth(0),
					sty.FontSize(14.5),
					sty.TextColor(func() sty.Color { return readTheme().Foreground }),
					sty.PlaceholderColor(func() sty.Color { return readTheme().MutedText }),
				).FocusRing(false).Label("Search commands").AutoFocus()
				field.Element.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods != 0 {
						return false
					}
					switch k.Key {
					case ui.KeyDown:
						current.Set(stepEnabled(items, filtered, current.Peek(), 1))
					case ui.KeyUp:
						current.Set(stepEnabled(items, filtered, current.Peek(), -1))
					default:
						return false
					}
					return true
				})
				// Subtle ESC keycap hint
				keycap("ESC", 10.5, 600)
			})

			ui.Dynamic(func() {
				query.Get()
				// Results list
				if len(filtered) == 0 {
					ui.Row().Style(sty.Width(sty.Fill), sty.Padding(32, 16), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						ui.Text(cfg.emptyText).Style(sty.FontSize(13.5), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
					})
					return
				}

				ui.ScrollView().Style(sty.Width(sty.Fill), sty.MaxHeight(cfg.maxHeight)).ScrollbarAxes(false, true).Children(func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Padding(6), sty.Gap(2)).Children(func() {
						lastGroup := ""
						for fi, origIdx := range filtered {
							it := items[origIdx]
							if it.Group != "" && it.Group != lastGroup {
								lastGroup = it.Group
								head := ui.Text(it.Group).Style(sty.FontSize(11), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.Padding(6, 10, 2, 10))
								if fi > 0 {
									head.Style(sty.Margin(4, 0, 0, 0))
								}
							}

							active := func() bool { return current.Get() == fi }
							row := ui.ButtonBase().Style(sty.Width(sty.Fill), sty.MinHeight(36), sty.Padding(6, 10), sty.Gap(10), sty.Align(sty.Center)).
								FocusRing(false).DimDisabled(false).Label(it.Label)
							radiiFor := func(t theme.Theme) [4]float32 {
								pb := panel.LayoutBounds()
								panelRadii := corner.Uniform(t.Radius * 1.4)
								ownRadii := corner.Uniform(t.ControlRadius)
								rowRadii := ownRadii
								if rb := row.LayoutBounds(); pb.W > 0 && pb.H > 0 && rb.W > 0 && rb.H > 0 {
									inner := ui.Rect{X: rb.X - pb.X, Y: rb.Y - pb.Y, W: rb.W, H: rb.H}
									rowRadii = corner.ConcentricRadii(inner, pb.W, pb.H, panelRadii, ownRadii)
								}
								return rowRadii
							}
							row.Style(sty.Dynamic(func() sty.Attr {
								radii := radiiFor(readTheme())
								return sty.Radius(radii[0], radii[1:]...)
							}))
							if it.Disabled {
								row.Disabled(true).Style(sty.Opacity(0.45))
							} else {
								row.Style(sty.Cursor(sty.CursorPointer))
								row.OnHover(func(over bool) {
									if over {
										current.Set(fi)
									}
								})
								hi := ui.AnimateTo(func() float32 { return motion.Bool(active()) }, motion.Color)
								row.Style(sty.Background(func() sty.Color {
									if cfg.resolveSkin() == skinSolid {
										return sty.Transparent
									}
									return readTheme().Accent.Alpha(.16 * hi.Get())
								})).OnClick(func() { activate(origIdx) })
								ui.Effect(func() { readTheme(); cfg.resolveSkin(); hi.Get(); row.Repaint() })
								row.Draw(func(p *ui.Painter, r ui.Rect) {
									a := motion.Clamp01(hi.Peek())
									if a <= .004 || ui.Untrack(cfg.resolveSkin) != skinSolid {
										return
									}
									t := ui.Untrack(readTheme)
									face.ControlRadii(p, r, radiiFor(t), t.Hairline, t.Accent.Alpha(.16*a), t.StateEdge.Alpha(a),
										[]face.Line{{Y: t.Hairline, C: t.StateRim.Alpha(a)}}, t)
								})
							}
							row.Children(func() {
								if it.Leading != nil {
									icColor := func() sty.Color {
										t := readTheme()
										if active() {
											return t.Accent
										}
										return t.MutedText
									}
									ui.Icon(it.Leading).Style(sty.Width(15), sty.Height(15), sty.TextColor(icColor), sty.Shrink(0))
								}
								ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(1)).Children(func() {
									ui.Text(it.Label).Style(sty.FontSize(13.5), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
									if it.Description != "" {
										ui.Text(it.Description).Style(sty.FontSize(12), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
									}
								})
								if it.Shortcut != "" {
									keycap(it.Shortcut, 11, 500)
								}
							})

						}
					})
				})
			})
		})
	})
	if cfg.onDismiss != nil {
		ui.Watch(open.Get, func(on, previous bool) {
			if previous && !on && view.selected.Peek() < 0 {
				cfg.onDismiss()
			}
		})
	}
	return view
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

func materialFor(cfg config, sk skin) ui.Material {
	switch sk {
	case skinLiquid:
		return face.Liquid{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 44, Bezel: 20, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
