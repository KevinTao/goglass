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
	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/separator"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/textarea"
	"github.com/kevintao/goglass/liquid"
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
	mood    *ui.Signal[float64]
	energy  *ui.Signal[float64]
	sleep   *ui.Signal[float64]
	tag     string
	note    *ui.Signal[string]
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
	tab               *ui.Signal[int]
	day               *ui.Signal[int]
	days              [7]ritualDay
	editingNote       *ui.Signal[bool]
	audioFilter       *ui.Signal[int]
	playingIdx        *ui.Signal[int]
	selectedAssistant *ui.Signal[int]
}

func newShowcaseState() showcaseState {
	return showcaseState{
		selectedAssistant: ui.NewSignal(0),
		audioFilter:       ui.NewSignal(0),
		editingNote:       ui.NewSignal(false),
		tab:               ui.NewSignal(showcaseToday),
		day:               ui.NewSignal(1), // Tue 6 selected by default, matching the reference
		playingIdx:        ui.NewSignal(0),
		days: [7]ritualDay{
			{
				weekday: "Mon", dateNum: "5", full: "October 5",
				mood: ui.NewSignal(8.0), energy: ui.NewSignal(7.0), sleep: ui.NewSignal(8.0), tag: "Grounded",
				note: ui.NewSignal("Started the week with ten minutes of quiet breathing before opening messages."),
			},
			{
				weekday: "Tue", dateNum: "6", full: "October 6",
				mood: ui.NewSignal(10.0), energy: ui.NewSignal(9.0), sleep: ui.NewSignal(10.0), tag: "Joyful",
				note: ui.NewSignal("Today I made space to slow down, breathe deeply, and reflect on my rhythm."),
			},
			{
				weekday: "Wed", dateNum: "7", full: "October 7",
				mood: ui.NewSignal(9.0), energy: ui.NewSignal(8.0), sleep: ui.NewSignal(8.0), tag: "Focused",
				note: ui.NewSignal("Afternoon walk in warm sunlight reset my focus for the rest of the evening."),
			},
			{
				weekday: "Thu", dateNum: "8", full: "October 8",
				mood: ui.NewSignal(8.0), energy: ui.NewSignal(9.0), sleep: ui.NewSignal(9.0), tag: "Energized",
				note: ui.NewSignal("Kept a steady pace all day and finished the evening wind-down early."),
			},
			{
				weekday: "Fri", dateNum: "9", full: "October 9",
				mood: ui.NewSignal(9.0), energy: ui.NewSignal(8.0), sleep: ui.NewSignal(9.0), tag: "Grateful",
				note: ui.NewSignal("Wrapped up key milestones and spent an unhurried hour journaling."),
			},
			{
				weekday: "Sat", dateNum: "10", full: "October 10",
				mood: ui.NewSignal(10.0), energy: ui.NewSignal(9.0), sleep: ui.NewSignal(10.0), tag: "Restored",
				note: ui.NewSignal("Slow morning with tea and an extra-long deep sleep cycle."),
			},
			{
				weekday: "Sun", dateNum: "11", full: "October 11",
				mood: ui.NewSignal(9.0), energy: ui.NewSignal(9.0), sleep: ui.NewSignal(9.0), tag: "Peaceful",
				note: ui.NewSignal("Prepared intentions for week two and cleared my mental workspace."),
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
func (app *demo) showcasePage(c *ui.Context) {
	st := &app.showcase

	ui.Column().Style(sty.Gap(18), sty.Width(sty.Fill)).Children(func() {
		ui.DynamicOn(st.tab.Get, func(tab int) {
			app.showcaseHeader(c)
			switch tab {
			case showcasePractices:
				ui.DynamicOn(st.playingIdx.Get, func(int) { app.showcasePracticesView(c) })
			case showcaseAssistants:
				ui.DynamicOn(st.selectedAssistant.Get, func(int) { app.showcaseAssistantsView(c) })
			default:
				app.showcaseTodayView(c)
			}
		})

		// Floating stacked glass tab bar, mirroring the reference app shell.
		ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.Center), sty.Padding(4, 0, 0, 0)).Children(func() {
			tabOpts := append(app.tabOptions(),
				tabs.MD,
				tabs.Stacked(true),
				tabs.Equal(true),
				tabs.Name("Daily Ritual navigation"),
			)
			tabs.New(st.tab, []tabs.Item{
				{Label: "Today", Leading: iconCalendar},
				{Label: "Practices", Leading: iconHeadphones},
				{Label: "Assistants", Leading: iconUsers},
			}, tabOpts...).Style(sty.Width(360))
		})
	})
}

func (app *demo) showcaseHeader(c *ui.Context) {
	st := &app.showcase
	heading := "Today"
	sub := "Good evening, Participant"
	switch st.tab.Peek() {
	case showcasePractices:
		heading = "Audio Practices"
		sub = "Brain Programming • Guided sessions"
	case showcaseAssistants:
		heading = "Assistants"
		sub = "Choose who you would like help from today"
	}

	ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(12)).Children(func() {
		ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(2)).Children(func() {
			ui.Text(sub).Style(sty.FontSize(12.5), sty.TextColor(app.note()), sty.SingleLine(true), sty.Ellipsis("…"))
			ui.Text(heading).Style(sty.FontSize(22), sty.FontWeight(600), sty.TextColor(sty.Palette.Text), sty.SingleLine(true), sty.Ellipsis("…"))
		})
		badge.New("Day 7", append(app.badgeOptions(), badge.Warning, badge.Dot(true), badge.SM)...)
		avatar.New("AL", append(app.avatarOptions(), avatar.MD, avatar.Status(avatar.Online))...)
	})
}

func (app *demo) showcaseTodayView(c *ui.Context) {
	st := &app.showcase

	// 1. Hero program card with luminous crystal orb and progress bar.
	app.card(c, card.Content(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(20)).Children(func() {
			showcaseCrystalOrb(c, "7", "Program day")
			ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(10)).Children(func() {
				ui.Column().Style(sty.Gap(3)).Children(func() {
					ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
						ui.Text("Mindful Oasis").Style(sty.FontSize(16), sty.FontWeight(600), sty.TextColor(sty.Palette.Text), sty.SingleLine(true))
						badge.New("Week 1", append(app.badgeOptions(), badge.Secondary, badge.SM)...)
					})
					ui.Text("Daily rhythm for calm focus, evening reflection, and restorative sleep.").Style(sty.FontSize(13), sty.TextColor(app.note()))
				})
				ui.Column().Style(sty.Gap(5), sty.Width(sty.Fill)).Children(func() {
					ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).Children(func() {
						ui.Text("Program progress").Style(sty.FontSize(11.5), sty.TextColor(app.note()))
						ui.Spacer()
						ui.Text("7 / 10 days").Style(sty.FontSize(11.5), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
					})
					progress.New(0.70, append(app.progressOptions(),
						progress.SM,
						progress.Tint(sty.Oklch(0.72, 0.14, 58)),
						progress.Label("Program progress"),
					)...).Style(sty.Width(sty.Fill))
				})
				ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
					app.button(c, "Open Practice", button.Primary, button.SM, button.Leading(iconHeadphones),
						button.OnClick(func() { st.tab.Set(showcasePractices) }))
					app.button(c, "Talk to Mirror", button.Secondary, button.SM, button.Leading(iconSparkle),
						button.OnClick(func() {
							st.tab.Set(showcaseAssistants)
							st.selectedAssistant.Set(0)
						}))
				})
			})
		})
	})).Style(sty.Width(sty.Fill))

	ui.DynamicOn(st.day.Get, func(day int) {
		entry := &st.days[day]
		// 2. Journal header & 7-day calendar strip.
		ui.Column().Style(sty.Gap(10), sty.Width(sty.Fill)).Children(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).Children(func() {
				ui.Text("Journal").Style(sty.FontSize(16), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
				ui.Spacer()
				ui.Text(entry.full).Style(sty.FontSize(12.5), sty.TextColor(app.note()))
			})
			ui.Row().Style(sty.Width(sty.Fill), sty.Gap(8)).Children(func() {
				for i := range st.days {
					i := i
					d := st.days[i]

					variant := button.Glass
					if i == day {
						variant = button.Primary
					}
					app.button(c, d.weekday+" "+d.dateNum,
						variant, button.SM,
						button.OnClick(func() {
							st.day.Set(i)
							st.editingNote.Set(false)
						}),
					).Style(sty.Grow(1))
				}
			})
		})

		// 3. Three interactive Arc gauges: Mood, Energy, Sleep (matching 10/10 dials).
		ui.DynamicOn(app.lineLighting.glowHalo.Get, func(percent float64) {
			ui.Row().Style(sty.Width(sty.Fill), sty.Gap(12)).Children(func() {
				bloom := gauge.LightBloomWidth(float32(percent / 100))
				metrics := []struct {
					name  string
					val   *ui.Signal[float64]
					color sty.Color
				}{
					{"Mood", entry.mood, sty.Oklch(0.68, 0.16, 36)},
					{"Energy", entry.energy, sty.Oklch(0.74, 0.15, 74)},
					{"Sleep", entry.sleep, sty.Oklch(0.66, 0.14, 245)},
				}
				for _, m := range metrics {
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
						gauge.New(m.val, 0, 10, gOpts...).Style(sty.Width(sty.Fill))
					})).Style(sty.Grow(1))
				}
			})

		})

		// 4. Saved journal entry card with inline edit toggle & assistant shortcut.
		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Gap(12), sty.Width(sty.Fill)).Children(func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(8)).Children(func() {
					badge.New("Saved", append(app.badgeOptions(), badge.Success, badge.Dot(true), badge.SM)...)
					badge.New(entry.tag, append(app.badgeOptions(), badge.Warning, badge.SM)...)
					ui.Spacer()
					app.button(c, "", button.Icon, button.Glass, button.Circle(true),
						button.Leading(iconEdit),
						button.Name("Edit journal entry"),
						button.OnClick(func() { st.editingNote.Set(!st.editingNote.Peek()) }))
				})

				ui.Show(st.editingNote, func() {
					textarea.New(entry.note, append(app.textareaOptions(),
						textarea.Rows(2),
						textarea.Placeholder("Write a short reflection for today…"),
						textarea.Name("Journal note"),
					)...).Style(sty.Width(sty.Fill))
					ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.End), sty.Gap(8)).Children(func() {
						app.button(c, "Save Note", button.Primary, button.SM, button.OnClick(func() {
							st.editingNote.Set(false)
							app.toasts.Success("Journal saved", "Updated reflection for "+entry.full+".")
						}))
					})
				}, func() {
					ui.Text(entry.note).Style(sty.FontSize(13.5), sty.TextColor(sty.Palette.Text))
				})

				separator.New()

				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).Children(func() {
					ui.Text("Discuss this entry with Mirror").Style(sty.FontSize(12.5), sty.TextColor(app.note()))
					ui.Spacer()
					app.button(c, "Open Mirror", button.Ghost, button.SM, button.Trailing(iconChevron),
						button.OnClick(func() {
							st.tab.Set(showcaseAssistants)
							st.selectedAssistant.Set(0)
							app.toasts.Info("Mirror assistant", "Shared your "+entry.full+" journal entry.")
						}))
				})
			})
		})).Style(sty.Width(sty.Fill))
	})
}

func (app *demo) showcasePracticesView(c *ui.Context) {
	st := &app.showcase

	// Filter segmented control: All / In Program / Completed.
	segOpts := append(app.segmentedOptions(),
		segmented.MD,
		segmented.Equal(true),
		segmented.Name("Audio practice filter"),
	)
	segmented.New(st.audioFilter, []segmented.Item{
		{Label: "All"},
		{Label: "In Program"},
		{Label: "Completed"},
	}, segOpts...).Style(sty.Width(sty.Fill))

	// Featured lesson practice card with desert thumbnail.
	ui.Column().Style(sty.Gap(8), sty.Width(sty.Fill)).Children(func() {
		ui.Text("Practice for current lesson").Style(sty.FontSize(12.5), sty.FontWeight(600), sty.TextColor(app.note()))
		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Gap(10), sty.Width(sty.Fill)).Children(func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(14)).Children(func() {
					// Rounded thumbnail using the active light/dark desert photo.

					ui.Box().Style(sty.Width(92), sty.Height(70), sty.Radius(12), sty.Overflow(sty.Clip)).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Clip(r, 12, func() {
							if thumb := app.activePhoto(p.Theme().Dark); thumb != nil {
								p.Image(thumb, r, ui.Cover)
							} else {
								p.Fill(r, sty.Palette.SurfaceHover, 12)
							}
						})
						p.Border(r, galleryEdge, 1, 12)
					})
					ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Align(sty.Start), sty.Gap(4)).Children(func() {
						badge.New("Week 1", append(app.badgeOptions(), badge.Warning, badge.SM)...)
						ui.Text("Evening Breathing Reset").Style(sty.FontSize(15), sty.FontWeight(600), sty.TextColor(sty.Palette.Text), sty.SingleLine(true), sty.Ellipsis("…"))
						ui.Text("10 min • Available  —  calm your nervous system before rest").Style(sty.FontSize(12), sty.TextColor(app.note()), sty.SingleLine(true), sty.Ellipsis("…"))
					})
					playIcon := iconPlay
					playVariant := button.Glass
					if st.playingIdx.Peek() == 0 {
						playIcon = iconPause
						playVariant = button.Primary
					}
					app.button(c, "", button.Icon, playVariant, button.Circle(true),
						button.Leading(playIcon),
						button.Name("Play Evening Breathing Reset"),
						button.OnClick(func() {
							if st.playingIdx.Peek() == 0 {
								st.playingIdx.Set(-1)
							} else {
								st.playingIdx.Set(0)
								app.toasts.Info("Now playing", "Evening Breathing Reset (10 min)")
							}
						}))
				})
				if st.playingIdx.Peek() == 0 {
					progress.New(0.42, append(app.progressOptions(),
						progress.SM,
						progress.Tint(sty.Oklch(0.72, 0.14, 58)),
						progress.Label("Playback progress"),
					)...).Style(sty.Width(sty.Fill))
				}
			})
		})).Style(sty.Width(sty.Fill))
	})

	// 2x2 grid of other audio practices.
	ui.Column().Style(sty.Gap(8), sty.Width(sty.Fill)).Children(func() {
		ui.Text("Other audio practices").Style(sty.FontSize(12.5), sty.FontWeight(600), sty.TextColor(app.note()))

		ui.DynamicOn(st.audioFilter.Get, func(filter int) {
			var filtered []int
			for i, item := range showcaseAudioList {
				if filter == 0 || item.category == filter {
					filtered = append(filtered, i)
				}
			}

			for row := 0; row < len(filtered); row += 2 {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Stretch), sty.Gap(12)).Children(func() {
					for col := 0; col < 2; col++ {
						pos := row + col
						if pos >= len(filtered) {
							ui.Box().Style(sty.Grow(1))
							continue
						}
						idx := filtered[pos]
						item := showcaseAudioList[idx]

						app.card(c, card.Small(true), card.Content(func() {
							ui.Column().Style(sty.Gap(10), sty.Width(sty.Fill), sty.Align(sty.Start)).Children(func() {
								ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Start), sty.Gap(8)).Children(func() {
									ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(4)).Children(func() {
										ui.Text(item.title).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.Palette.Text), sty.SingleLine(true), sty.Ellipsis("…"))
										ui.Text(item.meta).Style(sty.FontSize(12), sty.TextColor(app.note()), sty.SingleLine(true), sty.Ellipsis("…"))
									})
									if item.locked {
										app.button(c, "", button.Icon, button.Glass, button.Circle(true),
											button.Leading(iconLock), button.Disabled(true),
											button.Name(item.title+" locked"))
									} else {
										playing := st.playingIdx.Peek() == idx+1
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
													st.playingIdx.Set(-1)
												} else {
													st.playingIdx.Set(idx + 1)
													app.toasts.Info("Now playing", item.title)
												}
											}))
									}
								})
								ui.Text(item.summary).Style(sty.FontSize(12), sty.TextColor(app.note()))
								if item.progress > 0 && item.progress < 1 {
									progress.New(item.progress, append(app.progressOptions(),
										progress.SM,
										progress.Tint(sty.Oklch(0.72, 0.14, 58)),
										progress.Label(item.title+" progress"),
									)...).Style(sty.Width(sty.Fill))
								} else if item.progress >= 1 {
									badge.New("Completed", append(app.badgeOptions(), badge.Success, badge.Dot(true), badge.SM)...)
								} else if item.locked {
									badge.New("Locked", append(app.badgeOptions(), badge.Secondary, badge.SM)...)
								}
							})
						})).Style(sty.Grow(1))
					}
				})
			}
		})
	})
}

func (app *demo) showcaseAssistantsView(c *ui.Context) {
	st := &app.showcase

	for row := 0; row < len(showcaseAssistantsList); row += 2 {
		ui.Row().Style(sty.Width(sty.Fill), sty.Gap(14)).Children(func() {
			for col := 0; col < 2; col++ {
				idx := row + col
				if idx >= len(showcaseAssistantsList) {
					ui.Box().Style(sty.Grow(1))
					continue
				}
				asst := showcaseAssistantsList[idx]

				selected := st.selectedAssistant.Peek() == idx
				app.card(c, card.Content(func() {
					ui.Column().Style(sty.Gap(12), sty.Width(sty.Fill)).Children(func() {
						ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).Children(func() {
							showcaseAssistantOrb(c, asst.hue, asst.icon)
							ui.Spacer()
							bv := badge.Secondary
							if selected {
								bv = badge.Success
							}
							badge.New(asst.status, append(app.badgeOptions(), bv, badge.Dot(selected), badge.SM)...)
						})
						ui.Column().Style(sty.Gap(4), sty.Width(sty.Fill)).Children(func() {
							ui.Text(asst.name).Style(sty.FontSize(16), sty.FontWeight(600), sty.TextColor(sty.Palette.Text), sty.SingleLine(true))
							ui.Text(asst.summary).Style(sty.FontSize(12.5), sty.TextColor(app.note()))
						})
						ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).Children(func() {
							label := "Start session"
							if selected {
								label = "Connected"
							}
							ui.Text(label).Style(sty.FontSize(12), sty.TextColor(app.note()))
							ui.Spacer()
							v := button.Glass
							if selected {
								v = button.Primary
							}
							app.button(c, "", button.Icon, v, button.Circle(true),
								button.Leading(iconChevron),
								button.Name("Open "+asst.name),
								button.OnClick(func() {
									st.selectedAssistant.Set(idx)
									app.toasts.Success(asst.name+" ready", asst.summary)
								}))
						})
					})
				})).Style(sty.Grow(1))
			}
		})
	}
}

// showcaseGaugeOptions returns the skin option for gauges inside the showcase.
func (app *demo) showcaseGaugeOptions() []gauge.Option {
	switch app.skin.Peek() {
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
func showcaseCrystalOrb(c *ui.Context, big, sub string) {
	const size = float32(106)
	ui.Column().Style(sty.Width(size), sty.Height(size), sty.Radius(size/2), sty.Align(sty.Center), sty.Justify(sty.Center)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			rad := min(r.W, r.H) / 2
			base := sty.Oklch(0.92, 0.06, 62).Alpha(0.55)
			glow := sty.Oklch(0.98, 0.05, 70).Alpha(0.85)
			rim := sty.Oklch(0.99, 0.03, 72).Alpha(0.92)
			innerRim := sty.Oklch(0.76, 0.09, 54).Alpha(0.45)
			if p.Theme().Dark {
				base = sty.Oklch(0.30, 0.06, 56).Alpha(0.58)
				glow = sty.Oklch(0.68, 0.11, 64).Alpha(0.46)
				rim = sty.Oklch(0.88, 0.08, 66).Alpha(0.70)
				innerRim = sty.Oklch(0.78, 0.10, 56).Alpha(0.32)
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
					{Color: sty.Transparent, At: 1},
				},
			}, rad)
			// Outer crystal rim and subtle inner bevel ring.
			p.Border(r, rim, 1.5, rad)
			in := ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}
			p.Border(in, innerRim, 1, rad-2.5)
		}).Children(func() {
		ui.Text(big).Style(sty.FontSize(34), sty.FontWeight(700), sty.TextColor(sty.Palette.Text))
		ui.Text(sub).Style(sty.FontSize(11), sty.TextColor(sty.Palette.TextMuted), sty.SingleLine(true))
	})
}

// showcaseAssistantOrb draws a soft luminous glass sphere emblem for each
// assistant card.
func showcaseAssistantOrb(c *ui.Context, hue float32, icon *ui.SVG) {
	const size = float32(46)
	ui.Row().Style(sty.Width(size), sty.Height(size), sty.Radius(size/2), sty.Align(sty.Center), sty.Justify(sty.Center)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			rad := min(r.W, r.H) / 2
			base := sty.Oklch(0.82, 0.11, hue).Alpha(0.42)
			core := sty.Oklch(0.95, 0.09, hue).Alpha(0.75)
			rim := sty.Oklch(0.98, 0.05, hue).Alpha(0.82)
			if p.Theme().Dark {
				base = sty.Oklch(0.42, 0.13, hue).Alpha(0.48)
				core = sty.Oklch(0.74, 0.14, hue).Alpha(0.55)
				rim = sty.Oklch(0.85, 0.10, hue).Alpha(0.62)
			}
			p.Fill(r, base, rad)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.34, Y: 0.28},
				Radius: rad * 0.90,
				Oklab:  true,
				Stops: []ui.GradientStop{
					{Color: core, At: 0},
					{Color: sty.Transparent, At: 1},
				},
			}, rad)
			p.Border(r, rim, 1.2, rad)
		}).Children(func() {
		ui.Icon(icon).Style(sty.Width(20), sty.Height(20), sty.TextColor(sty.Palette.Text))
	})
}
