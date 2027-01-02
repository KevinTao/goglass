package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/contextmenu"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/drawer"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/components/menu"
	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/components/toolbar"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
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
	services            *ui.Signal[[]serviceSample]
	query               *ui.Signal[string]
	sortCol, scrollEdge *ui.Signal[int]
	sortAsc             *ui.Signal[bool]
	dates               deploymentFilter

	selectedID, detailID, removeID *ui.Signal[string]
	detailsOpen, confirmOpen       *ui.Signal[bool]
	focusID                        string
	restoreFocus                   bool
}

func newDataBrowserDemo() dataBrowserDemo {
	return dataBrowserDemo{
		query: ui.NewSignal(""), sortCol: ui.NewSignal(-1), sortAsc: ui.NewSignal(true), scrollEdge: ui.NewSignal(0),
		dates: newDeploymentFilter(), selectedID: ui.NewSignal(""), detailID: ui.NewSignal(""), removeID: ui.NewSignal(""),
		detailsOpen: ui.NewSignal(false), confirmOpen: ui.NewSignal(false),
		services: ui.NewSignalFunc([]serviceSample{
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
		}, slices.Equal[[]serviceSample]),
	}
}

func serviceIndex(services []serviceSample, id string) int {
	return slices.IndexFunc(services, func(s serviceSample) bool { return s.id == id })
}

func (b *dataBrowserDemo) visibleServices() []serviceSample {
	query := strings.ToLower(strings.TrimSpace(b.query.Get()))
	visible := make([]serviceSample, 0, len(b.services.Get()))
	for _, s := range b.services.Get() {
		if b.dates.applied.Get().contains(s.deployedAt) && strings.Contains(strings.ToLower(s.name), query) {
			visible = append(visible, s)
		}
	}
	if b.sortCol.Get() >= 0 {
		slices.SortStableFunc(visible, func(a, c serviceSample) int {
			if !b.sortAsc.Get() {
				a, c = c, a
			}
			if b.sortCol.Get() == 1 {
				return strings.Compare(a.region, c.region)
			}
			return strings.Compare(a.name, c.name)
		})
	}
	return visible
}

func (b *dataBrowserDemo) showDetails(id string) {
	if serviceIndex(b.services.Peek(), id) >= 0 {
		b.selectedID.Set(id)
		b.detailID.Set(id)
		b.detailsOpen.Set(true)
	}
}

func (b *dataBrowserDemo) requestRemoval(id string) {
	if serviceIndex(b.services.Peek(), id) >= 0 {
		b.selectedID.Set(id)
		b.removeID.Set(id)
		b.confirmOpen.Set(true)
	}
}

func (b *dataBrowserDemo) confirmRemoval(id string) (serviceSample, bool) {
	index := serviceIndex(b.services.Peek(), id)
	b.confirmOpen.Set(false)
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

	removed := b.services.Peek()[index]
	b.services.Set(slices.Delete(slices.Clone(b.services.Peek()), index, index+1))
	if b.detailID.Peek() == id {
		b.detailsOpen.Set(false)
	}
	b.selectedID.Set(nextID)
	b.focusID, b.restoreFocus = nextID, true
	return removed, true
}

func (app *demo) dataBrowserPage(c *ui.Context) {
	var policy face.SurfacePolicy
	readTheme := policy.Track(c, face.ContainerSurface, false)
	b := &app.dataBrowser
	visible := ui.NewMemoFunc(b.visibleServices, slices.Equal[[]serviceSample])
	var search input.Input
	var dateTrigger ui.Element
	ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
		ui.Text("Scroll edge").Style(sty.FontSize(12), sty.TextColor(app.note()), sty.SingleLine(true))
		ui.DynamicOn(b.scrollEdge.Get, func(mode int) { app.switcher(c, scrollEdgeNames, mode, b.scrollEdge.Set) })
		dateTrigger = app.button(c, "Filter by date", button.Outline, button.SM).Element
		dateTrigger.OnClick(b.dates.begin)
	})
	bar := policy.Column(func() bool { return b.scrollEdge.Get() == scrollEdgeBackdrop }).Style(sty.Direction(sty.Horizontal), sty.Width(sty.Fill), sty.Gap(8), sty.Align(sty.Center))
	ui.Effect(func() {
		backdrop := b.scrollEdge.Get() == scrollEdgeBackdrop
		if backdrop {
			bar.Style(sty.Padding(6, 10), sty.Radius(12))
			if readTheme().FlatSurface || c.Preferences().ReduceTransparency {
				bar.Material(nil).Style(sty.Background(galleryPopover), sty.BorderWidth(func() float32 { return readTheme().Hairline }), sty.BorderColor(galleryEdge))
			} else {
				bar.Material(glass.Glass{Style: glass.Regular}).Style(sty.Background(sty.Transparent), sty.BorderWidth(0))
			}
		} else {
			bar.Material(nil).Style(sty.Padding(0), sty.Radius(0), sty.Background(sty.Transparent), sty.BorderWidth(0))
		}
	})
	bar.Children(func() {
		search = app.field(c, b.query,
			input.Name("Search services"), input.Placeholder("Search by service name…"),
			input.Leading(iconSearch), input.Clearable(true), input.SM,
		)
		search.Style(sty.Width(260), sty.MinWidth(150), sty.Shrink(1))
		search.Control().OnShortcut(0, ui.KeyEscape, func() { b.query.Set("") })
		toolbar.New(func() []toolbar.Action {
			id := b.selectedID.Get()
			disabled := serviceIndex(visible.Get(), id) < 0
			return []toolbar.Action{
				{ID: "details", Label: "View selected details", IconSpec: icon.Pulso(icons.Search()), Disabled: disabled, OnClick: func() { b.showDetails(id) }},
				{ID: "remove", Label: "Remove selected service", IconSpec: icon.SF("trash").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true)), Disabled: disabled, OnClick: func() { b.requestRemoval(id) }},
			}
		}, toolbar.Name("Service actions"), toolbar.ButtonOptions(app.buttonOptions()...)).Style(sty.Grow(1))
	})
	selected := ui.NewSignal(-1)
	ui.Watch(func() int { return serviceIndex(visible.Get(), b.selectedID.Get()) }, func(i, _ int) { selected.Set(i) })
	actionButtons := map[string]ui.Element{}
	actionOpen := map[string]*ui.Signal[bool]{}
	ui.Effect(func() {
		list := visible.Get()
		for id := range actionOpen {
			if serviceIndex(list, id) < 0 {
				delete(actionOpen, id)
			}
		}
	})
	services := visible.Peek()
	columns := []table.Column{
		{Title: "Service", MinWidth: 110, Sortable: true, Render: func(i int) {
			app.dataBrowserCell(c, services[i], services[i].name, sty.Palette.Text)
		}},
		{Title: "Region", Width: 136, MinWidth: 104, Sortable: true, Render: func(i int) {
			app.dataBrowserCell(c, services[i], services[i].region, sty.Palette.TextMuted)
		}},
		{Title: "Actions", Width: 92, Render: func(i int) {
			s := services[i]
			// Bind each menu to the service identity, including across sorts.
			open := actionOpen[s.id]
			if open == nil {
				open = ui.NewSignal(false)
				actionOpen[s.id] = open
			}
			actions := menu.New("", []menu.Item{
				{Label: "View details", OnSelect: func() { b.showDetails(s.id) }},
				{Label: "Remove service", Destructive: true, OnSelect: func() { b.requestRemoval(s.id) }},
			}, append(app.menuOptions(), menu.SM, menu.Leading(iconMenu), menu.Name("Actions for "+s.label()), menu.Open(open))...)
			actionButtons[s.id] = actions.Element
			// During a sort the replacement may mount before the old row is released.
			ui.OnCleanup(func() {
				if actionButtons[s.id] == actions.Element {
					delete(actionButtons, s.id)
				}
			})
		}},
	}
	rowsFor := func(list []serviceSample) []table.Row {
		rows := make([]table.Row, len(list))
		for i, s := range list {
			rows[i] = table.Row{ID: s.id, Cells: []string{s.name, s.region, ""}}
		}
		return rows
	}
	ui.Box().Style(sty.Width(sty.Fill)).Children(func() {
		grid := table.New(columns, rowsFor(services), app.tableFace(), table.Selected(selected),
			table.OnSelect(func(i int) { b.selectedID.Set(services[i].id) }),
			table.SortBy(b.sortCol, b.sortAsc), table.Resizable(true),
			table.MaxHeight(300), table.FixedRowHeight(40), table.EmptyText("No matching services"))
		ui.WatchFunc(visible.Get, func(next, prev []serviceSample) { services = next; grid.SetRows(rowsFor(next)) }, slices.Equal[[]serviceSample])
		ui.Show(func() bool { return b.scrollEdge.Get() == scrollEdgeFade }, func() {
			// Decorative soft scroll-edge fade placed over the top table border
			// with PassThrough so wheel scroll, header sort, column resize, and
			// first-row clicks remain unobstructed.
			ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Right(0), sty.Top(0), sty.Height(18)).PassThrough(true).IgnoreInput(true).AccessHidden(true).
				MaterialFunc(func() ui.Material {
					if readTheme().FlatSurface {
						return nil
					}
					return glass.ScrollEdge{Background: sty.Palette.Background}
				})
		})
	})

	ui.Dynamic(func() { app.deploymentTrend(c, visible.Get()) })
	app.deploymentFilterDialog(c, dateTrigger, b)
	app.dataBrowserOverlays(c)
	ui.AfterFrame(func() {
		if !b.restoreFocus || b.detailsOpen.Peek() || b.confirmOpen.Peek() {
			return
		}
		if target := actionButtons[b.focusID]; target.Valid() {
			target.Focus()
		} else {
			search.Control().Focus()
		}
		b.restoreFocus = false
	})
}

func (app *demo) dataBrowserCell(c *ui.Context, s serviceSample, value string, color sty.Color) {
	b := &app.dataBrowser
	anchor := ui.Row().Style(sty.Width(sty.Fill), sty.Shrink(1), sty.MinWidth(0)).Children(func() {
		ui.Text(value).Style(sty.TextColor(color), sty.FontSize(13), sty.SingleLine(true), sty.Ellipsis("…"), sty.Shrink(1), sty.MinWidth(0))
	})
	anchor.OnClick(func() { b.selectedID.Set(s.id) })
	open := ui.NewSignal(false)
	contextmenu.New(anchor, open, []contextmenu.Item{
		{Label: "View details", OnSelect: func() { b.showDetails(s.id) }},
		{Label: "Remove service", Destructive: true, OnSelect: func() { b.requestRemoval(s.id) }},
	}, app.contextMenuOptions()...)
}

func (app *demo) dataBrowserOverlays(c *ui.Context) {
	b := &app.dataBrowser
	indexFordetailID := func() int { return serviceIndex(b.services.Get(), b.detailID.Get()) }
	ui.Watch(indexFordetailID, func(i, _ int) {
		if i < 0 {
			b.detailsOpen.Set(false)
		}
	})
	ui.DynamicOn(indexFordetailID, func(index int) {
		if index < 0 {
			return
		}
		s := b.services.Peek()[index]
		drawer.New(b.detailsOpen, app.drawerFace(), drawer.Title(s.name),
			drawer.Description(s.region), drawer.Content(func() {
				ui.Text("Service ID: " + s.id)
				ui.Text("Status: " + s.status)
				ui.Text("Deployed: " + s.deployedAt.Format(time.DateOnly))
			}), drawer.Footer(func() {
				app.button(c, "Remove service", button.Destructive, button.SM).OnClick(func() { b.requestRemoval(s.id) })
			}))
	})
	ui.Watch(b.detailsOpen.Get, func(open, old bool) {
		if !open && old && !b.confirmOpen.Peek() && !b.restoreFocus {
			b.focusID, b.restoreFocus = b.detailID.Peek(), true
		}
	})
	indexForremoveID := func() int { return serviceIndex(b.services.Get(), b.removeID.Get()) }
	ui.Watch(indexForremoveID, func(i, _ int) {
		if i < 0 {
			b.confirmOpen.Set(false)
		}
	})
	ui.DynamicOn(indexForremoveID, func(index int) {
		if index < 0 {
			return
		}
		s := b.services.Peek()[index]
		dialog.New(b.confirmOpen, append(app.dialogOptions(), dialog.Alert(true),
			dialog.Title("Remove service?"), dialog.Closable(false),
			dialog.Description(fmt.Sprintf("Remove %s (%s) from the local sample?", s.label(), s.id)),
			dialog.Footer(func() {
				app.button(c, "Cancel", button.Outline, button.SM).AutoFocus().OnClick(func() { b.confirmOpen.Set(false) })
				app.button(c, "Confirm removal", button.Destructive, button.SM).OnClick(func() {
					if removed, ok := b.confirmRemoval(s.id); ok {
						app.toasts.Success("Service removed", removed.label())
					}
				})
			}))...)
	})
	ui.Watch(b.confirmOpen.Get, func(open, old bool) {
		if !open && old && !b.detailsOpen.Peek() && !b.restoreFocus {
			b.focusID, b.restoreFocus = b.removeID.Peek(), true
		}
	})
}
