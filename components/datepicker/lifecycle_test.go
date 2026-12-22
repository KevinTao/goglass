package datepicker_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/datepicker"
)

func TestDatePickerDisablesAndClearsUnmountedCalendar(t *testing.T) {
	value := ui.NewSignal(time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC))
	shown := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() {
		ui.Show(shown, func() {
			ui.DynamicOn(disabled.Get, func(v bool) { datepicker.New(value, datepicker.Name("Report date"), datepicker.Disabled(v)) })
		})
	}, 410, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en-US")
	open := func() {
		t.Helper()
		if err := tt.Click("Report date"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("February 2024") {
			t.Fatalf("calendar did not open %v", tt.Texts())
		}
	}
	open()
	disabled.Set(true)
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Report date")
	if !ok || !trigger.Disabled || tt.HasText("February 2024") {
		t.Fatal("disabling the trigger should dismiss its calendar")
	}
	disabled.Set(false)
	tt.Frame()
	open()
	shown.Set(false)
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	if tt.HasText("February 2024") {
		t.Fatal("remount restored a transient calendar")
	}
	open()
}
