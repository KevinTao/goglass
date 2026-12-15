package datepicker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/datepicker"
)

func TestDatePickerDisablesAndClearsUnmountedCalendar(t *testing.T) {
	value := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)
	shown, disabled := true, false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		if shown {
			datepicker.New(c, &value, datepicker.Name("Report date"), datepicker.Disabled(disabled))
		}
	}, 410, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en-US")
	open := func() {
		t.Helper()
		if err := tt.Click("Report date"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("February 2024") {
			t.Fatal("calendar did not open")
		}
	}
	open()
	disabled = true
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Report date")
	if !ok || !trigger.Disabled || tt.HasText("February 2024") {
		t.Fatal("disabling the trigger should dismiss its calendar")
	}
	disabled = false
	tt.Frame()
	open()
	shown = false
	tt.Frame()
	shown = true
	tt.Frame()
	if tt.HasText("February 2024") {
		t.Fatal("remount restored a transient calendar")
	}
	open()
}
