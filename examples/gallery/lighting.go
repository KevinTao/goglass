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
					card.LightColor(preset.primary),
					card.LightSecondary(preset.secondary),
					card.LightAngle(float32(st.angle)),
					card.LightSpread(float32(st.spread)),
					card.LightIntensity(float32(st.intensity)),
					card.Content(func() {
						ui.Column(c).Gap(10).Children(func() {
							separator.New(c,
								separator.LightSpecular,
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
				liquidMat := liquid.Material{
					Style:        liquid.Regular,
					Refraction:   44,
					Bezel:        20,
					BezelProfile: bezelProfile,
					Specular:     true,
					Dispersion:   float32(st.dispersion),
					Fresnel:      float32(st.fresnel),
					LightAngle:   float32(st.angle),
					SpecularTint: preset.primary,
					AdaptiveRim:  st.adaptiveRim,
					SoftwareLens: app.softwareLens,
				}
				card.New(c,
					card.Title("Liquid Optics"),
					card.Description(fmt.Sprintf("%s · Disp %.0f%% · Fresnel %.0f%%", bezelProfile, st.dispersion*100, st.fresnel*100)),
					card.LiquidWith(liquidMat),
					card.Content(func() {
						ui.Column(c).Gap(10).Children(func() {
							ui.Text(c, "Chromatic bezel dispersion, Fresnel bevel reflection, bezel profile & nested elevation.").
								FontSize(12.5).TextColor(t.MutedText)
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
						card.LightColor(item.color),
						card.LightSecondary(item.sec),
						card.LightAngle(item.angle),
						card.LightSpread(item.spread),
					).Width(210)
				}
			})
		})
	})

	section(c, t, app.note(t), "Edge lighting modes", "Card perimeter effects powered by internal/light: Glow, Sweep, Pointer reveal (hover), and Kage-shader Iridescent rim.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, item := range []struct {
				title, desc string
				effect      card.LightEffect
				color       ui.Color
			}{
				{"Glow", "Multi-layer luminous rim.", card.LightGlow, ui.Oklch(0.70, 0.17, 235)},
				{"Sweep", "Animated light beam around perimeter.", card.LightSweep, ui.Oklch(0.72, 0.17, 195)},
				{"Pointer", "Hover edge to follow cursor specular.", card.LightPointer, ui.Oklch(0.74, 0.16, 265)},
				{"Iridescent", "Kage shader chromatic rim & bloom.", card.LightIridescent, ui.Transparent},
			} {
				app.card(c,
					card.Title(item.title),
					card.Description(item.desc),
					card.Small(true),
					card.Light(item.effect),
					card.LightColor(item.color),
				).Width(210)
			}
		})
	})

	section(c, t, app.note(t), "Line lighting", "Separator dividers with Glow, Sweep, Pointer reveal, Iridescent, and directional Specular bevels.", func() {
		app.card(c,
			card.Small(true),
			card.LightSpecular,
			card.LightAngle(-135),
			card.LightSpread(16),
			card.Content(func() {
				ui.Column(c).Gap(14).Children(func() {
					separator.New(c, separator.Label("Glow"), separator.LightGlow, separator.LightColor(ui.Oklch(0.70, 0.17, 235)))
					separator.New(c, separator.Label("Sweep"), separator.LightSweep, separator.LightColor(ui.Oklch(0.72, 0.17, 195)))
					separator.New(c, separator.Label("Pointer"), separator.LightPointer, separator.LightColor(ui.Oklch(0.74, 0.16, 265)))
					separator.New(c, separator.Label("Iridescent"), separator.LightIridescent)
					separator.New(c, separator.Label("Specular · Glacier"), separator.LightSpecular, separator.LightColor(ui.Oklch(0.76, 0.14, 225)), separator.LightAngle(-135), separator.LightSpread(8))
					separator.New(c, separator.Label("Specular · Amber"), separator.LightSpecular, separator.LightColor(ui.Oklch(0.78, 0.14, 75)), separator.LightAngle(-45), separator.LightSpread(14))
					ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "Vertical").FontSize(12.5).TextColor(t.MutedText)
						separator.New(c, separator.Vertical(true), separator.Length(18), separator.LightGlow, separator.LightColor(ui.Oklch(0.70, 0.17, 235)))
						ui.Text(c, "Sweep").FontSize(12.5).TextColor(t.MutedText)
						separator.New(c, separator.Vertical(true), separator.Length(18), separator.LightSweep, separator.LightColor(ui.Oklch(0.72, 0.17, 195)))
						ui.Text(c, "Specular").FontSize(12.5).TextColor(t.MutedText)
						separator.New(c, separator.Vertical(true), separator.Length(18), separator.LightSpecular, separator.LightColor(ui.Oklch(0.76, 0.14, 225)))
					})
				})
			}),
		).Width(420)
	})

	section(c, t, app.note(t), "Arc light modes", "Gauge progress arcs sharing the same internal/light primitives: Specular, Sweep, Pointer reveal, and Iridescent.", func() {
		specVal, sweepVal, ptrVal, iriVal := 58.0, 64.0, 78.0, 86.0
		ui.Row(c).Wrap().Gap(20).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Width(186).Children(func() {
				gauge.New(c, &specVal, 0, 100,
					gauge.Arc,
					gauge.Label("Specular"),
					gauge.LightSpecular,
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
				card.LightColor(ui.Oklch(0.76, 0.14, 215)),
				card.LightSecondary(ui.Oklch(0.74, 0.15, 345)),
				card.LightAngle(-135),
				card.LightSpread(30),
				card.Action(func() {
					badge.New(c, "Ready", badge.Success, badge.SM, badge.Dot(true))
				}),
				card.Content(func() {
					ui.Column(c).Gap(10).Children(func() {
						separator.New(c, separator.LightSpecular, separator.LightColor(ui.Oklch(0.76, 0.14, 215)), separator.LightSpread(10))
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
				card.LightColor(ui.Oklch(0.72, 0.17, 195)),
				card.Content(func() {
					ui.Column(c).Gap(10).AlignItems(ui.Center).Children(func() {
						separator.New(c, separator.LightGlow, separator.LightColor(ui.Oklch(0.72, 0.17, 195)))
						gauge.New(c, &loadVal, 0, 100,
							gauge.Arc,
							gauge.Label("CPU"),
							gauge.LightSweep,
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
