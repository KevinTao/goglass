package datepicker

import (
	"time"

	"github.com/egoist/mygo/i18n"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/theme"
)

// The calendar uses UTC day coordinates for civil arithmetic. Selection is
// converted back to the caller's time zone only when it is committed.
func civilDay(value time.Time, loc *time.Location) time.Time {
	if value.IsZero() {
		return time.Time{}
	}
	y, m, d := value.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func localDay(day time.Time, loc *time.Location) (time.Time, bool) {
	y, m, d := day.Date()
	local := time.Date(y, m, d, 0, 0, 0, 0, loc)
	// A clock change at midnight can normalize to the previous day.
	if !civilDay(local, loc).Equal(day) {
		local = time.Date(y, m, d, 12, 0, 0, 0, loc)
	}
	return local, civilDay(local, loc).Equal(day)
}

type bounds struct{ min, max time.Time }

func (b bounds) contains(day time.Time) bool {
	return (b.min.IsZero() || !day.Before(b.min)) && (b.max.IsZero() || !day.After(b.max))
}

func (b bounds) clamp(day time.Time) time.Time {
	if !b.min.IsZero() && day.Before(b.min) {
		return b.min
	}
	if !b.max.IsZero() && day.After(b.max) {
		return b.max
	}
	return day
}

func monthStart(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func monthEnd(day time.Time) time.Time {
	return monthStart(day).AddDate(0, 1, -1)
}

func moveMonth(day time.Time, delta int) time.Time {
	month := monthStart(day).AddDate(0, delta, 0)
	return month.AddDate(0, 0, min(day.Day(), monthEnd(month).Day())-1)
}

func buildCalendar(c *ui.Context, selected *ui.Memo[time.Time], limits bounds, loc *time.Location, decorate func(DayState) DayMeta, choose func(time.Time)) {
	readTheme := theme.Track(c)
	height := float32(28)
	if decorate != nil {
		height = 40
	}
	today := civilDay(c.Now(), loc)
	grid := ui.Column().Style(sty.Width(sty.Fill), sty.Gap(2)).Role(ui.RoleGrid).Focusable().AutoFocus()
	if decorate != nil {
		// Protect small counts and dates from the photograph behind the panel.
		grid.Style(sty.Radius(9), sty.Background(func() sty.Color {
			t := readTheme()
			prefs := c.Preferences()
			if prefs.HighContrast || prefs.ReduceTransparency {
				return t.Background.Alpha(1)
			}
			return t.Background.Alpha(.84)
		}))
	}
	// A new committed day supersedes the browsing cursor. A time change
	// within the same civil day leaves the current preview intact.
	current := ui.NewSignal(time.Time{})
	ui.Watch(selected.Get, func(day, _ time.Time) {
		if day.IsZero() {
			day = civilDay(c.Now(), loc)
		}
		current.Set(limits.clamp(day))
	})
	grid.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		cursor := current.Peek()

		back, forward := ui.KeyLeft, ui.KeyRight
		if c.Direction() == ui.RightToLeft {
			back, forward = forward, back
		}
		next := cursor
		switch ev.Key {
		case back:
			next = cursor.AddDate(0, 0, -1)
		case forward:
			next = cursor.AddDate(0, 0, 1)
		case ui.KeyUp:
			next = cursor.AddDate(0, 0, -7)
		case ui.KeyDown:
			next = cursor.AddDate(0, 0, 7)
		case ui.KeyPageUp:
			next = moveMonth(cursor, -1)
		case ui.KeyPageDown:
			next = moveMonth(cursor, 1)
		case ui.KeyHome:
			next = monthStart(cursor)
		case ui.KeyEnd:
			next = monthEnd(cursor)
		case ui.KeyEnter, ui.KeySpace:
			choose(cursor)
		default:
			return false
		}
		current.Set(limits.clamp(next))
		return true
	})
	type page struct {
		month     time.Time
		first     time.Weekday
		direction ui.Direction
		locale    string
	}
	monthValue := ui.NewMemo(func() page {
		return page{monthStart(current.Get()), c.Region().Get().FirstWeekday, c.Direction(), c.Locale()}
	})
	grid.Children(func() {
		ui.DynamicOn(monthValue.Get, func(view page) {
			month := view.month
			title := formatDate(c, month, "yMMMM")
			grid.Label(title)
			first := view.first

			start := month.AddDate(0, 0, -((int(month.Weekday()) - int(first) + 7) % 7))

			ui.Row().Style(sty.Width(sty.Fill), sty.Gap(6), sty.Align(sty.Center)).Children(func() {
				previous, next := "‹", "›"
				if view.direction == ui.RightToLeft {
					previous, next = next, previous
				}
				button.New(previous, button.Ghost, button.SM, button.Name("Previous month"),
					button.Disabled(!limits.min.IsZero() && !month.After(monthStart(limits.min)))).KeepFocus().OnClick(func() { current.Set(limits.clamp(moveMonth(current.Peek(), -1))) })
				ui.Text(title).Style(sty.TextAlign(sty.Center), sty.Grow(1), sty.MinWidth(0), sty.FontWeight(600))
				button.New(next, button.Ghost, button.SM, button.Name("Next month"),
					button.Disabled(!limits.max.IsZero() && !month.Before(monthStart(limits.max)))).KeepFocus().OnClick(func() { current.Set(limits.clamp(moveMonth(current.Peek(), 1))) })
			})
			names := i18n.Weekdays(view.locale, i18n.Short, true)
			ui.Row().Style(sty.Width(sty.Fill)).Role(ui.RoleRow).Children(func() {
				for i := range 7 {
					ui.Text(names[(int(first)+i)%7]).Style(sty.Grow(1), sty.Basis(0), sty.MinWidth(0)).
						Role(ui.RoleColumnHeader).Style(sty.TextAlign(sty.Center), sty.FontSize(11), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
				}
			})
			for week := range 6 {
				ui.Row().Style(sty.Width(sty.Fill)).Role(ui.RoleRow).Children(func() {
					for i := range 7 {
						day := start.AddDate(0, 0, 7*week+i)
						local, exists := localDay(day, loc)
						enabled := exists && limits.contains(day)
						cell := ui.Box().Style(sty.Grow(1), sty.Basis(0), sty.MinWidth(0), sty.Height(height), sty.Align(sty.Center), sty.Justify(sty.Center)).KeepFocus().Style(sty.Radius(func() float32 { return readTheme().ControlRadius })).Role(ui.RoleButton).Label(formatDate(c, day, "yMMMMd")).
							Checked(func() bool { return day.Equal(selected.Get()) }).Disabled(!enabled)
						hovered := ui.NewSignal(false)
						if enabled {
							cell.OnHover(hovered.Set)
						}
						cell.Style(sty.Background(func() sty.Color {
							t := readTheme()
							if !enabled {
								return sty.Transparent
							}
							if day.Equal(selected.Get()) {
								return t.Primary
							}
							if hovered.Get() || current.Get().Equal(day) {
								return t.Hover
							}
							return sty.Transparent
						}))
						ui.Effect(func() {
							if current.Get().Equal(day) {
								grid.ActiveDescendant(cell)
							}
						})
						cell.Style(sty.Dynamic(func() sty.Attr {
							if current.Get().Equal(day) && grid.FocusVisible() {
								t := readTheme()
								return sty.Of(sty.BorderWidth(t.Hairline), sty.BorderColor(t.FocusLine))
							}
							return sty.Attr{}
						}))
						number := func() {
							text := ui.Text(i18n.FormatNumber(view.locale, day.Day(), i18n.NumberOptions{})).Style(sty.FontSize(12), sty.TextColor(func() sty.Color {
								t := readTheme()
								switch {
								case !enabled:
									return t.MutedText.Alpha(.5)
								case day.Equal(selected.Get()):
									return t.PrimaryText
								case day.Month() != month.Month():
									return t.MutedText
								default:
									return t.Foreground
								}
							}))

							if decorate != nil {
								text.AccessHidden(true)
							}
						}
						if decorate == nil || !exists {
							cell.Children(number)
						} else {
							state := DayState{Date: local, InMonth: day.Month() == month.Month(), Today: today.Equal(day), Disabled: !enabled}
							meta := ui.NewMemo(func() DayMeta {
								s := state
								s.Selected = day.Equal(selected.Get())
								s.Current = day.Equal(current.Get())
								return decorate(s)
							})
							decorateCell(cell, number, meta.Get, readTheme, func() bool { return day.Equal(selected.Get()) }, state)
						}
						cell.OnClick(func() { choose(day) })
					}
				})
			}
		})
	})
}
