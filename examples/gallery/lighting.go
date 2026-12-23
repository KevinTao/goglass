package main

import (
	"fmt"

	sty "github.com/egoist/mygo/style"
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
	angle       *ui.Signal[float64] // directional light angle in degrees (-180..180)
	spread      *ui.Signal[float64] // inward frosted diffusion in DIPs (2..56)
	intensity   *ui.Signal[float64] // highlight intensity multiplier (0.2..2.0)
	tint        *ui.Signal[int]     // index into specularTints
	dispersion  *ui.Signal[float64] // liquid.Material.Dispersion (0..1)
	fresnel     *ui.Signal[float64] // liquid.Material.Fresnel (0..1)
	bezelMode   *ui.Signal[int]     // 0=Circle, 1=Soft, 2=Concave
	adaptiveRim *ui.Signal[bool]    // liquid.Material.AdaptiveRim
}

type lineLightingState struct {
	glowHalo  *ui.Signal[float64] // percent of the default halo width
	sweepHalo *ui.Signal[float64] // percent of the default halo width
	incidence *ui.Signal[float64] // degrees from the screen normal
}

func (s lineLightingState) glowWidthScale() float32 {
	return float32(s.glowHalo.Get() / 100)
}

func (s lineLightingState) glowWidthScalePeek() float32 {
	return float32(s.glowHalo.Peek() / 100)
}

var bezelProfileLabels = segmented.Labels("Circle", "Soft", "Concave")

func newLightingState() lightingState {
	return lightingState{
		bezelMode: ui.NewSignal[int](0), angle: ui.NewSignal[float64](-135),
		spread:      ui.NewSignal[float64](28),
		intensity:   ui.NewSignal[float64](1.0),
		tint:        ui.NewSignal[int](2), // Cyan · Rose dual-tint default
		dispersion:  ui.NewSignal[float64](0.55),
		fresnel:     ui.NewSignal[float64](0.72),
		adaptiveRim: ui.NewSignal[bool](true),
	}
}

type specularTintPreset struct {
	name      string
	primary   sty.Color
	secondary sty.Color
}

var specularTints = []specularTintPreset{
	{name: "Frosted", primary: sty.Transparent, secondary: sty.Transparent},
	{name: "Glacier", primary: sty.Oklch(0.76, 0.14, 215), secondary: sty.Transparent},
	{name: "Cyan · Rose", primary: sty.Oklch(0.76, 0.14, 215), secondary: sty.Oklch(0.74, 0.15, 345)},
	{name: "Emerald", primary: sty.Oklch(0.74, 0.15, 160), secondary: sty.Oklch(0.76, 0.10, 195)},
	{name: "Amber", primary: sty.Oklch(0.78, 0.14, 75), secondary: sty.Oklch(0.74, 0.12, 35)},
	{name: "Rose", primary: sty.Oklch(0.74, 0.15, 350), secondary: sty.Oklch(0.74, 0.13, 305)},
}

var specularTintLabels = segmented.Labels("Frosted", "Glacier", "Cyan · Rose", "Emerald", "Amber", "Rose")

// lightingPage showcases internal/light's unified edge, line, and arc lighting
// effects across Card, Separator, Gauge, and composite component combinations.
func (app *demo) lightingPage(c *ui.Context) {
	readTheme := theme.Track(c)
	faceOpt := app.gaugeFace()
	st := &app.lighting
	effects := &app.lineLighting
	ui.DynamicOn(effects.incidence.Get, func(angle float64) {
		incidence := float32(angle)
		cardIncidence := card.LightIncidenceAngle(incidence)
		separatorIncidence := separator.LightIncidenceAngle(incidence)
		gaugeIncidence := gauge.LightIncidenceAngle(incidence)

		section(c, app.note(), "Tinted glass specular", "Restrained glassmorphism specular: drag the sliders to tune angle, inward spread, intensity, and tint in real time.", func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(16)).Children(func() {
				// Live interactive preview + slider control panel.
				ui.Row().Style(sty.Wrap(true), sty.Gap(18), sty.Align(sty.Start)).Children(func() {
					ui.Dynamic(func() {
						preset := specularTints[st.tint.Get()]
						app.card(c,
							card.Title("Live Specular Card"),
							card.Description(fmt.Sprintf("%s · %.0f° · Spread %.0f DIP · %.0f%%",
								preset.name, st.angle.Get(), st.spread.Get(), st.intensity.Get()*100)),
							card.LightSpecular,
							cardIncidence,
							card.LightColor(preset.primary),
							card.LightSecondary(preset.secondary),
							card.LightAngle(float32(st.angle.Get())),
							card.LightSpread(float32(st.spread.Get())),
							card.LightIntensity(float32(st.intensity.Get())),
							card.Content(func() {
								ui.Column().Style(sty.Gap(10)).Children(func() {
									separator.New(separator.Skin(app.themeSkin), separator.LightSpecular,
										separatorIncidence,
										separator.LightColor(preset.primary),
										separator.LightSecondary(preset.secondary),
										separator.LightAngle(float32(st.angle.Get())),
										separator.LightSpread(float32(st.spread.Get())),
										separator.LightIntensity(float32(st.intensity.Get())),
									)
									ui.Text("Inward frosted diffusion clipped strictly inside the glass contour.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
								})
							}),
						).Style(sty.Width(280))

						// Live Liquid Glass P0/P1 Optics Card (Dispersion + Fresnel + BezelProfile + AdaptiveRim).
						bezelProfile := liquid.BezelProfile(st.bezelMode.Get())
						disp := float32(st.dispersion.Get())
						if st.dispersion.Get() <= 0.001 {
							disp = -1
						}
						liquidMat := liquid.Material{
							Style:        liquid.Regular,
							Refraction:   44,
							Bezel:        20,
							BezelProfile: bezelProfile,
							Specular:     true,
							Dispersion:   disp,
							Fresnel:      float32(st.fresnel.Get()),
							LightAngle:   float32(st.angle.Get()),
							SpecularTint: preset.primary,
							AdaptiveRim:  st.adaptiveRim.Get(),
							SoftwareLens: app.softwareLens,
						}
						matOpt := ui.NewMemo(func() liquid.ResolvedOptics { return liquidMat.ResolveOptics(260, 140, readTheme().Dark) })
						morphMat := liquid.Morph{
							Material:      liquidMat,
							From:          ui.Rect{X: 0, Y: 0, W: 44, H: 32},
							To:            ui.Rect{X: 0, Y: 48, W: 260, H: 140},
							Merge:         0.26,
							ExcludeAnchor: true,
							Dispersion:    float32(st.dispersion.Get()),
						}
						morphOpt := ui.NewMemo(func() liquid.ResolvedOptics { return morphMat.ResolveOptics(readTheme().Dark) })
						card.New(card.Title("Liquid Optics"),
							card.Description(fmt.Sprintf("%s · Disp %.0f%% · Fresnel %.0f%%", bezelProfile, st.dispersion.Get()*100, st.fresnel.Get()*100)),
							card.LiquidWith(liquidMat),
							card.Content(func() {
								ui.Column().Style(sty.Gap(8)).Children(func() {
									ui.Text(func() string {
										opt := matOpt.Get()
										return fmt.Sprintf("Material: B %.1f/%0.f (%s) · R %.1f/%.0f (%s)",
											opt.Bezel, opt.RequestedBezel, opt.BezelLimit,
											opt.Refraction, opt.RequestedRefraction, opt.RefractionLimit)
									}).Style(sty.FontSize(11), sty.TextColor(sty.Palette.TextMuted))
									ui.Text(func() string {
										opt := matOpt.Get()
										return fmt.Sprintf("Blur %.2f · Disp %.2f (%s) · Rim %.2f/%.2f",
											opt.Blur, opt.Dispersion, opt.DispersionSource, opt.Rim, opt.Shade)
									}).Style(sty.FontSize(11), sty.TextColor(sty.Palette.TextMuted))
									ui.Text(func() string {
										opt := morphOpt.Get()
										return fmt.Sprintf("Morph(0.26): B %.1f · R %.1f · Disp %.3f · Rim %.2f/%.2f",
											opt.Bezel, opt.Refraction, opt.Dispersion, opt.Rim, opt.Shade)
									}).Style(sty.FontSize(11), sty.TextColor(sty.Palette.TextMuted))
									// Nested glass pill demonstrating glass-on-glass elevation.
									nestedMat := liquidMat.AsNested()
									ui.Row().Style(sty.Padding(6, 12), sty.Radius(12)).Material(nestedMat).Style(sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Children(func() {
										ui.Text("Nested Glass Pill").Style(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
										ui.Text("Lifted").Style(sty.FontSize(11), sty.TextColor(sty.Palette.TextMuted))
									})
								})
							}),
						).Style(sty.Width(260))

						// Live preview Arc Gauge reacting to the same sliders.
						liveVal := 68.0
						gaugeTint := preset.primary
						if gaugeTint.A == 0 {
							gaugeTint = sty.RGB(238, 244, 255)
						}
						ui.Column().Style(sty.Width(172)).Children(func() {
							gauge.New(ui.NewSignal(liveVal), 0, 100,
								gauge.Arc,
								gauge.Label(preset.name),
								gauge.LightSpecular,
								gaugeIncidence,
								gauge.Tint(gaugeTint),
								gauge.LightSecondary(preset.secondary),
								gauge.LightAngle(float32(st.angle.Get())),
								gauge.LightSpread(float32(st.spread.Get())),
								gauge.LightIntensity(float32(st.intensity.Get())),
								gauge.Height(172),
								faceOpt,
							)
						})

					})
					app.card(c,
						card.Title("Specular Controls"),
						card.Small(true),
						card.Action(func() {
							app.button(c, "Reset", button.Secondary, button.XS).OnClick(func() {
								defaults := newLightingState()
								st.angle.Set(defaults.angle.Peek())
								st.spread.Set(defaults.spread.Peek())
								st.intensity.Set(defaults.intensity.Peek())
								st.tint.Set(defaults.tint.Peek())
								st.dispersion.Set(defaults.dispersion.Peek())
								st.fresnel.Set(defaults.fresnel.Peek())
								st.bezelMode.Set(defaults.bezelMode.Peek())
								st.adaptiveRim.Set(defaults.adaptiveRim.Peek())
							})
						}),
						card.Content(func() {
							ui.Column().Style(sty.Gap(14)).Children(func() {
								segmented.New(st.tint, specularTintLabels, segmented.SM,
									segmented.Name("Specular tint preset"),
									segmented.OnSelect(func(idx int) { st.tint.Set(idx) }))
								ui.Row().Style(sty.Wrap(true), sty.Gap(18), sty.Align(sty.Start)).Children(func() {
									labSlider(c, app.note(), "Light Angle", st.angle, -180, 180, 1, func() string { return fmt.Sprintf("%.0f°", st.angle.Get()) })
									labSlider(c, app.note(), "Spread", st.spread, 2, 56, 1, func() string { return fmt.Sprintf("%.0f DIP", st.spread.Get()) })
									labSlider(c, app.note(), "Intensity", st.intensity, 0.2, 2.0, 0.05, func() string { return fmt.Sprintf("%.0f%%", st.intensity.Get()*100) })
									labSlider(c, app.note(), "Dispersion", st.dispersion, 0, 1, 0.05, func() string { return fmt.Sprintf("%.0f%%", st.dispersion.Get()*100) })
									labSlider(c, app.note(), "Fresnel", st.fresnel, 0, 1, 0.05, func() string { return fmt.Sprintf("%.0f%%", st.fresnel.Get()*100) })
								})
								ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Center)).Children(func() {
									segmented.New(st.bezelMode, bezelProfileLabels, segmented.SM,
										segmented.Name("Bezel refraction profile"),
										segmented.OnSelect(func(idx int) { st.bezelMode.Set(idx) }))
									toggle.New(st.adaptiveRim, toggle.Label("Adaptive Rim (backdrop contrast)"), toggle.SM)
								})
							})
						}),
					).Style(sty.Grow(1), sty.MinWidth(320))
				})

				// Quick preset gallery for side-by-side comparison.
				ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
					for _, item := range []struct {
						title, desc   string
						color, sec    sty.Color
						angle, spread float32
					}{
						{"Frosted · Tight", "Angle -135° · Spread 6 DIP.", sty.Transparent, sty.Transparent, -135, 6},
						{"Frosted · Soft", "Angle -90° · Spread 20 DIP.", sty.Transparent, sty.Transparent, -90, 20},
						{"Frosted · Flood", "Angle -135° · Spread 42 DIP.", sty.Transparent, sty.Transparent, -135, 42},
						{"Glacier Cyan", "Angle -45° · Spread 34 DIP.", sty.Oklch(0.76, 0.14, 215), sty.Transparent, -45, 34},
						{"Cyan · Rose", "Dual tint · Angle -135° · Spread 32.", sty.Oklch(0.76, 0.14, 215), sty.Oklch(0.74, 0.15, 345), -135, 32},
						{"Warm Amber", "Angle 180° · Spread 24 DIP.", sty.Oklch(0.78, 0.14, 75), sty.Oklch(0.74, 0.12, 35), 180, 24},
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
						).Style(sty.Width(210))
					}
				})
			})
		})
	})

	type settings struct{ glow, sweep, angle float32 }
	current := func() settings {
		return settings{effects.glowWidthScale(), float32(effects.sweepHalo.Get() / 100), float32(effects.incidence.Get())}
	}
	ui.DynamicOn(current, func(v settings) {
		glowHalo, sweepHalo := v.glow, v.sweep
		section(c, app.note(), "Edge lighting modes", "Gaussian Glow and Sweep, Pointer reveal, and Iridescent rims.", func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
				for _, item := range []struct {
					title, desc string
					effect      card.LightEffect
					color       sty.Color
					halo        float32
				}{
					{"Glow", "Soft light around the perimeter.", card.LightGlow, sty.Oklch(0.70, 0.17, 235), glowHalo},
					{"Sweep", "Animated light beam around perimeter.", card.LightSweep, sty.Oklch(0.72, 0.17, 195), sweepHalo},
					{"Pointer", "Hover edge to follow cursor specular.", card.LightPointer, sty.Oklch(0.74, 0.16, 265), 0},
					{"Iridescent", "Kage shader chromatic rim & bloom.", card.LightIridescent, sty.Transparent, 0},
				} {
					app.card(c,
						card.Title(item.title),
						card.Description(item.desc),
						card.Small(true),
						card.Light(item.effect),
						card.LightBloomWidth(item.halo),
						card.LightColor(item.color),
					).Style(sty.Width(210))
				}
			})
		})
	})

	section(c, app.note(), "Line lighting", "Compare the effects and adjust the lighting across this page.", func() {
		lineLightingComparison(c, effects)
		ui.DynamicOn(current, func(v settings) {
			glowHalo, sweepHalo := v.glow, v.sweep
			cardIncidence := card.LightIncidenceAngle(v.angle)
			separatorIncidence := separator.LightIncidenceAngle(v.angle)
			app.card(c,
				card.Small(true),
				card.LightSpecular,
				cardIncidence,
				card.LightAngle(-135),
				card.LightSpread(16),
				card.Content(func() {
					ui.Column().Style(sty.Gap(14)).Children(func() {
						separator.New(separator.Skin(app.themeSkin), separator.Label("Glow"), separator.LightGlow, separator.LightColor(sty.Oklch(0.70, 0.17, 235)), separator.LightBloomWidth(glowHalo))
						separator.New(separator.Skin(app.themeSkin), separator.Label("Sweep"), separator.LightSweep, separator.LightColor(sty.Oklch(0.72, 0.17, 195)), separator.LightBloomWidth(sweepHalo))
						separator.New(separator.Skin(app.themeSkin), separator.Label("Pointer"), separator.LightPointer, separator.LightColor(sty.Oklch(0.74, 0.16, 265)))
						separator.New(separator.Skin(app.themeSkin), separator.Label("Iridescent"), separator.LightIridescent)
						separator.New(separator.Skin(app.themeSkin), separator.Label("Specular · Glacier"), separator.LightSpecular, separator.LightColor(sty.Oklch(0.76, 0.14, 225)), separator.LightAngle(-135), separator.LightSpread(8), separatorIncidence)
						separator.New(separator.Skin(app.themeSkin), separator.Label("Specular · Amber"), separator.LightSpecular, separator.LightColor(sty.Oklch(0.78, 0.14, 75)), separator.LightAngle(-45), separator.LightSpread(14), separatorIncidence)
						ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
							ui.Text("Vertical").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
							separator.New(separator.Skin(app.themeSkin), separator.Vertical(true), separator.Length(18), separator.LightGlow, separator.LightColor(sty.Oklch(0.70, 0.17, 235)), separator.LightBloomWidth(glowHalo))
							ui.Text("Sweep").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
							separator.New(separator.Skin(app.themeSkin), separator.Vertical(true), separator.Length(18), separator.LightSweep, separator.LightColor(sty.Oklch(0.72, 0.17, 195)), separator.LightBloomWidth(sweepHalo))
							ui.Text("Specular").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
							separator.New(separator.Skin(app.themeSkin), separator.Vertical(true), separator.Length(18), separator.LightSpecular, separator.LightColor(sty.Oklch(0.76, 0.14, 225)), separatorIncidence)
						})
					})
				}),
			).Style(sty.Width(420))
		})
	})

	ui.DynamicOn(current, func(v settings) {
		glowHalo, sweepHalo := v.glow, v.sweep
		cardIncidence := card.LightIncidenceAngle(v.angle)
		separatorIncidence := separator.LightIncidenceAngle(v.angle)
		gaugeIncidence := gauge.LightIncidenceAngle(v.angle)
		section(c, app.note(), "Arc light modes", "Fresnel Specular, Gaussian Sweep, Pointer reveal, and Iridescent.", func() {
			specVal, sweepVal, ptrVal, iriVal := 58.0, 64.0, 78.0, 86.0
			ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Justify(sty.Center), sty.Align(sty.Center)).Children(func() {
				ui.Column().Style(sty.Width(186)).Children(func() {
					gauge.New(ui.NewSignal(specVal), 0, 100,
						gauge.Arc,
						gauge.Label("Specular"),
						gauge.LightSpecular,
						gaugeIncidence,
						gauge.LightAngle(-120),
						gauge.LightSpread(16),
						gauge.Tint(sty.Oklch(0.74, 0.15, 160)),
						gauge.Height(186),
						faceOpt,
					)
				})
				ui.Column().Style(sty.Width(186)).Children(func() {
					gauge.New(ui.NewSignal(sweepVal), 0, 100,
						gauge.Arc,
						gauge.Label("Sweep"),
						gauge.LightSweep,
						gauge.LightBloomWidth(sweepHalo),
						gauge.Tint(sty.Oklch(0.72, 0.17, 200)),
						gauge.Height(186),
						faceOpt,
					)
				})
				ui.Column().Style(sty.Width(186)).Children(func() {
					gauge.New(ui.NewSignal(ptrVal), 0, 100,
						gauge.Arc,
						gauge.Label("Pointer"),
						gauge.LightPointer,
						gauge.Tint(sty.Oklch(0.74, 0.16, 265)),
						gauge.Height(186),
						faceOpt,
					)
				})
				ui.Column().Style(sty.Width(186)).Children(func() {
					gauge.New(ui.NewSignal(iriVal), 0, 100,
						gauge.Arc,
						gauge.Label("Iridescent"),
						gauge.LightIridescent,
						gauge.Height(186),
						faceOpt,
					)
				})
			})
		})

		section(c, app.note(), "Component compositions", "Real UI assemblies combining different components with tailored lighting effects.", func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
				// 1. Tinted Specular card + Badge + Specular Separator + Progress + Button
				app.card(c,
					card.Title("Release v2.4"),
					card.Description("Restrained cyan-rose glass specular."),
					card.Small(true),
					card.LightSpecular,
					cardIncidence,
					card.LightColor(sty.Oklch(0.76, 0.14, 215)),
					card.LightSecondary(sty.Oklch(0.74, 0.15, 345)),
					card.LightAngle(-135),
					card.LightSpread(30),
					card.Action(func() {
						badge.New("Ready", badge.Success, badge.SM, badge.Dot(true))
					}),
					card.Content(func() {
						ui.Column().Style(sty.Gap(10)).Children(func() {
							separator.New(separator.Skin(app.themeSkin), separator.LightSpecular, separator.LightColor(sty.Oklch(0.76, 0.14, 215)), separator.LightSpread(10), separatorIncidence)
							ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.SpaceBetween), sty.Align(sty.Center)).Children(func() {
								ui.Text("Rollout").Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
								ui.Text("78%").Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
							})
							progress.New(0.78, append(app.progressOptions(), progress.Label("Rollout"), progress.SM)...)
						})
					}),
					card.Footer(func() {
						ui.Spacer()
						app.button(c, "Ship", button.Primary, button.SM)
					}),
				).Style(sty.Width(280))

				// 2. Sweep card + Sweep Gauge + Glow Separator
				loadVal := 72.0
				app.card(c,
					card.Title("Live Telemetry"),
					card.Description("Synchronized perimeter & arc sweep."),
					card.Small(true),
					card.LightSweep,
					card.LightBloomWidth(sweepHalo),
					card.LightColor(sty.Oklch(0.72, 0.17, 195)),
					card.Content(func() {
						ui.Column().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
							separator.New(separator.Skin(app.themeSkin), separator.LightGlow, separator.LightColor(sty.Oklch(0.72, 0.17, 195)), separator.LightBloomWidth(glowHalo))
							gauge.New(ui.NewSignal(loadVal), 0, 100,
								gauge.Arc,
								gauge.Label("CPU"),
								gauge.LightSweep,
								gauge.LightBloomWidth(sweepHalo),
								gauge.Tint(sty.Oklch(0.72, 0.17, 195)),
								gauge.Height(132),
								faceOpt,
							).Style(sty.Width(140))
						})
					}),
				).Style(sty.Width(240))

				// 3. Pointer reveal card + Avatar + Input + Pointer Separator
				app.card(c,
					card.Title("Quick Invite"),
					card.Description("Hover to reveal pointer edge light."),
					card.Small(true),
					card.LightPointer,
					card.LightColor(sty.Oklch(0.74, 0.16, 265)),
					card.Content(func() {
						ui.Column().Style(sty.Gap(10)).Children(func() {
							ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
								avatar.New("Ada", avatar.SM)
								ui.Text("Workspace · Design").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
							})
							separator.New(separator.Skin(app.themeSkin), separator.LightPointer, separator.LightColor(sty.Oklch(0.74, 0.16, 265)))
							app.field(c, app.email, input.Placeholder("teammate@acme.dev"), input.Name("Invite email"))
						})
					}),
					card.Footer(func() {
						ui.Spacer()
						app.button(c, "Invite", button.Secondary, button.SM)
					}),
				).Style(sty.Width(280))
			})
		})
	})
}

func lineLightingComparison(c *ui.Context, settings *lineLightingState) {
	readTheme := theme.Track(c)
	const labelWidth = 68

	ui.Column().Style(sty.Width(sty.Fill), sty.MaxWidth(536), sty.Padding(12), sty.Gap(6), sty.Background(galleryPopover.Alpha(1)), sty.BorderWidth(func() float32 { return readTheme().Hairline }), sty.BorderColor(galleryEdge), sty.Radius(func() float32 { return readTheme().ControlRadius })).
		Children(func() {
			ui.Dynamic(func() {
				incidence := float32(settings.incidence.Get())
				ui.Row().Style(sty.Width(sty.Fill), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
					ui.Box().Style(sty.Width(labelWidth), sty.Shrink(0))
					for _, heading := range []string{"Before", "After"} {
						ui.Column().Style(sty.Basis(0), sty.Grow(1), sty.Padding(0, 14)).Children(func() {
							ui.Text(heading).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
						})
					}
				})
				for _, spec := range []light.Spec{
					{Mode: light.Glow, Color: sty.Oklch(0.70, 0.17, 235), BloomWidthScale: settings.glowWidthScale()},
					{Mode: light.Sweep, Color: sty.Oklch(0.72, 0.17, 195), BloomWidthScale: float32(settings.sweepHalo.Get() / 100), Animated: true, TipFlare: true},
					{Mode: light.Specular, Color: sty.Oklch(0.76, 0.14, 225), Angle: -135, IncidenceAngle: &incidence, Spread: 8},
				} {

					spec.Width = 2
					ui.Row().Style(sty.Width(sty.Fill), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
						ui.Text(spec.Mode.String()).Style(sty.Width(labelWidth), sty.Shrink(0), sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
						for _, draw := range []func(*ui.Painter, float32, float32, float32, float32, light.Spec){light.DrawLegacyLine, light.DrawLine} {
							ui.Box().Style(sty.Basis(0), sty.Grow(1), sty.Height(42), sty.Radius(6), sty.Background(sty.Palette.SurfaceHover), sty.Overflow(sty.Clip)).
								Draw(func(p *ui.Painter, r ui.Rect) {
									const inset = 18
									x0, x1 := r.X+inset, r.X+r.W-inset
									if x1 <= x0 {
										return
									}
									y := r.Y + r.H/2
									line := spec
									line.Dark = p.Theme().Dark
									draw(p, x0, y, x1, y, line)
								})
						}
					})
				}
			})
			ui.Row().Style(sty.Width(sty.Fill), sty.Gap(14), sty.Margin(6, 0, 0, 0)).Children(func() {
				labSlider(c, sty.Palette.TextMuted, "Glow halo", settings.glowHalo, 50, 200, 1, func() string { return fmt.Sprintf("%.0f%%", settings.glowHalo.Get()) }).Style(sty.MinWidth(0), sty.Basis(0), sty.Grow(1))
				labSlider(c, sty.Palette.TextMuted, "Sweep halo", settings.sweepHalo, 50, 200, 1, func() string { return fmt.Sprintf("%.0f%%", settings.sweepHalo.Get()) }).Style(sty.MinWidth(0), sty.Basis(0), sty.Grow(1))
				labSlider(c, sty.Palette.TextMuted, "Incidence angle", settings.incidence, 0, 85, 1, func() string { return fmt.Sprintf("%.0f°", settings.incidence.Get()) }).Style(sty.MinWidth(0), sty.Basis(0), sty.Grow(1))
			})
		})
}
