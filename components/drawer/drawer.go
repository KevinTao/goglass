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
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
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
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Title[V ui.StringValue](title V) Option {
	fn := values.String(title)
	return optionFunc(func(cfg *config) { cfg.title = fn })
}

// Description sets the muted line below the title.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Description[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.description = fn })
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
// Accepts a static float32, *ui.Signal[float32], *ui.Memo[float32], or func() float32.
func Width[V values.Float32Value](dips V) Option {
	fn := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.width = fn })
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

// Skin selects the drawer surface skin (Solid, Liquid, or Lens) and updates in
// place without rebuilding the drawer when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the drawer as the stylesheet's thickest popover pane (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the drawer on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the drawer with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the drawer with a caller-provided material.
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

type config struct {
	policy      face.SurfacePolicy
	side        Side
	title       func() string
	description func() string
	content     func()
	footer      func()
	width       func() float32
	closable    bool
	onDismiss   func()
	popupMotion popup.Motion
	skin        skin
	skinFn      func() theme.Skin
	face        ui.Material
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

// Drawer is a built slide-over drawer. It embeds the panel ui.Element (invalid
// while closed).
type Drawer struct {
	ui.Element
}

var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))

// New shows a glass slide-over drawer while open is true.
func New(open *ui.Signal[bool], opts ...Option) *Drawer {
	c := ui.Current()

	cfg := config{side: Right, width: func() float32 { return 360 }, closable: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if open == nil {
		return &Drawer{}
	}

	readTheme := cfg.policy.Track(c, face.FloatingContainer, cfg.skin == skinCustom)
	radius := func() float32 { return readTheme().Radius * 1.4 }

	view := &Drawer{}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		view.Element = panel
		window := c.Size()
		width := func() float32 { return min(cfg.width(), max(window.Get().Width-32, 240)) }

		backdrop.Style(
			sty.Background(func() sty.Color {
				if readTheme().Dark {
					return sty.RGB(0, 0, 0).Alpha(0.46)
				}
				return sty.RGB(0, 0, 0).Alpha(0.28)
			}),
			sty.Enter(sty.Opacity(0)),
			sty.Exit(sty.Opacity(0)),
			ui.Animate(&ui.Transition{
				Animation:    motion.FastFade,
				Opacity:      true,
				ExitDuration: 200 * time.Millisecond,
				ExitEase:     ui.EaseOut,
			}),
			sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.Align(sty.Stretch), sty.Padding(10),
		)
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
		if cfg.title != nil {
			panel.Label(cfg.title)
		}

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

		sign := float32(1)
		if cfg.side == Left {
			sign = -1
		}
		if cfg.popupMotion.Valid() {
			cfg.popupMotion.ApplyOverlay(panel, sty.X(48*sign))
		} else {
			panel.Style(
				sty.Enter(sty.X(48*sign), sty.Opacity(0)),
				sty.Exit(sty.X(24*sign), sty.Opacity(0)),
				ui.Animate(&ui.Transition{
					Animation:    motion.Slide,
					Pose:         true,
					Opacity:      true,
					ExitDuration: 200 * time.Millisecond,
					ExitEase:     ui.CubicBezier(0.23, 1, 0.32, 1),
				}),
			)
		}
		const pad = float32(20)
		panel.Children(func() {
			if cfg.title != nil || cfg.description != nil || cfg.closable {
				ui.Show(func() bool {
					return (cfg.title != nil && cfg.title() != "") || (cfg.description != nil && cfg.description() != "") || cfg.closable
				}, func() {
					ui.Row().Style(sty.Padding(pad, pad, 14, pad), sty.Gap(12), sty.Align(sty.Start), sty.Dynamic(func() sty.Attr {
						t := readTheme()
						return sty.Of(sty.BorderWidth(0, 0, t.Hairline, 0), sty.BorderColor(t.Border))
					})).Children(func() {
						ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(4)).Children(func() {
							if cfg.title != nil {
								ui.Show(func() bool { return cfg.title() != "" }, func() {
									ui.Text(cfg.title).Style(sty.FontSize(16), sty.FontWeight(600), sty.LineHeight(1.3), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
								})
							}
							if cfg.description != nil {
								ui.Show(func() bool { return cfg.description() != "" }, func() {
									ui.Text(cfg.description).Style(sty.FontSize(13), sty.LineHeight(1.4), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
								})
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
				})
			}

			ui.ScrollView().Style(sty.Grow(1), sty.Shrink(1)).ScrollbarAxes(false, true).Children(func() {
				if cfg.content != nil {
					cfg.policy.Column(func() bool { return cfg.resolveSkin() != skinSolid || readTheme().Blur > 0 }).Style(sty.Padding(16, pad), sty.Gap(12)).Children(cfg.content)
				}
			})

			if cfg.footer != nil {
				cfg.policy.Column(func() bool { return cfg.resolveSkin() != skinSolid || readTheme().Blur > 0 }).Style(sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.Justify(sty.End), sty.Gap(8), sty.Padding(14, pad), sty.Dynamic(func() sty.Attr {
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
