package main

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/datepicker"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/form"
	"github.com/kevintao/goglass/components/linechart"
	"github.com/kevintao/goglass/components/timebar"
	"github.com/kevintao/goglass/theme"
)

type deploymentRange struct{ start, end time.Time }

func (r deploymentRange) contains(instant time.Time) bool {
	// Use the next local midnight as the exclusive end, including on
	// calendar days of 23 or 25 hours.
	return !instant.Before(r.start) && instant.Before(r.end.AddDate(0, 0, 1))
}

func (r deploymentRange) clamp(day time.Time) time.Time {
	if day.Before(r.start) {
		return r.start
	}
	if day.After(r.end) {
		return r.end
	}
	return day
}

func (r deploymentRange) label() string {
	return r.start.Format(time.DateOnly) + " to " + r.end.Format(time.DateOnly)
}

type deploymentFilter struct {
	applied, draft deploymentRange
	cursor         time.Time
	open           bool
	validate       bool
	focusEnd       bool
}

func sampleDay(month time.Month, day int) time.Time {
	return time.Date(2024, month, day, 0, 0, 0, 0, time.UTC)
}

func sampleDeployment(month time.Month, day int) time.Time {
	return sampleDay(month, day).Add(23*time.Hour + 30*time.Minute)
}

func newDeploymentFilter() deploymentFilter {
	start, end := sampleDay(time.February, 26), sampleDay(time.March, 12)
	return deploymentFilter{applied: deploymentRange{start, end}, cursor: start}
}

func (f *deploymentFilter) begin() {
	f.draft, f.open = f.applied, true
	f.validate, f.focusEnd = false, false
}

func (f *deploymentFilter) endError() string {
	if f.draft.end.Before(f.draft.start) {
		return "Choose an end date on or after the start date."
	}
	return ""
}

func (f *deploymentFilter) apply() bool {
	if f.endError() != "" {
		f.validate, f.focusEnd = true, true
		return false
	}
	f.open = false
	if f.draft == f.applied {
		return false
	}
	f.applied = f.draft
	f.cursor = f.applied.clamp(f.cursor)
	return true
}

func (app *demo) deploymentFilterDialog(c *ui.Context, trigger ui.Element, b *dataBrowserDemo) {
	f := &b.dates
	if !f.open {
		return
	}
	face := datepicker.Solid(true)
	switch app.skin {
	case skinLiquid:
		face = datepicker.Liquid(true)
	case skinLens:
		face = datepicker.Lens(true)
	}
	pickerOptions := []datepicker.Option{face, datepicker.Location(f.applied.start.Location()),
		datepicker.Min(sampleDay(time.February, 1)), datepicker.Max(sampleDay(time.March, 31))}
	dialog.New(c, &f.open, append(app.dialogOptions(),
		dialog.Title("Deployment dates"), dialog.Width(420),
		dialog.Content(func() {
			var endError string
			if f.validate {
				endError = f.endError()
			}
			fields := form.New(c, func(fields *form.Form) {
				fields.Field("Start date", func() ui.Element {
					return datepicker.New(c, &f.draft.start, pickerOptions...).Element
				}, form.ID("start"))
				fields.Field("End date", func() ui.Element {
					return datepicker.New(c, &f.draft.end, pickerOptions...).Element
				}, form.ID("end"), form.Error(endError))
			}, form.Name("Deployment date range"))
			if f.focusEnd {
				fields.FocusFirstInvalid()
				f.focusEnd = false
			}
		}),
		dialog.Footer(func() {
			if app.button(c, "Cancel date filter", button.Secondary, button.SM).Clicked() {
				f.open = false
			}
			if app.button(c, "Apply dates", button.Primary, button.SM).Clicked() {
				if f.apply() {
					if serviceIndex(b.visibleServices(), b.selectedID) < 0 {
						b.selectedID = ""
					}
					app.toasts.Success("Date filter applied", f.applied.label())
				}
				c.Invalidate()
			}
		}),
	)...)
	if !f.open {
		f.draft, f.validate, f.focusEnd = f.applied, false, false
		trigger.Focus()
	}
}

func deploymentSeries(r deploymentRange, services []serviceSample) (labels []string, counts []float64) {
	daily := make(map[time.Time]float64)
	loc := r.start.Location()
	for _, service := range services {
		y, m, d := service.deployedAt.In(loc).Date()
		daily[time.Date(y, m, d, 0, 0, 0, 0, loc)]++
	}
	for day := r.start; !day.After(r.end); day = day.AddDate(0, 0, 1) {
		labels = append(labels, day.Format("Jan 2"))
		value := math.NaN()
		if count, ok := daily[day]; ok {
			value = count
		}
		counts = append(counts, value)
	}
	return labels, counts
}

func (app *demo) deploymentTrend(c *ui.Context, t theme.Theme, services []serviceSample) {
	f := &app.dataBrowser.dates
	labels, counts := deploymentSeries(f.applied, services)
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
		ui.Text(c, "Deployments by day").Role(ui.RoleHeading).FontSize(14).FontWeight(600).TextColor(t.Foreground)
		ui.Text(c, f.applied.label()).FontSize(12).TextColor(t.MutedText)
		linechart.New(c, []linechart.Series{{Name: "Deployments", Data: counts}}, app.lineChartFace(),
			linechart.Name("Deployments trend"), linechart.Small(true), linechart.Height(140),
			linechart.YMin(0), linechart.Labels(labels), linechart.ShowLegend(false), linechart.ShowPoints(true)).FillWidth()
		timebar.New(c, &f.cursor, timebar.Range{Start: f.applied.start, End: f.applied.end},
			append(app.timeBarOptions(), timebar.Bottom, timebar.Label("Deployment timeline"))...).FillWidth()
		ui.Text(c, "Timeline date: "+f.cursor.Format(time.DateOnly)).FontSize(12).TextColor(t.MutedText)
	})
}
