package main

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func TestDataBrowserDateFilterWorkflow(t *testing.T) {
	app := newDemo()
	app.page.Set(pageDataBrowser)
	app.backdrop.Set(backdropGrid)
	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en-US")
	tt.Resize(float32(minWidth), float32(minHeight))
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	choose := func(day time.Time) {
		t.Helper()
		click(i18n.FormatDate("en-US", day, i18n.DateOptions{Skeleton: "yMMMMd"}))
	}
	openPicker := func(name string) {
		t.Helper()
		picker, ok := tt.AccessByRole(ui.RolePopUpButton, name)
		if !ok {
			t.Fatalf("missing date picker %q", name)
		}
		bounds := picker.Bounds
		tt.ClickAt(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2})
	}
	f := &app.dataBrowser.dates
	original := f.applied.Peek()
	start, end := sampleDay(time.February, 29), sampleDay(time.March, 2)
	const errorMessage = "Choose an end date on or after the start date."

	click("Filter by date")
	openPicker("Start date")
	choose(start)
	if f.draft().start != start || f.applied.Peek() != original || app.toasts.Len() != 0 {
		t.Fatal("day confirmation should update the filter draft only")
	}

	openPicker("End date")
	tt.Key(0, ui.KeyPageUp)
	choose(sampleDay(time.February, 28))
	click("Apply dates")
	endField, ok := tt.AccessByRole(ui.RolePopUpButton, "End date")
	if !f.open.Peek() || !ok || !endField.Invalid || !endField.Focused || !slices.Contains(endField.ErrorMessage, errorMessage) {
		t.Fatalf("invalid range should keep the dialog open and focus the end date, got %+v", endField)
	}

	openPicker("End date")
	tt.Key(0, ui.KeyPageDown)
	choose(end)
	openPicker("Start date")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEscape)
	if !f.open.Peek() || f.draft().start != start || !tt.Focused("Start date") {
		t.Fatal("first Escape should close only the calendar, restore trigger focus and preserve the field")
	}

	click("Apply dates")
	want := deploymentRange{start, end}
	if f.open.Peek() || f.applied.Peek() != want || f.cursor.Peek() != start || app.toasts.Len() != 1 || !tt.Focused("Filter by date") {
		t.Fatalf("apply should close, update once, clamp the cursor and restore focus: %+v", f)
	}
	visible := app.dataBrowser.visibleServices()
	if len(visible) != 5 || serviceIndex(visible, "svc-api-west") >= 0 || serviceIndex(visible, "svc-api-east") < 0 {
		t.Fatalf("applied range did not filter the service rows: %v", visible)
	}
	labels, counts := deploymentSeries(f.applied.Peek(), visible)
	if !slices.Equal(labels, []string{"Feb 29", "Mar 1", "Mar 2"}) || !slices.Equal(counts, []float64{2, 1, 2}) {
		t.Fatalf("chart data did not follow the applied inclusive range: %v %v", labels, counts)
	}
	timeline, ok := tt.AccessByRole(ui.RoleSlider, "Deployment timeline")
	if !ok || timeline.Max != 2 || timeline.Now != 0 {
		t.Fatalf("timeline did not use the updated range: %+v", timeline)
	}
	tt.Scroll(ui.Point{X: 380, Y: 510}, 0, 1100)
	chart, ok := tt.AccessNamed("Deployments trend")
	if !ok {
		t.Fatal("missing chart after filtering")
	}
	tt.MoveTo(ui.Point{X: chart.Bounds.X + chart.Bounds.W/2, Y: chart.Bounds.Y + chart.Bounds.H/2})
	if f.applied.Peek() != want || app.toasts.Len() != 1 {
		t.Fatal("hovering the chart committed a change")
	}
	click("Deployment timeline")
	tt.Key(0, ui.KeyEnd)
	if f.cursor.Peek() != end || f.applied.Peek() != want || f.draft() != want || app.toasts.Len() != 1 {
		t.Fatal("timeline should only move the cursor")
	}

	tt.Scroll(ui.Point{X: 380, Y: 240}, 0, -1100)
	click("Filter by date")
	openPicker("End date")
	choose(sampleDay(time.March, 3))
	tt.Key(0, ui.KeyEscape)
	if f.open.Peek() || f.applied.Peek() != want || f.draft() != want || app.toasts.Len() != 1 {
		t.Fatal("outer Escape applied the discarded draft")
	}
	click("Filter by date")
	if f.draft() != want {
		t.Fatal("reopening did not restore the last applied range")
	}
	click("Apply dates")
	if app.toasts.Len() != 1 {
		t.Fatal("applying an unchanged range notified again")
	}
}

func TestDeploymentRangeCoversLocalDSTDays(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		month time.Month
		day   int
		hours time.Duration
	}{
		{time.March, 10, 23 * time.Hour},
		{time.November, 3, 25 * time.Hour},
	} {
		start := time.Date(2024, tc.month, tc.day, 0, 0, 0, 0, loc)
		exclusiveEnd := start.AddDate(0, 0, 1)
		if exclusiveEnd.Sub(start) != tc.hours {
			t.Fatal("test did not cross the intended clock change")
		}
		r := deploymentRange{start, start}
		if !r.contains(start) || !r.contains(exclusiveEnd.Add(-time.Nanosecond)) || r.contains(exclusiveEnd) {
			t.Fatalf("range should include the whole local day %v", start)
		}
		labels, counts := deploymentSeries(deploymentRange{start, exclusiveEnd}, []serviceSample{{deployedAt: exclusiveEnd.Add(-time.Second)}})
		if len(labels) != 2 || counts[0] != 1 || !math.IsNaN(counts[1]) {
			t.Fatalf("series skipped or duplicated a local day: %v %v", labels, counts)
		}
	}
}
