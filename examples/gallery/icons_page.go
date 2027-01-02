package main

import (
	"fmt"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/theme"
)

func (app *demo) iconsPage(c *ui.Context) {
	ui.Column().Style(sty.Width(sty.Fill), sty.Gap(24)).Children(func() {
		ui.Row().Style(sty.Align(sty.Center)).Children(func() {
			tabs.New(app.iconsTab, []tabs.Item{
				{Label: "SF Symbols", LeadingIcon: icon.SF("sparkles")},
				{Label: "PulsoIcon", LeadingIcon: icon.Pulso(icons.Sparkles())},
				{Label: "SVG", LeadingIcon: icon.SVG(iconSparkle).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))},
			}, tabs.SM, tabs.Skin(app.themeSkin), tabs.Name("Icon libraries"))
		})

		ui.DynamicOn(app.iconsTab.Get, func(tab int) {
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(28)).Children(func() {
				switch tab {
				case 1:
					app.pulsoIconPage(c)
				case 2:
					app.svgIconPage(c)
				default:
					app.sfSymbolPage(c)
				}
			})
		})
	})
}

func (app *demo) svgIconPage(c *ui.Context) {
	note := app.note()
	th := theme.Track(c)
	fg := func() sty.Color { return th().Foreground }

	catalog := []struct {
		name string
		svg  *ui.SVG
	}{
		{"Sparkle", iconSparkle},
		{"Grid", iconGrid},
		{"Sun", iconSun},
		{"Settings", iconSettings},
		{"Star", iconStarOutline},
		{"Pointer", iconPointer},
		{"Badge", iconBadge},
		{"Card", iconCard},
	}

	// 1. Interactive Playground
	section(c, note, "Interactive Playground", "Inspect plain *ui.SVG icons wrapped with icon.SVG — live sizing, theme tinting, and unified motion effects.", func() {
		sizes := []float32{18, 28, 40}
		sizeLabels := []string{"18 DIP", "28 DIP", "40 DIP"}
		tintLabels := []string{"Foreground", "Primary", "Progress", "Destructive"}
		effects := []struct {
			label  string
			effect icon.Effect
		}{
			{"Bounce", icon.EffectBounce},
			{"Wiggle", icon.EffectWiggle},
			{"Rotate", icon.EffectRotate},
			{"Pulse", icon.EffectPulse},
			{"Breathe", icon.EffectBreathe},
		}

		svgIdx := ui.NewSignal(0)
		sizeIdx := ui.NewSignal(1)
		tintIdx := ui.NewSignal(0)
		fxIdx := ui.NewSignal(0)
		playCount := ui.NewSignal(0)

		activeSize := ui.NewMemo(func() float32 { return sizes[sizeIdx.Get()] })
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
				ui.Row().Style(sty.Gap(18), sty.Align(sty.Center)).Children(func() {
					ui.Box().Style(
						sty.Width(72), sty.Height(72), sty.Radius(16),
						sty.Align(sty.Center), sty.Justify(sty.Center),
						sty.Background(func() sty.Color { return th().Control }),
					).Children(func() {
						ui.DynamicOn(func() [2]int { return [2]int{svgIdx.Get(), fxIdx.Get()} }, func(pair [2]int) {
							entry := catalog[pair[0]]
							eff := effects[pair[1]].effect
							icon.New(
								icon.SVG(entry.svg),
								icon.PointSize(activeSize),
								icon.Color(activeColor),
								icon.Animate(eff),
								icon.Trigger(playCount),
								icon.OnHover(true),
								icon.Label(entry.name),
							)
						})
					})
					ui.Column().Style(sty.Gap(4)).Children(func() {
						ui.Text(func() string { return catalog[svgIdx.Get()].name }).
							Style(sty.FontSize(16), sty.FontWeight(600), sty.TextColor(fg))
						ui.Text(func() string {
							return fmt.Sprintf("%s · %s · %s", sizeLabels[sizeIdx.Get()], tintLabels[tintIdx.Get()], effects[fxIdx.Get()].label)
						}).Style(sty.FontSize(12), sty.TextColor(note))
					})
				})

				// Icon picker
				ui.Row().Style(sty.Gap(8), sty.Wrap(true)).Children(func() {
					for i, entry := range catalog {
						idx := i
						app.button(c, entry.name, button.SM, button.OnClick(func() { svgIdx.Set(idx) }))
					}
				})

				// Size, tint, and effect controls
				ui.Row().Style(sty.Gap(8), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					for i, lbl := range sizeLabels {
						idx := i
						app.button(c, lbl, button.XS, button.OnClick(func() { sizeIdx.Set(idx) }))
					}
					for i, lbl := range tintLabels {
						idx := i
						app.button(c, lbl, button.XS, button.OnClick(func() { tintIdx.Set(idx) }))
					}
				})
				ui.Row().Style(sty.Gap(8), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					for i, eff := range effects {
						idx := i
						app.button(c, eff.label, button.XS, button.OnClick(func() {
							fxIdx.Set(idx)
							playCount.Set(playCount.Peek() + 1)
						}))
					}
					app.button(c, "Play Once", button.SM, button.Primary, button.OnClick(func() {
						playCount.Set(playCount.Peek() + 1)
					}))
				})
			})
		}))
	})

	// 2. Hover Effects Showcase
	section(c, note, "Hover Effects", "Hover any tile to preview unified icon.Effect animations on standard *ui.SVG assets.", func() {
		tiles := []struct {
			title  string
			svg    *ui.SVG
			effect icon.Effect
		}{
			{"Bounce", iconGrid, icon.EffectBounce},
			{"Wiggle", iconBadge, icon.EffectWiggle},
			{"Rotate", iconSettings, icon.EffectRotate},
			{"Pulse", iconSun, icon.EffectPulse},
			{"Breathe", iconSparkle, icon.EffectBreathe},
		}
		ui.Row().Style(sty.Gap(12), sty.Wrap(true)).Children(func() {
			for _, item := range tiles {
				it := item
				app.card(c, card.Content(func() {
					ui.Column().Style(sty.Width(104), sty.Align(sty.Center), sty.Gap(8)).Children(func() {
						icon.New(
							icon.SVG(it.svg),
							icon.PointSize(28),
							icon.Color(fg),
							icon.Animate(it.effect),
							icon.OnHover(true),
							icon.Label(it.title),
						)
						ui.Text(it.title).Style(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(fg))
					})
				}))
			}
		})
	})

	// 3. Component Integration
	section(c, note, "Component Integration", "Pass icon.SVG directly to buttons and badges alongside theme sizing and hover motion.", func() {
		app.card(c, card.Content(func() {
			ui.Row().Style(sty.Gap(10), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
				app.button(c, "Sparkle Action", button.SM, button.Primary,
					button.LeadingIcon(icon.SVG(iconSparkle).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))))
				app.button(c, "Preferences", button.SM,
					button.LeadingIcon(icon.SVG(iconSettings).With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))))
				badge.New("Vector SVG", append(app.badgeOptions(),
					badge.LeadingIcon(icon.SVG(iconStarOutline).With(icon.Animate(icon.EffectBounce), icon.OnHover(true))))...)
				badge.New("Live Pulse", append(app.badgeOptions(), badge.Primary,
					badge.LeadingIcon(icon.SVG(iconSun).With(icon.Animate(icon.EffectPulse))))...)
			})
		}))
	})
}
