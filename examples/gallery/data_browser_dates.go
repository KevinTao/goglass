package main

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/datepicker"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/form"
	"github.com/kevintao/goglass/components/linechart"
	"github.com/kevintao/goglass/components/timebar"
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
	applied            *ui.Signal[deploymentRange]
	start, end, cursor *ui.Signal[time.Time]
	open, validate     *ui.Signal[bool]
}

func (f *deploymentFilter) draft() deploymentRange {
	return deploymentRange{f.start.Get(), f.end.Get()}
}
func (f *deploymentFilter) reset() {
	applied := f.applied.Peek()
	f.start.Set(applied.start)
	f.end.Set(applied.end)
	f.validate.Set(false)
}

func sampleDay(month time.Month, day int) time.Time {
	return time.Date(2024, month, day, 0, 0, 0, 0, time.UTC)
}

func sampleDeployment(month time.Month, day int) time.Time {
	return sampleDay(month, day).Add(23*time.Hour + 30*time.Minute)
}

func newDeploymentFilter() deploymentFilter {
	start, end := sampleDay(time.February, 26), sampleDay(time.March, 12)
	return deploymentFilter{
		applied: ui.NewSignal(deploymentRange{start, end}),
		cursor:  ui.NewSignal(start), start: ui.NewSignal(start), end: ui.NewSignal(end),
		open: ui.NewSignal(false), validate: ui.NewSignal(false),
	}
}

func (f *deploymentFilter) begin() { f.reset(); f.open.Set(true) }
func (f *deploymentFilter) endError() string {
	if f.end.Get().Before(f.start.Get()) {
		return "Choose an end date on or after the start date."
	}
	return ""
}
func (f *deploymentFilter) apply() bool {
	if f.endError() != "" {
		f.validate.Set(true)
		return false
	}
	next := f.draft()
	f.open.Set(false)
	if next == f.applied.Peek() {
		return false
	}
	f.applied.Set(next)
	f.cursor.Set(next.clamp(f.cursor.Peek()))
	return true
}
func (app *demo) deploymentFilterDialog(c *ui.Context, trigger ui.Element, b *dataBrowserDemo) {
	f := &b.dates
	var fields form.Form
	face := datepicker.Solid(true)
	switch app.skin.Peek() {
	case skinLiquid:
		face = datepicker.Liquid(true)
	case skinLens:
		face = datepicker.Lens(true)
	}
	pickerOptions := []datepicker.Option{face, datepicker.Location(f.applied.Peek().start.Location()),
		datepicker.Min(sampleDay(time.February, 1)), datepicker.Max(sampleDay(time.March, 31))}
	dialog.New(f.open, append(app.dialogOptions(),
		dialog.Title("Deployment dates"), dialog.Width(420),
		dialog.Content(func() {
			endError := func() string {
				if f.validate.Get() {
					return f.endError()
				}
				return ""
			}
			fields = form.New(func(fields *form.Form) {
				fields.Field("Start date", func() ui.Element {
					return datepicker.New(f.start, pickerOptions...).Element
				}, form.ID("start"))
				fields.Field("End date", func() ui.Element {
					return datepicker.New(f.end, pickerOptions...).Element
				}, form.ID("end"), form.Error(endError))
			}, form.Name("Deployment date range"))
		}),
		dialog.Footer(func() {
			app.button(c, "Cancel date filter", button.Secondary, button.SM).OnClick(func() { f.open.Set(false) })
			app.button(c, "Apply dates", button.Primary, button.SM).OnClick(func() {
				if f.apply() {
					if serviceIndex(b.visibleServices(), b.selectedID.Peek()) < 0 {
						b.selectedID.Set("")
					}
					app.toasts.Success("Date filter applied", f.applied.Peek().label())
				} else if f.open.Peek() {
					fields.FocusFirstInvalid()
				}
			})
		}),
	)...)
	ui.Watch(f.open.Get, func(open, wasOpen bool) {
		if !open && wasOpen {
			f.reset()
			trigger.Focus()
		}
	})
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

func (app *demo) deploymentTrend(c *ui.Context, services []serviceSample) {
	f := &app.dataBrowser.dates
	applied := f.applied.Get()
	labels, counts := deploymentSeries(applied, services)
	ui.Column().Style(sty.Width(sty.Fill), sty.MinWidth(0), sty.Gap(8)).Children(func() {
		ui.Text("Deployments by day").Role(ui.RoleHeading).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
		ui.Text(applied.label()).Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
		linechart.New([]linechart.Series{{Name: "Deployments", Data: counts}}, app.lineChartFace(),
			linechart.Name("Deployments trend"), linechart.Small(true), linechart.Height(140),
			linechart.YMin(0), linechart.Labels(labels), linechart.ShowLegend(false), linechart.ShowPoints(true)).Style(sty.Width(sty.Fill))
		timebar.New(f.cursor, timebar.Range{Start: applied.start, End: applied.end},
			append(app.timeBarOptions(), timebar.Bottom, timebar.Label("Deployment timeline"))...).Style(sty.Width(sty.Fill))
		ui.Text(func() string { return "Timeline date: " + f.cursor.Get().Format(time.DateOnly) }).Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
	})
}
