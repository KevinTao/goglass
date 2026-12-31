// Package popover draws Solid Glass's floating popover — a pane of the
// thickest glass anchored to any trigger element — for mygo's native UI.
//
//	btn := button.New("Filter", button.Outline)
//	btn.OnClick(func() { app.filterOpen.Set(!app.filterOpen.Peek()) })
//	popover.New(btn.Element, app.filterOpen, func() {
//		ui.Text("Filter options…")
//	}, popover.Title("Filters"), popover.Width(260))
//
// Behaviour — anchoring, Escape and outside-click dismissal — comes from
// ui.PopoverBase.
package popover

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/values"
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

// Title sets an optional heading at the top of the popover. Supports reactive
// ui.StringValue.
func Title[V ui.StringValue](title V) Option {
	return optionFunc(func(cfg *config) { cfg.title = values.String(title) })
}

// Description sets an optional muted line below the title. Supports reactive
// ui.StringValue.
func Description[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.description = values.String(text) })
}

// Width sets an explicit width for the popover panel in DIPs. Supports static
// or reactive values.Float32Value.
func Width[V values.Float32Value](dips V) Option {
	return optionFunc(func(cfg *config) { cfg.width = values.Float32(dips) })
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
// Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the popover on mygo's glass plugin. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the popover with goglass's Liquid Glass. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the popover's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the popover with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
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

// PopupMotion selects the opening/closing popup animation (popup.LiquidPreset,
// popup.DropPreset, popup.IOSPreset, or a caller-provided popup.CustomMotion).
func PopupMotion(m popup.Motion) Option {
	return optionFunc(func(cfg *config) { cfg.popupMotion = m })
}

type config struct {
	policy      face.SurfacePolicy
	title       func() string
	description func() string
	width       func() float32
	padding     float32
	placement   Placement
	onDismiss   func()
	popupMotion popup.Motion
	skin        skin
	skinFunc    func() theme.Skin
	face        ui.Material
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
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

// Popover is a built popover panel element (invalid while closed).
type Popover struct{ ui.Element }

// New shows a glass popover anchored to anchor while open is true.
func New(anchor ui.Element, open *ui.Signal[bool], content func(), opts ...Option) *Popover {
	c := ui.Current()

	cfg := config{padding: 14, placement: BottomStart}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if open == nil || !anchor.Valid() {
		return &Popover{}
	}

	readTheme := cfg.policy.Track(c, face.FloatingContainer, cfg.skin == skinCustom)
	if cfg.popupMotion.Valid() {
		return newMorphPopover(anchor, open, content, cfg, readTheme)
	}
	radius := func() float32 { return readTheme().Radius }

	place := ui.Placement{Side: ui.SideBottom, Align: sty.Start, Offset: 6}
	switch cfg.placement {
	case BottomEnd:
		place.Align = sty.End
	case TopStart:
		place.Side = ui.SideTop
	case TopEnd:
		place.Side, place.Align = ui.SideTop, sty.End
	case RightStart:
		place.Side = ui.SideRight
	case LeftStart:
		place.Side = ui.SideLeft
	}
	view := &Popover{}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		view.Element = panel
		if cfg.width != nil {
			panel.Style(sty.Dynamic(func() sty.Attr {
				if w := cfg.width(); w > 0 {
					return sty.Width(w)
				}
				return sty.Attr{}
			}))
		}
		panel.Style(
			sty.Padding(cfg.padding),
			sty.Gap(10),
			sty.Radius(radius),
			sty.TextColor(func() sty.Color { return readTheme().Foreground }),
		).FocusRing(false).Style(sty.Dynamic(func() sty.Attr {
			t := readTheme()
			return sty.Shadow(sty.BoxShadow{X: 0, Y: 24, Blur: 60, Spread: -18, Color: t.Shade}, sty.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: -6, Color: t.Lift})
		}))
		if cfg.title != nil {
			panel.Label(cfg.title)
		}

		var isSolid bool
		var prevMat ui.Material
		ui.Effect(func() {
			readTheme()
			mat := materialFor(cfg)
			if mat != nil {
				isSolid = false
				mat = liquid.PreserveInteraction(mat, prevMat)
				prevMat = mat
				panel.Material(mat)
			} else {
				isSolid = true
				prevMat = nil
				face.ApplySurfacePane(panel, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Popover })
			}
			panel.Repaint()
		})
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			if !isSolid {
				return
			}
			t := ui.Untrack(readTheme)
			rad := t.Radius
			face.PopoverEdge(p, r, rad, t, t.PopoverEdge)
		})

		var enterOffset sty.Attr
		switch cfg.placement {
		case TopStart, TopEnd:
			enterOffset = sty.Y(5)
		case RightStart:
			enterOffset = sty.X(-5)
		case LeftStart:
			enterOffset = sty.X(5)
		default:
			enterOffset = sty.Y(-5)
		}
		if cfg.popupMotion.Valid() {
			cfg.popupMotion.ApplyOverlay(panel, enterOffset)
		} else {
			panel.Style(
				sty.Enter(enterOffset, sty.Scale(0.95), sty.Opacity(0)),
				sty.Exit(enterOffset, sty.Scale(0.96), sty.Opacity(0)),
				ui.Animate(&ui.Transition{
					Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
					Pose:         true,
					Opacity:      true,
					Flip:         true,
					ExitDuration: 125 * time.Millisecond,
					ExitEase:     ui.EaseOut,
				}),
			)
		}
		panel.Children(func() {
			if cfg.title != nil || cfg.description != nil {
				ui.Show(func() bool {
					return (cfg.title != nil && cfg.title() != "") || (cfg.description != nil && cfg.description() != "")
				}, func() {
					ui.Column().Style(sty.Gap(2)).Children(func() {
						if cfg.title != nil {
							ui.Show(func() bool { return cfg.title() != "" }, func() {
								ui.Text(cfg.title).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
							})
						}
						if cfg.description != nil {
							ui.Show(func() bool { return cfg.description() != "" }, func() {
								ui.Text(cfg.description).Style(sty.FontSize(12.5), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
							})
						}
					})
				})
			}
			if content != nil {
				cfg.policy.Column(func() bool { return cfg.resolveSkin() != skinSolid || readTheme().Blur > 0 }).Style(sty.Gap(10)).Children(content)
			}
		})
	}, place)

	if cfg.onDismiss != nil {
		ui.Watch(open.Get, func(on, previous bool) {
			if previous && !on {
				cfg.onDismiss()
			}
		})
	}
	return view
}

func newMorphPopover(anchor ui.Element, open *ui.Signal[bool], content func(), cfg config, readTheme func() theme.Theme) *Popover {
	popPlace := popup.BottomStart
	switch cfg.placement {
	case BottomEnd:
		popPlace = popup.BottomEnd
	case TopStart:
		popPlace = popup.TopStart
	case TopEnd:
		popPlace = popup.TopEnd
	case RightStart:
		popPlace = popup.RightStart
	case LeftStart:
		popPlace = popup.LeftStart
	default:
		if cfg.popupMotion.Kind == popup.KindDrop {
			popPlace = popup.BottomCenter
		}
	}

	popOpts := []popup.Option{
		popPlace,
		popup.Padding(cfg.padding),
		popup.Radius(ui.Untrack(readTheme).Radius),
	}
	if cfg.popupMotion.Kind != popup.KindIOS {
		popOpts = append(popOpts, popup.Gap(10))
	}
	popOpts = append(popOpts, cfg.popupMotion.PopupOption())
	if cfg.width != nil {
		if w := ui.Untrack(cfg.width); w > 0 {
			popOpts = append(popOpts, popup.Width(w))
		}
	}
	if cfg.policy.Mode != nil {
		popOpts = append(popOpts, popup.Surface(cfg.policy.Mode))
	}
	if cfg.skinFunc != nil {
		popOpts = append(popOpts, popup.Skin(cfg.skinFunc))
	} else {
		switch cfg.skin {
		case skinSolid:
			popOpts = append(popOpts, popup.Solid(true))
		case skinLiquid:
			popOpts = append(popOpts, popup.Liquid(true))
		case skinLens:
			popOpts = append(popOpts, popup.Lens(true))
		case skinCustom:
			if lm, ok := cfg.face.(liquid.Material); ok {
				popOpts = append(popOpts, popup.LiquidWith(lm))
			}
		}
	}
	if cfg.onDismiss != nil {
		popOpts = append(popOpts, popup.OnDismiss(cfg.onDismiss))
	}

	pop := popup.NewAnchor(popup.Anchor{Element: anchor}, open, func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10), sty.TextColor(func() sty.Color { return readTheme().Foreground })).Children(func() {
			if cfg.title != nil || cfg.description != nil {
				ui.Show(func() bool {
					return (cfg.title != nil && cfg.title() != "") || (cfg.description != nil && cfg.description() != "")
				}, func() {
					ui.Column().Style(sty.Gap(2)).Children(func() {
						if cfg.title != nil {
							ui.Show(func() bool { return cfg.title() != "" }, func() {
								ui.Text(cfg.title).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
							})
						}
						if cfg.description != nil {
							ui.Show(func() bool { return cfg.description() != "" }, func() {
								ui.Text(cfg.description).Style(sty.FontSize(12.5), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
							})
						}
					})
				})
			}
			if content != nil {
				content()
			}
		})
	}, popOpts...)

	return &Popover{Element: pop.Element}
}

func materialFor(cfg config) ui.Material {
	switch cfg.resolveSkin() {
	case skinLiquid:
		return face.Liquid{}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Refraction: 36, Bezel: 18, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
