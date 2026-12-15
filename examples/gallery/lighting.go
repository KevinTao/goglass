package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/avatar"
	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/separator"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/internal/light"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// lightingState holds interactive slider & preset parameters for the Lighting
// page's live Tinted Glass Specular and Liquid Optics playgrounds.
type lightingState struct {
	angle       float64 // directional light angle in degrees (-180..180)
	spread      float64 // inward frosted diffusion in DIPs (2..56)
	intensity   float64 // highlight intensity multiplier (0.2..2.0)
	tint        int     // index into specularTints
	dispersion  float64 // liquid.Material.Dispersion (0..1)
	fresnel     float64 // liquid.Material.Fresnel (0..1)
	bezelMode   int     // 0=Circle, 1=Soft, 2=Concave
	adaptiveRim bool    // liquid.Material.AdaptiveRim
}

type lineLightingState struct {
	glowHalo  float64 // percent of the default halo width
	sweepHalo float64 // percent of the default halo width
	incidence float64 // degrees from the screen normal
}

func (s lineLightingState) glowWidthScale() float32 {
	return float32(s.glowHalo / 100)
}

var bezelProfileLabels = segmented.Labels("Circle", "Soft", "Concave")

func newLightingState() lightingState {
	return lightingState{
		angle:       -135,
		spread:      28,
		intensity:   1.0,
		tint:        2, // Cyan · Rose dual-tint default
		dispersion:  0.55,
		fresnel:     0.72,
		adaptiveRim: true,
	}
}

type specularTintPreset struct {
	name      string
	primary   ui.Color
	secondary ui.Color
}

var specularTints = []specularTintPreset{
	{name: "Frosted", primary: ui.Transparent, secondary: ui.Transparent},
	{name: "Glacier", primary: ui.Oklch(0.76, 0.14, 215), secondary: ui.Transparent},
	{name: "Cyan · Rose", primary: ui.Oklch(0.76, 0.14, 215), secondary: ui.Oklch(0.74, 0.15, 345)},
	{name: "Emerald", primary: ui.Oklch(0.74, 0.15, 160), secondary: ui.Oklch(0.76, 0.10, 195)},
	{name: "Amber", primary: ui.Oklch(0.78, 0.14, 75), secondary: ui.Oklch(0.74, 0.12, 35)},
	{name: "Rose", primary: ui.Oklch(0.74, 0.15, 350), secondary: ui.Oklch(0.74, 0.13, 305)},
}

var specularTintLabels = segmented.Labels("Frosted", "Glacier", "Cyan · Rose", "Emerald", "Amber", "Rose")

// lightingPage showcases internal/light's unified edge, line, and arc lighting
// effects across Card, Separator, Gauge, and composite component combinations.
func (app *demo) lightingPage(c *ui.Context, t theme.Theme) {
	faceOpt := app.gaugeFace()
	st := &app.lighting
	effects := &app.lineLighting
	glowHalo, sweepHalo := effects.glowWidthScale(), float32(effects.sweepHalo/100)
	incidence := float32(effects.incidence)
	cardIncidence := card.LightIncidenceAngle(incidence)
	separatorIncidence := separator.LightIncidenceAngle(incidence)
	gaugeIncidence := gauge.LightIncidenceAngle(incidence)
	if st.tint < 0 || st.tint >= len(specularTints) {
		st.tint = 0
	}
	preset := specularTints[st.tint]

	section(c, t, app.note(t), "Tinted glass specular", "Restrained glassmorphism specular: drag the sliders to tune angle, inward spread, intensity, and tint in real time.", func() {
		ui.Column(c).FillWidth().Gap(16).Children(func() {
			// Live interactive preview + slider control panel.
			ui.Row(c).Wrap().Gap(18).AlignItems(ui.Start).Children(func() {
				// Live preview Card + Specular Separator.
				app.card(c,
					card.Title("Live Specular Card"),
					card.Description(fmt.Sprintf("%s · %.0f° · Spread %.0f DIP · %.0f%%",
						preset.name, st.angle, st.spread, st.intensity*100)),
					card.LightSpecular,
					cardIncidence,
					card.LightColor(preset.primary),
					card.LightSecondary(preset.secondary),
					card.LightAngle(float32(st.angle)),
					card.LightSpread(float32(st.spread)),
					card.LightIntensity(float32(st.intensity)),
					card.Content(func() {
						ui.Column(c).Gap(10).Children(func() {
							separator.New(c,
								separator.LightSpecular,
								separatorIncidence,
								separator.LightColor(preset.primary),
								separator.LightSecondary(preset.secondary),
								separator.LightAngle(float32(st.angle)),
								separator.LightSpread(float32(st.spread)),
								separator.LightIntensity(float32(st.intensity)),
							)
							ui.Text(c, "Inward frosted diffusion clipped strictly inside the glass contour.").
								FontSize(12.5).TextColor(t.MutedText)
						})
					}),
				).Width(280)

				// Live Liquid Glass P0/P1 Optics Card (Dispersion + Fresnel + BezelProfile + AdaptiveRim).
				bezelProfile := liquid.BezelProfile(st.bezelMode)
				disp := float32(st.dispersion)
				if st.dispersion <= 0.001 {
					disp = -1
				}
				liquidMat := liquid.Material{
					Style:        liquid.Regular,
					Refraction:   44,
					Bezel:        20,
					BezelProfile: bezelProfile,
					Specular:     true,
					Dispersion:   disp,
					Fresnel:      float32(st.fresnel),
					LightAngle:   float32(st.angle),
					SpecularTint: preset.primary,
					AdaptiveRim:  st.adaptiveRim,
					SoftwareLens: app.softwareLens,
				}
				matOpt := liquidMat.ResolveOptics(260, 140, t.Dark)
				morphOpt := liquid.Morph{
					Material:      liquidMat,
					From:          ui.Rect{X: 0, Y: 0, W: 44, H: 32},
					To:            ui.Rect{X: 0, Y: 48, W: 260, H: 140},
					Merge:         0.26,
					ExcludeAnchor: true,
					Dispersion:    float32(st.dispersion),
				}.ResolveOptics(t.Dark)
				card.New(c,
					card.Title("Liquid Optics"),
					card.Description(fmt.Sprintf("%s · Disp %.0f%% · Fresnel %.0f%%", bezelProfile, st.dispersion*100, st.fresnel*100)),
					card.LiquidWith(liquidMat),
					card.Content(func() {
						ui.Column(c).Gap(8).Children(func() {
							ui.Text(c, fmt.Sprintf("Material: B %.1f/%0.f (%s) · R %.1f/%.0f (%s)",
								matOpt.Bezel, matOpt.RequestedBezel, matOpt.BezelLimit,
								matOpt.Refraction, matOpt.RequestedRefraction, matOpt.RefractionLimit)).
								FontSize(11).TextColor(t.MutedText)
							ui.Text(c, fmt.Sprintf("Blur %.2f · Disp %.2f (%s) · Rim %.2f/%.2f",
								matOpt.Blur, matOpt.Dispersion, matOpt.DispersionSource, matOpt.Rim, matOpt.Shade)).
								FontSize(11).TextColor(t.MutedText)
							ui.Text(c, fmt.Sprintf("Morph(0.26): B %.1f · R %.1f · Disp %.3f · Rim %.2f/%.2f",
								morphOpt.Bezel, morphOpt.Refraction, morphOpt.Dispersion, morphOpt.Rim, morphOpt.Shade)).
								FontSize(11).TextColor(t.MutedText)
							// Nested glass pill demonstrating glass-on-glass elevation.
							nestedMat := liquidMat.AsNested()
							ui.Row(c).Padding(6, 12).Radius(12).Material(nestedMat).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Text(c, "Nested Glass Pill").FontSize(12).FontWeight(500).TextColor(t.Foreground)
								ui.Text(c, "Lifted").FontSize(11).TextColor(t.MutedText)
							})
						})
					}),
				).Width(260)

				// Live preview Arc Gauge reacting to the same sliders.
				liveVal := 68.0
				gaugeTint := preset.primary
				if gaugeTint.A == 0 {
					gaugeTint = ui.RGB(238, 244, 255)
				}
				ui.Column(c).Width(172).Children(func() {
					gauge.New(c, &liveVal, 0, 100,
						gauge.Arc,
						gauge.Label(preset.name),
						gauge.LightSpecular,
						gaugeIncidence,
						gauge.Tint(gaugeTint),
						gauge.LightSecondary(preset.secondary),
						gauge.LightAngle(float32(st.angle)),
						gauge.LightSpread(float32(st.spread)),
						gauge.LightIntensity(float32(st.intensity)),
						gauge.Height(172),
						faceOpt,
					)
				})

				// Interactive parameter controls card.
				app.card(c,
					card.Title("Specular Controls"),
					card.Small(true),
					card.Action(func() {
						if app.button(c, "Reset", button.Secondary, button.XS).Clicked() {
							*st = newLightingState()
						}
					}),
					card.Content(func() {
						ui.Column(c).Gap(14).Children(func() {
							segmented.New(c, st.tint, specularTintLabels, segmented.SM,
								segmented.Name("Specular tint preset"),
								segmented.OnSelect(func(idx int) { st.tint = idx }))
							ui.Row(c).Wrap().Gap(18).AlignItems(ui.Start).Children(func() {
								labSlider(c, t, app.note(t), "Light Angle", &st.angle, -180, 180, 1, fmt.Sprintf("%.0f°", st.angle))
								labSlider(c, t, app.note(t), "Spread", &st.spread, 2, 56, 1, fmt.Sprintf("%.0f DIP", st.spread))
								labSlider(c, t, app.note(t), "Intensity", &st.intensity, 0.2, 2.0, 0.05, fmt.Sprintf("%.0f%%", st.intensity*100))
								labSlider(c, t, app.note(t), "Dispersion", &st.dispersion, 0, 1, 0.05, fmt.Sprintf("%.0f%%", st.dispersion*100))
								labSlider(c, t, app.note(t), "Fresnel", &st.fresnel, 0, 1, 0.05, fmt.Sprintf("%.0f%%", st.fresnel*100))
							})
							ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
								segmented.New(c, st.bezelMode, bezelProfileLabels, segmented.SM,
									segmented.Name("Bezel refraction profile"),
									segmented.OnSelect(func(idx int) { st.bezelMode = idx }))
								toggle.New(c, &st.adaptiveRim, toggle.Label("Adaptive Rim (backdrop contrast)"), toggle.SM)
							})
						})
					}),
				).Grow(1).MinWidth(320)
			})

			// Quick preset gallery for side-by-side comparison.
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
				for _, item := range []struct {
					title, desc   string
					color, sec    ui.Color
					angle, spread float32
				}{
					{"Frosted · Tight", "Angle -135° · Spread 6 DIP.", ui.Transparent, ui.Transparent, -135, 6},
					{"Frosted · Soft", "Angle -90° · Spread 20 DIP.", ui.Transparent, ui.Transparent, -90, 20},
					{"Frosted · Flood", "Angle -135° · Spread 42 DIP.", ui.Transparent, ui.Transparent, -135, 42},
					{"Glacier Cyan", "Angle -45° · Spread 34 DIP.", ui.Oklch(0.76, 0.14, 215), ui.Transparent, -45, 34},
					{"Cyan · Rose", "Dual tint · Angle -135° · Spread 32.", ui.Oklch(0.76, 0.14, 215), ui.Oklch(0.74, 0.15, 345), -135, 32},
					{"Warm Amber", "Angle 180° · Spread 24 DIP.", ui.Oklch(0.78, 0.14, 75), ui.Oklch(0.74, 0.12, 35), 180, 24},
				} {
					app.card(c,
						card.Title(item.title),
						card.Description(item.desc),
						card.Small(true),
						card.LightSpecular,
						cardIncidence,
						card.LightColor(item.color),
						card.LightSecondary(item.sec),
						card.LightAngle(item.angle),
						card.LightSpread(item.spread),
					).Width(210)
				}
			})
		})
	})

	section(c, t, app.note(t), "Edge lighting modes", "Gaussian Glow and Sweep, Pointer reveal, and Iridescent rims.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, item := range []struct {
				title, desc string
				effect      card.LightEffect
				color       ui.Color
				halo        float32
			}{
				{"Glow", "Soft light around the perimeter.", card.LightGlow, ui.Oklch(0.70, 0.17, 235), glowHalo},
				{"Sweep", "Animated light beam around perimeter.", card.LightSweep, ui.Oklch(0.72, 0.17, 195), sweepHalo},
				{"Pointer", "Hover edge to follow cursor specular.", card.LightPointer, ui.Oklch(0.74, 0.16, 265), 0},
				{"Iridescent", "Kage shader chromatic rim & bloom.", card.LightIridescent, ui.Transparent, 0},
			} {
				app.card(c,
					card.Title(item.title),
					card.Description(item.desc),
					card.Small(true),
					card.Light(item.effect),
					card.LightBloomWidth(item.halo),
					card.LightColor(item.color),
				).Width(210)
			}
		})
	})

	section(c, t, app.note(t), "Line lighting", "Compare the effects and adjust the lighting across this page.", func() {
		lineLightingComparison(c, t, effects)
		app.card(c,
			card.Small(true),
			card.LightSpecular,
			cardIncidence,
			card.LightAngle(-135),
			card.LightSpread(16),
			card.Content(func() {
				ui.Column(c).Gap(14).Children(func() {
					separator.New(c, separator.Label("Glow"), separator.LightGlow, separator.LightColor(ui.Oklch(0.70, 0.17, 235)), separator.LightBloomWidth(glowHalo))
					separator.New(c, separator.Label("Sweep"), separator.LightSweep, separator.LightColor(ui.Oklch(0.72, 0.17, 195)), separator.LightBloomWidth(sweepHalo))
					separator.New(c, separator.Label("Pointer"), separator.LightPointer, separator.LightColor(ui.Oklch(0.74, 0.16, 265)))
					separator.New(c, separator.Label("Iridescent"), separator.LightIridescent)
					separator.New(c, separator.Label("Specular · Glacier"), separator.LightSpecular, separator.LightColor(ui.Oklch(0.76, 0.14, 225)), separator.LightAngle(-135), separator.LightSpread(8), separatorIncidence)
					separator.New(c, separator.Label("Specular · Amber"), separator.LightSpecular, separator.LightColor(ui.Oklch(0.78, 0.14, 75)), separator.LightAngle(-45), separator.LightSpread(14), separatorIncidence)
					ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "Vertical").FontSize(12.5).TextColor(t.MutedText)
						separator.New(c, separator.Vertical(true), separator.Length(18), separator.LightGlow, separator.LightColor(ui.Oklch(0.70, 0.17, 235)), separator.LightBloomWidth(glowHalo))
						ui.Text(c, "Sweep").FontSize(12.5).TextColor(t.MutedText)
						separator.New(c, separator.Vertical(true), separator.Length(18), separator.LightSweep, separator.LightColor(ui.Oklch(0.72, 0.17, 195)), separator.LightBloomWidth(sweepHalo))
						ui.Text(c, "Specular").FontSize(12.5).TextColor(t.MutedText)
						separator.New(c, separator.Vertical(true), separator.Length(18), separator.LightSpecular, separator.LightColor(ui.Oklch(0.76, 0.14, 225)), separatorIncidence)
					})
				})
			}),
		).Width(420)
	})

	section(c, t, app.note(t), "Arc light modes", "Fresnel Specular, Gaussian Sweep, Pointer reveal, and Iridescent.", func() {
		specVal, sweepVal, ptrVal, iriVal := 58.0, 64.0, 78.0, 86.0
		ui.Row(c).Wrap().Gap(20).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Width(186).Children(func() {
				gauge.New(c, &specVal, 0, 100,
					gauge.Arc,
					gauge.Label("Specular"),
					gauge.LightSpecular,
					gaugeIncidence,
					gauge.LightAngle(-120),
					gauge.LightSpread(16),
					gauge.Tint(ui.Oklch(0.74, 0.15, 160)),
					gauge.Height(186),
					faceOpt,
				)
			})
			ui.Column(c).Width(186).Children(func() {
				gauge.New(c, &sweepVal, 0, 100,
					gauge.Arc,
					gauge.Label("Sweep"),
					gauge.LightSweep,
					gauge.LightBloomWidth(sweepHalo),
					gauge.Tint(ui.Oklch(0.72, 0.17, 200)),
					gauge.Height(186),
					faceOpt,
				)
			})
			ui.Column(c).Width(186).Children(func() {
				gauge.New(c, &ptrVal, 0, 100,
					gauge.Arc,
					gauge.Label("Pointer"),
					gauge.LightPointer,
					gauge.Tint(ui.Oklch(0.74, 0.16, 265)),
					gauge.Height(186),
					faceOpt,
				)
			})
			ui.Column(c).Width(186).Children(func() {
				gauge.New(c, &iriVal, 0, 100,
					gauge.Arc,
					gauge.Label("Iridescent"),
					gauge.LightIridescent,
					gauge.Height(186),
					faceOpt,
				)
			})
		})
	})

	section(c, t, app.note(t), "Component compositions", "Real UI assemblies combining different components with tailored lighting effects.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			// 1. Tinted Specular card + Badge + Specular Separator + Progress + Button
			app.card(c,
				card.Title("Release v2.4"),
				card.Description("Restrained cyan-rose glass specular."),
				card.Small(true),
				card.LightSpecular,
				cardIncidence,
				card.LightColor(ui.Oklch(0.76, 0.14, 215)),
				card.LightSecondary(ui.Oklch(0.74, 0.15, 345)),
				card.LightAngle(-135),
				card.LightSpread(30),
				card.Action(func() {
					badge.New(c, "Ready", badge.Success, badge.SM, badge.Dot(true))
				}),
				card.Content(func() {
					ui.Column(c).Gap(10).Children(func() {
						separator.New(c, separator.LightSpecular, separator.LightColor(ui.Oklch(0.76, 0.14, 215)), separator.LightSpread(10), separatorIncidence)
						ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
							ui.Text(c, "Rollout").FontSize(12).TextColor(t.MutedText)
							ui.Text(c, "78%").FontSize(12).FontWeight(600).TextColor(t.Foreground)
						})
						progress.New(c, 0.78, append(app.progressOptions(), progress.Label("Rollout"), progress.SM)...)
					})
				}),
				card.Footer(func() {
					ui.Spacer(c)
					app.button(c, "Ship", button.Primary, button.SM)
				}),
			).Width(280)

			// 2. Sweep card + Sweep Gauge + Glow Separator
			loadVal := 72.0
			app.card(c,
				card.Title("Live Telemetry"),
				card.Description("Synchronized perimeter & arc sweep."),
				card.Small(true),
				card.LightSweep,
				card.LightBloomWidth(sweepHalo),
				card.LightColor(ui.Oklch(0.72, 0.17, 195)),
				card.Content(func() {
					ui.Column(c).Gap(10).AlignItems(ui.Center).Children(func() {
						separator.New(c, separator.LightGlow, separator.LightColor(ui.Oklch(0.72, 0.17, 195)), separator.LightBloomWidth(glowHalo))
						gauge.New(c, &loadVal, 0, 100,
							gauge.Arc,
							gauge.Label("CPU"),
							gauge.LightSweep,
							gauge.LightBloomWidth(sweepHalo),
							gauge.Tint(ui.Oklch(0.72, 0.17, 195)),
							gauge.Height(132),
							faceOpt,
						).Width(140)
					})
				}),
			).Width(240)

			// 3. Pointer reveal card + Avatar + Input + Pointer Separator
			app.card(c,
				card.Title("Quick Invite"),
				card.Description("Hover to reveal pointer edge light."),
				card.Small(true),
				card.LightPointer,
				card.LightColor(ui.Oklch(0.74, 0.16, 265)),
				card.Content(func() {
					ui.Column(c).Gap(10).Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							avatar.New(c, "Ada", avatar.SM)
							ui.Text(c, "Workspace · Design").FontSize(12.5).TextColor(t.MutedText)
						})
						separator.New(c, separator.LightPointer, separator.LightColor(ui.Oklch(0.74, 0.16, 265)))
						app.field(c, &app.email, input.Placeholder("teammate@acme.dev"), input.Name("Invite email"))
					})
				}),
				card.Footer(func() {
					ui.Spacer(c)
					app.button(c, "Invite", button.Secondary, button.SM)
				}),
			).Width(280)
		})
	})
}

func lineLightingComparison(c *ui.Context, t theme.Theme, settings *lineLightingState) {
	const labelWidth = 68
	incidence := float32(settings.incidence)
	ui.Column(c).FillWidth().MaxWidth(536).Padding(12).Gap(6).
		Background(t.Popover.Alpha(1)).Border(t.Hairline, t.Edge).Radius(t.ControlRadius).
		Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(labelWidth).Shrink(0)
				for _, heading := range []string{"Before", "After"} {
					ui.Column(c).Basis(0).Grow(1).Padding(0, 14).Children(func() {
						ui.Text(c, heading).FontSize(12).FontWeight(600).TextColor(t.Foreground)
					})
				}
			})
			for _, spec := range []light.Spec{
				{Mode: light.Glow, Color: ui.Oklch(0.70, 0.17, 235), BloomWidthScale: settings.glowWidthScale()},
				{Mode: light.Sweep, Color: ui.Oklch(0.72, 0.17, 195), BloomWidthScale: float32(settings.sweepHalo / 100), Animated: true, TipFlare: true},
				{Mode: light.Specular, Color: ui.Oklch(0.76, 0.14, 225), Angle: -135, IncidenceAngle: &incidence, Spread: 8},
			} {
				spec.Dark = t.Dark
				spec.Width = 2
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, spec.Mode.String()).Width(labelWidth).Shrink(0).FontSize(12).TextColor(t.MutedText)
					for _, draw := range []func(*ui.Painter, float32, float32, float32, float32, light.Spec){light.DrawLegacyLine, light.DrawLine} {
						ui.Box(c).Basis(0).Grow(1).Height(42).Radius(6).Background(t.Muted).Clip().
							Draw(func(p *ui.Painter, r ui.Rect) {
								const inset = 18
								x0, x1 := r.X+inset, r.X+r.W-inset
								if x1 <= x0 {
									return
								}
								y := r.Y + r.H/2
								draw(p, x0, y, x1, y, spec)
							})
					}
				})
			}
			ui.Row(c).FillWidth().Gap(14).Margin(6, 0, 0, 0).Children(func() {
				labSlider(c, t, t.MutedText, "Glow halo", &settings.glowHalo, 50, 200, 1, fmt.Sprintf("%.0f%%", settings.glowHalo)).MinWidth(0).Basis(0).Grow(1)
				labSlider(c, t, t.MutedText, "Sweep halo", &settings.sweepHalo, 50, 200, 1, fmt.Sprintf("%.0f%%", settings.sweepHalo)).MinWidth(0).Basis(0).Grow(1)
				labSlider(c, t, t.MutedText, "Incidence angle", &settings.incidence, 0, 85, 1, fmt.Sprintf("%.0f°", settings.incidence)).MinWidth(0).Basis(0).Grow(1)
			})
		})
}
