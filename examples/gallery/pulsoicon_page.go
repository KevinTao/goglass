package main

import (
	"fmt"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/alert"
	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/theme"
)

func (app *demo) pulsoIconPage(c *ui.Context) {
	note := app.note()
	th := theme.Track(c)
	fg := func() sty.Color { return th().Foreground }

	catalog := []struct {
		name string
		icon *pulsoicon.Icon
	}{
		{"Bell", icons.Bell()},
		{"Heart", icons.Heart()},
		{"Sparkles", icons.Sparkles()},
		{"Folder", icons.Folder()},
		{"Send", icons.Send()},
		{"Settings", icons.Settings()},
		{"Star", icons.Star()},
		{"Download", icons.Download()},
		{"Check", icons.Check()},
		{"Lock", icons.Lock()},
		{"Sun", icons.Sun()},
		{"Mail", icons.Mail()},
	}

	// 1. Interactive Playground
	section(c, note, "Interactive Playground", "Hover the stage or press Play Once to trigger native PulsoIcon micro-animations. Color and playback state update without remounting.", func() {
		sizes := []float32{20, 28, 40}
		sizeLabels := []string{"20 DIP", "28 DIP", "40 DIP"}
		strokes := []float32{1.5, 2, 2.5}
		strokeLabels := []string{"1.5", "2.0", "2.5"}
		tintLabels := []string{"Foreground", "Primary", "Progress", "Destructive"}

		iconIdx := ui.NewSignal(0)
		sizeIdx := ui.NewSignal(2)
		strokeIdx := ui.NewSignal(1)
		tintIdx := ui.NewSignal(0)
		solidOn := ui.NewSignal(false)
		playCount := ui.NewSignal(0)

		activeIcon := ui.NewMemo(func() *pulsoicon.Icon { return catalog[iconIdx.Get()].icon })
		activeName := ui.NewMemo(func() string { return catalog[iconIdx.Get()].name })
		activeSize := ui.NewMemo(func() float32 { return sizes[sizeIdx.Get()] })
		activeStroke := ui.NewMemo(func() float32 { return strokes[strokeIdx.Get()] })
		activeColor := ui.NewMemo(func() sty.Color {
			t := th()
			switch tintIdx.Get() {
			case 1:
				return t.Primary
			case 2:
				return t.Progress
			case 3:
				return t.Destructive
			default:
				return t.Foreground
			}
		})

		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Gap(16), sty.Width(sty.Fill)).Children(func() {
				// Stage preview
				ui.Row().Style(sty.Gap(18), sty.Align(sty.Center)).Children(func() {
					ui.Box().Style(
						sty.Width(76), sty.Height(76), sty.Radius(16),
						sty.Align(sty.Center), sty.Justify(sty.Center),
						sty.Background(func() sty.Color { return th().Control }),
					).Children(func() {
						pulsoicon.New(activeIcon,
							pulsoicon.PointSize(activeSize),
							pulsoicon.Solid(solidOn),
							pulsoicon.StrokeWidth(activeStroke),
							pulsoicon.Color(activeColor),
							pulsoicon.Trigger(playCount),
							pulsoicon.Label(activeName),
						)
					})
					ui.Column().Style(sty.Gap(6)).Children(func() {
						ui.Text(activeName).Style(sty.FontSize(16), sty.FontWeight(600), sty.TextColor(fg))
						ui.Text(func() string {
							variant := "Outline"
							if solidOn.Get() {
								variant = "Solid"
							}
							return fmt.Sprintf("%s · %s · Stroke %s · %s", variant, sizeLabels[sizeIdx.Get()], strokeLabels[strokeIdx.Get()], tintLabels[tintIdx.Get()])
						}).Style(sty.FontSize(12), sty.TextColor(note))
						ui.Row().Style(sty.Gap(8)).Children(func() {
							app.button(c, "Play Once", button.SM, button.Primary, button.OnClick(func() {
								playCount.Set(playCount.Peek() + 1)
							}))
							button.New(func() string {
								if solidOn.Get() {
									return "Variant: Solid"
								}
								return "Variant: Outline"
							}, button.SM, button.Skin(app.themeSkin), button.OnClick(func() {
								solidOn.Set(!solidOn.Peek())
							}))
						})
					})
				})

				// Icon picker row
				ui.Row().Style(sty.Gap(8), sty.Wrap(true)).Children(func() {
					for i, item := range catalog[:8] {
						idx := i
						app.button(c, item.name, button.SM, button.OnClick(func() { iconIdx.Set(idx) }))
					}
				})

				// Size, stroke & tint controls
				ui.Row().Style(sty.Gap(16), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
						ui.Text("Size").Style(sty.FontSize(12), sty.TextColor(note))
						for i, lbl := range sizeLabels {
							idx := i
							app.button(c, lbl, button.SM, button.OnClick(func() { sizeIdx.Set(idx) }))
						}
					})
					ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
						ui.Text("Stroke").Style(sty.FontSize(12), sty.TextColor(note))
						for i, lbl := range strokeLabels {
							idx := i
							app.button(c, lbl, button.SM, button.OnClick(func() { strokeIdx.Set(idx) }))
						}
					})
					ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
						ui.Text("Tint").Style(sty.FontSize(12), sty.TextColor(note))
						for i, lbl := range tintLabels {
							idx := i
							app.button(c, lbl, button.SM, button.OnClick(func() { tintIdx.Set(idx) }))
						}
					})
				})
			})
		})).Style(sty.Width(sty.Fill))
	})

	// 2. Ancestor Coordination (Within) & Programmatic Control
	section(c, note, "Ancestor Coordination & Playback Control", "Hover anywhere on a Within button to animate its icon, or drive playback via Handle and Hovered signals.", func() {
		handle := pulsoicon.NewHandle()
		hoveredSig := ui.NewSignal(false)

		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Gap(14), sty.Width(sty.Fill)).Children(func() {
				ui.Row().Style(sty.Gap(10), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					for _, item := range []struct {
						label string
						icon  *pulsoicon.Icon
					}{
						{"Save Changes", icons.Save()},
						{"Send Message", icons.Send()},
						{"Search", icons.Search()},
					} {
						ic := item.icon
						lbl := item.label
						var btn ui.Element
						btn = ui.Button("").Label(lbl).Style(
							sty.Padding(8, 14), sty.Radius(10),
							sty.Gap(8), sty.Align(sty.Center),
							sty.Background(func() sty.Color { return th().Control }),
							sty.TextColor(fg),
						).Children(func() {
							pulsoicon.New(ic, pulsoicon.SM, pulsoicon.Within(btn))
							ui.Text(lbl).Style(sty.FontSize(13), sty.FontWeight(500), sty.TextColor(fg))
						})
					}
				})

				ui.Row().Style(sty.Gap(12), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
						pulsoicon.New(icons.Bell(), pulsoicon.LG, pulsoicon.WithHandle(handle), pulsoicon.Still(true))
						pulsoicon.New(icons.Sparkles(), pulsoicon.LG, pulsoicon.WithHandle(handle), pulsoicon.Still(true), pulsoicon.Color(func() sty.Color { return th().Primary }))
						app.button(c, "Start", button.SM, button.OnClick(handle.StartAnimation))
						app.button(c, "Stop", button.SM, button.OnClick(handle.StopAnimation))
					})
					ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
						pulsoicon.New(icons.Compass(), pulsoicon.LG, pulsoicon.Hovered(hoveredSig), pulsoicon.Still(true))
						button.New(func() string {
							if hoveredSig.Get() {
								return "Hovered: On"
							}
							return "Hovered: Off"
						}, button.SM, button.Skin(app.themeSkin), button.OnClick(func() { hoveredSig.Set(!hoveredSig.Peek()) }))
					})
				})
			})
		})).Style(sty.Width(sty.Fill))
	})

	// 3. Animated Catalog Grid
	section(c, note, "Hover Micro-Animations", "Hover any tile to preview its built-in PulsoIcon motion. Only imported icons are compiled into your binary.", func() {
		app.card(c, card.Content(func() {
			ui.Row().Style(sty.Gap(12), sty.Wrap(true)).Children(func() {
				for _, item := range catalog {
					ic := item.icon
					name := item.name
					var tile ui.Element
					tile = ui.Column().Style(
						sty.Width(96), sty.Padding(12, 8), sty.Radius(12),
						sty.Align(sty.Center), sty.Gap(8),
						sty.Background(func() sty.Color { return th().Control }),
					).Children(func() {
						pulsoicon.New(ic, pulsoicon.LG, pulsoicon.Within(tile), pulsoicon.Color(fg))
						ui.Text(name).Style(sty.FontSize(11), sty.TextColor(note))
					})
				}
			})
		})).Style(sty.Width(sty.Fill))
	})

	// 4. Size Presets & AbsoluteStrokeWidth
	section(c, note, "Size Presets & AbsoluteStrokeWidth", "Preset sizes (SM 16, MD 20, LG 24, XL 32) and constant-DIP stroke thickness.", func() {
		app.card(c, card.Content(func() {
			ui.Row().Style(sty.Gap(24), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
				for _, sz := range pulsoicon.Sizes {
					s := sz
					ui.Column().Style(sty.Align(sty.Center), sty.Gap(6)).Children(func() {
						pulsoicon.New(icons.Camera(), s, pulsoicon.Color(fg))
						ui.Text(s.String()).Style(sty.FontSize(11), sty.TextColor(note))
					})
				}
				ui.Column().Style(sty.Align(sty.Center), sty.Gap(6)).Children(func() {
					pulsoicon.New(icons.Camera(), pulsoicon.XL, pulsoicon.AbsoluteStrokeWidth(true), pulsoicon.Color(fg))
					ui.Text("xl · abs").Style(sty.FontSize(11), sty.TextColor(note))
				})
			})
		})).Style(sty.Width(sty.Fill))
	})

	// 5. Unified icon.New & Cross-Component Controllable Animations (SVG + SF Symbol + PulsoIcon)
	section(c, note, "Unified Icon Component & Controllable Animations (SVG · SF · PulsoIcon)", "One icon.New / icon.Spec API drives static SVGs, SF Symbols, and PulsoIcons with a shared icon.Controller (Play / Start / Stop) both standalone and inside any component.", func() {
		ctrl := icon.NewController()
		demoTab := ui.NewSignal(0)
		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Gap(14), sty.Width(sty.Fill)).Children(func() {
				// Shared Controller bar driving all 3 icon sources together.
				ui.Row().Style(sty.Gap(14), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
						icon.New(icon.SVG(iconSparkle), icon.LG, icon.Animate(icon.EffectRotate), icon.WithController(ctrl), icon.Color(fg))
						icon.New(icon.SF("bell.fill"), icon.LG, icon.Animate(icon.EffectWiggle), icon.WithController(ctrl), icon.Color(func() sty.Color { return th().Primary }))
						icon.New(icon.Pulso(icons.Heart(), pulsoicon.Solid(true)), icon.LG, icon.Animate(icon.EffectAuto), icon.WithController(ctrl), icon.Color(func() sty.Color { return th().Destructive }))
					})
					app.button(c, "Play Once", button.SM, button.Primary, button.OnClick(ctrl.Play))
					button.New(func() string {
						if ctrl.Playing() {
							return "Stop Loop"
						}
						return "Start Loop"
					}, button.SM, button.Skin(app.themeSkin), button.OnClick(ctrl.Toggle))
				})

				ui.Row().Style(sty.Gap(10), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					app.button(c, "SVG Spin", button.SM, button.LeadingIcon(icon.SVG(iconSparkle).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))))
					app.button(c, "Save (PulsoIcon)", button.SM, button.Primary, button.LeadingIcon(icon.Pulso(icons.Save())))
					app.button(c, "Notify (SF Wiggle)", button.SM, button.LeadingIcon(icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))))
					badge.New("Live Spark", badge.LeadingIcon(icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))))
					badge.New("Liked", badge.LeadingIcon(icon.Pulso(icons.Heart(), pulsoicon.Solid(true))))
				})
				tabs.New(demoTab, []tabs.Item{
					{Label: "SVG", LeadingIcon: icon.SVG(iconGrid).With(icon.Animate(icon.EffectBounce), icon.OnHover(true))},
					{Label: "Inbox", LeadingIcon: icon.Pulso(icons.Mail())},
					{Label: "Alerts", LeadingIcon: icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))},
				}, tabs.SM, tabs.Skin(app.themeSkin))
				alert.New("Unified icon.Spec active",
					alert.Description("Hover the buttons or tabs above, or use Play Once / Start Loop to drive SVG, SF Symbol, and PulsoIcon together."),
					alert.IconSpec(icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))),
				)
			})
		})).Style(sty.Width(sty.Fill))
	})
}
