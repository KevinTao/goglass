// Package drawer draws Solid Glass's slide-over sheet / drawer — a full-height
// glass panel anchored to the left or right edge of the window over a dimmed
// backdrop — for mygo's native UI.
//
//	drawer.New(app.inspectorOpen,
//		drawer.Title("Inspector"),
//		drawer.Description("Adjust layer properties."),
//		drawer.Content(func() { ... }),
//		drawer.Footer(func() {
//			button.New("Done", button.Primary, button.SM).OnClick(func() { app.inspectorOpen.Set(false) })
//		}),
//	)
//
// Behaviour — Escape to dismiss, backdrop click to dismiss, focus trapping, and
// assistive technology's dialog role — comes from ui.DialogBase.
package drawer

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Side selects which window edge the drawer slides in from.
type Side int

const (
	Right Side = iota
	Left
)

// Sides lists every drawer side.
var Sides = []Side{Right, Left}

func (s Side) String() string {
	switch s {
	case Right:
		return "right"
	case Left:
		return "left"
	}
	return "side(" + strconv.Itoa(int(s)) + ")"
}

func (s Side) apply(cfg *config) { cfg.side = s }

// Option configures a drawer before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets the drawer's heading and accessible name.
func Title(title string) Option {
	return optionFunc(func(cfg *config) { cfg.title = title })
}

// Description sets the muted line below the title.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// Content builds the drawer's scrollable body.
func Content(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.content = build })
}

// Footer builds the action row pinned to the bottom of the drawer.
func Footer(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.footer = build })
}

// Width sets the drawer panel's target width in DIPs (360 by default).
func Width(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.width = dips })
}

// Closable shows a close button in the top-right corner of the header (true by
// default).
func Closable(closable bool) Option {
	return optionFunc(func(cfg *config) { cfg.closable = closable })
}

// OnDismiss runs fn whenever the drawer is closed via Escape, backdrop click,
// or its close button.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Solid draws the drawer as the stylesheet's thickest popover pane (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the drawer on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the drawer with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the drawer with a caller-provided material.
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
	side        Side
	title       string
	description string
	content     func()
	footer      func()
	width       float32
	closable    bool
	onDismiss   func()
	skin        skin
	face        ui.Material
}

// Drawer is a built slide-over drawer. It embeds the panel ui.Element (invalid
// while closed).
type Drawer struct {
	ui.Element
}

var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))

// New shows a glass slide-over drawer while open is true.
func New(open *ui.Signal[bool], opts ...Option) *Drawer {
	c := ui.Current()

	cfg := config{side: Right, width: 360, closable: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if open == nil {
		return &Drawer{}
	}

	readTheme := theme.Track(c)
	radius := func() float32 { return readTheme().Radius * 1.4 }

	view := &Drawer{}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		view.Element = panel
		window := c.Size()
		width := func() float32 { return min(cfg.width, max(window.Get().Width-32, 240)) }

		scrimFade := motion.Enter(backdrop, motion.FastFade)
		backdrop.Style(sty.Background(func() sty.Color {
			scrim := sty.RGB(0, 0, 0).Alpha(0.28)
			if readTheme().Dark {
				scrim = sty.RGB(0, 0, 0).Alpha(0.46)
			}
			return scrim.Alpha(motion.Clamp01(scrimFade.Get()))
		}), sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.Align(sty.Stretch), sty.Padding(10))
		if cfg.side == Left {
			backdrop.Style(sty.Justify(sty.Start))
		} else {
			backdrop.Style(sty.Justify(sty.End))
		}

		panel.Style(sty.Width(width), sty.Height(sty.Fill), sty.Radius(radius), sty.Overflow(sty.Clip)).Role(ui.RoleDialog).Style(
			sty.TextColor(func() sty.Color { return readTheme().Foreground }),
			sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Shadow(sty.BoxShadow{X: 0, Y: 24, Blur: 60, Spread: -18, Color: t.Shade}, sty.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: -6, Color: t.Lift})
			}),
		)
		if cfg.title != "" {
			panel.Label(cfg.title)
		}

		mat := materialFor(cfg)
		if mat != nil {
			panel.Material(mat)
		} else {
			face.ApplyThemedPaneFrom(panel, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Popover })
			ui.Effect(func() { readTheme(); panel.Repaint() })
			panel.Draw(func(p *ui.Painter, r ui.Rect) {
				t := ui.Untrack(readTheme)
				rad := t.Radius * 1.4
				face.Draw(p, r, rad, 0, sty.Color{}, sty.Color{}, []face.Line{
					{Y: t.Hairline, C: t.Rim},
					{Y: -t.Hairline, C: t.PopoverUnder},
				}, 1)
				face.Ring(p, r, rad, t.Hairline, t.PopoverEdge)
			})
		}

		slide := motion.Enter(panel, motion.Slide)
		panel.Style(sty.Dynamic(func() sty.Attr {
			v := slide.Get()
			dx := (1 - v) * 48
			if cfg.side == Left {
				dx = -dx
			}
			return sty.Of(sty.Opacity(motion.Clamp01(v)), sty.Translate(dx, 0))
		}))
		const pad = float32(20)
		panel.Children(func() {
			if cfg.title != "" || cfg.description != "" || cfg.closable {
				ui.Row().Style(sty.Padding(pad, pad, 14, pad), sty.Gap(12), sty.Align(sty.Start), sty.Dynamic(func() sty.Attr {
					t := readTheme()
					return sty.Of(sty.BorderWidth(0, 0, t.Hairline, 0), sty.BorderColor(t.Border))
				})).Children(func() {
					ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(4)).Children(func() {
						if cfg.title != "" {
							ui.Text(cfg.title).Style(sty.FontSize(16), sty.FontWeight(600), sty.LineHeight(1.3), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
						}
						if cfg.description != "" {
							ui.Text(cfg.description).Style(sty.FontSize(13), sty.LineHeight(1.4), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
						}
					})
					if cfg.closable {
						btn := ui.ButtonBase().Style(sty.Width(24), sty.Height(24), sty.Shrink(0), sty.Radius(999), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).FocusRing(false).Label("Close")
						hovered := ui.NewSignal(false)
						btn.OnHover(hovered.Set)
						btn.Style(
							sty.TextColor(func() sty.Color {
								t := readTheme()
								if hovered.Get() {
									return t.Foreground
								}
								return t.MutedText
							}),
							sty.Background(func() sty.Color {
								if hovered.Get() {
									return readTheme().Hover
								}
								return sty.Transparent
							}),
							sty.Scale(motion.PressScale(btn, .88).Get),
						)
						btn.OnClick(func() { open.Set(false) })
						btn.Children(func() {
							ui.Icon(closeIcon).Style(sty.Width(14), sty.Height(14))
						})

					}
				})
			}

			ui.ScrollView().Style(sty.Grow(1), sty.Shrink(1)).ScrollbarAxes(false, true).Children(func() {
				if cfg.content != nil {
					ui.Column().Style(sty.Padding(16, pad), sty.Gap(12)).Children(cfg.content)
				}
			})

			if cfg.footer != nil {
				ui.Row().Style(sty.Align(sty.Center), sty.Justify(sty.End), sty.Gap(8), sty.Padding(14, pad), sty.Dynamic(func() sty.Attr {
					t := readTheme()
					return sty.Of(sty.BorderWidth(t.Hairline, 0, 0, 0), sty.BorderColor(t.Border), sty.Background(t.Muted.Alpha(0.5)))
				})).Children(cfg.footer)
			}
		})
	})

	if cfg.onDismiss != nil {
		ui.Watch(open.Get, func(on, previous bool) {
			if previous && !on {
				cfg.onDismiss()
			}
		})
	}
	return view
}

func materialFor(cfg config) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 44, Bezel: 20, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
