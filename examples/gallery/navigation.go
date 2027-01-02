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
		{"Start", []int{pageOverview}},
		{"Compositions", []int{pageShowcase, pageDataBrowser, pageSettingsForm, pageSiteChecks}},
		{"Actions & Layout", []int{pageButtons, pageGlassPair, pageCards, pageSeparator}},
		{"Form & Inputs", []int{
			pageFields, pageTextArea, pageCheckbox, pageRadio, pageChoiceCard,
			pageSwitch, pageSlider, pageStepper, pageSelects, pageDatePicker, pagePicker,
		}},
		{"Navigation", []int{
			pageTabBars, pageSegmented, pageSidebar, pageModules, pageBreadcrumb,
			pagePagination, pageCommand, pageTagBar, pageSteps,
		}},
		{"Overlays & Menus", []int{
			pageDialog, pageDrawer, pagePopover, pagePopup, pageBubble, pageMenu, pageContextMenu,
		}},
		{"Display & Feedback", []int{
			pageAccordion, pageAlert, pageToast, pageBadge, pageAvatar, pageSkeleton, pageEmpty, pageProgress,
		}},
		{"Data & Charts", []int{
			pageTable, pageListbox, pageLineChart, pageBarChart, pagePieChart,
			pageGauge, pageCapsule, pageRoute,
		}},
		{"Media & Photo", []int{pagePhotoCard, pageFilmstrip, pagePhotoGallery, pageTimeBar}},
		{"Icons & Type", []int{pageIconsView, pageTypography, pageVerticalText}},
		{"Foundation", []int{pageTransitions, pageMotion}},
		{"Experiments", []int{pageIridescent, pageLighting, pageEtching, pageMagicMotion}},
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
