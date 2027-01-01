package main

import (
	"slices"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/sidebar"
)

var gallerySidebarSections, gallerySidebarPages = buildGallerySidebar()

func buildGallerySidebar() ([]sidebar.Section, []int) {
	groups := []struct {
		title string
		pages []int
	}{
		{"Start", []int{pageOverview, pageShowcase}},
		{"Basics", []int{
			pageButtons, pageGlassPair, pageFields, pageSettingsForm, pageSelects, pageTextArea, pageSwitch,
			pageCheckbox, pageRadio, pageChoiceCard, pagePicker, pageDatePicker, pageSlider, pageStepper,
			pageCards, pagePhotoCard, pageBadge, pageProgress, pageAlert, pageAvatar,
			pageSkeleton, pageEmpty, pageVerticalText, pageTypography, pageSFSymbol, pagePulsoIcon, pageSeparator,
		}},
		{"Advanced", []int{
			pageAccordion, pageMenu, pageContextMenu, pagePopover, pageBubble, pageDialog, pageDrawer,
			pageToast, pageCommand, pageSiteChecks, pageTransitions, pageMotion,
		}},
		{"Navigation", []int{
			pageBreadcrumb, pageTabBars, pageSegmented, pageSidebar,
			pagePagination, pageFilmstrip, pagePhotoGallery, pageSteps, pageModules, pageTimeBar, pageTagBar,
		}},
		{"Data & Charts", []int{
			pageDataBrowser, pageTable, pageListbox, pageLineChart, pageBarChart, pagePieChart,
			pageGauge, pageCapsule, pageRoute,
		}},
		{"Experiments", []int{pagePopup, pageIridescent, pageLighting, pageEtching}},
	}

	sections := make([]sidebar.Section, 0, len(groups))
	pages := make([]int, 0, len(pageNames))
	for _, group := range groups {
		items := make([]sidebar.Item, 0, len(group.pages))
		for _, page := range group.pages {
			items = append(items, sidebar.Item{Label: pageNames[page], Leading: pageIcons[page]})
		}
		sections = append(sections, sidebar.Section{Title: group.title, Items: items})
		pages = append(pages, group.pages...)
	}
	return sections, pages
}

func (app *demo) sidebarRail(c *ui.Context) {
	opts := []sidebar.Option{sidebar.SM, sidebar.Name("Components")}
	if !app.softwareLens {
		opts = append(opts, sidebar.Skin(app.themeSkin))
	} else {
		switch app.skin.Peek() {
		case skinLiquid:
			opts = append(opts, sidebar.Liquid(true))
		case skinLens:
			opts = append(opts, sidebar.LiquidWith(app.sidebarLensFace), sidebar.Highlight(sidebar.Flat))
		}
	}
	// The sidebar selects a row in display order. The page ID is shared by
	// the content switch, the -page flag, and gallery snapshots.
	selected := ui.NewSignal(0)
	ui.Watch(app.page.Get, func(page, _ int) { selected.Set(max(0, slices.Index(gallerySidebarPages, page))) })
	opts = append(opts, sidebar.OnChange(func(index int) { app.page.Set(gallerySidebarPages[index]) }))
	ui.ScrollView().Style(sty.Height(sty.Fill), sty.Shrink(0)).ScrollbarAxes(false, true).Children(func() {
		ui.Column().Style(sty.Width(196), sty.Shrink(0)).Children(func() {
			sidebar.NewSections(selected, gallerySidebarSections, opts...).Style(sty.Width(sty.Fill))
		})
	})
}
