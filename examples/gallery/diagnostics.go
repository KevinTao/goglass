package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/diagnostics"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/separator"
	"github.com/kevintao/goglass/components/sitecheck"
	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/theme"
)

type diagnosticsDemo struct {
	completed   int
	recheckAt   time.Time
	detailsOpen bool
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
	if d.recheckAt.IsZero() {
		return
	}
	if remaining := d.recheckAt.Sub(c.Now()); remaining > 0 {
		c.After(remaining)
		return
	}
	d.completed++
	d.recheckAt = time.Time{}
}

func (d *diagnosticsDemo) results() []diagnosticResult {
	return diagnosticSamples[d.completed%len(diagnosticSamples)][:]
}

func (app *demo) siteCheckFace() sitecheck.Option {
	switch app.skin {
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
	sites := d.results()
	checkedAt := time.Time{}.Add(14*time.Hour + 2*time.Minute + time.Duration(d.completed)*time.Minute)
	checked := "Checked at " + checkedAt.Format("15:04")
	face := app.siteCheckFace()
	app.card(c,
		card.Title("Network diagnostics"),
		card.Action(func() {
			diagnostics.Refresh(c, app.buttonOptions(
				button.Loading(!d.recheckAt.IsZero()),
				button.OnClick(func() {
					d.recheckAt = c.Now().Add(diagnosticCheckDuration)
					c.After(diagnosticCheckDuration)
				}),
			)...)
		}),
		card.Content(func() {
			ui.Column(c).Gap(12).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(16).Children(func() {
					diagnostics.PublicIP(c, "203.0.113.93").Grow(1).Basis(0)
					separator.New(c, separator.Vertical(true), separator.Length(32))
					diagnostics.Location(c, "California, US").Grow(1).Basis(0)
				})
				separator.New(c)
				diagnostics.SiteChecks(c, "Site checks", checked, func() {
					// Wrap in pairs to keep two balanced rows at the minimum window width.
					ui.Row(c).FillWidth().Wrap().AlignItems(ui.Stretch).Gap(tileGap).Children(func() {
						for pair := range slices.Chunk(sites, 2) {
							ui.Row(c).Grow(1).MinWidth(2*tileWidth + tileGap).AlignItems(ui.Stretch).Gap(tileGap).Children(func() {
								for _, site := range pair {
									sitecheck.New(c, site.name, site.status, site.latency, face).Width(tileWidth).PaddingY(5).Grow(1)
								}
							})
						}
					})
				})
			})
		}),
		card.Footer(func() {
			ui.Spacer(c)
			// Keep 6 DIPs of the card footer's standard 16-DIP vertical padding.
			diagnostics.Details(c, "View diagnostic details",
				app.buttonOptions(button.OnClick(func() { d.detailsOpen = true }))...).MarginY(-10)
		}),
	).FillWidth().MaxWidth(4*tileWidth + 3*tileGap + 32)
	app.siteCheckDetails(c, checked, sites)
}

// siteCheckRows puts the same results in an app-defined, single-line layout.
func (app *demo) siteCheckRows(c *ui.Context, t theme.Theme) {
	face := app.siteCheckFace()
	ui.Column(c).FillWidth().MaxWidth(400).Gap(8).Children(func() {
		ui.Text(c, "Inline layout").FontSize(13).FontWeight(600).TextColor(t.Foreground)
		for _, site := range app.diagnostics.results() {
			row := ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(6, 10).Gap(8)
			sitecheck.ApplySurface(c, row, site.status, face).Children(func() {
				sitecheck.Dot(c, site.status)
				ui.Text(c, site.name).FontSize(13).FontWeight(600).TextColor(t.Foreground)
				ui.Spacer(c)
				sitecheck.Result(c, site.status, site.latency)
			})
		}
	})
}

func (app *demo) siteCheckDetails(c *ui.Context, checked string, sites []diagnosticResult) {
	dialog.New(c, &app.diagnostics.detailsOpen, append(app.dialogOptions(),
		dialog.Title("Diagnostic details"),
		dialog.Description(checked),
		dialog.Content(func() {
			columns := []table.Column{
				{Title: "Site"},
				{Title: "Status", Width: 104},
				{Title: "Latency", Width: 96, Align: ui.End},
			}
			rows := make([]table.Row, 0, len(sites))
			for _, site := range sites {
				latency := "—"
				if site.status == sitecheck.Normal || site.status == sitecheck.Slow {
					latency = fmt.Sprintf("%d ms", site.latency.Milliseconds())
				}
				rows = append(rows, table.Row{Cells: []string{site.name, site.status.String(), latency}})
			}
			table.New(c, columns, rows, table.Small(true), app.tableFace()).Label("Site check results")
		}),
	)...)
}
