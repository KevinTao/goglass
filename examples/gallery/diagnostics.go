package main

import (
	"fmt"
	"slices"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/diagnostics"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/separator"
	"github.com/kevintao/goglass/components/sitecheck"
	"github.com/kevintao/goglass/components/table"
)

type diagnosticsDemo struct {
	completed             *ui.Signal[int]
	checking, detailsOpen *ui.Signal[bool]
}

type diagnosticResult struct {
	name    string
	status  sitecheck.Status
	latency time.Duration
}

var diagnosticSamples = [...][4]diagnosticResult{
	{
		{"GitHub", sitecheck.Slow, 1736 * time.Millisecond},
		{"Google", sitecheck.Normal, 846 * time.Millisecond},
		{"YouTube", sitecheck.Normal, 677 * time.Millisecond},
		{"Netflix", sitecheck.Timeout, 0},
	},
	{
		{"GitHub", sitecheck.Normal, 692 * time.Millisecond},
		{"Google", sitecheck.Slow, 1490 * time.Millisecond},
		{"YouTube", sitecheck.Timeout, 0},
		{"Netflix", sitecheck.Normal, 512 * time.Millisecond},
	},
}

const diagnosticCheckDuration = 500 * time.Millisecond

func (d *diagnosticsDemo) update(c *ui.Context) {
	if d.completed == nil {
		d.completed = ui.NewSignal(0)
		d.checking = ui.NewSignal(false)
		d.detailsOpen = ui.NewSignal(false)
	}
}

func (d *diagnosticsDemo) refresh(c *ui.Context) {
	if d.checking.Peek() {
		return
	}
	d.checking.Set(true)
	c.After(diagnosticCheckDuration, func() {
		d.checking.Set(false)
		d.completed.Set(d.completed.Peek() + 1)
	})
}

func (d *diagnosticsDemo) results() []diagnosticResult {
	return diagnosticSamples[d.completed.Peek()%len(diagnosticSamples)][:]
}

func (app *demo) siteCheckFace() sitecheck.Option {
	switch app.skin.Peek() {
	case skinLiquid:
		return sitecheck.Liquid(true)
	case skinLens:
		return sitecheck.Lens(true)
	default:
		return sitecheck.Solid(true)
	}
}

// siteCheckCard shows the last completed check while a new check is running.
func (app *demo) siteCheckCard(c *ui.Context) {
	const tileWidth, tileGap = 134, 8
	d := &app.diagnostics
	ui.DynamicOn(d.completed.Get, func(completed int) {
		sites := d.results()
		checkedAt := time.Time{}.Add(14*time.Hour + 2*time.Minute + time.Duration(completed)*time.Minute)
		checked := "Checked at " + checkedAt.Format("15:04")
		face := app.siteCheckFace()
		app.card(c,
			card.Title("Network diagnostics"),
			card.Action(func() {
				diagnostics.Refresh(app.buttonOptions(
					button.Loading(d.checking),
					button.OnClick(func() { d.refresh(c) }),
				)...)
			}),
			card.Content(func() {
				ui.Column().Style(sty.Gap(12)).Children(func() {
					ui.Row().Style(sty.Align(sty.Center), sty.Gap(16)).Children(func() {
						diagnostics.PublicIP("203.0.113.93").Style(sty.Grow(1), sty.Basis(0))
						separator.New(separator.Vertical(true), separator.Length(32))
						diagnostics.Location("California, US").Style(sty.Grow(1), sty.Basis(0))
					})
					separator.New()
					diagnostics.SiteChecks("Site checks", checked, func() {
						// Wrap in pairs to keep two balanced rows at the minimum window width.
						ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Align(sty.Stretch), sty.Gap(tileGap)).Children(func() {
							for pair := range slices.Chunk(sites, 2) {
								ui.Row().Style(sty.Grow(1), sty.MinWidth(2*tileWidth+tileGap), sty.Align(sty.Stretch), sty.Gap(tileGap)).Children(func() {
									for _, site := range pair {
										sitecheck.New(site.name, site.status, site.latency, face).Style(sty.Width(tileWidth), sty.PaddingY(5), sty.Grow(1))
									}
								})
							}
						})
					})
				})
			}),
			card.Footer(func() {
				ui.Spacer()
				// Keep 6 DIPs of the card footer's standard 16-DIP vertical padding.
				diagnostics.Details("View diagnostic details",
					app.buttonOptions(button.OnClick(func() { d.detailsOpen.Set(true) }))...).Style(sty.MarginY(-10))
			}),
		).Style(sty.Width(sty.Fill), sty.MaxWidth(4*tileWidth+3*tileGap+32))
		app.siteCheckDetails(c, checked, sites)
	})
}

// siteCheckRows puts the same results in an app-defined, single-line layout.
func (app *demo) siteCheckRows(c *ui.Context) {
	face := app.siteCheckFace()
	ui.Column().Style(sty.Width(sty.Fill), sty.MaxWidth(400), sty.Gap(8)).Children(func() {
		ui.Text("Inline layout").Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
		ui.DynamicOn(app.diagnostics.completed.Get, func(_ int) {
			for _, site := range app.diagnostics.results() {
				row := ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Padding(6, 10), sty.Gap(8))
				sitecheck.ApplySurface(row, site.status, face).Children(func() {
					sitecheck.Dot(site.status)
					ui.Text(site.name).Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
					ui.Spacer()
					sitecheck.Result(site.status, site.latency)
				})
			}
		})
	})
}

func (app *demo) siteCheckDetails(c *ui.Context, checked string, sites []diagnosticResult) {
	dialog.New(app.diagnostics.detailsOpen, append(app.dialogOptions(),
		dialog.Title("Diagnostic details"),
		dialog.Description(checked),
		dialog.Content(func() {
			columns := []table.Column{
				{Title: "Site"},
				{Title: "Status", Width: 104},
				{Title: "Latency", Width: 96, Align: sty.End},
			}
			rows := make([]table.Row, 0, len(sites))
			for _, site := range sites {
				latency := "—"
				if site.status == sitecheck.Normal || site.status == sitecheck.Slow {
					latency = fmt.Sprintf("%d ms", site.latency.Milliseconds())
				}
				rows = append(rows, table.Row{Cells: []string{site.name, site.status.String(), latency}})
			}
			table.New(columns, rows, table.Small(true), app.tableFace()).Label("Site check results")
		}),
	)...)
}
