package datepicker

import (
	"time"

	"github.com/egoist/mygo/i18n"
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

func buildCalendar(c *ui.Context, st *pickerState, selected time.Time, limits bounds, loc *time.Location, choose func(time.Time)) {
	t := theme.Resolve(c)
	grid := ui.Column(c).FillWidth().Gap(2).Role(ui.RoleGrid).Focusable().AutoFocus()
	cursor := st.cursor
	if grid.Focused() {
		back, forward := ui.KeyLeft, ui.KeyRight
		if c.Direction() == ui.RightToLeft {
			back, forward = forward, back
		}
		next := cursor
		switch {
		case grid.Shortcut(0, back):
			next = cursor.AddDate(0, 0, -1)
		case grid.Shortcut(0, forward):
			next = cursor.AddDate(0, 0, 1)
		case grid.Shortcut(0, ui.KeyUp):
			next = cursor.AddDate(0, 0, -7)
		case grid.Shortcut(0, ui.KeyDown):
			next = cursor.AddDate(0, 0, 7)
		case grid.Shortcut(0, ui.KeyPageUp):
			next = moveMonth(cursor, -1)
		case grid.Shortcut(0, ui.KeyPageDown):
			next = moveMonth(cursor, 1)
		case grid.Shortcut(0, ui.KeyHome):
			next = monthStart(cursor)
		case grid.Shortcut(0, ui.KeyEnd):
			next = monthEnd(cursor)
		case grid.Shortcut(0, ui.KeyEnter), grid.Shortcut(0, ui.KeySpace):
			choose(cursor)
		}
		cursor = limits.clamp(next)
		st.cursor = cursor
	}

	month := monthStart(cursor)
	title := formatDate(c, month, "yMMMM")
	grid.Label(title)
	first := c.Region().FirstWeekday
	start := month.AddDate(0, 0, -((int(month.Weekday()) - int(first) + 7) % 7))
	grid.Children(func() {
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			previous, next := "‹", "›"
			if c.Direction() == ui.RightToLeft {
				previous, next = next, previous
			}
			if button.New(c, previous, button.Ghost, button.SM, button.Name("Previous month"),
				button.Disabled(!limits.min.IsZero() && !month.After(monthStart(limits.min)))).KeepFocus().Clicked() {
				st.cursor = limits.clamp(moveMonth(cursor, -1))
			}
			ui.Text(c, title).TextAlign(ui.Center).Grow(1).MinWidth(0).FontWeight(600)
			if button.New(c, next, button.Ghost, button.SM, button.Name("Next month"),
				button.Disabled(!limits.max.IsZero() && !month.Before(monthStart(limits.max)))).KeepFocus().Clicked() {
				st.cursor = limits.clamp(moveMonth(cursor, 1))
			}
		})
		names := i18n.Weekdays(c.Locale(), i18n.Short, true)
		ui.Row(c).FillWidth().Role(ui.RoleRow).Children(func() {
			for i := range 7 {
				ui.Text(c, names[(int(first)+i)%7]).Grow(1).Basis(0).MinWidth(0).
					Role(ui.RoleColumnHeader).TextAlign(ui.Center).FontSize(11).TextColor(t.MutedText)
			}
		})
		for week := range 6 {
			ui.Row(c).FillWidth().Role(ui.RoleRow).Children(func() {
				for i := range 7 {
					day := start.AddDate(0, 0, 7*week+i)
					_, exists := localDay(day, loc)
					enabled := exists && limits.contains(day)
					cell := ui.Box(c).Grow(1).Basis(0).MinWidth(0).Height(28).AlignItems(ui.Center).Justify(ui.Center).KeepFocus().
						Radius(t.ControlRadius).Role(ui.RoleButton).Label(formatDate(c, day, "yMMMMd")).
						Checked(day.Equal(selected)).Disabled(!enabled)
					text := t.Foreground
					switch {
					case !enabled:
						text = t.MutedText.Alpha(.5)
					case day.Equal(selected):
						cell.Background(t.Primary)
						text = t.PrimaryText
					case day.Month() != month.Month():
						text = t.MutedText
					}
					if enabled && !day.Equal(selected) && (day.Equal(cursor) || cell.Hovered()) {
						cell.Background(t.Hover)
					}
					if day.Equal(cursor) {
						grid.ActiveDescendant(cell)
						if grid.FocusVisible() {
							cell.Border(t.Hairline, t.FocusLine)
						}
					}
					cell.Children(func() {
						ui.Text(c, i18n.FormatNumber(c.Locale(), day.Day(), i18n.NumberOptions{})).
							FontSize(12).TextColor(text)
					})
					if cell.Clicked() {
						choose(day)
					}
				}
			})
		}
	})
}
