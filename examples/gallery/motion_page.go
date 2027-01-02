package main

import (
	"fmt"
	"strings"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/motion"
	"github.com/kevintao/goglass/motion/fx"
	"github.com/kevintao/goglass/motion/gesture"
	"github.com/kevintao/goglass/motion/page"
	"github.com/kevintao/goglass/theme"
)

type motionDemo struct {
	raceTarget   *ui.Signal[bool]
	detentIdx    *ui.Signal[int]
	detentStatus *ui.Signal[string]

	shakeCount *ui.Signal[int]
	favCount   *ui.Signal[int]
	pulseOn    *ui.Signal[bool]

	balance *ui.Signal[int]
	percent *ui.Signal[int]

	fxOpen   *ui.Signal[bool]
	fxPreset *ui.Signal[int]
	fxStatus *ui.Signal[string]
	fxTab    *ui.Signal[int]

	navStack    *page.StackController[string]
	sheetOpen   *ui.Signal[bool]
	sheetDetent *ui.Signal[int]

	zoomSel     *ui.Signal[string]
	scrollState *ui.ScrollState
	liquidOpen  *ui.Signal[bool]
	liquidSide  *ui.Signal[int]

	glareCount *ui.Signal[int]

	rippleCount *ui.Signal[int]
	rippleMode  *ui.Signal[int]
	revealCtrl  *fx.RadialRevealController[bool]
	statusIdx   *ui.Signal[int]
}

func newMotionDemo() motionDemo {
	return motionDemo{
		raceTarget:   ui.NewSignal(false),
		detentIdx:    ui.NewSignal(0),
		detentStatus: ui.NewSignal("Drag the puck past either end or fling between stops"),
		shakeCount:   ui.NewSignal(0),
		favCount:     ui.NewSignal(0),
		pulseOn:      ui.NewSignal(true),
		balance:      ui.NewSignal(1248),
		percent:      ui.NewSignal(84),
		fxOpen:       ui.NewSignal(true),
		fxPreset:     ui.NewSignal(0),
		fxStatus:     ui.NewSignal("Settled (open)"),
		fxTab:        ui.NewSignal(0),
		navStack:     page.NewStack("Inbox"),
		sheetOpen:    ui.NewSignal(false),
		sheetDetent:  ui.NewSignal(0),
		zoomSel:      ui.NewSignal(""),
		scrollState:  ui.NewScrollState(),
		liquidOpen:   ui.NewSignal(false),
		liquidSide:   ui.NewSignal(0),
		glareCount:   ui.NewSignal(0),
		rippleCount:  ui.NewSignal(0),
		rippleMode:   ui.NewSignal(0),
		revealCtrl:   fx.NewRadialReveal(false),
		statusIdx:    ui.NewSignal(0),
	}
}

func formatDollars(v int) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%d", v)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteByte('$')
	rem := len(s) % 3
	if rem == 0 {
		rem = 3
	}
	for i := 0; i < len(s); i++ {
		if i > 0 && (i-rem)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func (app *demo) motionPage(c *ui.Context) {
	m := &app.motionLab
	readTheme := theme.Track(c)
	progressColor := func() sty.Color { return readTheme().Progress }
	accentColor := func() sty.Color { return readTheme().Accent }
	fgColor := func() sty.Color { return readTheme().Foreground }
	mutedColor := func() sty.Color { return readTheme().MutedText }

	// Keep instructions readable even in the narrowest gallery window.
	group := func(title, hint string, body func()) {
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(3)).Children(func() {
				ui.Text(title).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(fgColor))
				ui.Text(hint).Style(sty.FontSize(12), sty.TextColor(app.note()))
			})
			body()
		})
	}
	well := sty.Dynamic(func() sty.Attr {
		t := readTheme()
		return sty.Of(sty.Background(t.Accent), sty.Shadow(
			sty.BoxShadow{Inset: true, Y: 1, Blur: 3, Color: t.WellShade},
			sty.BoxShadow{Inset: true, Y: -1, Color: t.WellRim},
		))
	})
	lens := sty.Dynamic(func() sty.Attr {
		t := readTheme()
		return sty.Of(sty.Background(t.Progress), sty.Shadow(
			sty.BoxShadow{Inset: true, Y: 1, Color: t.Rim},
			sty.BoxShadow{Y: 2, Blur: 4, Color: t.Contact},
		))
	})

	// 1. Spring Presets Race
	group("Spring presets", "Reverse direction mid-flight to compare how each spring settles.",
		func() {
			type springRow struct {
				name string
				desc string
				anim ui.Animation
			}
			rows := []springRow{
				{"Smooth", "380ms · bounce 0.00", motion.Smooth},
				{"Snappy", "300ms · bounce 0.16", motion.Snappy},
				{"Bouncy", "360ms · bounce 0.32", motion.Bouncy},
				{"PressBack", "390ms · bounce 0.42", motion.PressBack},
				{"SurfaceTension", "340ms · bounce 0.54", motion.SurfaceTension},
			}

			ui.Row().Style(sty.Align(sty.Center), sty.Gap(10), sty.Wrap(true)).Children(func() {
				button.New("Toggle Target", app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
					m.raceTarget.Set(!m.raceTarget.Peek())
				})
				badge.New(func() string {
					if m.raceTarget.Get() {
						return "Target: Right"
					}
					return "Target: Left"
				}, append(app.badgeOptions(), badge.SM)...)
			})

			// Leave space beyond the targets for SurfaceTension's overshoot.
			const travel, margin, knob = 200, 42, 48
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
				for _, r := range rows {
					row := r
					x := ui.AnimateTo(func() float32 {
						if m.raceTarget.Get() {
							return travel
						}
						return 0
					}, row.anim)

					ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(12), sty.Wrap(true)).Children(func() {
						ui.Column().Style(sty.Width(132), sty.Shrink(0), sty.Gap(2)).Children(func() {
							ui.Text(row.name).Style(sty.FontSize(13), sty.FontWeight(500), sty.TextColor(fgColor))
							ui.Text(row.desc).Style(sty.FontSize(11), sty.TextColor(mutedColor))
						})
						ui.Box().Style(
							sty.Width(travel+margin*2+knob),
							sty.Height(30),
							sty.Radius(15),
							well,
							sty.Padding(3, margin),
						).Children(func() {
							for _, x0 := range []float32{margin, margin + travel} {
								ui.Box().Style(sty.Position(sty.Absolute), sty.Left(x0+knob/2-2), sty.Top(13), sty.Width(4), sty.Height(4), sty.Radius(2), sty.Background(mutedColor), sty.Opacity(.5))
							}
							ui.Box().Style(
								sty.Width(knob),
								sty.Height(24),
								sty.Radius(12),
								lens,
								ui.LivePose(ui.AnimatedPose{X: x}),
							)
						})
					})
				}
			})
		})

	// 2. Rubber-Banding & Velocity Detent Projection
	group("Drag and release", "Pull beyond the rail or flick between stops. Release slowly to choose the nearest stop.",
		func() {
			detents := []float32{0, 140, 280}
			puckX := ui.NewAnimated(detents[m.detentIdx.Peek()], motion.Snappy)

			snapTo := func(idx int, vel float32, reason string) {
				m.detentIdx.Set(idx)
				puckX.Animate(detents[idx], motion.SpringWithVelocity(340*time.Millisecond, 0.20, min(1800, max(-1800, vel))))
				m.detentStatus.Set(reason)
			}

			ui.Row().Style(sty.Align(sty.Center), sty.Gap(8), sty.Wrap(true)).Children(func() {
				button.New("Fling Left", app.buttonOptions(button.Glass, button.SM)...).OnClick(func() {
					idx, target := motion.NearestDetent(puckX.Peek(), -1800, detents, motion.DecelFast)
					snapTo(idx, -1800, fmt.Sprintf("Projected v=-1800 → Stop %d (%.0f DIP)", idx, target))
				})
				button.New("Center", app.buttonOptions(button.Glass, button.SM)...).OnClick(func() {
					snapTo(1, 0, "Snapped to Stop 1 (140 DIP)")
				})
				button.New("Fling Right", app.buttonOptions(button.Glass, button.SM)...).OnClick(func() {
					idx, target := motion.NearestDetent(puckX.Peek(), 1800, detents, motion.DecelFast)
					snapTo(idx, 1800, fmt.Sprintf("Projected v=+1800 → Stop %d (%.0f DIP)", idx, target))
				})
			})

			var dragging bool
			var startWinX, startPos float32
			var velocity gesture.VelocityTracker
			lift := ui.NewAnimated(1, motion.Interactive)
			track := func(x float32) {
				raw := startPos + x - startWinX
				puckX.Jump(motion.ClampRubber(raw, detents[0], detents[len(detents)-1], 44, motion.DefaultRubberCoeff))
			}

			rail := ui.Box().Style(
				sty.Width(340),
				sty.Height(46),
				sty.Radius(23),
				well,
				sty.Padding(5, 5),
			)
			rail.OnPointer(func(e ui.PointerEvent) {
				switch e.Kind {
				case ui.PointerPress:
					if e.Button != 0 {
						return
					}
					dragging = true
					puckX.Stop()
					lift.Set(1.06)
					startWinX, startPos = e.Window.X, puckX.Peek()
					velocity.Reset(e.Window, c.Now())
				case ui.PointerMove:
					if !dragging {
						return
					}
					velocity.Add(e.Window, c.Now())
					track(e.Window.X)
				case ui.PointerRelease, ui.PointerCancel:
					if !dragging {
						return
					}
					dragging = false
					lift.Animate(1, motion.Snappy)
					if e.Kind == ui.PointerCancel {
						puckX.Stop()
						snapTo(m.detentIdx.Peek(), 0, "Drag canceled")
						return
					}
					track(e.Window.X)
					vx, _ := velocity.Release(e.Window, c.Now())
					puckX.Stop() // hand off only the sampled release velocity
					cur := puckX.Peek()
					idx, target := motion.NearestDetent(cur, vx, detents, motion.DecelFast)
					proj := motion.Project(cur, vx, motion.DecelFast)
					snapTo(idx, vx, fmt.Sprintf("v=%.0f DIP/s · projected=%.0f → Stop %d (%.0f)", vx, proj, idx, target))
				}
			})

			rail.Children(func() {
				for _, stopX := range detents {
					sx := stopX
					ui.Box().IgnoreInput(true).Style(
						sty.Position(sty.Absolute),
						sty.Left(sx+27),
						sty.Top(20),
						sty.Width(6),
						sty.Height(6),
						sty.Radius(3),
						sty.Background(mutedColor),
						sty.Opacity(0.45),
					)
				}
				ui.Box().IgnoreInput(true).Style(
					sty.Width(50),
					sty.Height(36),
					sty.Radius(18),
					lens,
					ui.LivePose(ui.AnimatedPose{X: puckX, Scale: lift}),
				)
			})

			ui.Text(m.detentStatus.Get).Style(sty.FontSize(12), sty.TextColor(mutedColor))
		})

	// 3. PhaseAnimator
	group("Phase animator", "Trigger a shake or a two-stage pop. The dot pulses while it’s in view.",
		func() {
			type shakePhase int
			const (
				shakeIdle shakePhase = iota
				shakeLeft
				shakeRight
				shakeLeftSoft
			)
			shake := motion.Phases([]shakePhase{shakeIdle, shakeLeft, shakeRight, shakeLeftSoft, shakeIdle},
				motion.PhaseTrigger[shakePhase](m.shakeCount.Get),
				motion.PhaseStep[shakePhase](65*time.Millisecond),
			)
			shakeX := ui.AnimateTo(func() float32 {
				switch shake.Phase() {
				case shakeLeft:
					return -9
				case shakeRight:
					return 7
				case shakeLeftSoft:
					return -3
				default:
					return 0
				}
			}, motion.Spring(160*time.Millisecond, 0.16))

			type favPhase int
			const (
				favIdle favPhase = iota
				favCompress
				favBloom
			)
			fav := motion.Phases([]favPhase{favIdle, favCompress, favBloom, favIdle},
				motion.PhaseTrigger[favPhase](m.favCount.Get),
				motion.PhaseStep[favPhase](85*time.Millisecond),
			)
			favScale := ui.AnimateTo(func() float32 {
				switch fav.Phase() {
				case favCompress:
					return 0.90
				case favBloom:
					return 1.16
				default:
					return 1
				}
			}, motion.Spring(200*time.Millisecond, 0.24))
			favRot := ui.AnimateTo(func() float32 {
				if fav.Phase() == favBloom {
					return -6
				}
				return 0
			}, motion.Spring(200*time.Millisecond, 0.24))

			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(16), sty.Wrap(true)).Children(func() {
				ui.Box().Style(ui.LivePose(ui.AnimatedPose{X: shakeX})).Children(func() {
					button.New("Trigger Error Shake", app.buttonOptions(button.Destructive, button.SM)...).OnClick(func() {
						m.shakeCount.Set(m.shakeCount.Peek() + 1)
					})
				})

				ui.Box().Style(ui.LivePose(ui.AnimatedPose{Scale: favScale, Rotate: favRot})).Children(func() {
					button.New("Favorite Pop", app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
						m.favCount.Set(m.favCount.Peek() + 1)
					})
				})

				ui.Row().Style(sty.Align(sty.Center), sty.Gap(10)).Children(func() {
					dot := ui.Box()
					inView := dot.InView(ui.InViewOptions{})
					pulse := motion.Phases([]int{0, 1},
						motion.PhaseLoop[int](true),
						motion.PhaseActive[int](func() bool { return inView.Get() && m.pulseOn.Get() }),
						motion.PhaseStep[int](650*time.Millisecond),
					)
					pulseScale := ui.AnimateTo(func() float32 {
						if pulse.Phase() == 1 {
							return 1.14
						}
						return 1.0
					}, motion.Smooth)

					dot.Style(
						sty.Width(14),
						sty.Height(14),
						sty.Radius(7),
						sty.Background(progressColor),
						ui.LivePose(ui.AnimatedPose{Scale: pulseScale}),
					)
					ui.Text("Pulse").Style(sty.FontSize(12), sty.TextColor(fgColor))
					toggle.New(m.pulseOn, append(app.switchOptions(), toggle.SM, toggle.Label("Pulse Loop"))...)
				})
			})
		})

	// 4. NumericText Rolling Counter
	group("Rolling numbers", "Change the amount or try a carry from 99 to 100.",
		func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(24), sty.Wrap(true)).Children(func() {
				ui.Column().Style(sty.Gap(8)).Children(func() {
					motion.NumericText(m.balance.Get,
						motion.NumericFormat(formatDollars),
						motion.NumericTextStyle(sty.Of(sty.FontSize(28), sty.FontWeight(700), sty.FontFeatures("tnum"), sty.TextColor(fgColor))),
						motion.NumericTravel(22),
					)
					ui.Row().Style(sty.Gap(6), sty.Wrap(true)).Children(func() {
						button.New("-100", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
							m.balance.Set(m.balance.Peek() - 100)
						})
						button.New("-1", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
							m.balance.Set(m.balance.Peek() - 1)
						})
						button.New("+1", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
							m.balance.Set(m.balance.Peek() + 1)
						})
						button.New("+100", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
							m.balance.Set(m.balance.Peek() + 100)
						})
						button.New("99 → 100", app.buttonOptions(button.Primary, button.XS)...).OnClick(func() {
							if m.balance.Peek() == 99 {
								m.balance.Set(100)
							} else {
								m.balance.Set(99)
							}
						})
					})
				})

				ui.Column().Style(sty.Gap(8)).Children(func() {
					motion.NumericText(m.percent.Get,
						motion.NumericFormat(func(v int) string { return fmt.Sprintf("%d%%", v) }),
						motion.NumericTextStyle(sty.Of(sty.FontSize(28), sty.FontWeight(700), sty.FontFeatures("tnum"), sty.TextColor(progressColor))),
						motion.NumericAnimation(motion.Bouncy),
						motion.NumericTravel(20),
					)
					ui.Row().Style(sty.Gap(6), sty.Wrap(true)).Children(func() {
						for _, pct := range []int{0, 42, 84, 100} {
							v := pct
							button.New(fmt.Sprintf("%d%%", v), app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
								m.percent.Set(v)
							})
						}
					})
				})
			})
		})

	// 5. motion/fx Composable & Asymmetric Transitions
	group("Composable transitions", "Choose an effect, then hide or show the card. Reverse it halfway through.",
		func() {
			fxPresetItems := []segmented.Item{
				{Label: "LiquidPop"},
				{Label: "BlurFade"},
				{Label: "LiquidBloom"},
				{Label: "Asymmetric"},
				{Label: "Move + Rotate"},
				{Label: "Clip Wipe"},
			}
			fxSpecs := []fx.Spec{
				fx.LiquidPop(),
				fx.BlurFade(),
				fx.LiquidBloom(),
				fx.Asymmetric(
					fx.Combine(fx.Opacity(), fx.ScaleFrom(0.90, 0.5, 0), fx.Move(fx.Bottom, 16)),
					fx.Combine(fx.Opacity(), fx.Scale(0.97), fx.Move(fx.Top, 8)),
				),
				fx.Combine(fx.Opacity(), fx.Move(fx.Trailing, 24), fx.Rotate(-4)),
				fx.Combine(fx.Opacity(), fx.Clip(fx.Leading)),
			}

			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(10), sty.Wrap(true)).Children(func() {
				segmented.New(m.fxPreset, fxPresetItems,
					append(app.segmentedOptions(), segmented.SM, segmented.OnSelect(func(i int) {
						m.fxPreset.Set(i)
						if m.fxOpen.Peek() {
							m.fxStatus.Set("Settled (open)")
						} else {
							m.fxStatus.Set("Settled (closed)")
						}
					}))...)
			})
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(10)).Children(func() {
				button.New(func() string {
					if m.fxOpen.Get() {
						return "Hide Card"
					}
					return "Show Card"
				}, app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
					if m.fxOpen.Peek() {
						m.fxStatus.Set("Closing")
					} else {
						m.fxStatus.Set("Opening")
					}
					m.fxOpen.Set(!m.fxOpen.Peek())
				})
				ui.Text(m.fxStatus.Get).Style(sty.FontSize(12), sty.TextColor(mutedColor))
			})

			ui.Box().Style(sty.Width(sty.Fill), sty.MinHeight(84)).Children(func() {
				ui.DynamicOn(m.fxPreset.Get, func(idx int) {
					spec := fxSpecs[0]
					if idx >= 0 && idx < len(fxSpecs) {
						spec = fxSpecs[idx]
					}
					fx.Show(m.fxOpen, func() {
						card.New(card.Skin(app.themeSkin)).Style(sty.Padding(14, 16), sty.Gap(4)).Children(func() {
							ui.Text("Composable Liquid Glass Surface").Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(fgColor))
							ui.Text("The card keeps its momentum when you reverse direction.").
								Style(sty.FontSize(12), sty.TextColor(mutedColor))
						})
					},
						fx.With(spec),
						fx.Animation(motion.Pop),
						fx.ExitAnimation(motion.Snappy),
						fx.OnComplete(func(open bool) {
							if open {
								m.fxStatus.Set("Settled (open)")
							} else {
								m.fxStatus.Set("Settled (closed)")
							}
						}),
						fx.OnInterrupt(func(prev bool) {
							if prev {
								m.fxStatus.Set("Reversing to close")
							} else {
								m.fxStatus.Set("Reversing to open")
							}
						}),
					)
				})
			})

			switchItems := []segmented.Item{
				{Label: "Overview"},
				{Label: "Physics"},
				{Label: "Optics"},
			}
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
				ui.Row().Children(func() {
					segmented.New(m.fxTab, switchItems,
						append(app.segmentedOptions(), segmented.SM, segmented.OnSelect(func(i int) { m.fxTab.Set(i) }))...)
				})
				ui.Box().Style(sty.Width(sty.Fill), sty.MinHeight(84)).Children(func() {
					fx.Switch(m.fxTab.Get, func(tab int) {
						titles := []string{"Fluid Rhythm", "Velocity Handoff", "Liquid Glass Cohesion"}
						bodies := []string{
							"Every transition uses perceptual Duration + Bounce springs tuned to goglass's tactile identity.",
							"Gesture release velocities project cleanly onto detents via motion.Project and motion.NearestDetent.",
							"Spatial transforms automatically degrade to in-place opacity fades whenever ReduceMotion is active.",
						}
						card.New(card.Skin(app.themeSkin)).Style(sty.Padding(14, 16), sty.Gap(4)).Children(func() {
							ui.Text(titles[tab]).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(fgColor))
							ui.Text(bodies[tab]).Style(sty.FontSize(12), sty.TextColor(mutedColor))
						})
					},
						fx.With(fx.Asymmetric(
							fx.Combine(fx.Opacity(), fx.Move(fx.Trailing, 18), fx.Scale(0.98)),
							fx.Combine(fx.Opacity(), fx.Move(fx.Leading, 18), fx.Scale(0.98)),
						)),
						fx.Animation(motion.Snappy),
						fx.ExitAnimation(motion.TimedNonMotion(125*time.Millisecond, ui.EaseOut)),
					)
				})
			})
		})

	// 6. motion/page NavigationStack (Parallax Push/Pop + Edge-Swipe Back)
	group("Navigation stack", "Push a page, then drag from its left edge to go back.",
		func() {
			// Opaque pages keep the covered text from showing through during a swipe.
			panelBg := func() sty.Color {
				color := readTheme().Card
				color.A = 255
				return color
			}
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(8), sty.Wrap(true)).Children(func() {
				button.New("Push Detail", app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
					depth := ui.Untrack(m.navStack.Depth)
					m.navStack.Push(fmt.Sprintf("Detail #%d", depth))
				})
				button.New("Pop", app.buttonOptions(button.Glass, button.SM, button.Disabled(func() bool { return !m.navStack.CanPop() }))...).OnClick(func() {
					m.navStack.Pop()
				})
				button.New("Pop to Root", app.buttonOptions(button.Glass, button.SM, button.Disabled(func() bool { return !m.navStack.CanPop() }))...).OnClick(func() {
					m.navStack.PopToRoot()
				})
				badge.New(func() string {
					return fmt.Sprintf("Depth: %d · %s", m.navStack.Depth(), m.navStack.Top())
				}, append(app.badgeOptions(), badge.SM)...)
			})

			ui.Box().Style(
				sty.Width(sty.Fill),
				sty.MaxWidth(480),
				sty.Height(164),
				sty.Radius(16),
				sty.Overflow(sty.Clip),
				sty.Background(accentColor),
			).Children(func() {
				page.NavigationStack(m.navStack, func(route string) {
					ui.Column().Style(
						sty.Width(sty.Fill),
						sty.Height(sty.Fill),
						sty.Background(panelBg),
						sty.Padding(16, 18),
						sty.Gap(10),
					).Children(func() {
						ui.Text(route).Style(sty.FontSize(17), sty.FontWeight(600), sty.TextColor(fgColor))
						ui.Text("Open another detail to add it to the stack.").
							Style(sty.FontSize(12), sty.TextColor(mutedColor))
						ui.Row().Style(sty.Gap(8)).Children(func() {
							button.New("Push Next", app.buttonOptions(button.Primary, button.XS)...).OnClick(func() {
								depth := ui.Untrack(m.navStack.Depth)
								m.navStack.Push(fmt.Sprintf("Detail #%d", depth))
							})
							if route != "Inbox" {
								button.New("Back", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
									m.navStack.Pop()
								})
							}
						})
					})
				})
			})
		})

	// 7. motion/page Multi-Detent Sheet (Stacked Background Scale)
	group("Sheet", "Drag the handle between heights or flick down to dismiss.",
		func() {
			bgSurface := func() sty.Color { return readTheme().Card }
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(8), sty.Wrap(true)).Children(func() {
				button.New(func() string {
					if m.sheetOpen.Get() {
						return "Close Sheet"
					}
					return "Open Sheet"
				}, app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
					m.sheetOpen.Set(!m.sheetOpen.Peek())
				})
				button.New("Medium (45%)", app.buttonOptions(button.Glass, button.SM)...).OnClick(func() {
					m.sheetDetent.Set(0)
					m.sheetOpen.Set(true)
				})
				button.New("Large (88%)", app.buttonOptions(button.Glass, button.SM)...).OnClick(func() {
					m.sheetDetent.Set(1)
					m.sheetOpen.Set(true)
				})
				badge.New(func() string {
					if !m.sheetOpen.Get() {
						return "Closed"
					}
					if m.sheetDetent.Get() == 1 {
						return "Detent: Large (88%)"
					}
					return "Detent: Medium (45%)"
				}, append(app.badgeOptions(), badge.SM)...)
			})

			ui.Box().Style(
				sty.Width(sty.Fill),
				sty.MaxWidth(480),
				sty.Height(300),
				sty.Radius(18),
				sty.Overflow(sty.Clip),
			).Children(func() {
				page.Sheet(m.sheetOpen,
					func() {
						ui.Column().Style(
							sty.Width(sty.Fill),
							sty.Height(sty.Fill),
							sty.Background(bgSurface),
							sty.Padding(18, 20),
							sty.Gap(8),
						).Children(func() {
							ui.Text("Parent View").Style(sty.FontSize(16), sty.FontWeight(600), sty.TextColor(fgColor))
							ui.Text("Watch this card scale to 0.92× and round its corners as the sheet rises.").
								Style(sty.FontSize(12), sty.TextColor(mutedColor))
							button.New("Present Sheet", app.buttonOptions(button.Primary, button.XS)...).OnClick(func() {
								m.sheetOpen.Set(true)
							})
						})
					},
					func() {
						ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
							ui.Text("Liquid Glass Sheet").Style(sty.FontSize(15), sty.FontWeight(600), sty.TextColor(fgColor))
							ui.Text("Pull the handle to resize this sheet.").
								Style(sty.FontSize(12), sty.TextColor(mutedColor))
							ui.Row().Style(sty.Gap(8)).Children(func() {
								button.New("Expand", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
									m.sheetDetent.Set(1)
								})
								button.New("Medium", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
									m.sheetDetent.Set(0)
								})
								button.New("Dismiss", app.buttonOptions(button.Destructive, button.XS)...).OnClick(func() {
									m.sheetOpen.Set(false)
								})
							})
						})
					},
					page.SheetDetents(0.45, 0.88),
					page.SheetDetentSignal(m.sheetDetent),
				)
			})
		})

	// 8. motion/page ZoomRoute (Hero Match/Fly Transition)
	group("Hero zoom", "Open a card. Drag down or press Esc to return.",
		func() {
			type heroItem struct {
				id    string
				sub   string
				color sty.Color
			}
			items := []heroItem{
				{"Aurora", "Refractive emerald glass", sty.RGB(20, 131, 112)},
				{"Glacier", "Deep arctic lens tint", sty.RGB(36, 108, 195)},
				{"Prism", "Warm chromatic dispersion", sty.RGB(175, 72, 136)},
			}
			// Match only the surface. Scaling a whole column between the
			// different aspect ratios would squeeze its text and buttons.
			surface := func(item heroItem, match sty.Attr) {
				ui.Box().IgnoreInput(true).AccessHidden(true).Style(
					sty.Position(sty.Absolute), sty.Insets(0), sty.Radius(14),
					ui.GradientFill(ui.LinearGradient{From: item.color, To: item.color.Mix(sty.RGB(12, 28, 56), .38), Angle: 145}),
					sty.Shadow(sty.BoxShadow{Inset: true, Y: 1, Color: sty.RGBA(255, 255, 255, .42)}),
					match,
				)
			}
			findItem := func(id string) heroItem {
				for _, it := range items {
					if it.id == id {
						return it
					}
				}
				return items[0]
			}

			ui.Box().Style(
				sty.Width(sty.Fill),
				sty.MaxWidth(480),
				sty.Height(200),
				sty.Radius(16),
				sty.Overflow(sty.Clip),
				sty.Background(accentColor),
				sty.Padding(12, 12),
			).Children(func() {
				page.ZoomRoute(m.zoomSel, "",
					func(ns *page.ZoomNamespace) {
						ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Gap(10), sty.Align(sty.Center)).Children(func() {
							for _, it := range items {
								item := it
								tile := ui.ButtonBase().Label(item.id).Style(
									sty.Direction(sty.Vertical), sty.Align(sty.Start), sty.Width(0), sty.Shrink(1),
									sty.Grow(1),
									sty.Height(140),
									sty.Radius(14),
									sty.Padding(12, 12),
									sty.Justify(sty.End),
								)
								tile.OnClick(func() { m.zoomSel.Set(item.id) })
								tile.Children(func() {
									surface(item, ns.Source(item.id))
									ui.Text(item.id).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.RGB(255, 255, 255)))
									ui.Text("Tap to zoom").Style(sty.FontSize(11), sty.TextColor(sty.RGBA(255, 255, 255, .88)))
								})
							}
						})
					},
					func(id string, ns *page.ZoomNamespace) {
						item := findItem(id)
						surface(item, ns.Destination(item.id))
						fade := motion.FastFade
						fade.Delay = 120 * time.Millisecond
						alpha := ui.NewAnimated(0, fade)
						alpha.Set(1)
						ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16, 18), sty.Gap(8), ui.LiveOpacity(alpha)).Children(func() {
							ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.SpaceBetween), sty.Align(sty.Center)).Children(func() {
								ui.Text(item.id).Style(sty.FontSize(18), sty.FontWeight(700), sty.TextColor(sty.RGB(255, 255, 255)))
								button.New("Back", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
									m.zoomSel.Set("")
								})
							})
							ui.Text(item.sub).Style(sty.FontSize(13), sty.TextColor(sty.RGBA(255, 255, 255, .92)))
							ui.Text("Drag down or press Esc to return.").
								Style(sty.FontSize(11.5), sty.TextColor(sty.RGBA(255, 255, 255, .85)))
						})
					},
				)
			})
		})

	// 9. motion/fx ScrollTransition (Viewport-Driven Carousel)
	group("Scroll transition", "Scroll sideways or select a card to center it.",
		func() {
			const (
				viewW = float32(460)
				cardW = float32(120)
				gap   = float32(12)
				pad   = (viewW - cardW) / 2
			)
			ui.Row().
				TrackScroll(m.scrollState).ScrollSnap(sty.SnapMandatory).
				Style(
					sty.Width(viewW),
					sty.Height(112),
					sty.Overflow(sty.ScrollX),
					sty.Align(sty.Center),
					sty.Gap(gap),
					sty.Padding(10, pad),
					sty.Radius(14),
					sty.Background(accentColor),
				).
				Children(func() {
					labels := []string{"01 · Dawn", "02 · Mist", "03 · Glass", "04 · Lens", "05 · Prism", "06 · Dusk", "07 · Night"}
					for i, lbl := range labels {
						start := pad + float32(i)*(cardW+gap)
						ui.ButtonBase().Label(lbl).OnClick(func() {
							m.scrollState.ScrollTo(start-pad, 0, motion.Smooth)
						}).Style(
							sty.Direction(sty.Vertical), sty.Align(sty.Start), sty.SnapAlign(sty.Center),
							sty.Width(cardW),
							sty.Height(80),
							sty.Shrink(0),
							sty.Radius(12),
							ui.GradientFill(ui.LinearGradient{From: sty.RGB(40, 129, 209), To: sty.RGB(23, 74, 155), Angle: 145}),
							sty.Padding(10, 12),
							sty.Justify(sty.Center),
							fx.ScrollStyle(m.scrollState, start, cardW, viewW, fx.ScrollHorizontal, fx.ScrollCarousel()),
						).Children(func() {
							ui.Text(lbl).Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(sty.RGB(255, 255, 255)))
							ui.Text("Select to focus").Style(sty.FontSize(11), sty.TextColor(sty.RGBA(255, 255, 255, .85)))
						})
					}
				})
		})

	// 10. motion/fx LiquidContainer (SDF Liquid Glass Morph)
	group("Liquid morph", "Open the glass pill to see the bridge stretch and separate.",
		func() {
			sideItems := []segmented.Item{{Label: "Bottom"}, {Label: "Trailing"}}
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(10), sty.Wrap(true)).Children(func() {
				segmented.New(m.liquidSide, sideItems,
					append(app.segmentedOptions(), segmented.SM, segmented.OnSelect(func(i int) { m.liquidSide.Set(i) }))...)
				button.New(func() string {
					if m.liquidOpen.Get() {
						return "Coalesce"
					}
					return "Morph Open"
				}, app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
					m.liquidOpen.Set(!m.liquidOpen.Peek())
				})
			})

			// Reserve both orientations so changing direction at the bottom
			// of the gallery does not clamp the page's scroll offset.
			ui.Box().Style(sty.MinHeight(170)).Children(func() {
				ui.DynamicOn(m.liquidSide.Get, func(side int) {
					edge := fx.Bottom
					if side == 1 {
						edge = fx.Trailing
					}
					fx.LiquidContainer(m.liquidOpen,
						func() {
							btn := ui.ButtonBase().Label("Liquid Pill").Style(sty.Padding(8, 16), sty.Align(sty.Center), sty.Justify(sty.Center))
							btn.OnClick(func() { m.liquidOpen.Set(!m.liquidOpen.Peek()) })
							btn.Children(func() {
								ui.Text("Liquid Pill").Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(fgColor))
							})
						},
						func() {
							ui.Text("Unified SDF Glass").Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(fgColor))
							ui.Text("A single glass surface stretches, separates and joins again.").
								Style(sty.FontSize(11.5), sty.TextColor(mutedColor))
						},
						fx.LiquidDirection(edge),
						fx.LiquidGap(18),
						fx.LiquidMerge(48),
						fx.LiquidPanelSize(248, 108),
					)
				})
			})
		})

	// 11. Surface Glare (Diagonal Glass Sheen)
	group("Surface glare", "Hover or trigger diagonal glass glare for a single specular reflection.",
		func() {
			ui.Column().Style(sty.Width(240), sty.Gap(8)).Children(func() {
				fx.Glare(func() {
					card.New(card.Skin(app.themeSkin)).Style(sty.Width(240), sty.Padding(14, 16), sty.Gap(4)).Children(func() {
						ui.Text("Diagonal Glare").Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(fgColor))
						ui.Text("Hover this glass card or click Sweep for a single specular reflection.").
							Style(sty.FontSize(12), sty.TextColor(mutedColor))
					})
				},
					fx.GlareRadius(16),
					fx.GlareTrigger(m.glareCount.Get),
				)
				ui.Row().Children(func() {
					button.New("Sweep Glare", app.buttonOptions(button.Glass, button.XS)...).OnClick(func() {
						m.glareCount.Set(m.glareCount.Peek() + 1)
					})
				})
			})
		})

	// 12. Optical Glass Ripple (fx.Ripple via liquid.Etching)
	group("Liquid ripple", "Tap anywhere on the Lens pane to send embossed or etched refraction waves through the glass.",
		func() {
			modeItems := []segmented.Item{
				{Label: "Embossed (阳刻)"},
				{Label: "Etched (阴刻)"},
			}
			ui.Column().Style(sty.Gap(10)).Children(func() {
				ui.Row().Style(sty.Align(sty.Center), sty.Gap(10), sty.Wrap(true)).Children(func() {
					segmented.New(m.rippleMode, modeItems,
						append(app.segmentedOptions(), segmented.SM, segmented.OnSelect(func(i int) { m.rippleMode.Set(i) }))...)
					badge.New(func() string {
						return fmt.Sprintf("Taps: %d", m.rippleCount.Get())
					}, append(app.badgeOptions(), badge.SM)...)
				})

				ui.DynamicOn(m.rippleMode.Get, func(modeIdx int) {
					mode := liquid.EtchingEmbossed
					if modeIdx == 1 {
						mode = liquid.EtchingEtched
					}
					fx.Ripple(func() {
						ui.Column().Style(sty.Width(380), sty.Height(156), sty.Padding(20, 22), sty.Justify(sty.SpaceBetween)).Children(func() {
							ui.Column().Style(sty.Gap(4)).Children(func() {
								ui.Text("Optical Glass Ripple").Style(sty.FontSize(15), sty.FontWeight(600), sty.TextColor(fgColor))
								ui.Text("Each tap sculpts concentric wave ridges directly into the Lens etching height field — refracting the backdrop beneath.").
									Style(sty.FontSize(12), sty.TextColor(mutedColor))
							})
							ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
								button.New("Emit Wave", app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
									m.rippleCount.Set(m.rippleCount.Peek() + 1)
								})
								ui.Text("Try rapid multi-taps across corners").Style(sty.FontSize(11.5), sty.TextColor(mutedColor))
							})
						})
					},
						fx.RippleRadius(18),
						fx.RippleMode(mode),
					)
				})
			})
		})

	// 13. Radial Theme Reveal (fx.RadialReveal)
	group("Radial theme reveal", "Expand a circular theme transition directly from the trigger button or center.",
		func() {
			const panelW, panelH = float32(360), float32(148)
			ui.Column().Style(sty.Gap(10)).Children(func() {
				ui.Row().Style(sty.Gap(8), sty.Wrap(true)).Children(func() {
					button.New("Reveal from Top-Right", app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
						m.revealCtrl.Transition(!m.revealCtrl.Peek(), ui.Point{X: panelW - 28, Y: 28})
					})
					button.New("Reveal from Center", app.buttonOptions(button.Glass, button.SM)...).OnClick(func() {
						m.revealCtrl.TransitionCenter(!m.revealCtrl.Peek())
					})
				})

				fx.RadialReveal(m.revealCtrl, func(dark bool) {
					bg := sty.RGB(246, 248, 252)
					cardBg := sty.RGBA(255, 255, 255, 0.85)
					titleCol := sty.RGB(18, 24, 38)
					subCol := sty.RGB(94, 105, 126)
					borderCol := sty.RGBA(15, 23, 42, 0.10)
					modeLabel := "Daylight Glass"
					modeSub := "Crisp specular rim and soft paper contrast."
					if dark {
						bg = sty.RGB(16, 20, 30)
						cardBg = sty.RGBA(30, 38, 56, 0.86)
						titleCol = sty.RGB(240, 245, 255)
						subCol = sty.RGB(152, 165, 190)
						borderCol = sty.RGBA(255, 255, 255, 0.12)
						modeLabel = "Midnight Glass"
						modeSub = "Deep obsidian surface with calm luminous highlights."
					}
					ui.Box().Style(
						sty.Width(panelW),
						sty.Height(panelH),
						sty.Radius(18),
						sty.Background(bg),
						sty.BorderWidth(1),
						sty.BorderColor(borderCol),
						sty.Padding(16, 18),
					).Children(func() {
						ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Justify(sty.SpaceBetween)).Children(func() {
							ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Children(func() {
								ui.Column().Style(sty.Gap(2)).Children(func() {
									ui.Text(modeLabel).Style(sty.FontSize(15), sty.FontWeight(600), sty.TextColor(titleCol))
									ui.Text(modeSub).Style(sty.FontSize(12), sty.TextColor(subCol))
								})
								ui.ButtonBase().Label("Toggle Theme").OnClick(func() {
									m.revealCtrl.Transition(!m.revealCtrl.Peek(), ui.Point{X: panelW - 32, Y: 32})
								}).Style(
									sty.Width(32), sty.Height(32), sty.Radius(16),
									sty.Background(cardBg),
									sty.BorderWidth(1), sty.BorderColor(borderCol),
									sty.Align(sty.Center), sty.Justify(sty.Center),
								).Children(func() {
									ui.Icon(iconSun).Style(sty.Width(16), sty.Height(16), sty.TextColor(titleCol))
								})
							})
							ui.Row().Style(sty.Gap(8)).Children(func() {
								for _, chip := range []string{"Solid", "Liquid", "Lens"} {
									ui.Box().Style(
										sty.Padding(4, 10), sty.Radius(999),
										sty.Background(cardBg),
										sty.BorderWidth(1), sty.BorderColor(borderCol),
									).Children(func() {
										ui.Text(chip).Style(sty.FontSize(11), sty.FontWeight(500), sty.TextColor(titleCol))
									})
								}
							})
						})
					})
				}).Style(sty.Width(panelW), sty.Height(panelH), sty.Radius(18))
			})
		})

	// 14. Status Text Swap (fx.TextSwap)
	group("Status text swap", "Cycle short status messages with restrained vertical slide and soft focus blur.",
		func() {
			statuses := []string{
				"Connected · 18ms",
				"Syncing glass vault...",
				"Verifying refraction cache",
				"All systems ready",
			}
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(12), sty.Wrap(true)).Children(func() {
				card.New(card.Skin(app.themeSkin)).Style(sty.Width(240), sty.Padding(10, 14)).Children(func() {
					fx.TextSwap(func() string {
						return statuses[m.statusIdx.Get()%len(statuses)]
					},
						fx.TextSwapStyle(sty.Of(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(fgColor))),
						fx.TextSwapTravel(12),
						fx.TextSwapBlur(3),
					)
				})
				button.New("Next Status", app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
					m.statusIdx.Set((m.statusIdx.Peek() + 1) % len(statuses))
				})
			})
		})
}
