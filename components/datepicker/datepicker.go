// Package datepicker builds a compact control for choosing a single calendar day.
//
//	datepicker.New(c, &day, datepicker.Name("Start date"),
//		datepicker.Location(location), datepicker.Min(first), datepicker.Max(last))
package datepicker

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popover"
	"github.com/kevintao/goglass/theme"
)

// DatePicker is the trigger of a single-day calendar.
type DatePicker struct {
	ui.Element
	changed bool
}

// Changed reports whether the calendar committed a different day this frame.
func (p DatePicker) Changed() bool { return p.changed }

// Option configures a date picker.
type Option interface{ apply(*config) }

type config struct {
	name     string
	location *time.Location
	min, max time.Time
	disabled bool
	onChange func(time.Time)
	button   button.Option
	popover  popover.Option
}

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Name sets the trigger's accessible name.
func Name(name string) Option { return optionFunc(func(cfg *config) { cfg.name = name }) }

// Location supplies the time zone in which the day and bounds are read.
// Without it, the date's location is used, or time.Local for an empty date.
func Location(location *time.Location) Option {
	return optionFunc(func(cfg *config) { cfg.location = location })
}

// Min sets the first selectable day, inclusive. Zero leaves it open.
func Min(day time.Time) Option { return optionFunc(func(cfg *config) { cfg.min = day }) }

// Max sets the last selectable day, inclusive. Zero leaves it open.
func Max(day time.Time) Option { return optionFunc(func(cfg *config) { cfg.max = day }) }

// Disabled makes the calendar unavailable.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// OnChange runs once after the user chooses a different day.
func OnChange(fn func(time.Time)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Solid draws the picker using Solid Glass.
func Solid(solid bool) Option { return skin(button.Solid(solid), popover.Solid(solid)) }

// Liquid draws the picker using the mygo glass plugin.
func Liquid(enabled bool) Option { return skin(button.Liquid(enabled), popover.Liquid(enabled)) }

// Lens draws the picker using goglass's glass optics.
func Lens(enabled bool) Option { return skin(button.Lens(enabled), popover.Lens(enabled)) }

// LiquidWith applies a custom material to the trigger and the calendar panel.
func LiquidWith(material ui.Material) Option {
	return skin(button.LiquidWith(func(theme.Theme, button.Variant, bool) ui.Material {
		return material
	}), popover.LiquidWith(material))
}

func skin(trigger button.Option, panel popover.Option) Option {
	return optionFunc(func(cfg *config) { cfg.button, cfg.popover = trigger, panel })
}

type pickerState struct {
	open   bool
	cursor time.Time
}

// New builds a date picker bound to day. Browsing stays in the calendar.
// Confirming a different date writes it back in the configured location.
// An empty date remains empty until a selection is confirmed.
func New(c *ui.Context, day *time.Time, opts ...Option) DatePicker {
	cfg := config{name: "Date"}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	var selected time.Time
	if day != nil {
		selected = *day
	}
	location := cfg.location
	if location == nil {
		location = time.Local
		if !selected.IsZero() {
			location = selected.Location()
		}
	}
	selected = civilDay(selected, location)
	limits := bounds{min: civilDay(cfg.min, location), max: civilDay(cfg.max, location)}
	disabled := cfg.disabled || day == nil || (!limits.min.IsZero() && !limits.max.IsZero() && limits.max.Before(limits.min))
	label := "Choose date"
	if !selected.IsZero() {
		label = formatDate(c, selected, "yMMMd")
	}

	trigger := button.New(c, label, button.Outline, button.SM, cfg.button, button.Name(cfg.name), button.Disabled(disabled)).Element
	trigger.Role(ui.RolePopUpButton).HasPopup(ui.PopupGrid).Value(label)
	picker := DatePicker{Element: trigger}
	st := ui.Local(trigger, "gg:datepicker", func() pickerState { return pickerState{} })
	if st == nil {
		return picker
	}
	if disabled {
		st.open = false
	}
	if trigger.Clicked() {
		st.open = !st.open
		if st.open {
			st.cursor = selected
			if st.cursor.IsZero() {
				st.cursor = civilDay(c.Now(), location)
			}
		}
	}
	trigger.Expanded(st.open)
	if !st.open {
		return picker
	}

	st.cursor = limits.clamp(st.cursor)
	width := float32(280)
	if w, _ := c.Size(); w > 0 {
		width = min(width, max(w-16, 0))
	}
	popover.New(c, trigger, &st.open, func() {
		buildCalendar(c, st, selected, limits, location, func(next time.Time) {
			value, ok := localDay(next, location)
			if !st.open || !ok || !limits.contains(next) {
				return
			}
			st.open = false
			trigger.Expanded(false).Focus()
			if next.Equal(selected) {
				return
			}
			*day = value
			picker.changed = true
			trigger.SetChanged()
			if cfg.onChange != nil {
				cfg.onChange(value)
			}
		})
	}, cfg.popover, popover.Width(width), popover.Padding(10), popover.OnDismiss(func() {
		trigger.Expanded(false).Focus()
	}))
	return picker
}

func formatDate(c *ui.Context, day time.Time, skeleton string) string {
	return i18n.FormatDate(c.Locale(), day, i18n.DateOptions{Skeleton: skeleton})
}
