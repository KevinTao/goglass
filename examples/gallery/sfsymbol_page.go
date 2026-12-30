package main

import (
	"fmt"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/sfsymbol"
	"github.com/kevintao/goglass/theme"
)

func (app *demo) sfSymbolPage(c *ui.Context) {
	note := app.note()
	th := theme.Track(c)
	fg := func() sty.Color { return th().Foreground }

	// 1. Live Interactive Playground
	section(c, note, "Interactive Playground", "Switch symbol name, point size, and theme tint live with zero re-rasterization in Monochrome mode.", func() {
		symbols := []string{
			"sparkles",
			"gearshape.fill",
			"heart.fill",
			"play.fill",
			"pause.fill",
			"paperplane.fill",
			"bell.badge.fill",
			"lock.shield.fill",
		}
		sizes := []float32{18, 28, 40}
		sizeLabels := []string{"18 DIP", "28 DIP", "40 DIP"}
		tintLabels := []string{"Foreground", "Primary", "Progress", "Destructive"}

		symIdx := ui.NewSignal(0)
		sizeIdx := ui.NewSignal(1)
		tintIdx := ui.NewSignal(0)

		activeName := ui.NewMemo(func() string { return symbols[symIdx.Get()] })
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
				// Stage preview
				ui.Row().Style(sty.Gap(18), sty.Align(sty.Center)).Children(func() {
					ui.Box().Style(
						sty.Width(72), sty.Height(72), sty.Radius(16),
						sty.Align(sty.Center), sty.Justify(sty.Center),
						sty.Background(func() sty.Color { return th().Control }),
					).Children(func() {
						sfsymbol.New(activeName,
							sfsymbol.PointSize(activeSize),
							sfsymbol.Weight(sfsymbol.WeightSemibold),
							sfsymbol.Color(activeColor),
							sfsymbol.Replace(true),
							sfsymbol.Label(activeName),
						)
					})
					ui.Column().Style(sty.Gap(4)).Children(func() {
						ui.Text(activeName).Style(sty.FontSize(16), sty.FontWeight(600), sty.TextColor(fg))
						ui.Text(func() string {
							status := "Native SF Symbols active"
							if !sfsymbol.Supported() {
								status = "Fallback SVG active (non-Apple / CGO off)"
							}
							return fmt.Sprintf("%s · %s · %s", sizeLabels[sizeIdx.Get()], tintLabels[tintIdx.Get()], status)
						}).Style(sty.FontSize(12), sty.TextColor(note))
					})
				})

				// Symbol picker row
				ui.Row().Style(sty.Gap(8), sty.Wrap(true)).Children(func() {
					for i, name := range symbols {
						idx := i
						app.button(c, name, button.SM, button.OnClick(func() { symIdx.Set(idx) }))
					}
				})

				// Size & tint controls
				ui.Row().Style(sty.Gap(16), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
						ui.Text("Size").Style(sty.FontSize(12), sty.TextColor(note))
						for i, lbl := range sizeLabels {
							idx := i
							app.button(c, lbl, button.SM, button.OnClick(func() { sizeIdx.Set(idx) }))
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

	// 2. Symbol Effects & Animations
	section(c, note, "Symbol Effects & Animations", "Discrete triggers (Bounce, Wiggle, Rotate), smooth Replace transitions, and native VariableColor layer sweeps.", func() {
		bounceCount := ui.NewSignal(0)
		wiggleCount := ui.NewSignal(0)
		rotateCount := ui.NewSignal(0)
		replaceIdx := ui.NewSignal(0)
		continuousOn := ui.NewSignal(true)

		replaceCycle := []string{"play.fill", "pause.fill", "checkmark.circle.fill"}
		replaceName := ui.NewMemo(func() string { return replaceCycle[replaceIdx.Get()%len(replaceCycle)] })

		ui.Row().Style(sty.Gap(14), sty.Wrap(true), sty.Align(sty.Stretch)).Children(func() {
			// Discrete triggers
			app.card(c, card.Title("Discrete Triggers"), card.Description("Bounce, Wiggle & one-shot Rotate"), card.Content(func() {
				ui.Row().Style(sty.Gap(16), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					ui.Column().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
						sfsymbol.New("heart.fill", sfsymbol.XL,
							sfsymbol.Color(func() sty.Color { return theme.Resolve(c).Destructive }),
							sfsymbol.Animate(sfsymbol.EffectBounce),
							sfsymbol.Trigger(bounceCount),
							sfsymbol.Fallback(iconStarFilled),
							sfsymbol.Label("Bounce heart"),
						)
						app.button(c, "Bounce", button.SM, button.OnClick(func() { bounceCount.Set(bounceCount.Peek() + 1) }))
					})
					ui.Column().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
						sfsymbol.New("bell.badge.fill", sfsymbol.XL,
							sfsymbol.Mode(sfsymbol.Hierarchical),
							sfsymbol.Color(func() sty.Color { return theme.Resolve(c).Progress }),
							sfsymbol.Animate(sfsymbol.EffectWiggle),
							sfsymbol.Trigger(wiggleCount),
							sfsymbol.Fallback(iconToast),
							sfsymbol.Label("Wiggle bell"),
						)
						app.button(c, "Wiggle", button.SM, button.OnClick(func() { wiggleCount.Set(wiggleCount.Peek() + 1) }))
					})
					ui.Column().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
						sfsymbol.New("arrow.triangle.2.circlepath", sfsymbol.XL,
							sfsymbol.Animate(sfsymbol.EffectRotate),
							sfsymbol.Trigger(rotateCount),
							sfsymbol.Fallback(iconSettings),
							sfsymbol.Label("Spin sync"),
						)
						app.button(c, "Spin", button.SM, button.OnClick(func() { rotateCount.Set(rotateCount.Peek() + 1) }))
					})
				})
			})).Style(sty.MinWidth(260), sty.Grow(1))

			// Replace transition
			app.card(c, card.Title("Replace Transition"), card.Description("Shrink-out old, spring-in new"), card.Content(func() {
				ui.Column().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
					sfsymbol.New(replaceName, sfsymbol.XL,
						sfsymbol.Weight(sfsymbol.WeightSemibold),
						sfsymbol.Color(func() sty.Color { return theme.Resolve(c).Primary }),
						sfsymbol.Replace(true),
						sfsymbol.Fallback(iconPlay),
						sfsymbol.Label(replaceName),
					)
					app.button(c, "Replace", button.SM, button.OnClick(func() { replaceIdx.Set(replaceIdx.Peek() + 1) }))
				})
			})).Style(sty.MinWidth(180), sty.Grow(1))

			// Continuous & Native VariableColor
			app.card(c, card.Title("Continuous & VariableColor"), card.Description("Native variableValue sweep, Pulse, Breathe & Rotate"), card.Content(func() {
				ui.Column().Style(sty.Gap(12)).Children(func() {
					ui.Row().Style(sty.Gap(20), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
						ui.Column().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
							sfsymbol.New("wifi", sfsymbol.XL,
								sfsymbol.Color(func() sty.Color { return theme.Resolve(c).Progress }),
								sfsymbol.Animate(sfsymbol.EffectVariableColor),
								sfsymbol.Active(continuousOn),
								sfsymbol.Fallback(iconSettings),
								sfsymbol.Decorative(true),
							)
							ui.Text("Variable").Style(sty.FontSize(11), sty.TextColor(note))
						})
						ui.Column().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
							sfsymbol.New("speaker.wave.3.fill", sfsymbol.XL,
								sfsymbol.Color(func() sty.Color { return theme.Resolve(c).Progress }),
								sfsymbol.Animate(sfsymbol.EffectVariableColor),
								sfsymbol.Active(continuousOn),
								sfsymbol.Fallback(iconSettings),
								sfsymbol.Decorative(true),
							)
							ui.Text("Waves").Style(sty.FontSize(11), sty.TextColor(note))
						})
						ui.Column().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
							sfsymbol.New("waveform", sfsymbol.XL,
								sfsymbol.Animate(sfsymbol.EffectPulse),
								sfsymbol.Active(continuousOn),
								sfsymbol.Fallback(iconSettings),
								sfsymbol.Decorative(true),
							)
							ui.Text("Pulse").Style(sty.FontSize(11), sty.TextColor(note))
						})
						ui.Column().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
							sfsymbol.New("heart.circle.fill", sfsymbol.XL,
								sfsymbol.Color(func() sty.Color { return theme.Resolve(c).Destructive }),
								sfsymbol.Animate(sfsymbol.EffectBreathe),
								sfsymbol.Active(continuousOn),
								sfsymbol.Fallback(iconStarFilled),
								sfsymbol.Decorative(true),
							)
							ui.Text("Breathe").Style(sty.FontSize(11), sty.TextColor(note))
						})
						ui.Column().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
							sfsymbol.New("gearshape.fill", sfsymbol.XL,
								sfsymbol.Animate(sfsymbol.EffectRotate),
								sfsymbol.Active(continuousOn),
								sfsymbol.Fallback(iconSettings),
								sfsymbol.Decorative(true),
							)
							ui.Text("Rotate").Style(sty.FontSize(11), sty.TextColor(note))
						})
					})
					app.button(c, "Toggle Continuous", button.SM, button.OnClick(func() {
						continuousOn.Set(!continuousOn.Peek())
					}))
				})
			})).Style(sty.MinWidth(300), sty.Grow(2))
		})
	})

	// 3. Rendering Modes
	section(c, note, "Rendering Modes", "Monochrome (GPU-tinted), Hierarchical, Palette, and Apple's intrinsic Multicolor rendering.", func() {
		ui.Row().Style(sty.Gap(14), sty.Wrap(true), sty.Align(sty.Stretch)).Children(func() {
			// Monochrome
			app.card(c, card.Title("Monochrome"), card.Description("White template + GPU tint"), card.Content(func() {
				ui.Row().Style(sty.Gap(14), sty.Align(sty.Center)).Children(func() {
					for _, name := range []string{"house.fill", "magnifyingglass", "slider.horizontal.3", "bell.fill"} {
						sfsymbol.New(name, sfsymbol.LG, sfsymbol.Fallback(iconSettings), sfsymbol.Label(name))
					}
				})
			})).Style(sty.MinWidth(210), sty.Grow(1))

			// Hierarchical
			app.card(c, card.Title("Hierarchical"), card.Description("Multi-opacity depth layers"), card.Content(func() {
				ui.Row().Style(sty.Gap(14), sty.Align(sty.Center)).Children(func() {
					accent := func() sty.Color { return th().Progress }
					for _, name := range []string{"bell.badge.fill", "speaker.wave.3.fill", "wifi", "square.stack.3d.up.fill"} {
						sfsymbol.New(name, sfsymbol.LG, sfsymbol.Mode(sfsymbol.Hierarchical), sfsymbol.Color(accent), sfsymbol.Fallback(iconSettings), sfsymbol.Label(name))
					}
				})
			})).Style(sty.MinWidth(210), sty.Grow(1))

			// Palette
			app.card(c, card.Title("Palette"), card.Description("Explicit multi-layer colors"), card.Content(func() {
				ui.Row().Style(sty.Gap(14), sty.Align(sty.Center)).Children(func() {
					p1 := sty.RGB(52, 199, 89)
					p2 := sty.RGB(0, 122, 255)
					p3 := sty.RGB(255, 149, 0)
					for _, name := range []string{"person.crop.circle.badge.checkmark", "folder.fill.badge.plus", "envelope.badge.fill", "checkmark.seal.fill"} {
						sfsymbol.New(name, sfsymbol.LG, sfsymbol.PaletteColors(p1, p2, p3), sfsymbol.Fallback(iconSettings), sfsymbol.Label(name))
					}
				})
			})).Style(sty.MinWidth(210), sty.Grow(1))

			// Multicolor
			app.card(c, card.Title("Multicolor"), card.Description("Apple intrinsic symbol palette"), card.Content(func() {
				ui.Row().Style(sty.Gap(14), sty.Align(sty.Center)).Children(func() {
					for _, name := range []string{"cloud.sun.rain.fill", "calendar.badge.clock", "battery.100.bolt", "flame.fill"} {
						sfsymbol.New(name, sfsymbol.LG, sfsymbol.Mode(sfsymbol.Multicolor), sfsymbol.Fallback(iconSun), sfsymbol.Label(name))
					}
				})
			})).Style(sty.MinWidth(210), sty.Grow(1))
		})
	})

	// 3. Preset Sizes & Stroke Weights
	section(c, note, "Sizes & Weights", "Preset SM/MD/LG/XL boxes alongside all nine SF Symbol stroke weights.", func() {
		ui.Row().Style(sty.Gap(14), sty.Wrap(true), sty.Align(sty.Stretch)).Children(func() {
			app.card(c, card.Title("Preset Sizes"), card.Content(func() {
				ui.Row().Style(sty.Gap(20), sty.Align(sty.End)).Children(func() {
					for _, sz := range sfsymbol.Sizes {
						ui.Column().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
							sfsymbol.New("star.fill", sz, sfsymbol.Fallback(iconStarFilled), sfsymbol.Decorative(true))
							ui.Text(sz.String()).Style(sty.FontSize(11), sty.TextColor(note))
						})
					}
				})
			})).Style(sty.MinWidth(220), sty.Grow(1))

			app.card(c, card.Title("Stroke Weights"), card.Content(func() {
				weights := []struct {
					label string
					w     sfsymbol.SymbolWeight
				}{
					{"UL", sfsymbol.WeightUltralight},
					{"Th", sfsymbol.WeightThin},
					{"Lt", sfsymbol.WeightLight},
					{"Rg", sfsymbol.WeightRegular},
					{"Md", sfsymbol.WeightMedium},
					{"Sb", sfsymbol.WeightSemibold},
					{"Bd", sfsymbol.WeightBold},
					{"Hv", sfsymbol.WeightHeavy},
					{"Bk", sfsymbol.WeightBlack},
				}
				ui.Row().Style(sty.Gap(14), sty.Wrap(true), sty.Align(sty.Center)).Children(func() {
					for _, item := range weights {
						ui.Column().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
							sfsymbol.New("heart", sfsymbol.LG, sfsymbol.Weight(item.w), sfsymbol.Fallback(iconStarOutline), sfsymbol.Decorative(true))
							ui.Text(item.label).Style(sty.FontSize(11), sty.TextColor(note))
						})
					}
				})
			})).Style(sty.MinWidth(320), sty.Grow(2))
		})
	})

	// 5. Cross-Platform Fallback
	section(c, note, "Cross-Platform Fallback", "Common SF Symbols resolve automatically via built-in SVGs on non-Apple platforms; unknown names can also provide an explicit Fallback(*ui.SVG).", func() {
		app.card(c, card.Content(func() {
			ui.Row().Style(sty.Gap(16), sty.Align(sty.Center)).Children(func() {
				sfsymbol.New("nonexistent.symbol.demo", sfsymbol.XL, sfsymbol.Fallback(iconSparkle), sfsymbol.Label("Fallback example"))
				ui.Column().Style(sty.Gap(2)).Children(func() {
					ui.Text("nonexistent.symbol.demo").Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(fg))
					ui.Text("Automatically renders Fallback(iconSparkle) in the active theme foreground color.").Style(sty.FontSize(12), sty.TextColor(note))
				})
			})
		})).Style(sty.Width(sty.Fill))
	})
}
