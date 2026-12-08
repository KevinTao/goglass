package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/avatar"
	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/separator"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/textarea"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

const (
	showcaseToday = iota
	showcasePractices
	showcaseAssistants
)

type ritualDay struct {
	weekday string
	dateNum string
	full    string
	mood    float64
	energy  float64
	sleep   float64
	tag     string
	note    string
}

type audioPractice struct {
	title    string
	meta     string
	summary  string
	category int     // 1 = in program, 2 = completed
	progress float64 // 0..1
	locked   bool
}

type assistantProfile struct {
	name    string
	summary string
	status  string
	hue     float32
	icon    *ui.SVG
}

type showcaseState struct {
	tab               int
	day               int
	days              [7]ritualDay
	editingNote       bool
	audioFilter       int
	playingIdx        int
	selectedAssistant int
}

func newShowcaseState() showcaseState {
	return showcaseState{
		tab:        showcaseToday,
		day:        1, // Tue 6 selected by default, matching the reference
		playingIdx: 0,
		days: [7]ritualDay{
			{
				weekday: "Mon", dateNum: "5", full: "October 5",
				mood: 8, energy: 7, sleep: 8, tag: "Grounded",
				note: "Started the week with ten minutes of quiet breathing before opening messages.",
			},
			{
				weekday: "Tue", dateNum: "6", full: "October 6",
				mood: 10, energy: 9, sleep: 10, tag: "Joyful",
				note: "Today I made space to slow down, breathe deeply, and reflect on my rhythm.",
			},
			{
				weekday: "Wed", dateNum: "7", full: "October 7",
				mood: 9, energy: 8, sleep: 8, tag: "Focused",
				note: "Afternoon walk in warm sunlight reset my focus for the rest of the evening.",
			},
			{
				weekday: "Thu", dateNum: "8", full: "October 8",
				mood: 8, energy: 9, sleep: 9, tag: "Energized",
				note: "Kept a steady pace all day and finished the evening wind-down early.",
			},
			{
				weekday: "Fri", dateNum: "9", full: "October 9",
				mood: 9, energy: 8, sleep: 9, tag: "Grateful",
				note: "Wrapped up key milestones and spent an unhurried hour journaling.",
			},
			{
				weekday: "Sat", dateNum: "10", full: "October 10",
				mood: 10, energy: 9, sleep: 10, tag: "Restored",
				note: "Slow morning with tea and an extra-long deep sleep cycle.",
			},
			{
				weekday: "Sun", dateNum: "11", full: "October 11",
				mood: 9, energy: 9, sleep: 9, tag: "Peaceful",
				note: "Prepared intentions for week two and cleared my mental workspace.",
			},
		},
	}
}

var showcaseAudioList = []audioPractice{
	{
		title:    "Morning Clarity Breath",
		meta:     "12 min • 4 min listened",
		summary:  "Short: wake up gently with paced exhale breathing.",
		category: 1,
		progress: 0.34,
	},
	{
		title:    "Deep Focus Soundscape",
		meta:     "8 min • Completed",
		summary:  "Warm acoustic drones for uninterrupted creative flow.",
		category: 2,
		progress: 1.0,
	},
	{
		title:    "Sunset Body Scan",
		meta:     "Available later in program",
		summary:  "Unlocks on day 9 after completing week one.",
		category: 1,
		locked:   true,
	},
	{
		title:    "Gratitude Wind-Down",
		meta:     "12 min • 6 min listened",
		summary:  "Short: release tension and settle into restful sleep.",
		category: 1,
		progress: 0.50,
	},
}

var showcaseAssistantsList = []assistantProfile{
	{
		name:    "Mirror",
		summary: "Reflect calmly and untangle what is on your mind.",
		status:  "Active",
		hue:     42,
		icon:    iconSparkle,
	},
	{
		name:    "Curator",
		summary: "Find tailored answers across your program lessons.",
		status:  "Ready",
		hue:     26,
		icon:    iconCard,
	},
	{
		name:    "Coach",
		summary: "Turn weekly intentions into gentle daily actions.",
		status:  "Ready",
		hue:     68,
		icon:    iconSun,
	},
	{
		name:    "Balance",
		summary: "Review personal rhythm, sleep and energy trends.",
		status:  "Insights",
		hue:     245,
		icon:    iconGauge,
	},
}

// showcasePage renders the reference-inspired wellness app demo composed
// entirely from existing goglass components.
func (app *demo) showcasePage(c *ui.Context, t theme.Theme) {
	st := &app.showcase

	ui.Column(c).Gap(18).FillWidth().Children(func() {
		app.showcaseHeader(c, t)

		switch st.tab {
		case showcasePractices:
			app.showcasePracticesView(c, t)
		case showcaseAssistants:
			app.showcaseAssistantsView(c, t)
		default:
			app.showcaseTodayView(c, t)
		}

		// Floating stacked glass tab bar, mirroring the reference app shell.
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(4, 0, 0, 0).Children(func() {
			tabOpts := append(app.tabOptions(),
				tabs.MD,
				tabs.Stacked(true),
				tabs.Equal(true),
				tabs.Name("Daily Ritual navigation"),
			)
			tabs.New(c, &st.tab, []tabs.Item{
				{Label: "Today", Leading: iconCalendar},
				{Label: "Practices", Leading: iconHeadphones},
				{Label: "Assistants", Leading: iconUsers},
			}, tabOpts...).Width(360)
		})
	})
}

func (app *demo) showcaseHeader(c *ui.Context, t theme.Theme) {
	st := &app.showcase
	heading := "Today"
	sub := "Good evening, Participant"
	switch st.tab {
	case showcasePractices:
		heading = "Audio Practices"
		sub = "Brain Programming • Guided sessions"
	case showcaseAssistants:
		heading = "Assistants"
		sub = "Choose who you would like help from today"
	}

	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, sub).FontSize(12.5).TextColor(app.note(t)).SingleLine().Ellipsis("…")
			ui.Text(c, heading).FontSize(22).FontWeight(600).TextColor(t.Foreground).SingleLine().Ellipsis("…")
		})
		badge.New(c, "Day 7", append(app.badgeOptions(), badge.Warning, badge.Dot(true), badge.SM)...)
		avatar.New(c, "AL", append(app.avatarOptions(), avatar.MD, avatar.Status(avatar.Online))...)
	})
}

func (app *demo) showcaseTodayView(c *ui.Context, t theme.Theme) {
	st := &app.showcase
	entry := &st.days[st.day]

	// 1. Hero program card with luminous crystal orb and progress bar.
	app.card(c, card.Content(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(20).Children(func() {
			showcaseCrystalOrb(c, t, "7", "Program day")
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(10).Children(func() {
				ui.Column(c).Gap(3).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Text(c, "Mindful Oasis").FontSize(16).FontWeight(600).TextColor(t.Foreground).SingleLine()
						badge.New(c, "Week 1", append(app.badgeOptions(), badge.Secondary, badge.SM)...)
					})
					ui.Text(c, "Daily rhythm for calm focus, evening reflection, and restorative sleep.").
						FontSize(13).TextColor(app.note(t))
				})
				ui.Column(c).Gap(5).FillWidth().Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Text(c, "Program progress").FontSize(11.5).TextColor(app.note(t))
						ui.Spacer(c)
						ui.Text(c, "7 / 10 days").FontSize(11.5).FontWeight(600).TextColor(t.Foreground)
					})
					progress.New(c, 0.70, append(app.progressOptions(),
						progress.SM,
						progress.Tint(ui.Oklch(0.72, 0.14, 58)),
						progress.Label("Program progress"),
					)...).FillWidth()
				})
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					app.button(c, "Open Practice", button.Primary, button.SM, button.Leading(iconHeadphones),
						button.OnClick(func() { st.tab = showcasePractices }))
					app.button(c, "Talk to Mirror", button.Secondary, button.SM, button.Leading(iconSparkle),
						button.OnClick(func() {
							st.tab = showcaseAssistants
							st.selectedAssistant = 0
						}))
				})
			})
		})
	})).FillWidth()

	// 2. Journal header & 7-day calendar strip.
	ui.Column(c).Gap(10).FillWidth().Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Journal").FontSize(16).FontWeight(600).TextColor(t.Foreground)
			ui.Spacer(c)
			ui.Text(c, entry.full).FontSize(12.5).TextColor(app.note(t))
		})
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			for i := range st.days {
				i := i
				d := st.days[i]
				c.Key(i)
				variant := button.Glass
				if i == st.day {
					variant = button.Primary
				}
				app.button(c, d.weekday+" "+d.dateNum,
					variant, button.SM,
					button.OnClick(func() {
						st.day = i
						st.editingNote = false
					}),
				).Grow(1)
			}
		})
	})

	// 3. Three interactive Arc gauges: Mood, Energy, Sleep (matching 10/10 dials).
	ui.Row(c).FillWidth().Gap(12).Children(func() {
		bloom := gauge.LightBloomWidth(app.lineLighting.glowWidthScale())
		metrics := []struct {
			name  string
			val   *float64
			color ui.Color
		}{
			{"Mood", &entry.mood, ui.Oklch(0.68, 0.16, 36)},
			{"Energy", &entry.energy, ui.Oklch(0.74, 0.15, 74)},
			{"Sleep", &entry.sleep, ui.Oklch(0.66, 0.14, 245)},
		}
		for i, m := range metrics {
			c.Key(i)
			app.card(c, card.Small(true), card.Content(func() {
				gOpts := append(app.showcaseGaugeOptions(),
					gauge.Arc,
					bloom,
					gauge.Small(true),
					gauge.Frameless(true),
					gauge.Height(132),
					gauge.Label(m.name),
					gauge.Tint(m.color),
					gauge.Interactive(true),
					gauge.Step(1),
					gauge.Format(func(v float64) string { return fmt.Sprintf("%.0f/10", v) }),
					gauge.Name(m.name+" rating"),
				)
				gauge.New(c, m.val, 0, 10, gOpts...).FillWidth()
			})).Grow(1)
		}
	})

	// 4. Saved journal entry card with inline edit toggle & assistant shortcut.
	app.card(c, card.Content(func() {
		ui.Column(c).Gap(12).FillWidth().Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				badge.New(c, "Saved", append(app.badgeOptions(), badge.Success, badge.Dot(true), badge.SM)...)
				badge.New(c, entry.tag, append(app.badgeOptions(), badge.Warning, badge.SM)...)
				ui.Spacer(c)
				app.button(c, "", button.Icon, button.Glass, button.Circle(true),
					button.Leading(iconEdit),
					button.Name("Edit journal entry"),
					button.OnClick(func() { st.editingNote = !st.editingNote }))
			})

			if st.editingNote {
				textarea.New(c, &entry.note, append(app.textareaOptions(),
					textarea.Rows(2),
					textarea.Placeholder("Write a short reflection for today…"),
					textarea.Name("Journal note"),
				)...).FillWidth()
				ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
					app.button(c, "Save Note", button.Primary, button.SM, button.OnClick(func() {
						st.editingNote = false
						app.toasts.Success("Journal saved", "Updated reflection for "+entry.full+".")
					}))
				})
			} else {
				ui.Text(c, entry.note).FontSize(13.5).TextColor(t.Foreground)
			}

			separator.New(c)

			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Discuss this entry with Mirror").FontSize(12.5).TextColor(app.note(t))
				ui.Spacer(c)
				app.button(c, "Open Mirror", button.Ghost, button.SM, button.Trailing(iconChevron),
					button.OnClick(func() {
						st.tab = showcaseAssistants
						st.selectedAssistant = 0
						app.toasts.Info("Mirror assistant", "Shared your "+entry.full+" journal entry.")
					}))
			})
		})
	})).FillWidth()
}

func (app *demo) showcasePracticesView(c *ui.Context, t theme.Theme) {
	st := &app.showcase

	// Filter segmented control: All / In Program / Completed.
	segOpts := append(app.segmentedOptions(),
		segmented.MD,
		segmented.Equal(true),
		segmented.Name("Audio practice filter"),
		segmented.OnSelect(func(i int) { st.audioFilter = i }),
	)
	segmented.New(c, st.audioFilter, []segmented.Item{
		{Label: "All"},
		{Label: "In Program"},
		{Label: "Completed"},
	}, segOpts...).FillWidth()

	// Featured lesson practice card with desert thumbnail.
	ui.Column(c).Gap(8).FillWidth().Children(func() {
		ui.Text(c, "Practice for current lesson").FontSize(12.5).FontWeight(600).TextColor(app.note(t))
		app.card(c, card.Content(func() {
			ui.Column(c).Gap(10).FillWidth().Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(14).Children(func() {
					// Rounded thumbnail using the active light/dark desert photo.
					thumb := app.activePhoto(t.Dark)
					ui.Box(c).Width(92).Height(70).Radius(12).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
						p.Clip(r, 12, func() {
							if thumb != nil {
								p.Image(thumb, r, ui.Cover)
							} else {
								p.Fill(r, t.Muted, 12)
							}
						})
						p.Stroke(r, t.Edge, 12, 1)
					})
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).AlignItems(ui.Start).Gap(4).Children(func() {
						badge.New(c, "Week 1", append(app.badgeOptions(), badge.Warning, badge.SM)...)
						ui.Text(c, "Evening Breathing Reset").FontSize(15).FontWeight(600).TextColor(t.Foreground).SingleLine().Ellipsis("…")
						ui.Text(c, "10 min • Available  —  calm your nervous system before rest").
							FontSize(12).TextColor(app.note(t)).SingleLine().Ellipsis("…")
					})
					playIcon := iconPlay
					playVariant := button.Glass
					if st.playingIdx == 0 {
						playIcon = iconPause
						playVariant = button.Primary
					}
					app.button(c, "", button.Icon, playVariant, button.Circle(true),
						button.Leading(playIcon),
						button.Name("Play Evening Breathing Reset"),
						button.OnClick(func() {
							if st.playingIdx == 0 {
								st.playingIdx = -1
							} else {
								st.playingIdx = 0
								app.toasts.Info("Now playing", "Evening Breathing Reset (10 min)")
							}
						}))
				})
				if st.playingIdx == 0 {
					progress.New(c, 0.42, append(app.progressOptions(),
						progress.SM,
						progress.Tint(ui.Oklch(0.72, 0.14, 58)),
						progress.Label("Playback progress"),
					)...).FillWidth()
				}
			})
		})).FillWidth()
	})

	// 2x2 grid of other audio practices.
	ui.Column(c).Gap(8).FillWidth().Children(func() {
		ui.Text(c, "Other audio practices").FontSize(12.5).FontWeight(600).TextColor(app.note(t))

		var filtered []int
		for i, item := range showcaseAudioList {
			if st.audioFilter == 0 || item.category == st.audioFilter {
				filtered = append(filtered, i)
			}
		}

		for row := 0; row < len(filtered); row += 2 {
			ui.Row(c).FillWidth().AlignItems(ui.Stretch).Gap(12).Children(func() {
				for col := 0; col < 2; col++ {
					pos := row + col
					if pos >= len(filtered) {
						ui.Box(c).Grow(1)
						continue
					}
					idx := filtered[pos]
					item := showcaseAudioList[idx]
					c.Key(idx)
					app.card(c, card.Small(true), card.Content(func() {
						ui.Column(c).Gap(10).FillWidth().AlignItems(ui.Start).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(8).Children(func() {
								ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(func() {
									ui.Text(c, item.title).FontSize(14).FontWeight(600).TextColor(t.Foreground).SingleLine().Ellipsis("…")
									ui.Text(c, item.meta).FontSize(12).TextColor(app.note(t)).SingleLine().Ellipsis("…")
								})
								if item.locked {
									app.button(c, "", button.Icon, button.Glass, button.Circle(true),
										button.Leading(iconLock), button.Disabled(true),
										button.Name(item.title+" locked"))
								} else {
									playing := st.playingIdx == idx+1
									ic := iconChevron
									v := button.Glass
									if playing {
										ic = iconPause
										v = button.Primary
									}
									app.button(c, "", button.Icon, v, button.Circle(true),
										button.Leading(ic),
										button.Name("Play "+item.title),
										button.OnClick(func() {
											if playing {
												st.playingIdx = -1
											} else {
												st.playingIdx = idx + 1
												app.toasts.Info("Now playing", item.title)
											}
										}))
								}
							})
							ui.Text(c, item.summary).FontSize(12).TextColor(app.note(t))
							if item.progress > 0 && item.progress < 1 {
								progress.New(c, item.progress, append(app.progressOptions(),
									progress.SM,
									progress.Tint(ui.Oklch(0.72, 0.14, 58)),
									progress.Label(item.title + " progress"),
								)...).FillWidth()
							} else if item.progress >= 1 {
								badge.New(c, "Completed", append(app.badgeOptions(), badge.Success, badge.Dot(true), badge.SM)...)
							} else if item.locked {
								badge.New(c, "Locked", append(app.badgeOptions(), badge.Secondary, badge.SM)...)
							}
						})
					})).Grow(1)
				}
			})
		}
	})
}

func (app *demo) showcaseAssistantsView(c *ui.Context, t theme.Theme) {
	st := &app.showcase

	for row := 0; row < len(showcaseAssistantsList); row += 2 {
		ui.Row(c).FillWidth().Gap(14).Children(func() {
			for col := 0; col < 2; col++ {
				idx := row + col
				if idx >= len(showcaseAssistantsList) {
					ui.Box(c).Grow(1)
					continue
				}
				asst := showcaseAssistantsList[idx]
				c.Key(idx)
				selected := st.selectedAssistant == idx
				app.card(c, card.Content(func() {
					ui.Column(c).Gap(12).FillWidth().Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
							showcaseAssistantOrb(c, t, asst.hue, asst.icon)
							ui.Spacer(c)
							bv := badge.Secondary
							if selected {
								bv = badge.Success
							}
							badge.New(c, asst.status, append(app.badgeOptions(), bv, badge.Dot(selected), badge.SM)...)
						})
						ui.Column(c).Gap(4).FillWidth().Children(func() {
							ui.Text(c, asst.name).FontSize(16).FontWeight(600).TextColor(t.Foreground).SingleLine()
							ui.Text(c, asst.summary).FontSize(12.5).TextColor(app.note(t))
						})
						ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
							label := "Start session"
							if selected {
								label = "Connected"
							}
							ui.Text(c, label).FontSize(12).TextColor(app.note(t))
							ui.Spacer(c)
							v := button.Glass
							if selected {
								v = button.Primary
							}
							app.button(c, "", button.Icon, v, button.Circle(true),
								button.Leading(iconChevron),
								button.Name("Open "+asst.name),
								button.OnClick(func() {
									st.selectedAssistant = idx
									app.toasts.Success(asst.name+" ready", asst.summary)
								}))
						})
					})
				})).Grow(1)
			}
		})
	}
}

// showcaseGaugeOptions returns the skin option for gauges inside the showcase.
func (app *demo) showcaseGaugeOptions() []gauge.Option {
	switch app.skin {
	case skinLiquid:
		return []gauge.Option{gauge.Liquid(true)}
	case skinLens:
		return []gauge.Option{gauge.LiquidWith(liquid.Material{
			SoftwareLens: app.softwareLens, Style: liquid.Regular, Refraction: 28, Bezel: 14, Specular: true,
		})}
	default:
		return []gauge.Option{gauge.Solid(true)}
	}
}

// showcaseCrystalOrb draws the luminous crystal sphere medallion from the
// reference Today screen, adapting its warm glow to Light and Dark themes.
func showcaseCrystalOrb(c *ui.Context, t theme.Theme, big, sub string) {
	const size = float32(106)
	ui.Column(c).Width(size).Height(size).Radius(size/2).AlignItems(ui.Center).Justify(ui.Center).
		Draw(func(p *ui.Painter, r ui.Rect) {
			rad := min(r.W, r.H) / 2
			base := ui.Oklch(0.92, 0.06, 62).Alpha(0.55)
			glow := ui.Oklch(0.98, 0.05, 70).Alpha(0.85)
			rim := ui.Oklch(0.99, 0.03, 72).Alpha(0.92)
			innerRim := ui.Oklch(0.76, 0.09, 54).Alpha(0.45)
			if t.Dark {
				base = ui.Oklch(0.30, 0.06, 56).Alpha(0.58)
				glow = ui.Oklch(0.68, 0.11, 64).Alpha(0.46)
				rim = ui.Oklch(0.88, 0.08, 66).Alpha(0.70)
				innerRim = ui.Oklch(0.78, 0.10, 56).Alpha(0.32)
			}
			// Circular translucent sphere body.
			p.Fill(r, base, rad)
			// Warm inner luminescence fading cleanly to transparent inside the circle.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.36, Y: 0.28},
				Radius: rad * 0.92,
				Oklab:  true,
				Stops: []ui.GradientStop{
					{Color: glow, At: 0},
					{Color: glow.Alpha(0.28), At: 0.58},
					{Color: ui.Transparent, At: 1},
				},
			}, rad)
			// Outer crystal rim and subtle inner bevel ring.
			p.Stroke(r, rim, rad, 1.5)
			in := ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}
			p.Stroke(in, innerRim, rad-2.5, 1)
		}).Children(func() {
		ui.Text(c, big).FontSize(34).FontWeight(700).TextColor(t.Foreground)
		ui.Text(c, sub).FontSize(11).TextColor(t.MutedText).SingleLine()
	})
}

// showcaseAssistantOrb draws a soft luminous glass sphere emblem for each
// assistant card.
func showcaseAssistantOrb(c *ui.Context, t theme.Theme, hue float32, icon *ui.SVG) {
	const size = float32(46)
	ui.Row(c).Width(size).Height(size).Radius(size/2).AlignItems(ui.Center).Justify(ui.Center).
		Draw(func(p *ui.Painter, r ui.Rect) {
			rad := min(r.W, r.H) / 2
			base := ui.Oklch(0.82, 0.11, hue).Alpha(0.42)
			core := ui.Oklch(0.95, 0.09, hue).Alpha(0.75)
			rim := ui.Oklch(0.98, 0.05, hue).Alpha(0.82)
			if t.Dark {
				base = ui.Oklch(0.42, 0.13, hue).Alpha(0.48)
				core = ui.Oklch(0.74, 0.14, hue).Alpha(0.55)
				rim = ui.Oklch(0.85, 0.10, hue).Alpha(0.62)
			}
			p.Fill(r, base, rad)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.34, Y: 0.28},
				Radius: rad * 0.90,
				Oklab:  true,
				Stops: []ui.GradientStop{
					{Color: core, At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, rad)
			p.Stroke(r, rim, rad, 1.2)
		}).Children(func() {
		ui.Icon(c, icon).Size(20, 20).TextColor(t.Foreground)
	})
}
