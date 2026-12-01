// Package dialog draws Solid Glass's modal dialog — a pane of the thickest
// glass centered over a dimmed backdrop — for mygo's native UI.
//
//	dialog.New(c, &app.confirmOpen,
//		dialog.Title("Delete project?"),
//		dialog.Description("This action cannot be undone."),
//		dialog.Footer(func() {
//			if button.New(c, "Cancel", button.Ghost, button.SM).Clicked() { app.confirmOpen = false }
//			if button.New(c, "Delete", button.Destructive, button.SM).Clicked() { app.delete() }
//		}),
//	)
//
// Behaviour — Escape to dismiss, backdrop click to dismiss, focus trapping, and
// assistive technology's dialog role — comes from ui.DialogBase.
package dialog

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Option configures a dialog before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets the dialog's heading and accessible name.
func Title(title string) Option {
	return optionFunc(func(cfg *config) { cfg.title = title })
}

// Description sets the muted line below the title.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// Content builds the dialog's body.
func Content(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.content = build })
}

// Footer builds the action row along the bottom of the dialog.
func Footer(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.footer = build })
}

// Width sets the dialog panel's target width in DIPs (420 by default).
func Width(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.width = dips })
}

// Alert marks the dialog with RoleAlertDialog for urgent confirmations.
func Alert(alert bool) Option {
	return optionFunc(func(cfg *config) { cfg.alert = alert })
}

// Closable shows a close button in the top-right corner of the header (true by
// default).
func Closable(closable bool) Option {
	return optionFunc(func(cfg *config) { cfg.closable = closable })
}

// OnDismiss runs fn whenever the dialog is closed via Escape, backdrop click,
// or its close button.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Solid draws the dialog as the stylesheet's thickest popover pane (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the dialog on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the dialog with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws the dialog with a caller-provided material.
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
	content     func()
	footer      func()
	width       float32
	alert       bool
	closable    bool
	onDismiss   func()
	skin        skin
	face        ui.Material
}

// Dialog is a built modal dialog. It embeds the panel ui.Element (invalid while
// closed).
type Dialog struct {
	ui.Element
	dismissed bool
}

// Dismissed reports whether the dialog was dismissed in this frame.
func (d Dialog) Dismissed() bool {
	return d.dismissed || d.Element.Dismissed()
}

var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))

type pane struct {
	blur glass.Blur
	fill ui.Color
}

func (m pane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	m.blur.PaintMaterial(p, r, radii)
	p.FillRadii(r, radii, m.fill)
}

// New shows a glass modal dialog while *open is true.
func New(c *ui.Context, open *bool, opts ...Option) Dialog {
	cfg := config{width: 420, closable: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if open == nil {
		return Dialog{}
	}

	t := theme.Resolve(c)
	radius := t.Radius * 1.4
	closedByButton := false

	panel := ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		winW, _ := c.Size()
		w := cfg.width
		if winW > 0 {
			w = min(w, max(winW-40, 240))
		}

		scrim := ui.RGB(0, 0, 0).Alpha(0.32)
		if t.Dark {
			scrim = ui.RGB(0, 0, 0).Alpha(0.50)
		}
		scrimFade := motion.Enter(backdrop, "gg:dialog-scrim", motion.FastFade)
		backdrop.Background(scrim.Alpha(motion.Clamp01(scrimFade)))

		role := ui.RoleDialog
		if cfg.alert {
			role = ui.RoleAlertDialog
		}
		panel.Width(w).Radius(radius).Clip().Role(role).TextColor(t.Foreground).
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

		// Subtle entrance scale from 96% to 100%.
		pop := motion.Enter(panel, "gg:dialog-pop", motion.Pop)
		panel.Opacity(motion.Clamp01(pop)).Scale(0.96+0.04*pop, 0.96+0.04*pop)

		const pad = float32(20)
		panel.Gap(14)
		if cfg.footer != nil {
			panel.Padding(pad, 0, 0, 0)
		} else {
			panel.Padding(pad, 0, pad, 0)
		}
		panel.Children(func() {
			if cfg.title != "" || cfg.description != "" || cfg.closable {
				ui.Row(c).Padding(0, pad, 0, pad).Gap(12).AlignItems(ui.Start).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
						if cfg.title != "" {
							ui.Text(c, cfg.title).FontSize(16).FontWeight(600).LineHeight(1.3).TextColor(t.Foreground)
						}
						if cfg.description != "" {
							ui.Text(c, cfg.description).FontSize(13.5).LineHeight(1.4).TextColor(t.MutedText)
						}
					})
					if cfg.closable {
						btn := ui.ButtonBase(c).Size(24, 24).Shrink(0).Radius(999).
							AlignItems(ui.Center).Justify(ui.Center).
							Cursor(ui.CursorPointer).FocusRing(false).Label("Close")
						hov := btn.AnimateTo("gg:dlg-cls-hov", motion.Bool(btn.Hovered()), motion.Color)
						sc := motion.PressScale(btn, "gg:dlg-cls-press", btn.Pressed(), 0.88)
						btn.TextColor(t.MutedText.MixOklab(t.Foreground, hov))
						if hov > 0.01 {
							btn.Background(t.Hover.Alpha(hov))
						}
						if sc != 1 {
							btn.Scale(sc, sc)
						}
						btn.Children(func() {
							ui.Icon(c, closeIcon).Size(14, 14)
						})
						if btn.Clicked() {
							*open = false
							closedByButton = true
						}
					}
				})
			}
			if cfg.content != nil {
				ui.Column(c).Padding(0, pad, 0, pad).Gap(10).Children(cfg.content)
			}
			if cfg.footer != nil {
				ui.Row(c).AlignItems(ui.Center).Justify(ui.End).Gap(8).Padding(14, pad).
					BorderWidth(t.Hairline, 0, 0, 0).BorderColor(t.Border).
					Background(t.Muted.Alpha(0.5)).Children(cfg.footer)
			}
		})
	})

	d := Dialog{Element: panel, dismissed: closedByButton}
	if d.Dismissed() && cfg.onDismiss != nil {
		cfg.onDismiss()
	}
	return d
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
