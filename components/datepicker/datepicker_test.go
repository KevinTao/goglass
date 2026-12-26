package datepicker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/datepicker"
)

func dayLabel(day time.Time) string {
	return i18n.FormatDate("en-US", day, i18n.DateOptions{Skeleton: "yMMMMd"})
}

func TestDatePickerBoundsKeyboardAndCommit(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	day := func(month time.Month, d int) time.Time { return time.Date(2024, month, d, 0, 0, 0, 0, loc) }
	start, last := day(time.January, 31), day(time.March, 2)
	value := ui.NewSignal(start)
	var changes []time.Time
	tt := ui.NewTesterWith(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			datepicker.New(value, datepicker.Name("Report date"), datepicker.Location(loc),
				datepicker.Min(day(time.January, 29)), datepicker.Max(last),
				datepicker.OnChange(func(chosen time.Time) { changes = append(changes, chosen) }))
		})
	}, 410, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en-US")
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Report date")
	blocked, ok := tt.AccessByRole(ui.RoleButton, dayLabel(day(time.January, 28)))
	if !ok || !blocked.Disabled {
		t.Fatal("day below the lower bound should be disabled")
	}
	tt.ClickAt(ui.Point{X: blocked.Bounds.X + blocked.Bounds.W/2, Y: blocked.Bounds.Y + blocked.Bounds.H/2})
	if value.Peek() != start || len(changes) != 0 {
		t.Fatal("click on an out-of-range day committed a value")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != day(time.January, 29) || len(changes) != 1 {
		t.Fatalf("keyboard must stop at inclusive lower bound, got %v and %d changes", value.Peek(), len(changes))
	}

	click("Report date")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Report date") || value.Peek() != day(time.January, 29) || len(changes) != 1 {
		t.Fatal("Escape should close, restore focus and preserve the committed day")
	}
	click("Report date")
	tt.Key(0, ui.KeyPageDown)
	if value.Peek() != day(time.January, 29) || len(changes) != 1 {
		t.Fatal("browsing a different month committed the preview")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != day(time.February, 29) || len(changes) != 2 {
		t.Fatalf("expected leap day after confirmation, got %v and %d changes", value.Peek(), len(changes))
	}

	click("Report date")
	click("Next month")
	afterLimit, ok := tt.AccessByRole(ui.RoleButton, dayLabel(day(time.March, 3)))
	if !ok || !afterLimit.Disabled {
		t.Fatal("day above the upper bound should be disabled")
	}
	click(dayLabel(last))
	if value.Peek() != last || len(changes) != 3 || value.Peek().Location() != loc {
		t.Fatalf("wanted upper bound in the configured location, got %v and %d changes", value.Peek(), len(changes))
	}
	click("Report date")
	tt.Key(0, ui.KeyEnter)
	if len(changes) != 3 || !tt.Focused("Report date") {
		t.Fatal("confirming same day should close without notifying again")
	}
}

func TestDatePickerBoundsUseConfiguredLocation(t *testing.T) {
	loc := time.FixedZone("west of UTC", -8*60*60)
	// These instants are both still March 1 at the picker's location.
	bound := time.Date(2024, time.March, 2, 1, 0, 0, 0, time.UTC)
	value := ui.NewSignal(time.Time{})
	tt := ui.NewTesterWith(func() {
		datepicker.New(value, datepicker.Name("Report date"), datepicker.Location(loc), datepicker.Min(bound), datepicker.Max(bound))
	}, 410, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en-US")
	if !value.Peek().IsZero() {
		t.Fatal("building an empty picker wrote a default date")
	}
	if err := tt.Click("Report date"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	want := time.Date(2024, time.March, 1, 0, 0, 0, 0, loc)
	if value.Peek() != want {
		t.Fatalf("selected %v, want %v", value.Peek(), want)
	}
}

func TestDisableOpenPickerBlocksCommit(t *testing.T) {
	start := time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC)
	value := ui.NewSignal(start)
	off := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() { datepicker.New(value, datepicker.Name("Date"), datepicker.Disabled(off)) }, 410, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	defer tt.Close()
	tt.SetLocale("en-US")
	if err := tt.Click("Date"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Next month"); !ok {
		t.Fatal("calendar not open")
	}
	off.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Next month"); ok {
		t.Fatal("calendar still open")
	}
	if value.Peek() != start {
		t.Fatalf("disabled picker changed date to %v", value.Peek())
	}
}

func TestExternalDateWhileOpen(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2025, 1, d, 0, 0, 0, 0, time.UTC) }
	v := ui.NewSignal(day(1))
	tt := ui.NewTesterWith(func() { datepicker.New(v, datepicker.Name("Date")) }, 410, 430, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.SetLocale("en-US")
	if err := tt.Click("Date"); err != nil {
		t.Fatal(err)
	}
	v.Set(day(2))
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleButton, dayLabel(day(1)))
	if !ok {
		t.Fatal("missing date")
	}
	if a.Checked {
		t.Error("old day still checked")
	}
	if current, ok := tt.AccessByRole(ui.RoleButton, dayLabel(day(2))); !ok || !current.Checked {
		t.Error("new day not checked")
	}
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != day(2) {
		t.Errorf("new date overwritten: %v", v.Peek())
	}
}
