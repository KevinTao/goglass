// Package datepicker builds a compact control for choosing a single calendar day.
//
//	datepicker.New(day, datepicker.Name("Start date"),
//		datepicker.Location(location), datepicker.Min(first), datepicker.Max(last))
package datepicker

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/popover"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// DatePicker is the trigger of a single-day calendar.
type DatePicker struct {
	ui.Element
}

// Option configures a date picker.
type Option interface{ apply(*config) }

// Surface sets the policy independently on the trigger and floating calendar.
func Surface[V theme.SurfaceValue](mode V) Option {
	return optionFunc(func(cfg *config) {
		cfg.triggerSurface, cfg.panelSurface = button.Surface(mode), popover.Surface(mode)
	})
}

// Feedback configures decorative hover and press feedback intensity for the
// trigger and calendar navigation buttons.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	triggerSurface button.Option
	panelSurface   popover.Option
	feedbackSource feedback.Source
	name           string
	location       *time.Location
	min, max       time.Time
	disabled       func() bool
	onChange       func(time.Time)
	decoration     func(DayState) DayMeta
	button         button.Option
	popover        popover.Option
	popupMotion    popup.Motion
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

// Disabled makes the calendar unavailable. Supports reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// OnChange runs once after the user chooses a different day.
func OnChange(fn func(time.Time)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// PopupMotion selects the opening/closing animation for the calendar popover
// (popup.LiquidPreset, popup.DropPreset, popup.IOSPreset, or custom Motion).
func PopupMotion(m popup.Motion) Option {
	return optionFunc(func(cfg *config) { cfg.popupMotion = m })
}

// Solid draws the picker using Solid Glass. Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option { return skin(button.Solid(solid), popover.Solid(solid)) }

// Liquid draws the picker using the mygo glass plugin. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](enabled V) Option {
	return skin(button.Liquid(enabled), popover.Liquid(enabled))
}

// Lens draws the picker using goglass's glass optics. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](enabled V) Option { return skin(button.Lens(enabled), popover.Lens(enabled)) }

// Skin selects the picker's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option { return skin(button.Skin(s), popover.Skin(s)) }

// LiquidWith applies a custom material to the trigger and the calendar panel.
func LiquidWith(material ui.Material) Option {
	return skin(button.LiquidWith(func(theme.Theme, button.Variant, bool) ui.Material {
		return material
	}), popover.LiquidWith(material))
}

func skin(trigger button.Option, panel popover.Option) Option {
	return optionFunc(func(cfg *config) { cfg.button, cfg.popover = trigger, panel })
}

// New builds a date picker bound to day. Browsing stays in the calendar.
// Confirming a different date writes it back in the configured location.
// An empty date remains empty until a selection is confirmed.
func New(day *ui.Signal[time.Time], opts ...Option) DatePicker {
	c := ui.Current()

	cfg := config{name: "Date"}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}

	var selected time.Time
	if day != nil {
		selected = day.Peek()
	}
	location := cfg.location
	if location == nil {
		location = time.Local
		if !selected.IsZero() {
			location = selected.Location()
		}
	}
	limits := bounds{min: civilDay(cfg.min, location), max: civilDay(cfg.max, location)}
	staticUnavailable := day == nil || (!limits.min.IsZero() && !limits.max.IsZero() && limits.max.Before(limits.min))
	isDisabled := func() bool {
		return staticUnavailable || (cfg.disabled != nil && cfg.disabled())
	}
	label := func() string {
		if day == nil || day.Get().IsZero() {
			return "Choose date"
		}
		return formatDate(c, civilDay(day.Get(), location), "yMMMd")
	}
	trigger := button.New(label, button.Outline, button.SM, cfg.button, cfg.triggerSurface, button.Feedback(cfg.feedbackSource), button.Name(cfg.name), button.Disabled(ui.NewMemo(isDisabled))).Element
	trigger.Role(ui.RolePopUpButton).HasPopup(ui.PopupGrid).Value(label)
	picker := DatePicker{Element: trigger}
	if staticUnavailable {
		return picker
	}
	open := ui.NewSignal(false)
	ui.Watch(func() bool { return open.Get() && isDisabled() }, func(close, _ bool) {
		if close {
			open.Set(false)
		}
	})
	trigger.OnClick(func() {
		if ui.Untrack(isDisabled) {
			return
		}
		open.Update(func(v bool) bool { return !v })
	})
	size := c.Size()
	width := func() float32 {
		w := size.Get().Width
		if w <= 0 {
			return 280
		}
		return min(280, max(w-16, 0))
	}
	popover.New(trigger, open, func() {
		selected := ui.NewMemo(func() time.Time { return civilDay(day.Get(), location) })
		buildCalendar(c, selected, limits, location, cfg.decoration, func(next time.Time) {
			value, ok := localDay(next, location)
			if !open.Peek() || ui.Untrack(isDisabled) || !ok || !limits.contains(next) {
				return
			}
			open.Set(false)
			if next.Equal(civilDay(day.Peek(), location)) {
				return
			}
			day.Set(value)
			trigger.SetChanged()
			if cfg.onChange != nil {
				cfg.onChange(value)
			}
		})
	}, cfg.popover, cfg.panelSurface, popover.PopupMotion(cfg.popupMotion), popover.Width(width), popover.Padding(10), popover.OnDismiss(func() { trigger.Focus() }))
	return picker
}

func formatDate(c *ui.Context, day time.Time, skeleton string) string {
	return i18n.FormatDate(c.Locale(), day, i18n.DateOptions{Skeleton: skeleton})
}
