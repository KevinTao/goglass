package datepicker_test

import (
	"strings"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/datepicker"
	"github.com/kevintao/goglass/theme"
)

func TestDayDecoration(t *testing.T) {
	loc := time.FixedZone("east", 8*3600)
	day := func(d int) time.Time { return time.Date(2024, 2, d, 0, 0, 0, 0, loc) }
	value := ui.NewSignal(day(28))
	sub := ui.NewSignal("12张")
	states := map[int]datepicker.DayState{}
	changes := 0
	skin := ui.NewSignal(theme.SkinSolid)
	tt := ui.NewTesterWith(func() {
		datepicker.New(value, datepicker.Location(loc), datepicker.Min(day(2)), datepicker.Max(day(30)), datepicker.Skin(skin),
			datepicker.OnChange(func(time.Time) { changes++ }),
			datepicker.DayDecoration(func(s datepicker.DayState) datepicker.DayMeta {
				if s.Date.Location() != loc {
					t.Fatal("wrong zone", s)
				}
				states[s.Date.YearDay()] = s
				if s.Date.Equal(day(29)) {
					return datepicker.DayMeta{Subtitle: sub.Get(), Indicator: true, Tint: sty.Hex("#7EBD9C"), Tooltip: "Leap day", Description: "Archive · " + sub.Get()}
				}
				if s.Date.Equal(day(1)) {
					return datepicker.DayMeta{Subtitle: "Old", Indicator: true}
				}
				return datepicker.DayMeta{}
			}))
	}, 410, 480, ui.TesterOptions{Now: day(28).Add(time.Hour), ReduceMotion: true})
	defer tt.Close()
	tt.SetLocale("en-US")
	if err := tt.Click("Date"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	state := states[day(28).YearDay()]
	if !state.Selected || !state.Current || !state.Today || !state.InMonth || !states[day(1).YearDay()].Disabled || states[day(30).YearDay()].InMonth {
		t.Fatal(state, len(states))
	}
	info := func(d int) ui.AccessInfo {
		t.Helper()
		n, ok := tt.AccessByRole(ui.RoleButton, dayLabel(day(d)))
		if !ok {
			t.Fatal(day(d), tt.Texts())
		}
		return n
	}
	if !tt.HasText("12张") || !strings.Contains(info(29).Description, "Archive · 12张") || !strings.Contains(info(29).Description, "Leap day") || !info(1).Disabled || info(1).Description != "Old" || info(27).Description != "" {
		t.Fatal(info(29), info(1), tt.Texts())
	}
	tt.ClickAt(info(1).Bounds.Center())
	tt.Key(0, ui.KeyRight)
	if changes != 0 || !states[day(29).YearDay()].Current || states[day(29).YearDay()].Selected {
		t.Fatal(changes, states[day(29).YearDay()])
	}
	sub.Set("24张")
	skin.Set(theme.SkinLiquid)
	tt.Frame()
	if !tt.HasText("24张") || tt.HasText("12张") {
		t.Fatal(tt.Texts())
	}
	tt.Resize(210, 480)
	skin.Set(theme.SkinLens)
	tt.SetScale(2)
	tt.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true, ReduceTransparency: true})
	tt.Frame()
	tt.Frame()
	if tt.HasText("24张") || !strings.Contains(info(29).Description, "Archive · 24张") || tt.Image() == nil {
		t.Fatal("narrow", info(29), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != day(29) || changes != 1 || !tt.Focused("Date") {
		t.Fatal(value.Peek(), changes, tt.Focused("Date"))
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestDecorationZoneAndMonth(t *testing.T) {
	instant := time.Date(2024, 3, 1, 1, 0, 0, 0, time.UTC)
	zone := ui.NewSignal(time.FixedZone("west", -8*3600))
	value := ui.NewSignal(instant)
	var selected datepicker.DayState
	calls := 0
	tt := ui.NewTesterWith(func() {
		ui.DynamicOn(zone.Get, func(loc *time.Location) {
			datepicker.New(value, datepicker.Location(loc), datepicker.DayDecoration(func(s datepicker.DayState) datepicker.DayMeta {
				calls++
				if s.Selected {
					selected = s
				}
				return datepicker.DayMeta{}
			}))
		})
	}, 420, 480, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.SetLocale("en-US")
	for _, loc := range []*time.Location{zone.Peek(), time.UTC} {
		value.Set(instant)
		zone.Set(loc)
		tt.Frame()
		if err := tt.Click("Date"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if selected.Date.Location() != loc || selected.Date.Day() != instant.In(loc).Day() {
			t.Fatal(selected)
		}
		tt.Key(0, ui.KeyPageDown)
		tt.Key(0, ui.KeyEscape)
		if value.Peek() != instant {
			t.Fatal("preview committed")
		}
		before := calls
		value.Set(instant.Add(time.Hour))
		tt.Frame()
		if calls != before {
			t.Fatal("metadata survived close")
		}
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

type calendarPaints struct{ panel bool }

func (m *calendarPaints) PaintMaterial(_ *ui.Painter, r ui.Rect, _ [4]float32) {
	if r.H > 200 {
		m.panel = true
	}
}

func TestDayDecorationSurface(t *testing.T) {
	day := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)
	mode := ui.NewSignal(theme.SurfaceGlass)
	m := new(calendarPaints)
	const description = "闰日归档 · 18 photographs from the winter collection"
	tt := ui.NewTesterWith(func() {
		datepicker.New(ui.NewSignal(day), datepicker.LiquidWith(m), datepicker.Surface(mode),
			datepicker.DayDecoration(func(s datepicker.DayState) datepicker.DayMeta {
				if s.Selected {
					return datepicker.DayMeta{Subtitle: "18", Description: description}
				}
				return datepicker.DayMeta{}
			}))
	}, 420, 480, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.SetLocale("en-US")
	if err := tt.Click("Date"); err != nil {
		t.Fatal(err)
	}
	for _, next := range []theme.SurfaceMode{theme.SurfaceGlass, theme.SurfaceFlat, theme.SurfaceAuto} {
		mode.Set(next)
		tt.Frame()
		n, ok := tt.AccessByRole(ui.RoleButton, dayLabel(day))
		if !ok || !n.Checked || n.Description != description || m.panel != (next != theme.SurfaceFlat) {
			t.Fatalf("mode %v, panel %t, day %+v", next, m.panel, n)
		}
		m.panel = false
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
