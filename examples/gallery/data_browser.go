package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/contextmenu"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/drawer"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/components/menu"
	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/components/toolbar"
	"github.com/kevintao/goglass/theme"
)

type serviceSample struct {
	id, name, region, status string
	deployedAt               time.Time
}

func (s serviceSample) label() string {
	return s.name + " in " + s.region
}

const (
	scrollEdgeNone = iota
	scrollEdgeBackdrop
	scrollEdgeFade
)

var scrollEdgeNames = []string{"No edge", "Backdrop", "Edge fade"}

type dataBrowserDemo struct {
	services   []serviceSample
	query      string
	sortCol    int
	sortAsc    bool
	scrollEdge int
	dates      deploymentFilter

	selectedID, detailID, removeID string
	detailsOpen, confirmOpen       bool

	focusID      string
	restoreFocus bool
}

func newDataBrowserDemo() dataBrowserDemo {
	return dataBrowserDemo{
		sortCol: -1,
		sortAsc: true,
		dates:   newDeploymentFilter(),
		services: []serviceSample{
			{"svc-api-west", "api-gateway", "us-west-2", "Healthy", sampleDeployment(time.February, 27)},
			{"svc-api-eu", "api-gateway", "eu-central-1", "Degraded", sampleDeployment(time.February, 29)},
			{"svc-api-east", "api-gateway", "us-east-1", "Healthy", sampleDeployment(time.March, 2)},
			{"svc-auth", "auth-service", "eu-central-1", "Healthy", sampleDeployment(time.February, 28)},
			{"svc-billing", "billing-worker", "us-east-1", "Degraded", sampleDeployment(time.February, 29)},
			{"svc-edge", "edge-cache", "eu-west-1", "Maintenance", sampleDeployment(time.March, 1)},
			{"svc-logs", "log-ingest", "us-west-2", "Healthy", sampleDeployment(time.March, 2)},
			{"svc-mail", "mail-relay", "eu-west-1", "Healthy", sampleDeployment(time.March, 5)},
			{"svc-search", "search-index", "ap-northeast-1", "Healthy", sampleDeployment(time.March, 10)},
			{"svc-sync", "sync-worker", "ap-northeast-1", "Healthy", sampleDeployment(time.March, 12)},
		},
	}
}

func serviceIndex(services []serviceSample, id string) int {
	return slices.IndexFunc(services, func(s serviceSample) bool { return s.id == id })
}

func (b *dataBrowserDemo) visibleServices() []serviceSample {
	query := strings.ToLower(strings.TrimSpace(b.query))
	visible := make([]serviceSample, 0, len(b.services))
	for _, s := range b.services {
		if b.dates.applied.contains(s.deployedAt) && strings.Contains(strings.ToLower(s.name), query) {
			visible = append(visible, s)
		}
	}
	if b.sortCol >= 0 {
		slices.SortStableFunc(visible, func(a, c serviceSample) int {
			if !b.sortAsc {
				a, c = c, a
			}
			if b.sortCol == 1 {
				return strings.Compare(a.region, c.region)
			}
			return strings.Compare(a.name, c.name)
		})
	}
	return visible
}

func (b *dataBrowserDemo) showDetails(id string) {
	if serviceIndex(b.services, id) >= 0 {
		b.selectedID, b.detailID, b.detailsOpen = id, id, true
	}
}

func (b *dataBrowserDemo) requestRemoval(id string) {
	if serviceIndex(b.services, id) >= 0 {
		b.selectedID, b.removeID, b.confirmOpen = id, id, true
	}
}

func (b *dataBrowserDemo) confirmRemoval(id string) (serviceSample, bool) {
	index := serviceIndex(b.services, id)
	b.confirmOpen = false
	if index < 0 {
		return serviceSample{}, false
	}

	visible := b.visibleServices()
	pos := serviceIndex(visible, id)
	var nextID string
	switch {
	case pos >= 0 && pos+1 < len(visible):
		nextID = visible[pos+1].id
	case pos > 0:
		nextID = visible[pos-1].id
	case pos < 0 && len(visible) != 0:
		nextID = visible[0].id
	}

	removed := b.services[index]
	b.services = slices.Delete(b.services, index, index+1)
	if b.detailID == id {
		b.detailsOpen = false
	}
	b.selectedID, b.focusID, b.restoreFocus = nextID, nextID, true
	return removed, true
}

func (app *demo) dataBrowserPage(c *ui.Context, t theme.Theme) {
	b := &app.dataBrowser
	var search input.Input
	var visible []serviceSample
	var dateTrigger ui.Element
	ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "Scroll edge").FontSize(12).TextColor(app.note(t)).SingleLine()
		app.switcher(c, scrollEdgeNames, b.scrollEdge, func(i int) { b.scrollEdge = i })
		dateTrigger = app.button(c, "Filter by date", button.Outline, button.SM).Element
		if dateTrigger.Clicked() {
			b.dates.begin()
		}
	})
	bar := ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center)
	if b.scrollEdge == scrollEdgeBackdrop {
		bar.Padding(6, 10).Radius(12)
		if c.Preferences().ReduceTransparency {
			bar.Background(t.Popover).Border(t.Hairline, t.Edge)
		} else {
			bar.Material(glass.Glass{Style: glass.Regular})
		}
	}
	bar.Children(func() {
		search = app.field(c, &b.query,
			input.Name("Search services"), input.Placeholder("Search by service name…"),
			input.Leading(iconSearch), input.Clearable(true), input.SM,
		)
		search.Width(260).MinWidth(150).Shrink(1)
		visible = b.visibleServices()
		selectedID := b.selectedID
		disabled := serviceIndex(visible, selectedID) < 0
		toolbar.New(c, []toolbar.Action{
			{ID: "details", Label: "View selected details", Disabled: disabled, OnClick: func() { b.showDetails(selectedID) }},
			{ID: "remove", Label: "Remove selected service", Disabled: disabled, OnClick: func() { b.requestRemoval(selectedID) }},
		}, toolbar.Name("Service actions"), toolbar.ButtonOptions(app.buttonOptions()...)).Grow(1)
	})
	selected := serviceIndex(visible, b.selectedID)

	rows := make([]table.Row, len(visible))
	for i, s := range visible {
		rows[i] = table.Row{ID: s.id, Cells: []string{s.name, s.region, ""}}
	}

	var focusTarget ui.Element
	columns := []table.Column{
		{Title: "Service", MinWidth: 110, Sortable: true, Render: func(c *ui.Context, i int) {
			app.dataBrowserCell(c, visible[i], visible[i].name, t.Foreground)
		}},
		{Title: "Region", Width: 136, MinWidth: 104, Sortable: true, Render: func(c *ui.Context, i int) {
			app.dataBrowserCell(c, visible[i], visible[i].region, t.MutedText)
		}},
		{Title: "Actions", Width: 92, Render: func(c *ui.Context, i int) {
			s := visible[i]
			// Keep open state with this keyed Table row, including after a sort.
			host := ui.Box(c).Shrink(0)
			open := ui.Local(host, "data-browser-actions", func() bool { return false })
			if open != nil && *open && !host.InView() {
				*open = false
			}
			host.Children(func() {
				actions := menu.New(c, "", []menu.Item{
					{Label: "View details", OnSelect: func() { b.showDetails(s.id) }},
					{Label: "Remove service", Destructive: true, OnSelect: func() { b.requestRemoval(s.id) }},
				}, append(app.menuOptions(), menu.SM, menu.Leading(iconMenu),
					menu.Name("Actions for "+s.label()), menu.Open(open))...)
				if b.restoreFocus && b.focusID == s.id {
					focusTarget = actions.Element
				}
			})
		}},
	}
	ui.Box(c).FillWidth().Children(func() {
		table.New(c, columns, rows, app.tableFace(), table.Selected(&selected),
			table.OnSelect(func(i int) { b.selectedID = visible[i].id }),
			table.SortBy(&b.sortCol, &b.sortAsc), table.Resizable(true),
			table.MaxHeight(300), table.FixedRowHeight(40), table.EmptyText("No matching services"))
		if b.scrollEdge == scrollEdgeFade {
			// Decorative soft scroll-edge fade placed over the top table border
			// with PassThrough so wheel scroll, header sort, column resize, and
			// first-row clicks remain unobstructed.
			ui.Box(c).Absolute().Left(0).Right(0).Top(0).Height(18).
				PassThrough().IgnoreInput(true).AccessHidden(true).
				Material(glass.ScrollEdge{Background: t.Background})
		}
	})

	app.deploymentTrend(c, t, visible)
	app.deploymentFilterDialog(c, dateTrigger, b)
	app.dataBrowserOverlays(c)
	if b.query != "" && search.Focused() && search.Shortcut(0, ui.KeyEscape) {
		b.query = ""
		c.Invalidate()
	}
	if b.restoreFocus && !b.detailsOpen && !b.confirmOpen {
		if focusTarget.Valid() {
			focusTarget.Focus()
			b.restoreFocus = false
		} else if serviceIndex(visible, b.focusID) < 0 {
			search.Control().Focus()
			b.restoreFocus = false
		} else {
			// A confirmation can change the rows after the table was built.
			c.Invalidate()
		}
	}
}

func (app *demo) dataBrowserCell(c *ui.Context, s serviceSample, value string, color ui.Color) {
	b := &app.dataBrowser
	anchor := ui.Row(c).FillWidth().Shrink(1).MinWidth(0).Children(func() {
		ui.Text(c, value).TextColor(color).FontSize(13).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
	})
	if anchor.Clicked() {
		b.selectedID = s.id
	}
	open := ui.Local(anchor, "data-browser-context", func() bool { return false })
	if open != nil && *open && !anchor.InView() {
		*open = false
	}
	contextmenu.New(c, anchor, open, []contextmenu.Item{
		{Label: "View details", OnSelect: func() { b.showDetails(s.id) }},
		{Label: "Remove service", Destructive: true, OnSelect: func() { b.requestRemoval(s.id) }},
	}, app.contextMenuOptions()...)
}

func (app *demo) dataBrowserOverlays(c *ui.Context) {
	b := &app.dataBrowser
	index := serviceIndex(b.services, b.detailID)
	if index < 0 {
		b.detailsOpen = false
	}
	if b.detailsOpen {
		s := b.services[index]
		drawer.New(c, &b.detailsOpen, app.drawerFace(), drawer.Title(s.name),
			drawer.Description(s.region), drawer.Content(func() {
				ui.Text(c, "Service ID: "+s.id)
				ui.Text(c, "Status: "+s.status)
				ui.Text(c, "Deployed: "+s.deployedAt.Format(time.DateOnly))
			}), drawer.Footer(func() {
				if app.button(c, "Remove service", button.Destructive, button.SM).Clicked() {
					b.requestRemoval(s.id)
				}
			}))
		if !b.detailsOpen && !b.confirmOpen {
			b.focusID, b.restoreFocus = s.id, true
		}
	}

	index = serviceIndex(b.services, b.removeID)
	if index < 0 {
		b.confirmOpen = false
	}
	if !b.confirmOpen {
		return
	}

	s := b.services[index]
	dialog.New(c, &b.confirmOpen, append(app.dialogOptions(), dialog.Alert(true),
		dialog.Title("Remove service?"), dialog.Closable(false),
		dialog.Description(fmt.Sprintf("Remove %s (%s) from the local sample?", s.label(), s.id)),
		dialog.Footer(func() {
			if app.button(c, "Cancel", button.Outline, button.SM).AutoFocus().Clicked() {
				b.confirmOpen = false
			}
			if app.button(c, "Confirm removal", button.Destructive, button.SM).Clicked() {
				if removed, ok := b.confirmRemoval(s.id); ok {
					app.toasts.Success("Service removed", removed.label())
				}
			}
		}))...)
	if !b.confirmOpen && !b.detailsOpen && !b.restoreFocus {
		b.focusID, b.restoreFocus = s.id, true
	}
}
