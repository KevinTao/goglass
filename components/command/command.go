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
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/lifted"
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
	LeadingIcon icon.Spec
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

// HighlightMode is shared with other GoGlass controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat draws the active command without reading the backdrop.
	Flat = theme.HighlightFlat
	// Glass gives the active command its own glass material.
	Glass = theme.HighlightGlass
)

// Highlight changes the active command in place. Liquid and Lens default
// to Flat. Omitting this option preserves Solid and custom styling.
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlightMode = read })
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

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// PopupMotion selects the opening/closing animation (popup.LiquidPreset,
// popup.DropPreset, popup.IOSPreset, or a caller-provided popup.CustomMotion).
func PopupMotion(m popup.Motion) Option {
	return optionFunc(func(cfg *config) { cfg.popupMotion = m })
}

// Feedback configures decorative hover feedback intensity for command rows and
// leading icons.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	feedbackSource feedback.Source
	policy        face.SurfacePolicy
	highlightMode func() theme.HighlightMode
	placeholder   func() string
	emptyText     func() string
	width         func() float32
	maxHeight     func() float32
	onSelect      func(int)
	onDismiss     func()
	popupMotion   popup.Motion
	skin          skin
	skinFn        func() theme.Skin
	face          ui.Material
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

	readTheme := cfg.policy.Track(c, face.FloatingSurface, cfg.skin == skinCustom)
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

		backdrop.Style(
			sty.Background(sty.Transparent),
			sty.Align(sty.Center),
			sty.Justify(sty.Center),
			sty.Padding(20),
		)

		panel.Style(sty.Width(width), sty.Radius(radius), sty.Overflow(sty.Clip)).Role(ui.RoleDialog).Label("Command Palette").Style(
			sty.TextColor(func() sty.Color { return readTheme().Foreground }),
			sty.Dynamic(func() sty.Attr {
				t := readTheme()
				if t.Dark {
					return sty.Shadow(
						sty.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: sty.RGB(0, 0, 0).Alpha(0.42)},
						sty.BoxShadow{X: 0, Y: 16, Blur: 36, Spread: -8, Color: sty.RGB(0, 0, 0).Alpha(0.55)},
					)
				}
				return sty.Shadow(
					sty.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: sty.RGB(0, 0, 0).Alpha(0.16)},
					sty.BoxShadow{X: 0, Y: 16, Blur: 36, Spread: -8, Color: sty.RGB(0, 0, 0).Alpha(0.24)},
				)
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

		// Lightweight GPU-friendly entrance/exit: Pose + Opacity only (no per-frame
		// shadow re-blurring, 3D tilt, jelly deformation, or per-row animations).
		if cfg.popupMotion.Valid() {
			cfg.popupMotion.ApplyOverlay(panel, sty.Y(-10))
		} else {
			panel.Style(
				sty.Enter(sty.Opacity(0), sty.Y(-10), sty.Scale(0.96)),
				sty.Exit(sty.Opacity(0), sty.Y(-6), sty.Scale(0.98)),
				ui.Animate(&ui.Transition{
					Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
					Pose:         true,
					Opacity:      true,
					ExitDuration: 120 * time.Millisecond,
					ExitEase:     ui.EaseOut,
				}),
			)
		}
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
			var search ui.Element
			// Search header

			ui.Row().Style(sty.Height(48), sty.Padding(0, 16), sty.Gap(10), sty.Align(sty.Center), sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Of(sty.BorderWidth(0, 0, t.Hairline, 0), sty.BorderColor(t.Border))
			})).Children(func() {
				ui.Icon(searchIcon).Style(sty.Width(16), sty.Height(16), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.Shrink(0))
				field := ui.TextInputBase(query)
				search = field.Element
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
				field.OnKey(func(k ui.KeyEvent) bool {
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
					list := ui.Column().Style(sty.Width(sty.Fill), sty.Padding(6), sty.Gap(2))
					rows := make([]ui.Element, len(filtered))
					slideAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.14}}
					pillY := ui.NewAnimated(0, slideAnim)
					pillH := ui.NewAnimated(0, slideAnim)
					positioned := false

					syncPill := func(idx int, allowAnimate bool) bool {
						if idx < 0 || idx >= len(rows) {
							return false
						}
						lb := list.LayoutBounds()
						rb := rows[idx].LayoutBounds()
						if lb.W <= 0 || rb.W <= 0 || rb.H <= 0 {
							return false
						}
						ty := rb.Y - lb.Y
						th := rb.H
						if !positioned || !allowAnimate {
							pillY.Jump(ty)
							pillH.Jump(th)
							positioned = true
						} else {
							pillY.Set(ty)
							pillH.Set(th)
						}
						return true
					}

					var mode HighlightMode
					var sk skin
					ui.Effect(func() {
						readTheme()
						sk = cfg.resolveSkin()
						mode = values.RestingHighlight(cfg.highlightMode, sk == skinLiquid || sk == skinLens)
						pillY.Get()
						pillH.Get()
						list.Repaint()
					})

					list.Draw(func(p *ui.Painter, r ui.Rect) {
						idx := current.Peek()
						if idx < 0 || idx >= len(rows) {
							return
						}
						if !positioned && !syncPill(idx, false) {
							return
						}
						lb := list.LayoutBounds()
						rb := rows[idx].LayoutBounds()
						if lb.W <= 0 || rb.W <= 0 {
							return
						}
						box := ui.Rect{
							X: r.X + (rb.X - lb.X),
							Y: r.Y + pillY.Peek(),
							W: rb.W,
							H: pillH.Peek(),
						}
						if box.W <= 0 || box.H <= 0 {
							return
						}
						t := ui.Untrack(readTheme)
						pb := panel.LayoutBounds()
						panelRadii := corner.Uniform(t.Radius * 1.4)
						ownRadii := corner.Uniform(t.ControlRadius)
						radii := ownRadii
						if pb.W > 0 && pb.H > 0 {
							inner := ui.Rect{
								X: (lb.X - pb.X) + (rb.X - lb.X),
								Y: (lb.Y - pb.Y) + pillY.Peek(),
								W: box.W,
								H: box.H,
							}
							radii = corner.ConcentricRadii(inner, pb.W, pb.H, panelRadii, ownRadii)
						}
						if mode != theme.HighlightDefault {
							lifted.PaintHighlight(p, box, radii, mode, nil, t.Progress, 0)
						} else {
							fillAlpha := float32(0.24)
							borderAlpha := float32(0.45)
							rimAlpha := float32(0.28)
							if t.Dark {
								fillAlpha = 0.34
								borderAlpha = 0.52
								rimAlpha = 0.16
							}
							if sk == skinSolid {
								face.ControlRadii(p, box, radii, t.Hairline, t.Accent.Alpha(fillAlpha), t.Accent.Alpha(borderAlpha),
									[]face.Line{{Y: t.Hairline, C: sty.RGB(255, 255, 255).Alpha(rimAlpha)}}, t)
							} else {
								corner.Fill(p, box, radii, t.Accent.Alpha(fillAlpha))
								corner.Stroke(p, box, radii, max(1, t.Hairline), t.Accent.Alpha(borderAlpha))
							}
						}
						// Crisp left accent bar sliding with the highlight pill.
						if barH := box.H - 12; barH > 4 {
							bar := ui.Rect{X: box.X + 3, Y: box.Y + 6, W: 3, H: barH}
							corner.Fill(p, bar, corner.Uniform(1.5), t.Progress)
						}
					})

					list.Children(func() {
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
							row := ui.ButtonBase().Style(sty.Width(sty.Fill), sty.MinHeight(36), sty.Padding(6, 12), sty.Gap(10), sty.Align(sty.Center)).
								FocusRing(false).DimDisabled(false).Label(it.Label)
							rows[fi] = row
							if it.Disabled {
								row.Disabled(true).Style(sty.Opacity(0.45))
							} else {
								row.Style(sty.Cursor(sty.CursorPointer))
								row.OnHover(func(over bool) {
									if over {
										current.Set(fi)
									}
								})
								row.OnClick(func() { activate(origIdx) })
							}
							row.Children(func() {
								if spec := icon.Resolve(it.LeadingIcon, it.Leading); spec.IsSet() {
									icColor := func() sty.Color {
										t := readTheme()
										if active() {
											return t.Progress
										}
										return t.MutedText
									}
									hoveredIcon := func() bool {
										return active() && feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences()).Hover != feedback.None
									}
									spec.Mount(icon.MountOptions{Size: 15, Color: icColor, Hovered: hoveredIcon})
								}
								ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(1)).Children(func() {
									labelColor := func() sty.Color {
										t := readTheme()
										if active() {
											return t.Foreground
										}
										return t.Foreground.Alpha(0.86)
									}
									ui.Text(it.Label).Style(sty.FontSize(13.5), sty.FontWeight(500), sty.TextColor(labelColor))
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
					ui.Effect(func() {
						idx := current.Get()
						if idx >= 0 && idx < len(rows) {
							search.ActiveDescendant(rows[idx])
							rows[idx].ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
						}
						syncPill(idx, true)
						list.Repaint()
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
