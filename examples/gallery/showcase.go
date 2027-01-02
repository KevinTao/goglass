package main

import (
	"fmt"
	"time"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/avatar"
	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/capsule"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/choicecard"
	"github.com/kevintao/goglass/components/datepicker"
	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/components/glasspair"
	"github.com/kevintao/goglass/components/photocard"
	"github.com/kevintao/goglass/components/picker"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/separator"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/tagbar"
	"github.com/kevintao/goglass/components/textarea"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/typography"
)

const (
	showcaseToday = iota
	showcasePractices
	showcaseAssistants
)

var (
	ritualWeekStart = time.Date(2026, time.October, 5, 0, 0, 0, 0, time.UTC)
	ritualWeekEnd   = time.Date(2026, time.October, 11, 0, 0, 0, 0, time.UTC)
)

type ritualDay struct {
	weekday string
	dateNum string
	full    string
	date    time.Time
	mood    *ui.Signal[float64]
	energy  *ui.Signal[float64]
	sleep   *ui.Signal[float64]
	rating  *ui.Signal[int]
	tags    *ui.Signal[tagbar.Selection]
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
	prompt  string
	status  string
	hue     float32
	icon    *ui.SVG
}

type showcaseState struct {
	tab               *ui.Signal[int]
	day               *ui.Signal[int]
	selectedDate      *ui.Signal[time.Time]
	days              [7]ritualDay
	editingNote       *ui.Signal[bool]
	audioFilter       *ui.Signal[int]
	playingIdx        *ui.Signal[int]
	playProgress      *ui.Signal[float64]
	featuredFav       *ui.Signal[bool]
	selectedAssistant *ui.Signal[int]
	assistantTone     *ui.Signal[int]
	promptOpen        [4]*ui.Signal[bool]
}

var ritualMoodTags = []tagbar.Item{
	{ID: "grounded", Name: "Grounded", Group: "Calm", Count: 4},
	{ID: "joyful", Name: "Joyful", Group: "Bright", Count: 3},
	{ID: "focused", Name: "Focused", Group: "Clarity", Count: 5},
	{ID: "energized", Name: "Energized", Group: "Bright", Count: 2},
	{ID: "grateful", Name: "Grateful", Group: "Calm", Count: 4},
	{ID: "restored", Name: "Restored", Group: "Rest", Count: 3},
	{ID: "peaceful", Name: "Peaceful", Group: "Rest", Count: 5},
}

func newShowcaseState() showcaseState {
	st := showcaseState{
		selectedAssistant: ui.NewSignal(0),
		assistantTone:     ui.NewSignal(1),
		audioFilter:       ui.NewSignal(0),
		editingNote:       ui.NewSignal(false),
		tab:               ui.NewSignal(showcaseToday),
		day:               ui.NewSignal(1), // Tue 6 selected by default, matching the reference
		selectedDate:      ui.NewSignal(ritualWeekStart.AddDate(0, 0, 1)),
		playingIdx:        ui.NewSignal(0),
		playProgress:      ui.NewSignal(0.42),
		featuredFav:       ui.NewSignal(true),
		days: [7]ritualDay{
			{
				weekday: "Mon", dateNum: "5", full: "October 5", date: ritualWeekStart,
				mood: ui.NewSignal(8.0), energy: ui.NewSignal(7.0), sleep: ui.NewSignal(8.0),
				rating: ui.NewSignal(4), tags: tagbar.NewSelection("grounded", "focused"),
				note: ui.NewSignal("Started the week with ten minutes of quiet breathing before opening messages."),
			},
			{
				weekday: "Tue", dateNum: "6", full: "October 6", date: ritualWeekStart.AddDate(0, 0, 1),
				mood: ui.NewSignal(10.0), energy: ui.NewSignal(9.0), sleep: ui.NewSignal(10.0),
				rating: ui.NewSignal(5), tags: tagbar.NewSelection("joyful", "grateful"),
				note: ui.NewSignal("Today I made space to slow down, breathe deeply, and reflect on my rhythm."),
			},
			{
				weekday: "Wed", dateNum: "7", full: "October 7", date: ritualWeekStart.AddDate(0, 0, 2),
				mood: ui.NewSignal(9.0), energy: ui.NewSignal(8.0), sleep: ui.NewSignal(8.0),
				rating: ui.NewSignal(4), tags: tagbar.NewSelection("focused"),
				note: ui.NewSignal("Afternoon walk in warm sunlight reset my focus for the rest of the evening."),
			},
			{
				weekday: "Thu", dateNum: "8", full: "October 8", date: ritualWeekStart.AddDate(0, 0, 3),
				mood: ui.NewSignal(8.0), energy: ui.NewSignal(9.0), sleep: ui.NewSignal(9.0),
				rating: ui.NewSignal(4), tags: tagbar.NewSelection("energized", "focused"),
				note: ui.NewSignal("Kept a steady pace all day and finished the evening wind-down early."),
			},
			{
				weekday: "Fri", dateNum: "9", full: "October 9", date: ritualWeekStart.AddDate(0, 0, 4),
				mood: ui.NewSignal(9.0), energy: ui.NewSignal(8.0), sleep: ui.NewSignal(9.0),
				rating: ui.NewSignal(5), tags: tagbar.NewSelection("grateful", "grounded"),
				note: ui.NewSignal("Wrapped up key milestones and spent an unhurried hour journaling."),
			},
			{
				weekday: "Sat", dateNum: "10", full: "October 10", date: ritualWeekStart.AddDate(0, 0, 5),
				mood: ui.NewSignal(10.0), energy: ui.NewSignal(9.0), sleep: ui.NewSignal(10.0),
				rating: ui.NewSignal(5), tags: tagbar.NewSelection("restored", "peaceful"),
				note: ui.NewSignal("Slow morning with tea and an extra-long deep sleep cycle."),
			},
			{
				weekday: "Sun", dateNum: "11", full: "October 11", date: ritualWeekStart.AddDate(0, 0, 6),
				mood: ui.NewSignal(9.0), energy: ui.NewSignal(9.0), sleep: ui.NewSignal(9.0),
				rating: ui.NewSignal(5), tags: tagbar.NewSelection("peaceful", "grateful"),
				note: ui.NewSignal("Prepared intentions for week two and cleared my mental workspace."),
			},
		},
	}
	for i := range st.promptOpen {
		st.promptOpen[i] = ui.NewSignal(false)
	}
	return st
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
		prompt:  "What felt most restorative about your rhythm today?",
		status:  "Active",
		hue:     42,
		icon:    iconSparkle,
	},
	{
		name:    "Curator",
		summary: "Find tailored answers across your program lessons.",
		prompt:  "Want a 5-minute recap of Week 1 breathing cues?",
		status:  "Ready",
		hue:     26,
		icon:    iconCard,
	},
	{
		name:    "Coach",
		summary: "Turn weekly intentions into gentle daily actions.",
		prompt:  "Let's pick one calm habit to anchor tomorrow morning.",
		status:  "Ready",
		hue:     68,
		icon:    iconSun,
	},
	{
		name:    "Balance",
		summary: "Review personal rhythm, sleep and energy trends.",
		prompt:  "Your sleep and mood peaked together on Tue & Sat.",
		status:  "Insights",
		hue:     245,
		icon:    iconGauge,
	},
}

// showcasePage renders the reference-inspired wellness app demo composed
// from goglass components with live skin, surface, and feedback updates.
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
				{Label: "Today", LeadingIcon: icon.Pulso(icons.Calendar())},
				{Label: "Practices", LeadingIcon: icon.SF("headphones")},
				{Label: "Assistants", LeadingIcon: icon.Pulso(icons.Sparkles())},
			}, tabOpts...).Style(sty.Width(360))
		})
	})
}

func (app *demo) showcaseHeader(c *ui.Context) {
	st := &app.showcase
	textRole := typography.Track(c)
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
			ui.Text(sub).Style(textRole(typography.Caption), sty.SingleLine(true), sty.Ellipsis("…"))
			ui.Text(heading).Style(textRole(typography.Heading), sty.SingleLine(true), sty.Ellipsis("…"))
		})
		badge.New("Day 7", append(app.badgeOptions(), badge.Warning, badge.Dot(true), badge.SM)...)
		avatar.New("AL", append(app.avatarOptions(), avatar.MD, avatar.Status(avatar.Online))...)
	})
}

func (app *demo) showcaseTodayView(c *ui.Context) {
	st := &app.showcase
	textRole := typography.Track(c)

	// 1. Hero program card with luminous crystal orb, progress bar, and glasspair actions.
	app.card(c, card.Content(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(20)).Children(func() {
			showcaseCrystalOrb(c, "7", "Program day")
			ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(10)).Children(func() {
				ui.Column().Style(sty.Gap(3)).Children(func() {
					ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
						ui.Text("Mindful Oasis").Style(textRole(typography.Title), sty.SingleLine(true))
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
					glasspair.New(
						glasspair.Item{
							Label: "Open Practice",
							Icon:  iconHeadphones,
							OnClick: func() {
								st.tab.Set(showcasePractices)
							},
						},
						glasspair.Item{
							Label: "Talk to Mirror",
							Icon:  iconSparkle,
							OnClick: func() {
								st.tab.Set(showcaseAssistants)
								st.selectedAssistant.Set(0)
							},
						},
						glasspair.SM,
						glasspair.Pill(true),
						glasspair.Skin(app.themeSkin),
						glasspair.Feedback(app.feedbackPolicy),
					)
				})
			})
		})
	})).Style(sty.Width(sty.Fill))

	// 2. Journal header with DatePicker (DayDecoration) and 7-day Tabs selector.
	ui.Column().Style(sty.Gap(10), sty.Width(sty.Fill)).Children(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(10)).Children(func() {
			ui.Text("Journal").Style(textRole(typography.Title))
			ui.Spacer()
			datepicker.New(st.selectedDate,
				datepicker.Min(ritualWeekStart),
				datepicker.Max(ritualWeekEnd),
				datepicker.Location(time.UTC),
				datepicker.Name("Journal date"),
				datepicker.Skin(app.themeSkin),
				datepicker.Feedback(app.feedbackPolicy),
				datepicker.DayDecoration(func(s datepicker.DayState) datepicker.DayMeta {
					idx := int(s.Date.Sub(ritualWeekStart).Hours() / 24)
					if idx < 0 || idx >= len(st.days) {
						return datepicker.DayMeta{}
					}
					return datepicker.DayMeta{
						Indicator:   true,
						Description: fmt.Sprintf("Mood %.0f/10", st.days[idx].mood.Peek()),
					}
				}),
				datepicker.OnChange(func(d time.Time) {
					idx := int(d.Sub(ritualWeekStart).Hours() / 24)
					if idx >= 0 && idx < len(st.days) {
						st.day.Set(idx)
						st.editingNote.Set(false)
					}
				}),
			)
		})

		dayItems := make([]tabs.Item, len(st.days))
		for i, d := range st.days {
			dayItems[i] = tabs.Item{Label: d.weekday + " " + d.dateNum}
		}
		dayTabsOpts := append(app.tabOptions(),
			tabs.SM,
			tabs.Equal(true),
			tabs.Name("Journal week selector"),
			tabs.OnChange(func(i int) {
				if i >= 0 && i < len(st.days) {
					st.selectedDate.Set(st.days[i].date)
					st.editingNote.Set(false)
				}
			}),
		)
		tabs.New(st.day, dayItems, dayTabsOpts...).Style(sty.Width(sty.Fill))
	})

	ui.DynamicOn(st.day.Get, func(day int) {
		entry := &st.days[day]

		// 3. Three interactive Arc gauges: Mood, Energy, Sleep.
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

		// 4. Saved journal entry card with TagBar mood tags, star Picker rating, and inline edit.
		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Gap(12), sty.Width(sty.Fill)).Children(func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(8)).Children(func() {
					badge.New("Saved", append(app.badgeOptions(), badge.Success, badge.Dot(true), badge.SM)...)
					picker.Rating(entry.rating, 5,
						picker.Name("Day reflection rating"),
						picker.Skin(app.themeSkin),
						picker.Feedback(app.feedbackPolicy),
					)
					ui.Spacer()
					app.button(c, "", button.Icon, button.Glass, button.Circle(true),
						button.Leading(iconEdit),
						button.Name("Edit journal entry"),
						button.OnClick(func() { st.editingNote.Set(!st.editingNote.Peek()) }))
				})

				tagbar.New(entry.tags, ritualMoodTags,
					tagbar.SM,
					tagbar.Framed(false),
					tagbar.ShowTitle(false),
					tagbar.ShowCounts(false),
					tagbar.ShowAllButton(false),
					tagbar.AllowCombine(true),
					tagbar.Skin(app.themeSkin),
					tagbar.Feedback(app.feedbackPolicy),
				).Style(sty.Width(sty.Fill))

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

	// Featured lesson practice card with PhotoCard thumbnail, interactive Slider, and Capsule energy meter.
	ui.Column().Style(sty.Gap(8), sty.Width(sty.Fill)).Children(func() {
		ui.Text("Practice for current lesson").Style(sty.FontSize(12.5), sty.FontWeight(600), sty.TextColor(app.note()))
		app.card(c, card.Content(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(16)).Children(func() {
				ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(10)).Children(func() {
					ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(14)).Children(func() {
						photocard.New(app.photo,
							photocard.DarkImage(app.activePhoto(true)),
							photocard.SM,
							photocard.AspectRatio(1.3),
							photocard.Skin(app.themeSkin),
							photocard.FeedbackPolicy(app.feedbackPolicy),
							photocard.Name("Evening Breathing Reset cover"),
							photocard.Layer(photocard.AnchorTopRight, func(s *photocard.State) {
								photocard.IconButton(icon.Pulso(icons.Heart()),
									photocard.IconButtonLabel("Favorite Evening Breathing Reset"),
									photocard.IconButtonActive(st.featuredFav),
									photocard.IconButtonTint(sty.Oklch(0.68, 0.21, 18)),
									photocard.IconButtonOnClick(func() {
										v := !st.featuredFav.Peek()
										st.featuredFav.Set(v)
										if v {
											app.toasts.Success("Saved practice", "Added Evening Breathing Reset to favorites.")
										}
									}),
								)
							}, photocard.LayerInteractive(true)),
						).Style(sty.Width(104))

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
						slider.New(st.playProgress, 0, 1, append(app.sliderOptions(),
							slider.SM,
							slider.Tint(sty.Oklch(0.72, 0.14, 58)),
							slider.ValueTooltip(true),
							slider.Format(func(v float64) string {
								sec := int(v * 600)
								return fmt.Sprintf("%d:%02d", sec/60, sec%60)
							}),
							slider.Label("Playback position"),
						)...).Style(sty.Width(sty.Fill))
					}
				})
				ui.Column().Style(sty.Align(sty.Center), sty.Gap(4), sty.Shrink(0)).Children(func() {
					capsule.New(0.78, append(app.capsuleOptions(),
						capsule.SM,
						capsule.Tint(sty.Oklch(0.72, 0.14, 58)),
						capsule.Label("Weekly focus minutes"),
					)...)
					ui.Text("78%").Style(sty.FontSize(11), sty.FontWeight(600), sty.TextColor(app.note()))
				})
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
								switch {
								case item.progress > 0 && item.progress < 1:
									progress.New(item.progress, append(app.progressOptions(),
										progress.SM,
										progress.Tint(sty.Oklch(0.72, 0.14, 58)),
										progress.Label(item.title+" progress"),
									)...).Style(sty.Width(sty.Fill))
								case item.progress >= 1:
									badge.New("Completed", append(app.badgeOptions(), badge.Success, badge.Dot(true), badge.SM)...)
								case item.locked:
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

	// Guidance cadence selector using ChoiceCard.
	choicecard.New(st.assistantTone, []choicecard.Item{
		{Label: "Gentle", Description: "Unrushed check-ins with open reflective questions."},
		{Label: "Reflective", Description: "Balanced journal synthesis with gentle next steps."},
		{Label: "Structured", Description: "Concise evening recap and clear tomorrow anchors."},
	}, app.choiceCardOptions(
		choicecard.SM,
		choicecard.Title("Session cadence"),
		choicecard.Status("Live"),
		choicecard.StatusDot(true),
	)...).Style(sty.Width(sty.Fill))

	for row := 0; row < len(showcaseAssistantsList); row += 2 {
		ui.Row().Style(sty.Width(sty.Fill), sty.Gap(14)).Children(func() {
			for col := 0; col < 2; col++ {
				idx := row + col
				if idx >= len(showcaseAssistantsList) {
					ui.Box().Style(sty.Grow(1))
					continue
				}
				asst := showcaseAssistantsList[idx]
				openSig := st.promptOpen[idx]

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
						ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(8)).Children(func() {
							label := "Start session"
							if selected {
								label = "Connected"
							}
							ui.Text(label).Style(sty.FontSize(12), sty.TextColor(app.note()))
							ui.Spacer()
							promptBtn := app.button(c, "Prompt", button.Ghost, button.SM,
								button.Name("Preview "+asst.name+" prompt"),
								button.OnClick(func() { openSig.Set(!openSig.Peek()) }))
							popup.New(promptBtn, openSig, func() {
								ui.Column().Style(sty.Gap(10), sty.Width(sty.Fill)).Children(func() {
									ui.Text(asst.prompt).Style(sty.FontSize(13), sty.TextColor(sty.Palette.Text))
									app.button(c, "Use prompt", button.Primary, button.SM, button.OnClick(func() {
										openSig.Set(false)
										st.selectedAssistant.Set(idx)
										app.toasts.Success(asst.name+" ready", asst.prompt)
									}))
								})
							}, popup.Title(asst.name), popup.Width(240), popup.Padding(12), popup.Skin(app.themeSkin))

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

// showcaseGaugeOptions returns reactive skin and feedback options for gauges inside the showcase.
func (app *demo) showcaseGaugeOptions() []gauge.Option {
	if app.softwareLens && app.skin.Peek() == skinLens {
		return []gauge.Option{
			gauge.LiquidWith(liquid.Material{
				SoftwareLens: true, Style: liquid.Regular, Refraction: 28, Bezel: 14, Specular: true,
			}),
			gauge.Feedback(app.feedbackPolicy),
		}
	}
	return []gauge.Option{
		gauge.Skin(app.themeSkin),
		gauge.Feedback(app.feedbackPolicy),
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
func showcaseAssistantOrb(c *ui.Context, hue float32, iconSVG *ui.SVG) {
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
		ui.Icon(iconSVG).Style(sty.Width(20), sty.Height(20), sty.TextColor(sty.Palette.Text))
	})
}
