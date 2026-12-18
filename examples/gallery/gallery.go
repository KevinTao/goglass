package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/accordion"
	"github.com/kevintao/goglass/components/alert"
	"github.com/kevintao/goglass/components/avatar"
	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/barchart"
	"github.com/kevintao/goglass/components/breadcrumb"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/capsule"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/checkbox"
	"github.com/kevintao/goglass/components/command"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/drawer"
	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/components/empty"
	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/components/linechart"
	"github.com/kevintao/goglass/components/listbox"
	"github.com/kevintao/goglass/components/menu"
	"github.com/kevintao/goglass/components/navigator"
	"github.com/kevintao/goglass/components/pagination"
	"github.com/kevintao/goglass/components/photocard"
	"github.com/kevintao/goglass/components/piechart"
	"github.com/kevintao/goglass/components/popover"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/components/progress"
	"github.com/kevintao/goglass/components/radio"
	"github.com/kevintao/goglass/components/route"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/separator"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/skeleton"
	"github.com/kevintao/goglass/components/slider"
	"github.com/kevintao/goglass/components/stepper"
	"github.com/kevintao/goglass/components/steps"
	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/textarea"
	"github.com/kevintao/goglass/components/timebar"
	"github.com/kevintao/goglass/components/toast"
	"github.com/kevintao/goglass/components/toggle"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// The appearances the gallery offers. Auto follows the desktop.
const (
	appearanceAuto = iota
	appearanceLight
	appearanceDark
)

var appearanceNames = []string{"Auto", "Light", "Dark"}

// The backdrops the gallery offers: what the panes stand on.
const (
	backdropMesh = iota
	backdropGrid
	backdropPhoto
	backdropGlitter
)

var backdropNames = []string{"Mesh", "Grid", "Photo", "Glitter"}

// The faces the gallery offers: the stylesheet's panes, mygo's glass plugin, or
// goglass's own Liquid Glass, drawn with the reference implementation's optics.
const (
	skinSolid = iota
	skinLiquid
	skinLens
)

var skinNames = []string{"Solid", "Liquid", "Lens"}

// The pages the sidebar switches between: what the gallery shows.
const (
	pageOverview = iota
	pageShowcase
	pageButtons
	pageCards
	pagePhotoCard
	pageSiteChecks
	pageFields
	pageSelects
	pageProgress
	pageCapsule
	pageSlider
	pageSwitch
	pageCheckbox
	pageRadio
	pageBadge
	pageDialog
	pageToast
	pageTextArea
	pageMenu
	pageContextMenu
	pagePopover
	pageBubble
	pagePopup
	pageAccordion
	pageAlert
	pageAvatar
	pageSkeleton
	pageBreadcrumb
	pageSeparator
	pageDrawer
	pageCommand
	pageStepper
	pageSteps
	pageRoute
	pageTable
	pageListbox
	pageEmpty
	pagePagination
	pageLineChart
	pageBarChart
	pagePieChart
	pageGauge
	pageTabBars
	pageSegmented
	pageModules
	pageTimeBar
	pageSidebar
	pageIridescent
	pageLighting
	pageDataBrowser
	pageSettingsForm
)

var pageNames = []string{
	"Overview", "Daily Ritual", "Buttons", "Cards", "Photo Card", "Site Checks", "Fields", "Selects", "Progress", "Capsule", "Slider",
	"Switch", "Checkbox", "Radio", "Badge", "Dialog", "Toast",
	"Textarea", "Menu", "Context Menu", "Popover", "Bubble", "Liquid Popup", "Accordion",
	"Alert", "Avatar", "Skeleton", "Breadcrumb", "Separator",
	"Drawer", "Command", "Stepper", "Steps", "Route", "Table", "Listbox", "Empty", "Pagination", "Line Chart", "Bar Chart", "Pie Chart",
	"Gauge", "Tab bars", "Segmented", "Modules", "Time bar", "Sidebar", "3D Glass Lab", "Lighting",
	"Data Browser",
	"Form Settings",
}

var pageNotes = []string{
	"Side-by-side comparison of Solid, Liquid and Lens across every component.",
	"Reference-inspired wellness app built with goglass cards, arc gauges, badges and tabs.",
	"Variants, edge finish, sizes, icons, round buttons, loading and press feedback.",
	"Standard, compact with header action, and interactive clickable cards.",
	"Concentric darkroom micro-glass photo frames with pointer frame glow, lit-glass selection and Clear lens corner badges.",
	"Sample data for a public egress connection and four site checks.",
	"Sizes, leading/trailing icons, clearable, password toggle and validation states.",
	"Sizes, clearable, searchable with groups & dividers, max height and states.",
	"Animated determinate bars, reversed/tinted variants, sizes and indeterminate state.",
	"Liquid-glass capsule meters with undulating liquid wave, glass meniscus lighting, auto-tint and sizes.",
	"Value tooltip with custom format, step ticks, sizes and states.",
	"Sizes, states, custom tint and interactive settings rows.",
	"Sizes, indeterminate mixed state, descriptions, tint, invalid and disabled.",
	"Vertical with descriptions, horizontal row, sizes, tint and disabled states.",
	"Semantic variants, status dots, pill vs rounded chip, sizes and dismissible tags.",
	"Standard modal, alert confirmation and non-closable glass dialogs.",
	"Live auto-dismissing overlay stack with configurable position, plus inline banners.",
	"Multiline glass inputs with configurable rows, character counter and validation states.",
	"Action menus with icons, shortcuts, checkable items, groups, dividers and destructive actions.",
	"Right-click and coordinate-anchored glass context menus with an integrated pointer triangle and submenus.",
	"Floating glass popovers anchored to any trigger with custom placements and interactive content.",
	"Speech-bubble glass dialogs with an integrated pointer triangle and Liquid Popover spring emergence.",
	"Choose an animation, then click a button to open its popup.",
	"Single-open and multi-open collapsible glass panels with subtitles, badges and icons.",
	"Persistent inline callouts with semantic variants, inline actions and dismissal.",
	"Photo and initials avatars with sizes, square shape, presence dots and overlapping groups.",
	"Glass shimmer loading placeholders for avatars, cards and text lines.",
	"Glass pill and bare breadcrumb trails with icons, custom separators and click events.",
	"Horizontal, labeled and vertical glass hairline dividers.",
	"Slide-over glass sheets anchored to the left or right edge with scrollable content.",
	"⌘K command palette with live search filtering, grouped items and shortcut hints.",
	"Numeric steppers with bounds, decimal step sizes, custom formatting and sizes.",
	"Multi-step glass progress indicator with glowing active ring, luminous connectors and gliding callout card.",
	"Hop-by-hop route & chain visualizer with flowing pulse connectors, auto responsive layout and collapsible middle hops.",
	"Glass data tables with sortable headers, row selection, striped and compact modes.",
	"High-density multi-column selectable grid with virtualized scrolling, live filter and noise-free unselected rows.",
	"Centered empty-state placeholders with icons, descriptions and optional actions.",
	"Glass pagination bars with smart ellipsis collapsing and configurable sizes.",
	"Smooth, linear and stepped line & area charts with reference lines, tooltips and interactive legends.",
	"Grouped, stacked, percent-stacked and horizontal glass bar charts with interactive selection and tooltips.",
	"Pie, donut and rose charts with spring radial explode, smooth angular morphing and live center cross-fade.",
	"Dashboard dials with zones, a redline, a springing needle and drag-to-set interaction.",
	"Horizontal, stacked, badges, equal-width segmented control and sizes.",
	"Controlled async segmented control with pending preview, rejection shake/flash, semantic tints and RadioGroup accessibility.",
	"Default, compact lazy-loaded and stacked deck module navigators.",
	"A year of days on each edge: preview a day with the pointer, choose it with a press, the day in a label.",
	"Sections with badges, externally controlled submenus, collapsed icon rail and sizes.",
	"Experimental 3D iridescent glassmorphism with chromatic dispersion, inner glow & outer bloom.",
	"Unified internal/light edge, line, and arc effects: tinted glass specular, glow, sweep, pointer reveal, and iridescent rim.",
	"Find a service, inspect its deployment, or remove it from this local sample.",
	"Edit alert preferences and validate the same fields in a dialog.",
}

var pageIcons = []*ui.SVG{
	iconGrid, iconSun, iconPointer, iconCard, iconCard, iconBadge, iconField, iconSelect, iconProgress, iconCapsule, iconSlider,
	iconSwitch, iconCheckbox, iconRadio, iconBadge, iconDialog, iconToast,
	iconTextArea, iconMenu, iconMenu, iconPopover, iconPopover, iconSparkle, iconAccordion,
	iconAlert, iconAvatar, iconSkeleton, iconBreadcrumb, iconSeparator,
	iconDrawer, iconCommand, iconStepper, iconBreadcrumb, iconBreadcrumb, iconTable, iconGrid, iconEmpty, iconPagination, iconChart, iconBarChart, iconPieChart,
	iconGauge, iconTabs, iconTabs, iconModules, iconSlider, iconRail, iconSparkle, iconSun,
	iconTable,
	iconSettings,
}

// backdropLightJPEG and backdropDarkJPEG are the light and dark desert
// photographs for the Photo backdrop. `-photo` overrides both with your own.
//
//go:embed assets/backdrop_light.jpg
var backdropLightJPEG []byte

//go:embed assets/backdrop_dark.jpg
var backdropDarkJPEG []byte

// demo is the app's state: what the gallery shows and what it counts.
type demo struct {
	appearance int
	backdrop   int
	skin       int
	page       int
	clicks     int
	// demo state for interactive controls across pages.
	email          string
	name           string
	bad            string
	searchQuery    string
	password       string
	readOnlyVal    string
	cardClicks     int
	cardDragFollow bool
	cardPressGrow  bool
	progressVal    float64
	capsuleValues  [5]float64
	photo          *ui.Bitmap
	photoDark      *ui.Bitmap
	glitter        *glitterSheet
	tab            int
	tabEqual       int
	tabSizes       [3]int
	segMode        int
	segPending     int
	segUntil       time.Time
	segFailNext    bool
	segReject      int
	segSizes       [3]int
	module         int
	moduleSmall    int
	moduleFaces    [3]int
	diagnostics    diagnosticsDemo
	callouts       calloutsDemo

	// sideChoices are the choices of the sidebar overview & page samples.
	sideChoices   [3]int
	listboxSel      int
	listboxPhotoSel int
	listboxPhotos   []photoCardSample
	listboxFilter   string
	listboxSize     int
	listboxFavs     map[string]bool
	sideCollapsed int
	sideSizes     [3]int
	sideSubOpen   bool

	// selectChoices are the choices of the select overview & page samples.
	selectChoices  [3]int
	sizeChoices    [3]int
	stateChoices   [3]int
	featureChoices [3]int

	// tbDays are the days of the four rails, each with the page it drives;
	// tbDay is the floating rail's, and tbWideDay the long range's.
	tbDays       [4]time.Time
	tbDay        time.Time
	tbWideDay    time.Time
	tbAutoDay    time.Time
	tbDiscreteID string
	tbScrolls    [4]ui.ScrollState
	tbAutoScroll ui.ScrollState

	// sliderValues are the values of the slider overview & page samples.
	sliderValues [3]float64
	sliderTipVal float64
	sliderSizes  [3]float64
	sliderStates [4]float64

	// switchFaces, switchSizes and switchStates hold the switch samples.
	switchFaces    [3]bool
	switchSizes    [3]bool
	switchStates   [4]bool
	switchSettings [3]bool

	// checkbox, radio, badge, dialog and toast demo states.
	cbFaces    [3]bool
	cbSizes    [3]bool
	cbStates   [4]bool
	radioFaces [3]int
	radioVert  int
	radioHoriz int
	radioSizes [3]int
	badgeTags  []string
	dialogOpen bool
	alertOpen  bool
	toastPos   int
	toasts     toast.Stack

	// textarea, menu, popover and accordion demo states.
	notesText    string
	promptText   string
	menuGrid     bool
	menuRulers   bool
	popoverOpen  bool
	popoverRight bool
	popupMode    int
	popupShare   bool
	popupRight   bool
	popupCircle  bool
	popupTinted  bool
	popupGroups  bool
	popupTune    popupTuneState
	popupLast    popup.Popup
	iosPopup     calendarPopup
	cardPull     cardPullDemo
	morphLab     morphLab

	// alert and breadcrumb demo states.
	alertDismissed bool
	crumbDepth     int

	// drawer, command, stepper, table and pagination demo states.
	drawerRightOpen bool
	drawerLeftOpen  bool
	cmdOpen         bool
	cmdLast         string
	stepperFaces    [3]float64
	stepperQty      float64
	stepperZoom     float64
	stepperOpacity  float64
	stepsFaces      [3]int
	stepsActive     int
	stepsPopupStep  int
	stepsFullTime   bool
	stepsRemote     bool
	stepsCity       int
	stepsName       string
	stepsRole       string
	stepsSizeStep   int
	routeSelected   int
	routeExpanded   bool
	tableRow        int
	tableSortCol    int
	tableSortAsc    bool
	tableOrder      []int
	tableChecked    []bool
	tableFilter     string
	dataBrowser     dataBrowserDemo
	settingsForm    settingsFormDemo
	pageFaces       [3]int
	pageNum         int
	pageCompact     int
	lineChartClick  string
	lineChartSmooth bool
	barChartMode    int
	barChartSel     int
	barChartClick   string
	pieChartMode    int
	pieChartSel     int
	pieChartClick   string

	// gaugeValues are the dashboard gauges' readings, and gaugeThrottle the
	// one an app can set with the pointer and the keys.
	gaugeSpeed    float64
	gaugeRevs     float64
	gaugeFuel     float64
	gaugeThrottle float64
	gaugeNote     string

	// deck is the choice of the navigator page's stacked sample.
	deck int

	// iridescent holds the interactive parameters for the 3D Glass Lab page.
	iridescent iridescentState

	// lighting holds the interactive specular tuning parameters for the Lighting page.
	lighting     lightingState
	lineLighting lineLightingState

	// showcase holds the interactive state for the Daily Ritual app demo page.
	showcase   showcaseState
	photoCards photoCardDemo

	softwareLens bool // full optics for offline snapshots

	light, dark *ui.Theme
}

func newDemo() *demo {
	d := &demo{
		appearance: appearanceAuto,
		backdrop:   backdropPhoto,
		glitter:    newGlitterSheet(),
		light:      theme.Light().UI(),
		dark:       theme.Dark().UI(),
	}
	// The first select shows its placeholder: nothing is chosen in it.
	d.stateChoices[0] = -1
	d.segMode = 1
	d.segPending = -1
	d.listboxSize = 1
	d.listboxFavs = map[string]bool{"SG-01": true, "SG-03": true}
	d.featureChoices = [3]int{1, 0, 2}
	d.password = "hunter2"
	d.readOnlyVal = "Read-only glass field"
	d.cardDragFollow = true
	d.cardPressGrow = true
	d.progressVal = 0.62
	d.capsuleValues = [5]float64{0.78, 0.89, 0.67, 0.83, 0.79}
	d.tbDay = time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local)
	for i := range d.tbDays {
		d.tbDays[i] = d.tbDay
	}
	d.tbWideDay = time.Date(2024, 6, 15, 0, 0, 0, 0, time.Local)
	d.tbAutoDay = d.tbDay
	d.tbDiscreteID = "2026-12-11"
	d.sliderValues = [3]float64{35, 60, 80}
	d.sliderTipVal = 64
	d.sliderSizes = [3]float64{25, 50, 75}
	d.sliderStates = [4]float64{40, 70, 55, 50}
	d.switchFaces = [3]bool{true, true, true}
	d.switchSizes = [3]bool{true, true, true}
	d.switchStates = [4]bool{false, true, true, true}
	d.switchSettings = [3]bool{true, false, true}
	d.cbFaces = [3]bool{true, true, true}
	d.cbSizes = [3]bool{true, true, true}
	d.cbStates = [4]bool{true, false, true, false}
	d.radioFaces = [3]int{0, 1, 0}
	d.radioVert = 1
	d.radioHoriz = 0
	d.badgeTags = []string{"Go", "Liquid Glass", "Native UI"}
	d.notesText = "Write release notes or a multi-line prompt…"
	d.promptText = "Summarize the changes in this pull request."
	d.menuGrid = true
	d.callouts = newCalloutsDemo()
	d.dataBrowser = newDataBrowserDemo()
	d.stepperFaces = [3]float64{2, 4, 8}
	d.stepperQty = 3
	d.stepperZoom = 1.0
	d.stepperOpacity = 0.8
	d.stepsFaces = [3]int{2, 2, 2}
	d.stepsActive = 2
	d.stepsPopupStep = 1
	d.stepsFullTime = false
	d.stepsRemote = true
	d.stepsCity = -1
	d.stepsName = "Alex Chen"
	d.stepsRole = "Staff Designer"
	d.stepsSizeStep = 1
	d.routeSelected = 1
	d.tableRow = 0
	d.tableSortCol = -1
	d.tableSortAsc = true
	d.tableOrder = []int{0, 1, 2, 3, 4}
	d.tableChecked = make([]bool, 5)
	d.pageFaces = [3]int{2, 2, 2}
	d.pageNum = 4
	d.pageCompact = 1
	d.lineChartSmooth = true
	d.barChartSel = -1
	d.pieChartSel = -1
	d.gaugeSpeed = 128
	d.gaugeRevs = 4.6
	d.gaugeFuel = 72
	d.gaugeThrottle = 55
	d.crumbDepth = 3
	d.sideSubOpen = true
	d.popupTune = defaultPopupTune()
	d.morphLab = defaultMorphLab()
	d.iridescent = newIridescentState()
	d.lighting = newLightingState()
	d.lineLighting = lineLightingState{glowHalo: 100, sweepHalo: 100, incidence: 54}
	d.showcase = newShowcaseState()
	if photo, err := ui.DecodeBitmap(backdropLightJPEG); err == nil {
		d.photo = photo
	}
	if photo, err := ui.DecodeBitmap(backdropDarkJPEG); err == nil {
		d.photoDark = photo
	}
	d.photoCards = newPhotoCardDemo(d.photo, d.photoDark)
	d.listboxPhotos = newListboxPhotoSamples(d.photo, d.photoDark)
	return d
}

// activePhoto returns the backdrop bitmap for the resolved theme appearance.
func (app *demo) activePhoto(dark bool) *ui.Bitmap {
	if dark && app.photoDark != nil {
		return app.photoDark
	}
	return app.photo
}

// view builds the window: the page, and the gallery on it.
//
// The gallery always builds with goglass's theme, so mygo's own widgets and the
// focus ring match the design system; Auto follows the desktop's appearance.
func (app *demo) view(c *ui.Context) {
	var t *ui.Theme
	switch app.appearance {
	case appearanceLight:
		t = app.light
	case appearanceDark:
		t = app.dark
	default:
		t = app.light
		if c.Theme().Dark {
			t = app.dark
		}
	}
	// The black sheet leaves the light appearance's ink unreadable, so the
	// gallery's chrome turns dark over the glitter, whichever appearance is
	// chosen.
	if app.backdrop == backdropGlitter && !t.Dark {
		t = app.dark
	}
	ui.Themed(c, t).Fill().Children(func() { app.gallery(c) })
}

func (app *demo) gallery(c *ui.Context) {
	app.diagnostics.update(c)
	t := theme.Resolve(c)
	mode, photo := app.backdrop, app.activePhoto(t.Dark)
	// The sheet is composed before the frame is built: thinning its dust is
	// work for the frame, not for the paint.
	var sparkle *ui.Bitmap
	if mode == backdropGlitter {
		sparkle = app.glitter.bitmap()
	}
	ui.Column(c).Fill().Background(t.Background).
		Draw(func(p *ui.Painter, r ui.Rect) { backdrop(p, r, t, mode, photo, sparkle) }).
		Clip().Children(func() {
		ui.Column(c).Padding(28, 40, 0, 40).Children(func() { app.header(c, t) })
		ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Start).Gap(26).
			Padding(20, 40, 30, 40).Children(func() {
			app.sidebarRail(c)
			ui.Scroll(c).Grow(1).FillHeight().Children(func() {
				c.Key(app.page)
				ui.Column(c).Gap(22).Padding(0, 0, 8, 0).Children(func() {
					app.pageIntro(c, t)
					app.pageContent(c, t)
					if app.page != pagePopup || app.popupMode != popupDrop {
						app.live(c, t)
					}
				})
			})
		})
	})
	toast.Show(c, &app.toasts, append(app.toastOptions(), toast.Position(app.toastPos))...)
}

// pageIntro names the page the sidebar chose, and says what it shows.
func (app *demo) pageIntro(c *ui.Context, t theme.Theme) {
	if app.page == pagePopup {
		app.popupIntro(c, t)
		return
	}
	ui.Column(c).Gap(4).Children(func() {
		ui.Text(c, pageNames[app.page]).FontSize(20).FontWeight(600).TextColor(t.Foreground)
		ui.Text(c, pageNotes[app.page]).FontSize(13).TextColor(app.note(t)).SingleLine()
	})
}

// pageContent builds the sections of the page the sidebar chose. Overview
// compares Solid, Liquid and Lens side by side with representative samples;
// each dedicated component page follows only the top-right skin switcher and
// demonstrates the component's configurable parameters.
func (app *demo) pageContent(c *ui.Context, t theme.Theme) {
	switch app.page {
	case pageButtons:
		app.variants(c, t)
		app.finish(c, t)
		app.sizes(c, t)
		app.icons(c, t)
		app.pillButtons(c, t)
		app.roundButtons(c, t)
		app.states(c, t)
		if app.skin == skinSolid {
			app.pressExample(c, t)
		}
	case pageCards:
		app.panels(c, t)
	case pagePhotoCard:
		app.photoCardsPage(c, t)
	case pageSiteChecks:
		app.siteCheckCard(c)
		app.siteCheckRows(c, t)
	case pageFields:
		app.fields(c, t)
	case pageSelects:
		app.selects(c, t)
	case pageProgress:
		app.progressBars(c, t)
	case pageCapsule:
		app.capsules(c, t)
	case pageSlider:
		app.sliders(c, t)
	case pageSwitch:
		app.switches(c, t)
	case pageCheckbox:
		app.checkboxes(c, t)
	case pageRadio:
		app.radios(c, t)
	case pageBadge:
		app.badges(c, t)
	case pageDialog:
		app.dialogs(c, t)
	case pageToast:
		app.toastShowcase(c, t)
	case pageTextArea:
		app.textareas(c, t)
	case pageMenu:
		app.menus(c, t)
	case pageContextMenu:
		app.contextMenusPage(c, t)
	case pagePopover:
		app.popovers(c, t)
	case pageBubble:
		app.bubblesPage(c, t)
	case pagePopup:
		switch app.popupMode {
		case popupDrop:
			app.cardPullPage(c, t)
		case popupIOS:
			app.iosPopupPage(c, t)
		default:
			app.popups(c, t)
		}
		app.morphExamples(c, t)
	case pageAccordion:
		app.accordions(c, t)
	case pageAlert:
		app.alerts(c, t)
	case pageAvatar:
		app.avatars(c, t)
	case pageSkeleton:
		app.skeletons(c, t)
	case pageBreadcrumb:
		app.breadcrumbs(c, t)
	case pageSeparator:
		app.separators(c, t)
	case pageDrawer:
		app.drawers(c, t)
	case pageCommand:
		app.commands(c, t)
	case pageStepper:
		app.steppers(c, t)
	case pageSteps:
		app.stepsPage(c, t)
	case pageRoute:
		app.routePage(c, t)
	case pageTable:
		app.tables(c, t)
	case pageDataBrowser:
		app.dataBrowserPage(c, t)
	case pageSettingsForm:
		app.settingsFormPage(c)
	case pageListbox:
		app.listboxPage(c, t)
	case pageEmpty:
		app.empties(c, t)
	case pagePagination:
		app.paginations(c, t)
	case pageLineChart:
		app.lineCharts(c, t)
	case pageBarChart:
		app.barCharts(c, t)
	case pagePieChart:
		app.pieCharts(c, t)
	case pageGauge:
		app.gauges(c, t)
	case pageTimeBar:
		app.timeBars(c, t)
	case pageTabBars:
		app.tabBars(c, t)
	case pageSegmented:
		app.segmentedShowcase(c, t)
	case pageSidebar:
		app.sidebarShowcase(c, t)
	case pageIridescent:
		app.iridescentLab(c, t)
	case pageLighting:
		app.lightingPage(c, t)
	case pageShowcase:
		app.showcasePage(c, t)
	case pageModules:
		app.modules(c, t)
	default: // pageOverview
		app.overview(c, t)
	}
}

// modeTabs is the mode bar in the header's top-right corner: the three faces of
// the glass. It wears the face it chooses, so the whole gallery turns at once.
func (app *demo) modeTabs(c *ui.Context) {
	opts := []tabs.Option{tabs.MD, tabs.Name("Glass")}
	switch app.skin {
	case skinLiquid:
		opts = append(opts, tabs.Liquid(true))
	case skinLens:
		opts = append(opts, tabs.LiquidWith(app.tabLensFace))
	default:
		opts = append(opts, tabs.Solid(true))
	}
	tabs.New(c, &app.skin, tabs.Labels(skinNames...), opts...)
}

func (app *demo) header(c *ui.Context, t theme.Theme) {
	header := ui.Row(c).AlignItems(ui.Start)
	width, _ := c.Size()
	compact := width < 720
	if compact {
		header.Column().AlignItems(ui.Start).Gap(12)
	}
	header.Children(func() {
		ui.Column(c).Grow(1).Gap(10).Children(func() {
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, "Solid Glass").FontSize(26).FontWeight(600).TextColor(t.Foreground)
				ui.Text(c, "Glass for mygo's native UI.").FontSize(13).
					TextColor(app.note(t)).SingleLine()
			})
			ui.Row(c).Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
				app.switcher(c, backdropNames, app.backdrop, func(i int) { app.backdrop = i })
				app.switcher(c, appearanceNames, app.appearance, func(i int) { app.appearance = i })
				if app.backdrop == backdropGlitter {
					app.densityControl(c, t)
				}
			})
		})
		app.modeTabs(c)
	})
}

// button builds a gallery button with the face the mode bar chose. The demo's
// chrome follows it too, so the whole gallery turns at once.
func (app *demo) button(c *ui.Context, label string, opts ...button.Option) button.Button {
	return button.New(c, label, app.buttonOptions(opts...)...)
}

func (app *demo) buttonOptions(opts ...button.Option) []button.Option {
	switch app.skin {
	case skinLiquid:
		opts = append(opts, button.Liquid(true))
	case skinLens:
		opts = append(opts, button.LiquidWith(app.lensFace))
	}
	return opts
}

// card builds a card with the pane the mode bar chose.
func (app *demo) card(c *ui.Context, opts ...card.Option) card.Card {
	switch app.skin {
	case skinLiquid:
		opts = append(opts, card.Liquid(true))
	case skinLens:
		opts = append(opts, card.LiquidWith(app.cardLensFace()))
	}
	return card.New(c, opts...)
}

func (app *demo) cardLensFace() liquid.Material {
	return liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular, Refraction: 44, Bezel: 20, Specular: true,
	}
}

// field builds a text field with the pane the mode bar chose.
func (app *demo) field(c *ui.Context, value *string, opts ...input.Option) input.Input {
	switch app.skin {
	case skinLiquid:
		opts = append(opts, input.Liquid(true))
	case skinLens:
		opts = append(opts, input.LiquidWith(liquid.Material{
			SoftwareLens: app.softwareLens, Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true,
		}))
	}
	return input.New(c, value, opts...)
}

// lensFace is the Liquid button's face for the Lens skin: a clear pane whose
// tint follows the variant, with the light along its top and bottom edges and
// press growth.
func (app *demo) lensFace(t theme.Theme, v button.Variant, hovered bool) ui.Material {
	m := liquid.Material{
		SoftwareLens: app.softwareLens,
		Style:        liquid.Clear,
		Refraction:   30,
		Bezel:        16,
		Specular:     true,
		Interactive:  true,
	}
	switch v {
	case button.Primary:
		m.Tint = t.Primary
	case button.Destructive:
		m.Tint = t.Destructive.Alpha(0.12)
	case button.Secondary:
		m.Refraction = 24
	case button.Glass:
		m.Refraction = 20
	}
	return m
}

// overview compares Solid, Liquid and Lens side by side for every component,
// picking only the most representative style for each.
func (app *demo) overview(c *ui.Context, t theme.Theme) {
	// Buttons: Primary, Outline, and a round Glass button in each face.
	section(c, t, app.note(t), "Buttons", "Primary, outline and round clear glass side by side in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opts []button.Option
			}{
				{"Solid", []button.Option{button.Solid(true)}},
				{"Liquid", []button.Option{button.Liquid(true)}},
				{"Lens", []button.Option{button.LiquidWith(app.lensFace)}},
			} {
				ui.Column(c).Gap(8).AlignItems(ui.Start).Children(func() {
					ui.Text(c, f.name).FontSize(12).FontWeight(600).TextColor(app.note(t))
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						button.New(c, "Primary", append([]button.Option{button.Primary, button.MD}, f.opts...)...)
						button.New(c, "Outline", append([]button.Option{button.Outline, button.MD}, f.opts...)...)
						button.New(c, "", append([]button.Option{button.Icon, button.Glass, button.Circle(true), button.Name(f.name + " round"), button.Leading(iconPlus)}, f.opts...)...)
					})
				})
			}
		})
	})

	// Cards: one compact card per face.
	section(c, t, app.note(t), "Cards", "Smoked glass, glass plugin and Liquid Glass panes side by side.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opts []card.Option
			}{
				{"Solid", []card.Option{card.Solid(true)}},
				{"Liquid", []card.Option{card.Liquid(true)}},
				{"Lens", []card.Option{card.LiquidWith(app.cardLensFace())}},
			} {
				opts := append([]card.Option{
					card.Title(f.name),
					card.Description("Smoked pane with header and footer."),
					card.Small(true),
					card.Footer(func() {
						ui.Spacer(c)
						app.button(c, "Action", button.Secondary, button.SM)
					}),
				}, f.opts...)
				card.New(c, opts...).Width(200)
			}
		})
	})

	app.siteCheckCard(c)

	// Fields: one clearable field per face.
	section(c, t, app.note(t), "Fields", "Text inputs in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opts []input.Option
			}{
				{"Solid", []input.Option{input.Solid(true)}},
				{"Liquid", []input.Option{input.Liquid(true)}},
				{"Lens", []input.Option{input.LiquidWith(liquid.Material{
					SoftwareLens: app.softwareLens, Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true,
				})}},
			} {
				ui.Column(c).Gap(6).AlignItems(ui.Start).Children(func() {
					ui.Text(c, f.name).FontSize(12).TextColor(app.note(t))
					opts := append([]input.Option{
						input.Placeholder("you@example.com"),
						input.Name(f.name + " field"),
						input.Clearable(true),
					}, f.opts...)
					input.New(c, &app.email, opts...).Width(190)
				})
			}
		})
	})

	// Selects: one dropdown per face.
	section(c, t, app.note(t), "Selects", "Trigger and popup in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(18).AlignItems(ui.Start).Children(func() {
			for i, f := range []struct {
				name string
				opts []dropdown.Option
			}{
				{"Solid", []dropdown.Option{dropdown.Solid(true)}},
				{"Liquid", []dropdown.Option{dropdown.Liquid(true)}},
				{"Lens", []dropdown.Option{dropdown.LiquidWith(app.selectLensFace)}},
			} {
				app.selectSample(c, t, f.name, &app.selectChoices[i], f.opts)
			}
		})
	})

	// Progress bars: one determinate bar per face.
	section(c, t, app.note(t), "Progress", "Determinate 62% fill in Solid, Liquid and Lens.", func() {
		ui.Column(c).Gap(10).Children(func() {
			for _, f := range app.progressFaces() {
				app.progressRow(c, t, f.name, f.name+" progress", 0.62, "62%", f.opts)
			}
		})
	})

	// Capsule meters: one liquid-glass capsule per face.
	section(c, t, app.note(t), "Capsule", "Liquid-glass capsule meters in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Start).Children(func() {
			for i, f := range []struct {
				name  string
				value float64
				phase float64
				opt   capsule.Option
			}{
				{"Solid", 0.89, 0.4, capsule.Solid(true)},
				{"Liquid", 0.67, 1.9, capsule.Liquid(true)},
				{"Lens", 0.83, 3.3, capsule.LiquidWith(app.capsuleLensFace)},
			} {
				c.Key(i)
				capsule.New(c, f.value, capsule.Caption(f.name), capsule.Phase(f.phase), f.opt)
			}
		})
	})

	// Sliders: one slider per face.
	section(c, t, app.note(t), "Slider", "Sliding glass knob in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Start).Children(func() {
			for i, f := range []struct {
				name string
				opts []slider.Option
			}{
				{"Solid", []slider.Option{slider.Solid(true)}},
				{"Liquid", []slider.Option{slider.Liquid(true)}},
				{"Lens", []slider.Option{slider.LiquidWith(app.sliderLensFace)}},
			} {
				app.sliderSample(c, t, f.name, &app.sliderValues[i], 190, f.opts)
			}
		})
	})

	// Switches: one switch per face.
	section(c, t, app.note(t), "Switch", "Toggle switches in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Start).Children(func() {
			for i, f := range []struct {
				name string
				opts []toggle.Option
			}{
				{"Solid", []toggle.Option{toggle.Solid(true)}},
				{"Liquid", []toggle.Option{toggle.Liquid(true)}},
				{"Lens", []toggle.Option{toggle.LiquidWith(app.switchLensFace)}},
			} {
				app.switchSample(c, t, f.name, &app.switchFaces[i], f.opts)
			}
		})
	})

	// Checkbox & Radio: one per face side by side.
	section(c, t, app.note(t), "Checkbox & Radio", "Checkboxes and radio groups in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(28).AlignItems(ui.Start).Children(func() {
			for i, f := range []struct {
				name  string
				cbOpt checkbox.Option
				rOpt  radio.Option
			}{
				{"Solid", checkbox.Solid(true), radio.Solid(true)},
				{"Liquid", checkbox.Liquid(true), radio.Liquid(true)},
				{"Lens", checkbox.Lens(true), radio.Lens(true)},
			} {
				ui.Column(c).Gap(8).AlignItems(ui.Start).Children(func() {
					ui.Text(c, f.name).FontSize(12).FontWeight(600).TextColor(app.note(t))
					checkbox.New(c, &app.cbFaces[i], checkbox.Label(f.name+" check"), f.cbOpt)
					radio.New(c, &app.radioFaces[i], radio.Labels("Option A", "Option B"), radio.Horizontal(true), radio.Name(f.name+" radio"), f.rOpt)
				})
			}
		})
	})

	// Badges: representative pills in each face.
	section(c, t, app.note(t), "Badge", "Status pills in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opt  badge.Option
			}{
				{"Solid", badge.Solid(true)},
				{"Liquid", badge.Liquid(true)},
				{"Lens", badge.Lens(true)},
			} {
				ui.Column(c).Gap(6).AlignItems(ui.Start).Children(func() {
					ui.Text(c, f.name).FontSize(12).TextColor(app.note(t))
					ui.Row(c).Gap(6).Children(func() {
						badge.New(c, "Primary", badge.Primary, f.opt)
						badge.New(c, "Online", badge.Success, badge.Dot(true), f.opt)
						badge.New(c, "Alert", badge.Destructive, f.opt)
					})
				})
			}
		})
	})

	// Toasts: one inline notification per face.
	section(c, t, app.note(t), "Toast", "Glass notification banners in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(14).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opt  toast.Option
			}{
				{"Solid", toast.Solid(true)},
				{"Liquid", toast.Liquid(true)},
				{"Lens", toast.Lens(true)},
			} {
				toast.New(c, f.name+" toast", toast.Description("Synced just now."), toast.Success, toast.Width(210), f.opt)
			}
		})
	})

	// Textarea & Accordion: compact 3-skin comparisons.
	section(c, t, app.note(t), "Textarea", "Multiline glass inputs in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opt  textarea.Option
			}{
				{"Solid", textarea.Solid(true)},
				{"Liquid", textarea.Liquid(true)},
				{"Lens", textarea.Lens(true)},
			} {
				ui.Column(c).Gap(6).Children(func() {
					ui.Text(c, f.name).FontSize(12).TextColor(app.note(t))
					textarea.New(c, &app.promptText, textarea.Name(f.name+" textarea"), textarea.Rows(2), f.opt).Width(200)
				})
			}
		})
	})

	section(c, t, app.note(t), "Accordion", "Collapsible glass panels in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opt  accordion.Option
			}{
				{"Solid", accordion.Solid(true)},
				{"Liquid", accordion.Liquid(true)},
				{"Lens", accordion.Lens(true)},
			} {
				accordion.New(c, []accordion.Item{
					{Title: f.name + " details", DefaultOpen: true, Body: func() {
						ui.Text(c, "Expandable glass section.").FontSize(12.5).TextColor(t.MutedText)
					}},
					{Title: "More info", Body: func() { ui.Text(c, "Hidden by default.").FontSize(12.5).TextColor(t.MutedText) }},
				}, accordion.Small(true), f.opt).Width(205)
			}
		})
	})

	section(c, t, app.note(t), "Alert & Avatar", "Inline callouts and presence avatars in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				aOpt alert.Option
				vOpt avatar.Option
			}{
				{"Solid", alert.Solid(true), avatar.Solid(true)},
				{"Liquid", alert.Liquid(true), avatar.Liquid(true)},
				{"Lens", alert.Lens(true), avatar.Lens(true)},
			} {
				ui.Column(c).Gap(8).Width(210).Children(func() {
					alert.New(c, f.name+" callout", alert.Info, alert.Description("Inline status banner."), f.aOpt).FillWidth()
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						avatar.New(c, "Ada Lovelace", avatar.SM, avatar.Status(avatar.Online), f.vOpt)
						avatar.Group(c, []avatar.Member{{Name: "Grace"}, {Name: "Linus"}, {Name: "Ken"}}, 2, avatar.SM, f.vOpt)
					})
				})
			}
		})
	})

	section(c, t, app.note(t), "Skeleton & Breadcrumb", "Loading placeholders and breadcrumb pills in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				sOpt skeleton.Option
				bOpt breadcrumb.Option
			}{
				{"Solid", skeleton.Solid(true), breadcrumb.Solid(true)},
				{"Liquid", skeleton.Liquid(true), breadcrumb.Liquid(true)},
				{"Lens", skeleton.Lens(true), breadcrumb.Lens(true)},
			} {
				ui.Column(c).Gap(8).Width(210).Children(func() {
					breadcrumb.New(c, breadcrumb.Labels("App", f.name), breadcrumb.SM, f.bOpt)
					skeleton.Lines(c, 2, f.sOpt)
				})
			}
		})
	})

	section(c, t, app.note(t), "Stepper & Pagination", "Numeric steppers and pagination pills in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(20).AlignItems(ui.Start).Children(func() {
			for i, f := range []struct {
				name string
				sOpt stepper.Option
				pOpt pagination.Option
			}{
				{"Solid", stepper.Solid(true), pagination.Solid(true)},
				{"Liquid", stepper.Liquid(true), pagination.Liquid(true)},
				{"Lens", stepper.Lens(true), pagination.Lens(true)},
			} {
				ui.Column(c).Gap(8).AlignItems(ui.Start).Children(func() {
					ui.Text(c, f.name).FontSize(12).TextColor(app.note(t))
					stepper.New(c, &app.stepperFaces[i], 0, 20, stepper.SM, f.sOpt)
					pagination.New(c, &app.pageFaces[i], 5, pagination.SM, f.pOpt)
				})
			}
		})
	})

	section(c, t, app.note(t), "Steps", "Multi-step glass progress indicators in Solid, Liquid and Lens.", func() {
		items := []steps.Item{
			{Title: "Profile"},
			{Title: "Experience"},
			{Title: "Prefs"},
			{Title: "Finish"},
		}
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			for i, f := range []struct {
				name string
				opt  steps.Option
			}{
				{"Solid", steps.Solid(true)},
				{"Liquid", steps.Liquid(true)},
				{"Lens", steps.Lens(true)},
			} {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, f.name).FontSize(12).TextColor(app.note(t))
					steps.New(c, &app.stepsFaces[i], items, steps.SM, steps.Clickable(true), f.opt)
				})
			}
		})
	})

	section(c, t, app.note(t), "Table & Empty", "Glass data tables and empty states in Solid, Liquid and Lens.", func() {
		cols := []table.Column{{Title: "Service"}, {Title: "Status", Width: 76, Align: ui.End}}
		rows := []table.Row{
			{Cells: []string{"api-edge", "Online"}},
			{Cells: []string{"worker", "Idle"}},
		}
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				tOpt table.Option
				eOpt empty.Option
			}{
				{"Solid", table.Solid(true), empty.Solid(true)},
				{"Liquid", table.Liquid(true), empty.Liquid(true)},
				{"Lens", table.Lens(true), empty.Lens(true)},
			} {
				ui.Column(c).Gap(8).Width(210).Children(func() {
					table.New(c, cols, rows, table.Small(true), f.tOpt)
					empty.New(c, f.name+" empty", empty.Small(true), f.eOpt)
				})
			}
		})
	})

	// Line Chart: compact 3-skin comparison.
	section(c, t, app.note(t), "Line Chart", "Smooth area line charts in Solid, Liquid and Lens.", func() {
		sampleSeries := []linechart.Series{
			{Name: "Requests", Data: []float64{32, 48, 42, 66, 59, 84}},
			{Name: "Errors", Data: []float64{8, 12, 9, 14, 11, 16}, Dashed: true},
		}
		sampleLabels := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opt  linechart.Option
			}{
				{"Solid", linechart.Solid(true)},
				{"Liquid", linechart.Liquid(true)},
				{"Lens", linechart.Lens(true)},
			} {
				ui.Column(c).Width(240).Children(func() {
					linechart.New(c, sampleSeries,
						linechart.Title(f.name),
						linechart.Labels(sampleLabels),
						linechart.Smooth(true),
						linechart.AreaFill(true),
						linechart.Small(true),
						linechart.Height(130),
						f.opt,
					)
				})
			}
		})
	})

	// Bar Chart: compact 3-skin comparison.
	section(c, t, app.note(t), "Bar Chart", "Grouped glass bar charts in Solid, Liquid and Lens.", func() {
		sampleSeries := []barchart.Series{
			{Name: "Q1", Values: []float64{42, 68, 54, 82}},
			{Name: "Q2", Values: []float64{56, 74, 62, 94}},
		}
		sampleCats := []string{"N", "S", "E", "W"}
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opt  barchart.Option
			}{
				{"Solid", barchart.Solid(true)},
				{"Liquid", barchart.Liquid(true)},
				{"Lens", barchart.Lens(true)},
			} {
				ui.Column(c).Width(240).Children(func() {
					barchart.New(c, sampleSeries,
						barchart.Title(f.name),
						barchart.Categories(sampleCats),
						barchart.Small(true),
						barchart.Height(130),
						f.opt,
					)
				})
			}
		})
	})

	// Pie Chart: compact 3-skin comparison.
	section(c, t, app.note(t), "Pie Chart", "Interactive donut charts in Solid, Liquid and Lens.", func() {
		sampleSlices := []piechart.Slice{
			{Label: "Compute", Value: 44},
			{Label: "Storage", Value: 28},
			{Label: "Network", Value: 18},
			{Label: "Other", Value: 10},
		}
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				opt  piechart.Option
			}{
				{"Solid", piechart.Solid(true)},
				{"Liquid", piechart.Liquid(true)},
				{"Lens", piechart.Lens(true)},
			} {
				ui.Column(c).Width(240).Children(func() {
					piechart.New(c, sampleSlices,
						piechart.Title(f.name),
						piechart.Donut(true),
						piechart.LegendPosition(piechart.LegendBottom),
						piechart.Small(true),
						piechart.Height(136),
						f.opt,
					)
				})
			}
		})
	})

	// Gauge: the face the switcher chose, with a redline beside the zones.
	section(c, t, app.note(t), "Gauge", "Dashboard dials in the face the switcher chose.", func() {
		faceOpt := app.gaugeFace()
		green := ui.Oklch(0.56, 0.16, 158)
		amber := ui.Oklch(0.68, 0.17, 70)
		red := ui.Oklch(0.54, 0.22, 25)
		speed := 128.0
		revs := 4.6
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Width(240).Children(func() {
				gauge.New(c, &speed, 0, 240,
					gauge.Title("Speed"),
					gauge.Caption("SPEED"),
					gauge.Unit("km/h"),
					gauge.Small(true),
					gauge.Height(154),
					gauge.Zones(
						gauge.Zone{From: 0, To: 160, Color: green},
						gauge.Zone{From: 160, To: 200, Color: amber},
						gauge.Zone{From: 200, To: 240, Color: red},
					),
					faceOpt,
				)
			})
			ui.Column(c).Width(240).Children(func() {
				gauge.New(c, &revs, 0, 8,
					gauge.Title("Revolutions"),
					gauge.Caption("RPM"),
					gauge.Unit("×1000"),
					gauge.Small(true),
					gauge.Height(154),
					gauge.Ticks(9),
					gauge.MinorTicks(1),
					gauge.Redline(6.5),
					faceOpt,
				)
			})
		})
	})

	// Tab bars: one horizontal bar per face, sharing a choice.
	section(c, t, app.note(t), "Tab bar", "Sliding pane in Solid, Liquid and Lens.", func() {
		ui.Column(c).Gap(10).Children(func() {
			for _, f := range []struct {
				name string
				opts []tabs.Option
			}{
				{"Solid", []tabs.Option{tabs.Solid(true)}},
				{"Liquid", []tabs.Option{tabs.Liquid(true)}},
				{"Lens", []tabs.Option{tabs.LiquidWith(app.tabLensFace)}},
			} {
				app.tabRow(c, t, f.name, f.opts, false)
			}
		})
	})

	// Sidebar: one compact rail per face.
	section(c, t, app.note(t), "Sidebar", "Navigation rail in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(18).AlignItems(ui.Start).Children(func() {
			for i, f := range []struct {
				name string
				opts []sidebar.Option
			}{
				{"Solid", []sidebar.Option{sidebar.Solid(true)}},
				{"Liquid", []sidebar.Option{sidebar.Liquid(true)}},
				{"Lens", []sidebar.Option{sidebar.LiquidWith(app.sidebarLensFace)}},
			} {
				app.sidebarSample(c, t, f.name, i, f.opts)
			}
		})
	})

	// Navigator: compact 3-module navigators in Solid, Liquid and Lens.
	section(c, t, app.note(t), "Navigator", "Folding module panes in Solid, Liquid and Lens.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for i, f := range []struct {
				name string
				opts []navigator.Option
			}{
				{"Solid", []navigator.Option{navigator.Solid(true)}},
				{"Liquid", []navigator.Option{navigator.Liquid(true)}},
				{"Lens", []navigator.Option{navigator.Lens(true)}},
			} {
				ui.Column(c).Gap(6).Width(240).Children(func() {
					ui.Text(c, f.name).FontSize(12).TextColor(app.note(t))
					opts := append([]navigator.Option{
						navigator.Name(f.name + " navigator"),
						navigator.Small(true),
						navigator.Height(160),
					}, f.opts...)
					navigator.New(c, &app.moduleFaces[i], []navigator.Item{
						{Label: "Home", Icon: iconGrid, Body: func() { ui.Text(c, f.name+" glass.").FontSize(13).TextColor(t.MutedText) }},
						{Label: "Stats", Icon: iconChart, Body: func() { ui.Text(c, "24 builds.").FontSize(13).TextColor(t.MutedText) }},
						{Label: "Prefs", Icon: iconSettings, Body: func() { ui.Text(c, "All set.").FontSize(13).TextColor(t.MutedText) }},
					}, opts...)
				})
			}
		})
	})
}

// panels shows the card in the selected skin: standard, compact with Action,
// and an interactive clickable card.
func (app *demo) panels(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Card", "Header, content and footer on the selected glass face.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			app.card(c,
				card.Title("Deploy"),
				card.Description("Ship the build to everyone on the channel."),
				card.Content(func() {
					ui.Column(c).Gap(8).Children(func() {
						app.field(c, &app.email, input.Placeholder("you@example.com"), input.Name("Email"))
						app.field(c, &app.name, input.Placeholder("Release name"), input.Name("Release name"))
					})
				}),
				card.Footer(func() {
					ui.Spacer(c)
					app.button(c, "Cancel", button.Ghost, button.SM)
					app.button(c, "Deploy", button.Primary, button.SM)
				}),
			).Width(360)

			app.card(c,
				card.Title("Storage"),
				card.Description("12 GB of 50 GB used."),
				card.Small(true),
				card.Action(func() {
					app.button(c, "Upgrade", button.Outline, button.XS)
				}),
				card.Content(func() {
					ui.Text(c, "Releases older than ninety days are dropped.").FontSize(13.5).TextColor(t.MutedText)
				}),
				card.Footer(func() {
					app.button(c, "Manage", button.Secondary, button.SM)
				}),
			).Width(260)
		})
	})

	section(c, t, app.note(t), "Interactive card", "Clickable and keyboard-focusable card with hover tint and focus ring.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			app.card(c,
				card.Title("Open workspace"),
				card.Description(fmt.Sprintf("Clicked %d times — click or press Space when focused.", app.cardClicks)),
				card.Small(true),
				card.OnClick(func() { app.cardClicks++ }),
			).Width(320)
		})
	})

	section(c, t, app.note(t), "Press motion", "DragFollow(bool) and PressGrow(bool) control press-drag following and press scaling independently.", func() {
		ui.Column(c).Gap(14).Children(func() {
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				toggle.New(c, &app.cardDragFollow, append(app.switchOptions(), toggle.SM, toggle.Label("DragFollow"))...)
				toggle.New(c, &app.cardPressGrow, append(app.switchOptions(), toggle.SM, toggle.Label("PressGrow"))...)
			})
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
				app.card(c,
					card.Title("Live playground"),
					card.Description(fmt.Sprintf("DragFollow(%v) · PressGrow(%v) — press and drag this card.", app.cardDragFollow, app.cardPressGrow)),
					card.Small(true),
					card.DragFollow(app.cardDragFollow),
					card.PressGrow(app.cardPressGrow),
				).Width(280)

				app.card(c,
					card.Title("No drag follow"),
					card.Description("DragFollow(false) — scales on press, stays put on drag."),
					card.Small(true),
					card.DragFollow(false),
				).Width(240)

				app.card(c,
					card.Title("No press grow"),
					card.Description("PressGrow(false) — follows drag without scaling up."),
					card.Small(true),
					card.PressGrow(false),
				).Width(240)

				app.card(c,
					card.Title("Static pane"),
					card.Description("DragFollow(false) + PressGrow(false) — stays completely still."),
					card.Small(true),
					card.DragFollow(false),
					card.PressGrow(false),
				).Width(240)
			})
		})
	})
}

// fields shows the text field in the selected skin: sizes, adornments, and states.
func (app *demo) fields(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Sizes", "SM (28), MD (32) and LG (36) DIPs tall.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			for _, size := range input.Sizes {
				label := upper(size.String()) + " field"
				app.field(c, &app.name, size, input.Placeholder(label), input.Name(label)).Width(180)
			}
		})
	})

	section(c, t, app.note(t), "Adornments", "Leading/trailing icons, clearable button and password visibility toggle.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			app.field(c, &app.searchQuery,
				input.Placeholder("Search components…"),
				input.Name("Search"),
				input.Leading(iconPointer),
				input.Clearable(true),
			).Width(220)
			app.field(c, &app.password,
				input.Placeholder("Password"),
				input.Name("Password"),
				input.Password(true),
				input.PasswordToggle(true),
			).Width(200)
			app.field(c, &app.email,
				input.Placeholder("you@example.com"),
				input.Name("With trailing"),
				input.Trailing(iconChevron),
				input.Clearable(true),
			).Width(220)
		})
	})

	section(c, t, app.note(t), "States", "Read-only, disabled and invalid fields with animated validation ring.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			app.field(c, &app.readOnlyVal, input.Name("ReadOnly"), input.ReadOnly(true)).Width(190)
			app.field(c, &app.email, input.Placeholder("Disabled"), input.Name("Disabled"), input.Disabled(true)).Width(160)
			app.field(c, &app.bad, input.Placeholder("you@example"), input.Name("Invalid"), input.Invalid(true)).Width(190)
		})
	})

	section(c, t, app.note(t), "Pill shape", "Pill(true) rounds single-line fields and search bars into capsules.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			app.field(c, &app.searchQuery,
				input.Placeholder("Search components…"),
				input.Name("Pill search"),
				input.Leading(iconPointer),
				input.Clearable(true),
				input.Pill(true),
			).Width(240)
			app.field(c, &app.email,
				input.Placeholder("you@example.com"),
				input.Name("Pill field"),
				input.Pill(true),
			).Width(210)
		})
	})
}

// selectItems are the options of the gallery's selects: an icon before each
// label, and one that cannot be chosen.
var selectItems = []dropdown.Item{
	{Label: "Small", Leading: iconField},
	{Label: "Medium", Leading: iconCard},
	{Label: "Large", Leading: iconTabs},
	{Label: "Extra large", Leading: iconProgress, Disabled: true},
}

var groupedSelectItems = []dropdown.Item{
	{Label: "Small", Group: "Standard", Leading: iconField},
	{Label: "Medium", Group: "Standard", Leading: iconCard},
	{Label: "Large", Group: "Standard", Leading: iconTabs},
	{Label: "Extra large", Group: "Enterprise", Divider: true, Leading: iconProgress},
	{Label: "Custom", Group: "Enterprise", Leading: iconSettings},
}

func (app *demo) selectOptions() []dropdown.Option {
	switch app.skin {
	case skinLiquid:
		return []dropdown.Option{dropdown.Liquid(true)}
	case skinLens:
		return []dropdown.Option{dropdown.LiquidWith(app.selectLensFace)}
	}
	return []dropdown.Option{dropdown.Solid(true)}
}

// selects shows the select in the selected skin: features (clearable,
// searchable with groups & dividers, custom max height), sizes and states.
func (app *demo) selects(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Features", "Clearable selection, searchable popup with groups & dividers, and custom max height.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "Clearable").FontSize(12).TextColor(app.note(t))
				opts := append(app.selectOptions(), dropdown.Name("Clearable select"),
					dropdown.Placeholder("Choose a size"), dropdown.Clearable(true))
				dropdown.New(c, &app.featureChoices[0], selectItems, opts...).Width(180)
			})
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "Searchable & grouped").FontSize(12).TextColor(app.note(t))
				opts := append(app.selectOptions(), dropdown.Name("Searchable select"),
					dropdown.Placeholder("Pick a tier"), dropdown.Searchable(true),
					dropdown.SearchPlaceholder("Filter tiers…"))
				dropdown.New(c, &app.featureChoices[1], groupedSelectItems, opts...).Width(200)
			})
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "MaxHeight 140").FontSize(12).TextColor(app.note(t))
				opts := append(app.selectOptions(), dropdown.Name("Short popup select"),
					dropdown.MaxHeight(140))
				dropdown.New(c, &app.featureChoices[2], groupedSelectItems, opts...).Width(170)
			})
		})
	})
	section(c, t, app.note(t), "Sizes", "28, 32 and 36 DIPs tall; the type, the padding and the options follow.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			for i, size := range dropdown.Sizes {
				opts := append(app.selectOptions(), dropdown.Name(upper(size.String())+" size"), size)
				dropdown.New(c, &app.sizeChoices[i], selectItems, opts...).Width(150)
			}
		})
	})
	section(c, t, app.note(t), "States", "Placeholder while nothing is chosen, disabled, and invalid.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			dropdown.New(c, &app.stateChoices[0], selectItems,
				append(app.selectOptions(), dropdown.Name("Placeholder"), dropdown.Placeholder("Choose a size"))...).Width(170)
			dropdown.New(c, &app.stateChoices[1], selectItems,
				append(app.selectOptions(), dropdown.Name("Disabled"), dropdown.Disabled(true), dropdown.Placeholder("Disabled"))...).Width(150)
			dropdown.New(c, &app.stateChoices[2], selectItems,
				append(app.selectOptions(), dropdown.Name("Invalid"), dropdown.Invalid(true), dropdown.Placeholder("Invalid"))...).Width(150)
		})
	})
	section(c, t, app.note(t), "Pill shape", "Pill(true) rounds the trigger, popup rows and outer panel into concentric capsules.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			dropdown.New(c, &app.selectChoices[0], selectItems,
				append(app.selectOptions(), dropdown.Name("Pill select"), dropdown.Pill(true))...).Width(180)
			dropdown.New(c, &app.selectChoices[1], groupedSelectItems,
				append(app.selectOptions(), dropdown.Name("Pill searchable"), dropdown.Searchable(true), dropdown.Clearable(true), dropdown.Pill(true))...).Width(200)
		})
	})
}

// selectSample is one select of the face showcase, with its caption beneath it.
func (app *demo) selectSample(c *ui.Context, t theme.Theme, name string, selected *int, opts []dropdown.Option) {
	opts = append(append([]dropdown.Option{}, opts...),
		dropdown.Name(name+" select"), dropdown.Placeholder("Choose a size"))
	ui.Column(c).Gap(7).AlignItems(ui.Start).Children(func() {
		dropdown.New(c, selected, selectItems, opts...).Width(168)
		ui.Text(c, name).FontSize(12).TextColor(app.note(t))
	})
}

// selectLensFace is the Lens select's three materials: a clear trigger, a
// frosted popup, and a clearer option lying on it, with the full optics an
// offline snapshot asks for.
func (app *demo) selectLensFace(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
	trigger := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Clear,
		Refraction: 14, Bezel: 10, Specular: true, Interactive: true,
	}
	popup := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 30, Bezel: 16, Specular: true,
	}
	option := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Clear,
		Refraction: 24, Bezel: 14, Specular: true,
	}
	return trigger, popup, option
}

// progressFaces are the three faces the progress bars are compared in: the
// stylesheet's glass, mygo's glass plugin and goglass's own Liquid Glass.
type progressFace struct {
	name string
	opts []progress.Option
}

func (app *demo) progressFaces() []progressFace {
	return []progressFace{
		{"Solid", nil},
		{"Liquid", []progress.Option{progress.Liquid(true)}},
		{"Lens", []progress.Option{progress.LiquidWith(app.progressLensFace)}},
	}
}

func (app *demo) progressOptions() []progress.Option {
	switch app.skin {
	case skinLiquid:
		return []progress.Option{progress.Liquid(true)}
	case skinLens:
		return []progress.Option{progress.LiquidWith(app.progressLensFace)}
	}
	return []progress.Option{progress.Solid(true)}
}

// progressBars shows progress bar variations in the selected skin: animated
// interactive bar, sizes, reverse & tint options, and unknown length.
func (app *demo) progressBars(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Animated", "Smooth spring transition when the determinate value updates.", func() {
		ui.Column(c).Gap(10).Children(func() {
			app.progressRow(c, t, "Animated", "Animated progress", app.progressVal,
				fmt.Sprintf("%.0f%%", app.progressVal*100), append(app.progressOptions(), progress.Animated(true)))
			ui.Row(c).Gap(8).Children(func() {
				if app.button(c, "-20%", button.Outline, button.SM).Clicked() {
					app.progressVal = max(0, app.progressVal-0.2)
				}
				if app.button(c, "+20%", button.Outline, button.SM).Clicked() {
					app.progressVal = min(1, app.progressVal+0.2)
				}
			})
		})
	})
	section(c, t, app.note(t), "Variants", "Reversed fill direction, custom tint, and indeterminate unknown length.", func() {
		ui.Column(c).Gap(12).Children(func() {
			app.progressRow(c, t, "Reverse", "Reversed progress", 0.62, "62%",
				append(app.progressOptions(), progress.Reverse(true)))
			app.progressRow(c, t, "Tinted", "Tinted progress", 0.78, "78%",
				append(app.progressOptions(), progress.Tint(t.Destructive)))
			app.progressRow(c, t, "Unknown", "Unknown progress", -1, "…", app.progressOptions())
		})
	})
	section(c, t, app.note(t), "Sizes", "4, 8 and 12 DIPs thick; the track and the fill round into a pill.", func() {
		ui.Column(c).Gap(12).Children(func() {
			for _, size := range progress.Sizes {
				name := upper(size.String())
				app.progressRow(c, t, name, name+" progress", 0.62, "62%",
					append(app.progressOptions(), size))
			}
		})
	})
}

// progressRow is one bar over its face's name, with the value beside it. The
// bar itself is named for assistive technology, and grows to the row's width.
func (app *demo) progressRow(c *ui.Context, t theme.Theme, name, label string, value float64, valueText string, opts []progress.Option) {
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, name).FontSize(12).Width(56).TextColor(app.note(t)).SingleLine()
		opts = append(append([]progress.Option{}, opts...), progress.Label(label))
		progress.New(c, value, opts...).Grow(1)
		ui.Text(c, valueText).FontSize(12).Width(36).TextColor(app.note(t)).SingleLine()
	})
}

// progressLensFace is the Lens bar's two materials: a frosted track with a
// clearer, tinted fill lying on it, with the full optics an offline snapshot
// asks for. A thin bar's lens band is thin, so the optics stay small too.
func (app *demo) progressLensFace(t theme.Theme) (ui.Material, ui.Material) {
	track := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 7, Bezel: 4, Specular: true,
	}
	fill := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Clear, Tint: t.Progress,
		Refraction: 6, Bezel: 3, Specular: true,
	}
	return track, fill
}

func (app *demo) capsuleOptions() []capsule.Option {
	switch app.skin {
	case skinLiquid:
		return []capsule.Option{capsule.Liquid(true)}
	case skinLens:
		return []capsule.Option{capsule.LiquidWith(app.capsuleLensFace)}
	}
	return []capsule.Option{capsule.Solid(true)}
}

func (app *demo) capsuleLensFace(t theme.Theme) ui.Material {
	return liquid.Material{
		SoftwareLens: app.softwareLens,
		Style:        liquid.Clear,
		Refraction:   16,
		Bezel:        11,
		Specular:     true,
	}
}

// capsules shows liquid-glass capsule meters in the selected skin: a weekly
// rhythm row with live spring transitions, auto-tint & custom tints, sizes &
// custom dimensions, and edge states.
func (app *demo) capsules(c *ui.Context, t theme.Theme) {
	days := [5]string{"T", "T", "W", "T", "F"}
	phases := [5]float64{0.2, 1.4, 2.7, 4.0, 5.2}

	section(c, t, app.note(t), "Weekly activity", "Single-layer undulating liquid fill with glass meniscus lighting and spring level transitions.", func() {
		ui.Column(c).Gap(14).Children(func() {
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.End).Children(func() {
				for i, day := range days {
					c.Key(i)
					opts := append([]capsule.Option{
						capsule.Caption(day),
						capsule.Label(fmt.Sprintf("Day %d", i+1)),
						capsule.Phase(phases[i]),
						capsule.Tooltip(fmt.Sprintf("Day %d: %d%%", i+1, int(math.Round(app.capsuleValues[i]*100)))),
					}, app.capsuleOptions()...)
					capsule.New(c, app.capsuleValues[i], opts...)
				}
			})
			ui.Row(c).Wrap().Gap(8).Children(func() {
				if app.button(c, "-15%", button.Outline, button.SM).Clicked() {
					for i := range app.capsuleValues {
						app.capsuleValues[i] = max(0, app.capsuleValues[i]-0.15)
					}
				}
				if app.button(c, "+15%", button.Outline, button.SM).Clicked() {
					for i := range app.capsuleValues {
						app.capsuleValues[i] = min(1, app.capsuleValues[i]+0.15)
					}
				}
				if app.button(c, "Reset", button.Ghost, button.SM).Clicked() {
					app.capsuleValues = [5]float64{0.78, 0.89, 0.67, 0.83, 0.79}
				}
			})
		})
	})

	section(c, t, app.note(t), "Auto-tint & tints", "AutoTint shifts to amber at <=20% and destructive at <=5%; custom tints color the liquid directly.", func() {
		ui.Row(c).Wrap().Gap(18).AlignItems(ui.End).Children(func() {
			samples := []struct {
				val     float64
				caption string
				phase   float64
				extra   capsule.Option
			}{
				{0.84, "Healthy", 0.5, capsule.AutoTint(true)},
				{0.18, "Low", 1.8, capsule.AutoTint(true)},
				{0.04, "Critical", 3.1, capsule.AutoTint(true)},
				{0.72, "Emerald", 4.3, capsule.Tint(ui.Oklch(0.66, 0.16, 155))},
				{0.58, "Violet", 5.5, capsule.Tint(ui.Oklch(0.64, 0.19, 295))},
			}
			for i, s := range samples {
				c.Key(i)
				opts := append([]capsule.Option{
					capsule.Caption(s.caption),
					capsule.Phase(s.phase),
					s.extra,
				}, app.capsuleOptions()...)
				capsule.New(c, s.val, opts...)
			}
		})
	})

	section(c, t, app.note(t), "Sizes & custom readout", "SM (44×76), MD (54×94), LG (66×114), custom dimensions and custom value text.", func() {
		ui.Row(c).Wrap().Gap(20).AlignItems(ui.End).Children(func() {
			for i, size := range capsule.Sizes {
				c.Key(i)
				name := upper(size.String())
				opts := append([]capsule.Option{
					size,
					capsule.Caption(name),
					capsule.Phase(float64(i) * 1.4),
				}, app.capsuleOptions()...)
				capsule.New(c, 0.74, opts...)
			}
			c.Key("custom")
			customOpts := append([]capsule.Option{
				capsule.Dimensions(72, 128),
				capsule.Caption("Custom"),
				capsule.ValueText("4.2h"),
				capsule.Phase(3.8),
			}, app.capsuleOptions()...)
			capsule.New(c, 0.64, customOpts...)
		})
	})

	section(c, t, app.note(t), "States", "Empty (0%), full (100%), unknown (NaN) and static (Animated false).", func() {
		ui.Row(c).Wrap().Gap(20).AlignItems(ui.End).Children(func() {
			states := []struct {
				val     float64
				caption string
				extra   []capsule.Option
			}{
				{0, "Empty", nil},
				{1, "Full", nil},
				{math.NaN(), "Unknown", nil},
				{0.62, "Static", []capsule.Option{capsule.Animated(false), capsule.Phase(1.1)}},
			}
			for i, s := range states {
				c.Key(i)
				opts := append([]capsule.Option{capsule.Caption(s.caption)}, s.extra...)
				opts = append(opts, app.capsuleOptions()...)
				capsule.New(c, s.val, opts...)
			}
		})
	})
}

// sliderOptions are the face the mode bar chose, for the slider samples that
// are not the comparison itself.
// timeBarRange is the year the gallery's time bars scrub: every day of 2026.
func (app *demo) timeBarRange() timebar.Range {
	return timebar.Range{
		Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local),
	}
}

// timeBarWideRange is three years, for the long range the gallery thins down.
func (app *demo) timeBarWideRange() timebar.Range {
	return timebar.Range{
		Start: time.Date(2023, 1, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2025, 12, 31, 0, 0, 0, 0, time.Local),
	}
}

// timeBarOptions picks the face the switcher chose for the time bars.
func (app *demo) timeBarOptions() []timebar.Option {
	switch app.skin {
	case skinLiquid:
		return []timebar.Option{timebar.Liquid(true)}
	case skinLens:
		return []timebar.Option{timebar.Lens(true)}
	}
	return []timebar.Option{timebar.Solid(true)}
}

// timeBars shows date ranges and controlled ticks on rails.
func (app *demo) timeBars(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Four edges", "A year of days on each border; the pointer previews a day, a press or a drag takes the entries there.", func() {
		ui.Row(c).Gap(16).Children(func() {
			app.timeBarPanel(c, t, timebar.Left, 0)
			app.timeBarPanel(c, t, timebar.Right, 1)
		})
		ui.Row(c).Gap(16).Children(func() {
			app.timeBarPanel(c, t, timebar.Top, 2)
			app.timeBarPanel(c, t, timebar.Bottom, 3)
		})
	})
	section(c, t, app.note(t), "A long range", "Three years on one rail: the days the rail has no room for are left out, and the months carry it.", func() {
		ui.Row(c).Gap(16).Children(func() {
			opt := append([]timebar.Option{timebar.Bottom, timebar.Floating(true)}, app.timeBarOptions()...)
			timebar.New(c, &app.tbWideDay, app.timeBarWideRange(), opt...).Width(400)
		})
	})
	section(c, t, app.note(t), "A day's label", "Rest the pointer on a rail and the day writes itself beside it; a press takes the page there.", func() {
		ui.Row(c).Gap(16).Children(func() {
			opt := append([]timebar.Option{timebar.Left, timebar.Floating(true)}, app.timeBarOptions()...)
			timebar.New(c, &app.tbDay, app.timeBarRange(), opt...).Width(48).Height(220)
		})
	})
	section(c, t, app.note(t), "Auto-hide", "Out of the way until the page scrolls or the pointer finds it; two seconds after both stop, it goes.", func() {
		app.timeBarAutoPanel(c, t)
	})
	section(c, t, app.note(t), "Discrete ticks", "The app supplies a sparse list of dates and the current highlight.", func() {
		app.timeBarDiscrete(c, t)
	})
}

func (app *demo) timeBarDiscrete(c *ui.Context, t theme.Theme) {
	ticks := []timebar.Tick{
		{ID: "2026-12-11", Label: "December 11, 2026", Level: timebar.TickMonth},
		{ID: "2026-12-02", Label: "December 2, 2026"},
		{ID: "2026-10-07", Label: "October 7, 2026", Level: timebar.TickMonth},
		{ID: "2025-08-19", Label: "August 19, 2025", Level: timebar.TickMonth},
		{ID: "undated", Label: "Capture time unavailable"},
	}
	selectTick := func(id string) { app.tbDiscreteID = id }
	opts := append([]timebar.Option{
		timebar.Label("Photo dates"),
		timebar.OnSeekID(selectTick),
		timebar.OnDrag(func(ev timebar.DragEvent) {
			if ev.Phase != timebar.DragCancel {
				selectTick(ev.ID)
			}
		}),
	}, app.timeBarOptions()...)
	ui.Row(c).FillWidth().Height(160).AlignItems(ui.Center).
		Background(t.Card).Radius(12).Children(func() {
		ui.Column(c).Grow(1).Padding(16).Children(func() {
			for _, tick := range ticks {
				if tick.ID == app.tbDiscreteID {
					ui.Text(c, tick.Label).TextColor(t.Foreground)
					break
				}
			}
		})
		timebar.NewDiscrete(c, ticks, app.tbDiscreteID, opts...)
	})
}

// timeBarAutoPanel is a rail that keeps out of sight until it is needed.
func (app *demo) timeBarAutoPanel(c *ui.Context, t theme.Theme) {
	start := app.timeBarRange().Start
	opts := append([]timebar.Option{
		timebar.Right,
		timebar.Scroll(&app.tbAutoScroll),
		timebar.AutoHide(true),
		timebar.Label("Timeline auto"),
	}, app.timeBarOptions()...)
	ui.Box(c).Height(220).Radius(12).Clip().
		Background(t.Card).Border(t.Hairline, t.Edge).Children(func() {
		ui.Row(c).Fill().Children(func() {
			ui.Scroll(c).Grow(1).FillHeight().TrackScroll(&app.tbAutoScroll).Children(func() {
				ui.Column(c).Padding(10, 12, 10, 12).Gap(6).Children(func() {
					for k := 0; k < 183; k++ {
						d := start.AddDate(0, 0, k*2)
						ui.Text(c, fmt.Sprintf("%s · entry %03d", d.Format("Mon, Jan 2"), k+1)).
							FontSize(11).TextColor(app.note(t)).SingleLine()
					}
				})
			})
			timebar.New(c, &app.tbAutoDay, app.timeBarRange(), opts...)
		})
	})
}

// timeBarPanel is one card of the four: a page of entries with the rail on the
// border the dock names.
func (app *demo) timeBarPanel(c *ui.Context, t theme.Theme, dock timebar.Dock, i int) {
	start := app.timeBarRange().Start
	// A row a day, so that a rail dragged across the year has a long page to
	// carry with it.
	entries := func(c *ui.Context) {
		ui.Column(c).Padding(10, 12, 10, 12).Gap(6).Children(func() {
			for k := 0; k < 365; k++ {
				d := start.AddDate(0, 0, k)
				ui.Text(c, fmt.Sprintf("%s · entry %03d", d.Format("Mon, Jan 2"), k+1)).
					FontSize(11).TextColor(app.note(t)).SingleLine()
			}
		})
	}
	page := func(c *ui.Context) {
		ui.Scroll(c).Grow(1).FillHeight().TrackScroll(&app.tbScrolls[i]).Children(func() { entries(c) })
	}
	opts := []timebar.Option{
		dock,
		timebar.Scroll(&app.tbScrolls[i]),
		timebar.Label("Timeline " + dock.String()),
	}
	if dock == timebar.Top || dock == timebar.Bottom {
		opts = append(opts, timebar.AxisY)
	}
	opts = append(opts, app.timeBarOptions()...)
	rail := func(c *ui.Context) { timebar.New(c, &app.tbDays[i], app.timeBarRange(), opts...) }

	ui.Box(c).Grow(1).Height(240).Radius(12).Clip().
		Background(t.Card).Border(t.Hairline, t.Edge).Children(func() {
		switch dock {
		case timebar.Left:
			ui.Row(c).Fill().Children(func() { rail(c); page(c) })
		case timebar.Right:
			ui.Row(c).Fill().Children(func() { page(c); rail(c) })
		case timebar.Top:
			ui.Column(c).Fill().Children(func() { rail(c); page(c) })
		case timebar.Bottom:
			ui.Column(c).Fill().Children(func() { page(c); rail(c) })
		}
	})
}

func (app *demo) sliderOptions() []slider.Option {
	switch app.skin {
	case skinLiquid:
		return []slider.Option{slider.Liquid(true)}
	case skinLens:
		return []slider.Option{slider.LiquidWith(app.sliderLensFace)}
	}
	return []slider.Option{slider.Solid(true)}
}

// sliders shows the slider in the selected skin: value tooltip with custom
// format, sizes, ticks on stepped/levelled tracks, disabled and tinted states.
func (app *demo) sliders(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Value tooltip", "Hold or focus the slider to show a floating formatted value bubble above the knob.", func() {
		opts := append(app.sliderOptions(),
			slider.ValueTooltip(true),
			slider.Format(func(v float64) string { return fmt.Sprintf("%.0f%%", v) }),
		)
		app.sliderSample(c, t, "Brightness", &app.sliderTipVal, 260, opts)
	})
	section(c, t, app.note(t), "Sizes", "24, 32 and 38 DIPs tall; the track, the knob and the padding follow.", func() {
		ui.Row(c).Wrap().Gap(18).AlignItems(ui.Start).Children(func() {
			for i, size := range slider.Sizes {
				opts := append(app.sliderOptions(), size)
				app.sliderSample(c, t, upper(size.String())+" size", &app.sliderSizes[i], 180, opts)
			}
		})
	})
	section(c, t, app.note(t), "Steps, ticks & states", "Stepped sliders with track tick marks, disabled, and custom tint.", func() {
		ui.Row(c).Wrap().Gap(18).AlignItems(ui.Start).Children(func() {
			stepped := append(app.sliderOptions(), slider.Step(10), slider.Ticks(true), slider.ValueTooltip(true))
			app.sliderSample(c, t, "Step 10", &app.sliderStates[1], 180, stepped)
			stepped25 := append(app.sliderOptions(), slider.Step(25), slider.Ticks(true), slider.ValueTooltip(true))
			app.sliderSample(c, t, "Step 25", &app.sliderStates[3], 180, stepped25)
			disabled := append(app.sliderOptions(), slider.Disabled(true))
			app.sliderSample(c, t, "Disabled", &app.sliderStates[0], 180, disabled)
			tinted := append(app.sliderOptions(), slider.Tint(t.Destructive))
			if app.skin == skinLens {
				tinted = []slider.Option{slider.LiquidWith(app.sliderLensFaceTinted(t.Destructive)), slider.Tint(t.Destructive)}
			}
			app.sliderSample(c, t, "Tinted", &app.sliderStates[2], 180, tinted)
		})
	})
}

func (app *demo) switchOptions() []toggle.Option {
	switch app.skin {
	case skinLiquid:
		return []toggle.Option{toggle.Liquid(true)}
	case skinLens:
		return []toggle.Option{toggle.LiquidWith(app.switchLensFace)}
	}
	return []toggle.Option{toggle.Solid(true)}
}

func (app *demo) switchLensFace(t theme.Theme, on bool) (ui.Material, ui.Material) {
	trackTint := t.Muted
	if on {
		trackTint = t.Progress
	}
	return liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular, Tint: trackTint,
		Refraction: 16, Bezel: 10, Specular: true,
	}, liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Clear,
		Refraction: 9, Bezel: 6, Specular: true,
	}
}

func (app *demo) switches(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Sizes", "SM (36×20), MD (44×24) and LG (52×28) DIPs on the selected face.", func() {
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Center).Children(func() {
			for i, size := range toggle.Sizes {
				opts := append(app.switchOptions(), size)
				app.switchSample(c, t, upper(size.String())+" size", &app.switchSizes[i], opts)
			}
		})
	})
	section(c, t, app.note(t), "States", "Off, on, disabled at half opacity, and tinted in the failure color.", func() {
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Center).Children(func() {
			app.switchSample(c, t, "Off", &app.switchStates[0], app.switchOptions())
			app.switchSample(c, t, "On", &app.switchStates[1], app.switchOptions())
			app.switchSample(c, t, "Disabled", &app.switchStates[2], append(app.switchOptions(), toggle.Disabled(true)))
			app.switchSample(c, t, "Tinted", &app.switchStates[3], append(app.switchOptions(), toggle.Tint(t.Destructive)))
		})
	})
	section(c, t, app.note(t), "Settings group", "Labeled rows inside a glass card, following the selected face.", func() {
		rows := []string{"Notifications", "Auto-update", "Reduce blur"}
		app.card(c,
			card.Title("Preferences"),
			card.Small(true),
			card.Content(func() {
				ui.Column(c).Gap(10).Children(func() {
					for i, name := range rows {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
							ui.Text(c, name).FontSize(13.5).TextColor(t.Foreground).SingleLine()
							ui.Spacer(c)
							toggle.New(c, &app.switchSettings[i], append(app.switchOptions(), toggle.SM, toggle.Label(name))...)
						})
					}
				})
			}),
		).Width(280)
	})
}

func (app *demo) switchSample(c *ui.Context, t theme.Theme, name string, on *bool, opts []toggle.Option) {
	opts = append(append([]toggle.Option{}, opts...), toggle.Label(name+" switch"))
	stateText := "Off"
	if *on {
		stateText = "On"
	}
	ui.Column(c).Gap(6).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, name).FontSize(12).TextColor(app.note(t)).SingleLine()
			ui.Text(c, stateText).FontSize(12).FontWeight(600).TextColor(t.Foreground).SingleLine()
		})
		toggle.New(c, on, opts...)
	})
}

func (app *demo) checkboxOptions() []checkbox.Option {
	switch app.skin {
	case skinLiquid:
		return []checkbox.Option{checkbox.Liquid(true)}
	case skinLens:
		return []checkbox.Option{checkbox.Lens(true)}
	}
	return []checkbox.Option{checkbox.Solid(true)}
}

func (app *demo) checkboxes(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Sizes", "SM (14), MD (16) and LG (20) DIP boxes on the selected face.", func() {
		ui.Row(c).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
			for i, size := range checkbox.Sizes {
				label := upper(size.String()) + " checkbox"
				opts := append(app.checkboxOptions(), size, checkbox.Label(label))
				checkbox.New(c, &app.cbSizes[i], opts...)
			}
		})
	})
	section(c, t, app.note(t), "States & descriptions", "Description line, indeterminate mixed state, custom tint, invalid and disabled.", func() {
		ui.Column(c).Gap(12).AlignItems(ui.Start).Children(func() {
			checkbox.New(c, &app.cbStates[0], append(app.checkboxOptions(),
				checkbox.Label("Email notifications"),
				checkbox.Description("Receive build summaries and release alerts."))...)
			checkbox.New(c, &app.cbStates[1], append(app.checkboxOptions(),
				checkbox.Label("Select all (indeterminate)"),
				checkbox.Indeterminate(true))...)
			checkbox.New(c, &app.cbStates[2], append(app.checkboxOptions(),
				checkbox.Label("Destructive tint"),
				checkbox.Tint(t.Destructive))...)
			checkbox.New(c, &app.cbStates[3], append(app.checkboxOptions(),
				checkbox.Label("Invalid required option"),
				checkbox.Invalid(true))...)
			disabled := true
			checkbox.New(c, &disabled, append(app.checkboxOptions(),
				checkbox.Label("Disabled option"),
				checkbox.Disabled(true))...)
		})
	})
}

func (app *demo) radioOptions() []radio.Option {
	switch app.skin {
	case skinLiquid:
		return []radio.Option{radio.Liquid(true)}
	case skinLens:
		return []radio.Option{radio.Lens(true)}
	}
	return []radio.Option{radio.Solid(true)}
}

func (app *demo) radios(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Vertical with descriptions", "One stop of Tab; arrows move among options.", func() {
		opts := append(app.radioOptions(), radio.Name("Plan"))
		radio.New(c, &app.radioVert, []radio.Item{
			{Label: "Starter", Description: "For personal projects and prototypes."},
			{Label: "Pro", Description: "Shared workspaces, previews and priority builds."},
			{Label: "Enterprise", Description: "Custom SLAs and dedicated runners.", Disabled: true},
		}, opts...)
	})
	section(c, t, app.note(t), "Horizontal & tinted", "Horizontal(true) lays options in a row with custom Tint.", func() {
		opts := append(app.radioOptions(), radio.Horizontal(true), radio.Tint(t.Destructive), radio.Name("Priority"))
		radio.New(c, &app.radioHoriz, radio.Labels("Low", "Medium", "High"), opts...)
	})
	section(c, t, app.note(t), "Sizes", "SM (14), MD (16) and LG (20) DIP rings.", func() {
		ui.Row(c).Wrap().Gap(28).AlignItems(ui.Start).Children(func() {
			for i, size := range radio.Sizes {
				name := upper(size.String())
				ui.Column(c).Gap(6).Children(func() {
					ui.Text(c, name).FontSize(12).TextColor(app.note(t))
					opts := append(app.radioOptions(), size, radio.Name(name+" radio"))
					radio.New(c, &app.radioSizes[i], radio.Labels("First", "Second"), opts...)
				})
			}
		})
	})
}

func (app *demo) badgeOptions() []badge.Option {
	switch app.skin {
	case skinLiquid:
		return []badge.Option{badge.Liquid(true)}
	case skinLens:
		return []badge.Option{badge.Lens(true)}
	}
	return []badge.Option{badge.Solid(true)}
}

func (app *demo) badges(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Variants", "All seven semantic variants on the selected face.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			for _, v := range badge.Variants {
				opts := append(app.badgeOptions(), v)
				badge.New(c, title(v.String()), opts...)
			}
		})
	})
	section(c, t, app.note(t), "Dots, icons & shapes", "Status Dot(true), Leading icon, and Pill(false) rounded chips.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			badge.New(c, "Online", append(app.badgeOptions(), badge.Success, badge.Dot(true))...)
			badge.New(c, "Degraded", append(app.badgeOptions(), badge.Warning, badge.Dot(true))...)
			badge.New(c, "Offline", append(app.badgeOptions(), badge.Destructive, badge.Dot(true))...)
			badge.New(c, "Settings", append(app.badgeOptions(), badge.Outline, badge.Leading(iconSettings), badge.Pill(false))...)
		})
	})
	section(c, t, app.note(t), "Sizes & removable tags", "SM, MD, LG sizes and OnDismiss removable chips.", func() {
		ui.Column(c).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				for _, sz := range badge.Sizes {
					badge.New(c, upper(sz.String()), append(app.badgeOptions(), badge.Primary, sz)...)
				}
			})
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				for i, tag := range app.badgeTags {
					idx := i
					badge.New(c, tag, append(app.badgeOptions(), badge.Outline, badge.OnDismiss(func() {
						app.badgeTags = slices.Delete(app.badgeTags, idx, idx+1)
					}))...)
				}
				if len(app.badgeTags) < 3 {
					if app.button(c, "Restore tags", button.Ghost, button.XS).Clicked() {
						app.badgeTags = []string{"Go", "Liquid Glass", "Native UI"}
					}
				}
			})
		})
	})
}

func (app *demo) dialogOptions() []dialog.Option {
	switch app.skin {
	case skinLiquid:
		return []dialog.Option{dialog.Liquid(true)}
	case skinLens:
		return []dialog.Option{dialog.Lens(true)}
	}
	return []dialog.Option{dialog.Solid(true)}
}

func (app *demo) dialogs(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Modal dialogs", "Glass dialogs centered over a dimmed backdrop; press Escape or click outside to dismiss.", func() {
		ui.Row(c).Wrap().Gap(10).Children(func() {
			if app.button(c, "Open dialog", button.Primary, button.MD).Clicked() {
				app.dialogOpen = true
			}
			if app.button(c, "Open alert dialog", button.Destructive, button.MD).Clicked() {
				app.alertOpen = true
			}
		})
	})

	dialog.New(c, &app.dialogOpen, append(app.dialogOptions(),
		dialog.Title("Edit profile"),
		dialog.Description("Changes take effect immediately across your workspace."),
		dialog.Content(func() {
			app.field(c, &app.name, input.Placeholder("Display name"), input.Name("Dialog name"))
			app.field(c, &app.email, input.Placeholder("you@example.com"), input.Name("Dialog email"))
		}),
		dialog.Footer(func() {
			if app.button(c, "Cancel", button.Ghost, button.SM).Clicked() {
				app.dialogOpen = false
			}
			if app.button(c, "Save changes", button.Primary, button.SM).Clicked() {
				app.dialogOpen = false
				app.toasts.Success("Profile saved", "Your display name has been updated.")
			}
		}),
	)...)

	dialog.New(c, &app.alertOpen, append(app.dialogOptions(),
		dialog.Title("Delete deployment?"),
		dialog.Description("This permanently removes the release and cannot be undone."),
		dialog.Alert(true),
		dialog.Width(360),
		dialog.Footer(func() {
			if app.button(c, "Keep", button.Outline, button.SM).Clicked() {
				app.alertOpen = false
			}
			if app.button(c, "Delete", button.Destructive, button.SM).Clicked() {
				app.alertOpen = false
				app.toasts.Error("Deployment deleted", "Release v1.4.2 was removed.")
			}
		}),
	)...)
}

func (app *demo) toastOptions() []toast.Option {
	switch app.skin {
	case skinLiquid:
		return []toast.Option{toast.Liquid(true)}
	case skinLens:
		return []toast.Option{toast.Lens(true)}
	}
	return []toast.Option{toast.Solid(true)}
}

func (app *demo) toastShowcase(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Live overlay stack", "Trigger auto-dismissing overlay notifications and choose where they anchor.", func() {
		ui.Column(c).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				if app.button(c, "Info toast", button.Outline, button.SM).Clicked() {
					app.toasts.Info("Sync started", "Fetching latest glass tokens.")
				}
				if app.button(c, "Success toast", button.Primary, button.SM).Clicked() {
					app.toasts.Success("Build deployed", "v1.5.0 is live on production.")
				}
				if app.button(c, "Warning toast", button.Secondary, button.SM).Clicked() {
					app.toasts.Warning("Storage 85% full", "Consider pruning old snapshots.")
				}
				if app.button(c, "Error toast", button.Destructive, button.SM).Clicked() {
					app.toasts.Error("Upload failed", "Connection timed out after 10s.")
				}
			})
			posNames := []string{"Bottom right", "Top right", "Bottom center", "Top center"}
			app.switcher(c, posNames, app.toastPos, func(i int) { app.toastPos = i })
		})
	})

	section(c, t, app.note(t), "Inline variants", "All five semantic variants rendered inline on the selected face.", func() {
		ui.Column(c).Gap(10).Children(func() {
			toast.New(c, "Default notification", append(app.toastOptions(), toast.Description("Quiet glass surface without semantic tint."))...)
			toast.New(c, "Update available", append(app.toastOptions(), toast.Info, toast.Description("Version 2.1 is ready to install."), toast.Action("Install", func() {}))...)
			toast.New(c, "Changes saved", append(app.toastOptions(), toast.Success, toast.Description("All settings synced to disk."))...)
			toast.New(c, "Rate limit approaching", append(app.toastOptions(), toast.Warning, toast.Description("90% of hourly quota used."))...)
			toast.New(c, "Connection lost", append(app.toastOptions(), toast.Destructive, toast.Description("Retrying automatically…"), toast.Action("Retry", func() {}))...)
		})
	})

	section(c, t, app.note(t), "Pill shape", "Pill(true) renders floating capsule toasts for compact single-line status feedback.", func() {
		ui.Column(c).Gap(10).Children(func() {
			toast.New(c, "Link copied to clipboard", append(app.toastOptions(), toast.Info, toast.Pill(true))...)
			toast.New(c, "Changes saved", append(app.toastOptions(), toast.Success, toast.Pill(true), toast.Action("Undo", func() {}))...)
		})
	})
}

func (app *demo) textareaOptions() []textarea.Option {
	switch app.skin {
	case skinLiquid:
		return []textarea.Option{textarea.Liquid(true)}
	case skinLens:
		return []textarea.Option{textarea.Lens(true)}
	}
	return []textarea.Option{textarea.Solid(true)}
}

func (app *demo) textareas(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Multiline & character counter", "Configurable Rows and MaxLength counter on the selected face.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			textarea.New(c, &app.notesText, append(app.textareaOptions(),
				textarea.Name("Notes"),
				textarea.Placeholder("Write a note…"),
				textarea.Rows(4),
			)...).Width(280)
			textarea.New(c, &app.promptText, append(app.textareaOptions(),
				textarea.Name("Prompt"),
				textarea.Rows(4),
				textarea.MaxLength(160),
			)...).Width(280)
		})
	})
	section(c, t, app.note(t), "States", "Read-only, disabled and invalid multiline fields.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ro := "This prompt template is read-only."
			textarea.New(c, &ro, append(app.textareaOptions(), textarea.Name("ReadOnly textarea"), textarea.Rows(2), textarea.ReadOnly(true))...).Width(200)
			dis := "Disabled notes."
			textarea.New(c, &dis, append(app.textareaOptions(), textarea.Name("Disabled textarea"), textarea.Rows(2), textarea.Disabled(true))...).Width(190)
			inv := "Too short"
			textarea.New(c, &inv, append(app.textareaOptions(), textarea.Name("Invalid textarea"), textarea.Rows(2), textarea.Invalid(true))...).Width(190)
		})
	})
}

func (app *demo) menuOptions() []menu.Option {
	switch app.skin {
	case skinLiquid:
		return []menu.Option{menu.Liquid(true)}
	case skinLens:
		return []menu.Option{menu.Lens(true)}
	}
	return []menu.Option{menu.Solid(true)}
}

func (app *demo) menus(c *ui.Context, t theme.Theme) {
	items := []menu.Item{
		{Label: "New file", Group: "Workspace", Leading: iconPlus, Shortcut: "⌘N", OnSelect: func() {
			app.toasts.Info("New file", "Created untitled.go")
		}},
		{Label: "Settings", Group: "Workspace", Leading: iconSettings, Shortcut: "⌘,", OnSelect: func() {
			app.toasts.Info("Settings", "Opened workspace preferences")
		}},
		{Label: "Show grid", Group: "View", Divider: true, Checked: &app.menuGrid},
		{Label: "Show rulers", Group: "View", Checked: &app.menuRulers},
		{Label: "Delete project", Divider: true, Destructive: true, Leading: iconTrash, Shortcut: "⌘⌫", OnSelect: func() {
			app.toasts.Error("Deleted", "Project moved to trash")
		}},
	}
	section(c, t, app.note(t), "Action menu", "Groups, icons, shortcuts, checkable items and destructive actions on the selected face.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			menu.New(c, "Actions", items, append(app.menuOptions(), menu.Leading(iconSettings))...)
			menu.New(c, "Disabled", items, append(app.menuOptions(), menu.Disabled(true))...)
		})
	})
	section(c, t, app.note(t), "Sizes", "SM (28), MD (32) and LG (36) DIP triggers.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			for _, sz := range menu.Sizes {
				menu.New(c, upper(sz.String())+" menu", items, append(app.menuOptions(), sz)...)
			}
		})
	})
	section(c, t, app.note(t), "Pill shape", "Pill(true) rounds the trigger and popup menu rows into concentric capsules.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			menu.New(c, "Pill actions", items, append(app.menuOptions(), menu.Leading(iconSettings), menu.Pill(true))...)
			menu.New(c, "Pill LG", items, append(app.menuOptions(), menu.LG, menu.Pill(true))...)
		})
	})
}

func (app *demo) popoverOptions() []popover.Option {
	switch app.skin {
	case skinLiquid:
		return []popover.Option{popover.Liquid(true)}
	case skinLens:
		return []popover.Option{popover.Lens(true)}
	}
	return []popover.Option{popover.Solid(true)}
}

func (app *demo) popovers(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Anchored popovers", "Click a trigger to open custom glass content anchored below or beside it.", func() {
		ui.Row(c).Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
			btn1 := app.button(c, "Quick filters", button.Outline, button.MD, button.Leading(iconSettings))
			if btn1.Clicked() {
				app.popoverOpen = !app.popoverOpen
			}
			popover.New(c, btn1.Element, &app.popoverOpen, func() {
				checkbox.New(c, &app.menuGrid, append(app.checkboxOptions(), checkbox.Label("Show grid"))...)
				checkbox.New(c, &app.menuRulers, append(app.checkboxOptions(), checkbox.Label("Show rulers"))...)
			}, append(app.popoverOptions(),
				popover.Title("View filters"),
				popover.Description("Toggle overlays on the canvas."),
				popover.Width(240),
				popover.BottomStart,
			)...)

			btn2 := app.button(c, "Open to right", button.Secondary, button.MD, button.Trailing(iconChevron))
			if btn2.Clicked() {
				app.popoverRight = !app.popoverRight
			}
			popover.New(c, btn2.Element, &app.popoverRight, func() {
				ui.Text(c, "Anchored with popover.RightStart.").FontSize(13).TextColor(t.MutedText)
				if app.button(c, "Done", button.Primary, button.XS).Clicked() {
					app.popoverRight = false
				}
			}, append(app.popoverOptions(),
				popover.Title("Side panel"),
				popover.Width(220),
				popover.RightStart,
			)...)
		})
	})
}

type popupTuneState struct {
	openMs        float64
	closeMs       float64
	bounce        float64
	gap           float64
	merge         float64
	pinchStart    float64
	pinchEnd      float64
	leadPower     float64
	sizeStart     float64
	refraction    float64
	bezel         float64
	dispersion    float64
	radius        float64
	excludeAnchor bool
	groups        bool
	scrub         bool
	scrubVal      float64
}

func defaultPopupTune() popupTuneState {
	return popupTuneState{
		openMs:        550,
		closeMs:       350,
		bounce:        0.24,
		gap:           20,
		merge:         56,
		pinchStart:    0.60,
		pinchEnd:      0.95,
		leadPower:     0.88,
		sizeStart:     0.10,
		refraction:    38,
		bezel:         18,
		dispersion:    0.18,
		radius:        20,
		excludeAnchor: true,
		scrub:         false,
		scrubVal:      0.45,
	}
}

func (app *demo) popupOptions() []popup.Option {
	p := app.popupTune
	opts := []popup.Option{
		popup.OpenDuration(time.Duration(p.openMs) * time.Millisecond),
		popup.CloseDuration(time.Duration(p.closeMs) * time.Millisecond),
		popup.Bounce(p.bounce),
		popup.Gap(float32(p.gap)),
		popup.Merge(float32(p.merge)),
		popup.PinchStart(float32(p.pinchStart)),
		popup.PinchEnd(float32(p.pinchEnd)),
		popup.LeadPower(float32(p.leadPower)),
		popup.SizeStart(float32(p.sizeStart)),
		popup.Refraction(float32(p.refraction)),
		popup.Bezel(float32(p.bezel)),
		popup.Dispersion(float32(p.dispersion)),
		popup.Radius(float32(p.radius)),
		popup.ExcludeAnchor(p.excludeAnchor),
		popup.Groups(p.groups),
	}
	switch app.skin {
	case skinLiquid:
		opts = append(opts, popup.Liquid(true))
	case skinSolid:
		opts = append(opts, popup.Solid(true))
	default:
		opts = append(opts, popup.Lens(true))
	}
	return opts
}

func (app *demo) popupSliderRow(c *ui.Context, t theme.Theme, label string, val *float64, lo, hi, step float64, format func(float64) string) {
	ui.Column(c).Gap(4).Grow(1).Shrink(1).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(t.Foreground).SingleLine()
			ui.Text(c, format(*val)).FontSize(11.5).TextColor(t.MutedText).SingleLine()
		})
		opts := append(app.sliderOptions(), slider.SM, slider.Step(step), slider.Label(label))
		slider.New(c, val, lo, hi, opts...).FillWidth()
	})
}

func (app *demo) popups(c *ui.Context, t theme.Theme) {
	p := &app.popupTune
	track := func(pop popup.Popup) {
		if pop.Progress() > 0 || pop.Elapsed() > 0 {
			app.popupLast = pop
		}
	}

	section(c, t, app.note(t), "Liquid separation from buttons", "Use the slow-motion presets to compare how the panel moves and the liquid bridge lets go.", func() {
		// Live telemetry readout + quick slow-mo speed presets.
		ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
			status := fmt.Sprintf("t = %.2fs  ·  travel = %.2f  ·  merge = %.1f DIP",
				app.popupLast.Elapsed().Seconds(), app.popupLast.Progress(), app.popupLast.MergeRadius())
			badge.New(c, status, badge.Outline, badge.SM)
			if app.button(c, "0.70s", button.Ghost, button.XS).Clicked() {
				p.openMs = 700
				p.closeMs = 400
				p.scrub = false
			}
			if app.button(c, "2.0s Slow", button.Ghost, button.XS).Clicked() {
				p.openMs = 2000
				p.closeMs = 1500
				p.scrub = false
			}
			if app.button(c, "4.0s Ultra-Slow", button.Ghost, button.XS).Clicked() {
				p.openMs = 4000
				p.closeMs = 3000
				p.scrub = false
			}
			if app.button(c, "Reset defaults", button.Outline, button.XS).Clicked() {
				*p = defaultPopupTune()
			}
		})

		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
			btnShare := app.button(c, "Share", button.Glass, button.MD, button.Leading(iconSparkle))
			if btnShare.Clicked() {
				app.popupShare = !app.popupShare
			}
			shareOpts := append(app.popupOptions(),
				popup.Title("Share document"),
				popup.Description("Emerges from the button without covering it."),
				popup.Closable(true),
				popup.Width(270),
				popup.BottomStart,
				popup.Footer(func() {
					if app.button(c, "Cancel", button.Ghost, button.XS).Clicked() {
						app.popupShare = false
					}
					if app.button(c, "Copy link", button.Primary, button.XS).Clicked() {
						app.popupShare = false
						app.toasts.Success("Link copied", "Ready to paste anywhere.")
					}
				}),
			)
			if p.scrub {
				shareOpts = append(shareOpts, popup.ManualProgress(float32(p.scrubVal)))
			}
			track(popup.New(c, btnShare, &app.popupShare, func() {
				checkbox.New(c, &app.menuGrid, append(app.checkboxOptions(), checkbox.Label("Allow editing"))...)
				checkbox.New(c, &app.menuRulers, append(app.checkboxOptions(), checkbox.Label("Notify collaborators"))...)
			}, shareOpts...))

			btnRight := app.button(c, "Expand right", button.Outline, button.MD, button.Trailing(iconChevron))
			if btnRight.Clicked() {
				app.popupRight = !app.popupRight
			}
			track(popup.New(c, btnRight, &app.popupRight, func() {
				ui.Text(c, "Separates horizontally with popup.RightStart.").FontSize(13).TextColor(t.MutedText)
				if app.button(c, "Close", button.Secondary, button.XS).Clicked() {
					app.popupRight = false
				}
			}, append(app.popupOptions(),
				popup.Title("Inspector"),
				popup.Width(240),
				popup.RightStart,
			)...))

			btnCircle := app.button(c, "", button.Glass, button.IconLG, button.Circle(true), button.Name("Quick controls"), button.Leading(iconSettings))
			if btnCircle.Clicked() {
				app.popupCircle = !app.popupCircle
			}
			track(popup.New(c, btnCircle, &app.popupCircle, func() {
				checkbox.New(c, &app.menuGrid, append(app.checkboxOptions(), checkbox.Label("Snap to grid"))...)
				checkbox.New(c, &app.menuRulers, append(app.checkboxOptions(), checkbox.Label("Show guides"))...)
			}, append(app.popupOptions(),
				popup.Title("Quick controls"),
				popup.Description("Morphed from a circular icon button."),
				popup.Width(240),
				popup.BottomCenter,
			)...))

			btnTint := app.button(c, "Tinted glass", button.Primary, button.MD, button.Circle(true))
			if btnTint.Clicked() {
				app.popupTinted = !app.popupTinted
			}
			track(popup.New(c, btnTint, &app.popupTinted, func() {
				ui.Text(c, "Luminance-modulated tint matching Glass-HQ/liquid-glass optics.").FontSize(13).TextColor(t.MutedText)
			}, append(app.popupOptions(),
				popup.Title("Accent surface"),
				popup.Closable(true),
				popup.Width(250),
				popup.Tint(t.Primary.Alpha(0.28)),
				popup.BottomStart,
			)...))

			// The Liquidum GlassGroup union, copied for comparison: the same
			// Share popup, but the smooth-minimum width follows only the angle
			// between the facing normals and Merge.
			btnGroups := app.button(c, "Groups fusion", button.Glass, button.MD, button.Leading(iconSparkle))
			if btnGroups.Clicked() {
				app.popupGroups = !app.popupGroups
			}
			track(popup.New(c, btnGroups, &app.popupGroups, func() {
				ui.Text(c, "The whole facing edge melts together; there is no localized liquid neck.").FontSize(13).TextColor(t.MutedText)
			}, append(app.popupOptions(),
				popup.Groups(true),
				popup.Title("Groups fusion"),
				popup.Description("Liquidum's broad GlassGroup union, copied for comparison."),
				popup.Width(270),
				popup.BottomStart,
			)...))
		})

		ui.Text(c, "Groups fusion uses popup.Groups(true): the blend width follows only the facing normals and Merge; the bridge window, root meniscus and neck bias are bypassed.").FontSize(12).TextColor(t.MutedText)
	})

	section(c, t, app.note(t), "Parameter tuning lab", "Adjust timing, separation trajectory, adhesion pinch-off and glass optics live. Enable Manual scrub to freeze and drag Share's progress.", func() {
		app.card(c, card.Content(func() {
			ui.Column(c).Gap(12).Children(func() {
				// Toggles row: ExcludeAnchor + Manual scrub.
				ui.Row(c).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
					toggle.New(c, &p.excludeAnchor, append(app.switchOptions(), toggle.SM, toggle.Label("Exclude button interior"))...)
					toggle.New(c, &p.groups, append(app.switchOptions(), toggle.SM, toggle.Label("Liquidum Groups union"))...)
					toggle.New(c, &p.scrub, append(app.switchOptions(), toggle.SM, toggle.Label("Manual scrub (Share)"))...)
				})
				if p.scrub {
					app.popupSliderRow(c, t, "Scrub progress (Share)", &p.scrubVal, 0, 1, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
				}

				// Row 1: Timing & Spring
				ui.Row(c).Gap(16).Children(func() {
					app.popupSliderRow(c, t, "Open duration", &p.openMs, 200, 5000, 50, func(v float64) string {
						return fmt.Sprintf("%.2fs", v/1000)
					})
					app.popupSliderRow(c, t, "Close duration", &p.closeMs, 200, 4000, 50, func(v float64) string {
						return fmt.Sprintf("%.2fs", v/1000)
					})
					app.popupSliderRow(c, t, "Spring bounce", &p.bounce, 0, 0.45, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
				})

				// Row 2: Gap, Merge, PinchStart, PinchEnd
				ui.Row(c).Gap(16).Children(func() {
					app.popupSliderRow(c, t, "Gap (distance)", &p.gap, 4, 80, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
					app.popupSliderRow(c, t, "Merge (adhesion)", &p.merge, 0, 120, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
				})
				ui.Row(c).Gap(16).Children(func() {
					app.popupSliderRow(c, t, "Pinch start", &p.pinchStart, 0.20, 0.95, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
					app.popupSliderRow(c, t, "Pinch end", &p.pinchEnd, 0.40, 1.00, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
				})

				// Row 3: Trajectory curves
				ui.Row(c).Gap(16).Children(func() {
					app.popupSliderRow(c, t, "Lead power (pull curve)", &p.leadPower, 0.25, 1.50, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
					app.popupSliderRow(c, t, "Size grow start", &p.sizeStart, 0.00, 0.60, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
				})

				// Row 4: Optics
				ui.Row(c).Gap(16).Children(func() {
					app.popupSliderRow(c, t, "Refraction", &p.refraction, 0, 80, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
					app.popupSliderRow(c, t, "Bezel depth", &p.bezel, 4, 40, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
					app.popupSliderRow(c, t, "Dispersion", &p.dispersion, 0, 0.45, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
					app.popupSliderRow(c, t, "Corner radius", &p.radius, 6, 36, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
				})
			})
		})).FillWidth()
	})
}

func (app *demo) accordionOptions() []accordion.Option {
	switch app.skin {
	case skinLiquid:
		return []accordion.Option{accordion.Liquid(true)}
	case skinLens:
		return []accordion.Option{accordion.Lens(true)}
	}
	return []accordion.Option{accordion.Solid(true)}
}

func (app *demo) accordions(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Single-open accordion", "Opening one section collapses the others; supports icons, subtitles and badges.", func() {
		accordion.New(c, []accordion.Item{
			{
				Title: "Reasoning trace", Subtitle: "3 steps · 420 ms", Leading: iconChart, DefaultOpen: true,
				Body: func() {
					ui.Text(c, "1. Resolved design tokens from theme.\n2. Sampled backdrop blur.\n3. Rendered hairline rim.").FontSize(13).TextColor(t.MutedText)
				},
			},
			{
				Title: "Tool calls", Badge: "2", Leading: iconSettings,
				Body: func() {
					ui.Text(c, "read_file(gallery.go), run_command(go test)").FontSize(13).TextColor(t.MutedText)
				},
			},
			{
				Title: "Disabled section", Disabled: true,
				Body: func() { ui.Text(c, "Unavailable") },
			},
		}, app.accordionOptions()...).Width(440)
	})
	section(c, t, app.note(t), "Multi-open compact", "Multiple(true) + Small(true) lets several sections remain expanded together.", func() {
		accordion.New(c, []accordion.Item{
			{Title: "Appearance", DefaultOpen: true, Body: func() {
				ui.Text(c, "Follows system light and dark mode automatically.").FontSize(12.5).TextColor(t.MutedText)
			}},
			{Title: "Accessibility", DefaultOpen: true, Body: func() {
				ui.Text(c, "Respects ReduceMotion, ReduceTransparency and HighContrast.").FontSize(12.5).TextColor(t.MutedText)
			}},
		}, append(app.accordionOptions(), accordion.Multiple(true), accordion.Small(true))...).Width(440)
	})
}

func (app *demo) alertOptions() []alert.Option {
	switch app.skin {
	case skinLiquid:
		return []alert.Option{alert.Liquid(true)}
	case skinLens:
		return []alert.Option{alert.Lens(true)}
	}
	return []alert.Option{alert.Solid(true)}
}

func (app *demo) alerts(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Semantic variants", "Default, Info, Success, Warning and Destructive callouts on the selected face.", func() {
		ui.Column(c).Gap(10).Width(460).Children(func() {
			alert.New(c, "Neutral callout", append(app.alertOptions(), alert.Description("Quiet glass surface for general notes."))...).FillWidth()
			alert.New(c, "New version available", append(app.alertOptions(), alert.Info, alert.Description("goglass v0.2 includes 24 glass components."))...).FillWidth()
			alert.New(c, "Deployment succeeded", append(app.alertOptions(), alert.Success, alert.Description("All health checks passed across 3 regions."))...).FillWidth()
			alert.New(c, "Storage at 90%", append(app.alertOptions(), alert.Warning, alert.Description("Prune old artifacts to free disk space."), alert.Action("Manage", func() {
				app.toasts.Info("Storage", "Opened storage manager.")
			}))...).FillWidth()
			alert.New(c, "Authentication expired", append(app.alertOptions(), alert.Destructive, alert.Description("Sign in again to resume syncing."))...).FillWidth()
		})
	})
	section(c, t, app.note(t), "Dismissible", "Inline alert with OnDismiss close button.", func() {
		if !app.alertDismissed {
			alert.New(c, "Tip: press Tab to inspect focus rings", append(app.alertOptions(),
				alert.Info,
				alert.OnDismiss(func() { app.alertDismissed = true }),
			)...).Width(460)
		} else if app.button(c, "Restore alert", button.Outline, button.SM).Clicked() {
			app.alertDismissed = false
		}
	})
}

func (app *demo) avatarOptions() []avatar.Option {
	switch app.skin {
	case skinLiquid:
		return []avatar.Option{avatar.Liquid(true)}
	case skinLens:
		return []avatar.Option{avatar.Lens(true)}
	}
	return []avatar.Option{avatar.Solid(true)}
}

func (app *demo) avatars(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Sizes & presence", "SM (28), MD (36), LG (44) and XL (56) DIPs with Online, Away, Busy and Offline dots.", func() {
		presences := []avatar.Presence{avatar.Online, avatar.Away, avatar.Busy, avatar.Offline}
		ui.Row(c).Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
			for i, sz := range avatar.Sizes {
				avatar.New(c, "Ada Lovelace", append(app.avatarOptions(), sz, avatar.Status(presences[i]))...)
			}
			if app.photo != nil {
				avatar.New(c, "Lake photo", append(app.avatarOptions(), avatar.LG, avatar.Image(app.photo), avatar.Status(avatar.Online))...)
			}
		})
	})
	section(c, t, app.note(t), "Shapes, tints & overlapping group", "Square(true), custom Tint and avatar.Group with overflow counter.", func() {
		ui.Row(c).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
			avatar.New(c, "Design System", append(app.avatarOptions(), avatar.MD, avatar.Square(true), avatar.Tint(t.Progress))...)
			avatar.New(c, "Alert Bot", append(app.avatarOptions(), avatar.MD, avatar.Square(true), avatar.Tint(t.Destructive))...)
			avatar.Group(c, []avatar.Member{
				{Name: "Ada Lovelace", Status: avatar.Online},
				{Name: "Grace Hopper", Tint: t.Progress},
				{Name: "Linus Torvalds"},
				{Name: "Ken Thompson"},
				{Name: "Rob Pike"},
			}, 3, append(app.avatarOptions(), avatar.MD)...)
		})
	})
}

func (app *demo) skeletonOptions() []skeleton.Option {
	switch app.skin {
	case skinLiquid:
		return []skeleton.Option{skeleton.Liquid(true)}
	case skinLens:
		return []skeleton.Option{skeleton.Lens(true)}
	}
	return []skeleton.Option{skeleton.Solid(true)}
}

func (app *demo) skeletons(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Card skeleton", "Circle avatar, title bar and multi-line shimmer placeholders on the selected face.", func() {
		app.card(c,
			card.Small(true),
			card.Content(func() {
				ui.Column(c).Gap(12).Children(func() {
					ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
						skeleton.New(c, 40, 40, append(app.skeletonOptions(), skeleton.Circle(true))...)
						ui.Column(c).Grow(1).Gap(6).Children(func() {
							skeleton.New(c, 140, 14, app.skeletonOptions()...)
							skeleton.New(c, 96, 10, app.skeletonOptions()...)
						})
					})
					skeleton.Lines(c, 3, app.skeletonOptions()...)
				})
			}),
		).Width(320)
	})
	section(c, t, app.note(t), "Static (unanimated)", "Animated(false) renders a still glass placeholder.", func() {
		ui.Column(c).Gap(8).Width(280).Children(func() {
			skeleton.New(c, 220, 14, append(app.skeletonOptions(), skeleton.Animated(false))...)
			skeleton.New(c, 160, 14, append(app.skeletonOptions(), skeleton.Animated(false))...)
		})
	})
}

func (app *demo) breadcrumbOptions() []breadcrumb.Option {
	switch app.skin {
	case skinLiquid:
		return []breadcrumb.Option{breadcrumb.Liquid(true)}
	case skinLens:
		return []breadcrumb.Option{breadcrumb.Lens(true)}
	}
	return []breadcrumb.Option{breadcrumb.Solid(true)}
}

func (app *demo) breadcrumbs(c *ui.Context, t theme.Theme) {
	all := []breadcrumb.Item{
		{Label: "Workspace", Leading: iconGrid},
		{Label: "goglass"},
		{Label: "Components"},
		{Label: "Breadcrumb"},
	}
	depth := max(1, min(app.crumbDepth+1, len(all)))
	section(c, t, app.note(t), "Interactive pill & bare trail", "Click any ancestor crumb to navigate up; reset restores the full path.", func() {
		ui.Column(c).Gap(10).AlignItems(ui.Start).Children(func() {
			breadcrumb.New(c, all[:depth], append(app.breadcrumbOptions(),
				breadcrumb.OnSelect(func(i int) { app.crumbDepth = i }),
			)...)
			breadcrumb.New(c, all[:depth], append(app.breadcrumbOptions(),
				breadcrumb.Pill(false),
				breadcrumb.Separator("/"),
				breadcrumb.OnSelect(func(i int) { app.crumbDepth = i }),
			)...)
			if depth < len(all) {
				if app.button(c, "Reset path", button.Ghost, button.XS).Clicked() {
					app.crumbDepth = len(all) - 1
				}
			}
		})
	})
	section(c, t, app.note(t), "Sizes", "SM, MD and LG glass pills.", func() {
		ui.Column(c).Gap(8).AlignItems(ui.Start).Children(func() {
			for _, sz := range breadcrumb.Sizes {
				breadcrumb.New(c, breadcrumb.Labels("Home", "Docs", upper(sz.String())),
					append(app.breadcrumbOptions(), sz)...)
			}
		})
	})
}

func (app *demo) separators(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Horizontal & labeled", "Two-tone glass bevel hairline, plain or with a centered label.", func() {
		app.card(c,
			card.Small(true),
			card.Content(func() {
				ui.Column(c).Gap(12).Children(func() {
					ui.Text(c, "Account settings").FontSize(13.5).FontWeight(500).TextColor(t.Foreground)
					separator.New(c)
					ui.Text(c, "Notifications & security").FontSize(13).TextColor(t.MutedText)
					separator.New(c, separator.Label("OR"))
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "Docs").FontSize(13).TextColor(t.Foreground)
						separator.New(c, separator.Vertical(true), separator.Length(16))
						ui.Text(c, "Changelog").FontSize(13).TextColor(t.Foreground)
						separator.New(c, separator.Vertical(true), separator.Length(16))
						ui.Text(c, "License").FontSize(13).TextColor(t.Foreground)
					})
				})
			}),
		).Width(360)
	})
}

// sliderSample is one slider with its face's name and value above it.
func (app *demo) sliderSample(c *ui.Context, t theme.Theme, name string, value *float64, width float32, opts []slider.Option) {
	opts = append(append([]slider.Option{}, opts...), slider.Label(name+" slider"))
	ui.Column(c).Gap(8).Width(width).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, name).FontSize(12).TextColor(app.note(t)).SingleLine()
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("%.0f", *value)).FontSize(12).FontWeight(600).
				TextColor(t.Foreground).SingleLine()
		})
		slider.New(c, value, 0, 100, opts...).FillWidth()
	})
}

// sliderLensFace is the Lens slider's three materials: a frosted track, a
// clearer tinted fill lying in it, and a knob of the clearest glass on top,
// both in the progress bar's azure, with the full optics an offline snapshot
// asks for. A thin track's lens band is thin, so the optics stay small.
func (app *demo) sliderLensFace(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
	return app.sliderLensFaceTinted(ui.Transparent)(t)
}

func (app *demo) sliderLensFaceTinted(tint ui.Color) slider.Face {
	return func(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
		if tint == ui.Transparent {
			tint = t.Progress
		}
		track := liquid.Material{
			SoftwareLens: app.softwareLens, Style: liquid.Regular,
			Refraction: 5, Bezel: 3, Specular: true,
		}
		fill := liquid.Material{
			SoftwareLens: app.softwareLens, Style: liquid.Clear, Tint: tint,
			Refraction: 5, Bezel: 3, Specular: true,
		}
		knob := liquid.Material{
			SoftwareLens: app.softwareLens, Style: liquid.Clear, Tint: tint,
			Refraction: 9, Bezel: 6, Specular: true,
		}
		return track, fill, knob
	}
}

// switcher builds a row of small buttons choosing one of names.
func (app *demo) switcher(c *ui.Context, names []string, chosen int, set func(int)) {
	ui.Row(c).Shrink(0).Gap(2).Children(func() {
		for i, name := range names {
			variant := button.Ghost
			if chosen == i {
				variant = button.Secondary
			}
			if app.button(c, name, variant, button.SM).Clicked() {
				set(i)
			}
		}
	})
}

// densityControl is the header's slider for the Glitter backdrop: how much of
// the sheet's dust still catches the light. It is built only while Glitter is
// chosen, since it says nothing about the other backdrops, and wears the face
// the mode bar chose, as every control does. It steps by whole percent, which
// is the sheet's own granularity.
func (app *demo) densityControl(c *ui.Context, t theme.Theme) {
	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, "Density").FontSize(12).TextColor(app.note(t)).SingleLine()
		opts := append(app.sliderOptions(), slider.SM, slider.Step(1), slider.Label("Glitter density"))
		slider.New(c, &app.glitter.density, 0, 100, opts...).Width(120)
		ui.Text(c, fmt.Sprintf("%.0f%%", app.glitter.density)).FontSize(12).
			FontWeight(600).TextColor(t.Foreground).SingleLine()
	})
}

func (app *demo) variants(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Variants", "Every look is one pane: the finish is at the edge, never across the face.", func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			for _, v := range button.Variants {
				app.button(c, title(v.String()), v, button.MD)
			}
		})
	})
}

func (app *demo) finish(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Edge light", "Edge sets the strength of the rim. EdgeEnds can taper it toward the corners.", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "Tapered", button.Primary, button.MD, button.EdgeEnds(0.45))
			app.button(c, "100", button.Primary, button.MD)
			app.button(c, "75", button.Primary, button.MD, button.Edge(0.75))
			app.button(c, "40", button.Primary, button.MD, button.Edge(0.4))
			app.button(c, "Glass", button.Glass, button.MD)
			app.button(c, "Outline", button.Outline, button.MD)
		})
	})
}

func (app *demo) sizes(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Sizes", "24, 28, 32 and 36 DIPs tall; the radius follows the size.", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			for _, s := range button.Sizes {
				app.button(c, upper(s.String()), button.Outline, s)
			}
			ui.Spacer(c)
			for _, s := range button.IconSizes {
				app.button(c, "", s, button.Outline, button.Name("Settings"), button.Leading(iconSettings))
			}
		})
	})
}

func (app *demo) icons(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Icons", "The padding narrows on the side an icon sits on, as the stylesheet does.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "New file", button.Primary, button.MD, button.Leading(iconPlus))
			app.button(c, "Continue", button.Secondary, button.MD, button.Trailing(iconChevron))
			app.button(c, "Move up", button.Outline, button.MD, button.Leading(iconArrowUp))
			app.button(c, "Delete", button.Destructive, button.MD, button.Leading(iconTrash))
			app.button(c, "Add", button.Glass, button.Icon, button.Name("Add"), button.Leading(iconPlus))
			app.button(c, "Settings", button.Ghost, button.IconSM, button.Name("Settings"), button.Leading(iconSettings))
		})
	})
}

// pillButtons shows Pill(true) across variants in the selected skin.
func (app *demo) pillButtons(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Pill buttons", "Pill(true) rounds buttons into capsules with extra horizontal padding on the selected face.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "Pill primary", button.Primary, button.MD, button.Pill(true))
			app.button(c, "Pill outline", button.Outline, button.MD, button.Pill(true))
			app.button(c, "Pill secondary", button.Secondary, button.MD, button.Pill(true))
			app.button(c, "Pill glass", button.Glass, button.MD, button.Pill(true))
			app.button(c, "Pill destructive", button.Destructive, button.MD, button.Pill(true))
			app.button(c, "Pill continue", button.Primary, button.MD, button.Pill(true), button.Trailing(iconChevron))
		})
	})
}

// roundButtons shows Circle(true) across variants in the selected skin.
func (app *demo) roundButtons(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Round buttons", "Circle(true) rounds icon buttons into circles on the selected face.", func() {
		ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
			app.button(c, "", button.IconLG, button.Glass, button.Circle(true), button.Name("Round glass"), button.Leading(iconPlus))
			app.button(c, "", button.IconLG, button.Primary, button.Circle(true), button.Name("Round primary"), button.Leading(iconArrowUp))
			app.button(c, "", button.IconLG, button.Outline, button.Circle(true), button.Name("Round outline"), button.Leading(iconSettings))
			app.button(c, "", button.IconLG, button.Destructive, button.Circle(true), button.Name("Round destructive"), button.Leading(iconTrash))
		})
	})
}

func (app *demo) tabOptions() []tabs.Option {
	switch app.skin {
	case skinLiquid:
		return []tabs.Option{tabs.Liquid(true)}
	case skinLens:
		return []tabs.Option{tabs.LiquidWith(app.tabLensFace)}
	}
	return []tabs.Option{tabs.Solid(true)}
}

// The tabs the gallery's bars show: an icon, a label, and one tab that cannot
// be chosen, so the disabled look is beside the others.
var tabLabels = []string{"Overview", "Analytics", "Reports", "Settings"}

var tabItems = []tabs.Item{
	{Label: tabLabels[0], Leading: iconGrid},
	{Label: tabLabels[1], Leading: iconChart},
	{Label: tabLabels[2], Disabled: true},
	{Label: tabLabels[3], Leading: iconSettings},
}

// tabBars shows tab bar layouts, badges, equal width and sizes in the selected skin.
func (app *demo) tabBars(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Layouts", "Horizontal row and icon-above-label stacked mode sharing one choice.", func() {
		ui.Column(c).Gap(10).Children(func() {
			app.tabRow(c, t, "Row", app.tabOptions(), false)
			app.tabRow(c, t, "Stacked", app.tabOptions(), true)
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Showing").FontSize(12).TextColor(app.note(t))
				ui.Text(c, tabLabels[app.tab]).FontSize(12).FontWeight(600).TextColor(t.Foreground)
			})
		})
	})
	section(c, t, app.note(t), "Badges & equal width", "Equal(true) distributes tabs evenly across a fixed width, with optional Badge pills.", func() {
		badgeItems := []tabs.Item{
			{Label: "Inbox", Badge: "3"},
			{Label: "Review", Badge: "12"},
			{Label: "Archive"},
		}
		opts := append(app.tabOptions(), tabs.Equal(true), tabs.Name("Equal tabs"))
		tabs.New(c, &app.tabEqual, badgeItems, opts...).Width(360)
	})
	section(c, t, app.note(t), "Sizes", "SM (28), MD (32) and LG (36) DIPs tall.", func() {
		ui.Column(c).Gap(10).Children(func() {
			for i, size := range tabs.Sizes {
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					name := upper(size.String())
					ui.Text(c, name).FontSize(12).Width(48).TextColor(app.note(t))
					opts := append(app.tabOptions(), size, tabs.Name(name+" tabs"))
					tabs.New(c, &app.tabSizes[i], tabs.Labels("Overview", "Metrics", "Settings"), opts...)
				})
			}
		})
	})
	section(c, t, app.note(t), "Pill & rounded shapes", "Pill(true) and Pill(false) explicitly choose capsule or rounded-rect bars on any skin.", func() {
		ui.Column(c).Gap(10).Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Pill(true)").FontSize(12).Width(68).TextColor(app.note(t))
				tabs.New(c, &app.tabSizes[1], tabs.Labels("Overview", "Metrics", "Settings"), append(app.tabOptions(), tabs.Pill(true), tabs.Name("Pill tabs"))...)
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Pill(false)").FontSize(12).Width(68).TextColor(app.note(t))
				tabs.New(c, &app.tabSizes[1], tabs.Labels("Overview", "Metrics", "Settings"), append(app.tabOptions(), tabs.Pill(false), tabs.Name("Rounded tabs"))...)
			})
		})
	})
	section(c, t, app.note(t), "Docked", "Top and Bottom dock the bar to a window's border: its outer corners square to it, its sides run straight into the frame, its pane's bloom stops there, and a press grows inward.", func() {
		ui.Row(c).Wrap().Gap(18).AlignItems(ui.Start).Children(func() {
			for _, f := range []struct {
				name string
				side tabs.Side
			}{
				{"Top docked tabs", tabs.Top},
				{"Bottom docked tabs", tabs.Bottom},
			} {
				app.dockedWindow(c, t, f.name, f.side)
			}
		})
	})
}

// dockedWindow is a window frame with the bar fused to its top or bottom
// border: the bar runs border to corner, and the frame clips the corners the
// window itself rounds, as a real one would.
func (app *demo) dockedWindow(c *ui.Context, t theme.Theme, name string, side tabs.Side) {
	ui.Column(c).Width(440).Radius(t.Radius).Border(t.Hairline, t.Border).Clip().
		Background(t.Panel).Children(func() {
		if side == tabs.Bottom {
			app.mockWindowContent(c, t)
		}
		// The bar keeps its own width inside the frame's sides and stands
		// flush with the border itself; a row centers it when the frame is
		// wider.
		ui.Row(c).Justify(ui.Center).Padding(0, 30).Children(func() {
			opts := append(app.tabOptions(), side, tabs.Name(name))
			tabs.New(c, &app.tab, tabItems, opts...)
		})
		if side == tabs.Top {
			app.mockWindowContent(c, t)
		}
	})
}

// mockWindowContent is the page behind a docked bar: a few lines of a report,
// so the window reads as one.
func (app *demo) mockWindowContent(c *ui.Context, t theme.Theme) {
	ui.Column(c).Grow(1).Padding(16, 16).Gap(7).Children(func() {
		ui.Text(c, tabLabels[app.tab]).FontSize(14).FontWeight(600).TextColor(t.Foreground).SingleLine()
		ui.Text(c, "Updated a moment ago by the nightly build.").FontSize(12).TextColor(t.MutedText).SingleLine()
		ui.Text(c, "All services are healthy.").FontSize(12).TextColor(t.MutedText).SingleLine()
	})
}

func (app *demo) tabRow(c *ui.Context, t theme.Theme, name string, opts []tabs.Option, stacked bool) {
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, name).FontSize(12).Width(48).TextColor(app.note(t))
		label := name + " tabs"
		if stacked {
			label = name + " stacked tabs"
			opts = append(opts, tabs.Stacked(true))
		}
		opts = append(append([]tabs.Option{}, opts...), tabs.Name(label))
		tabs.New(c, &app.tab, tabItems, opts...)
	})
}

// tabLensFace is the Lens bar's two materials: a frosted bar with a clearer
// pane lying on it, with the full optics an offline snapshot asks for.
func (app *demo) tabLensFace(t theme.Theme) (ui.Material, ui.Material) {
	bar := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 30, Bezel: 16, Specular: true,
	}
	pane := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 22, Bezel: 14, Specular: true, Nested: true,
	}
	return bar, pane
}

func (app *demo) segmentedOptions() []segmented.Option {
	switch app.skin {
	case skinLiquid:
		return []segmented.Option{segmented.Liquid(true)}
	case skinLens:
		return []segmented.Option{segmented.LiquidWith(func(t theme.Theme, tint ui.Color) (ui.Material, ui.Material) {
			var gt ui.Color
			if tint.A > 0 {
				a := float32(0.24)
				if t.Dark {
					a = 0.32
				}
				gt = tint.Alpha(a * float32(tint.A) / 255)
			}
			bar := liquid.Material{
				SoftwareLens: app.softwareLens, Style: liquid.Regular,
				Refraction: 30, Bezel: 16, Specular: true,
			}
			pane := liquid.Material{
				SoftwareLens: app.softwareLens, Style: liquid.Clear, Tint: gt,
				Refraction: 24, Bezel: 14, Specular: true,
			}
			return bar, pane
		})}
	default:
		return []segmented.Option{segmented.Solid(true)}
	}
}

func (app *demo) segmentedShowcase(c *ui.Context, t theme.Theme) {
	// Resolve simulated async switch timer.
	if app.segPending >= 0 {
		now := c.Now()
		if !now.Before(app.segUntil) {
			target := app.segPending
			app.segPending = -1
			if app.segFailNext {
				app.segReject++
				app.toasts.Push(toast.Item{
					Title:       "Switch failed",
					Description: "Kernel rejected mode change; reverted to previous state.",
					Variant:     toast.Destructive,
				})
			} else {
				app.segMode = target
			}
		} else {
			c.After(app.segUntil.Sub(now))
		}
	}

	section(c, t, app.note(t), "Async controlled mode & semantic tint", "Click a mode to preview an async switch. Toggle failure to see the 220ms shake, red edge flash, toast and spring rebound.", func() {
		ui.Column(c).Gap(12).Children(func() {
			items := []segmented.Item{
				{Label: "关闭"},
				{Label: "系统代理", Tint: ui.RGB(16, 185, 129)},
				{Label: "TUN", Tint: ui.RGB(168, 85, 247)},
			}
			opts := append(app.segmentedOptions(),
				segmented.SM,
				segmented.Equal(true),
				segmented.Pending(app.segPending),
				segmented.Rejected(app.segReject),
				segmented.Name("接管方式"),
				segmented.OnSelect(func(i int) {
					app.segPending = i
					app.segUntil = c.Now().Add(700 * time.Millisecond)
					c.After(700 * time.Millisecond)
				}),
			)
			segmented.New(c, app.segMode, items, opts...).Width(320)
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				toggle.New(c, &app.segFailNext, toggle.SM, toggle.Label("Simulate failure"))
				ui.Text(c, "Simulate backend failure").FontSize(12).TextColor(app.note(t))
			})
		})
	})

	section(c, t, app.note(t), "Sizes", "SM (28), MD (32) and LG (36) DIPs tall.", func() {
		ui.Column(c).Gap(10).Children(func() {
			for i, size := range segmented.Sizes {
				idx := i
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					name := upper(size.String())
					ui.Text(c, name).FontSize(12).Width(48).TextColor(app.note(t))
					opts := append(app.segmentedOptions(), size,
						segmented.Name(name+" segmented"),
						segmented.OnSelect(func(sel int) { app.segSizes[idx] = sel }),
					)
					segmented.New(c, app.segSizes[idx], []segmented.Item{
						{Label: "Auto"},
						{Label: "Light", Tint: ui.RGB(245, 158, 11)},
						{Label: "Dark", Tint: ui.RGB(99, 102, 241)},
					}, opts...)
				})
			}
		})
	})

	section(c, t, app.note(t), "Pill & rounded shapes", "Pill(true) and Pill(false) explicitly choose capsule or rounded-rect segments on any skin.", func() {
		ui.Column(c).Gap(10).Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Pill(true)").FontSize(12).Width(68).TextColor(app.note(t))
				segmented.New(c, app.segSizes[1], segmented.Labels("Auto", "Light", "Dark"),
					append(app.segmentedOptions(), segmented.Pill(true), segmented.Name("Pill segmented"),
						segmented.OnSelect(func(sel int) { app.segSizes[1] = sel }))...)
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Pill(false)").FontSize(12).Width(68).TextColor(app.note(t))
				segmented.New(c, app.segSizes[1], segmented.Labels("Auto", "Light", "Dark"),
					append(app.segmentedOptions(), segmented.Pill(false), segmented.Name("Rounded segmented"),
						segmented.OnSelect(func(sel int) { app.segSizes[1] = sel }))...)
			})
		})
	})
}

func (app *demo) sidebarOptions() []sidebar.Option {
	switch app.skin {
	case skinLiquid:
		return []sidebar.Option{sidebar.Liquid(true)}
	case skinLens:
		return []sidebar.Option{sidebar.LiquidWith(app.sidebarLensFace)}
	}
	return []sidebar.Option{sidebar.Solid(true)}
}

// sidebarShowcase shows sidebar features in the selected skin: badges and
// externally controlled submenu open state, collapsed icon-only rail, and sizes.
func (app *demo) sidebarShowcase(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Badges, controlled submenu & collapsed rail", "Item.Badge, controlled Item.Open, and Collapsed(true) icon-only rail.", func() {
		ui.Row(c).Wrap().Gap(20).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Gap(8).AlignItems(ui.Start).Children(func() {
				items := []sidebar.Item{
					{Label: "Inbox", Leading: iconGrid, Badge: "3"},
					{Label: "Projects", Leading: iconCard, Open: &app.sideSubOpen, Children: []sidebar.Item{
						{Label: "Website", Leading: iconField},
						{Label: "Mobile", Leading: iconTabs, Badge: "NEW"},
					}},
					{Label: "Archive", Leading: iconChart},
					{Label: "Trash", Leading: iconTrash, Disabled: true},
				}
				opts := append(app.sidebarOptions(), sidebar.MD, sidebar.Name("Full sidebar"))
				sidebar.NewSections(c, &app.sideChoices[0], []sidebar.Section{
					{Title: "Workspace", Items: items},
				}, opts...).Width(196)
				if app.button(c, "Toggle Projects", button.Outline, button.XS).Clicked() {
					app.sideSubOpen = !app.sideSubOpen
				}
			})

			ui.Column(c).Gap(7).AlignItems(ui.Start).Children(func() {
				collapsedItems := []sidebar.Item{
					{Label: "Inbox", Leading: iconGrid},
					{Label: "Projects", Leading: iconCard},
					{Label: "Analytics", Leading: iconChart},
					{Label: "Settings", Leading: iconSettings},
				}
				opts := append(app.sidebarOptions(), sidebar.MD, sidebar.Collapsed(true), sidebar.Name("Collapsed sidebar"))
				sidebar.New(c, &app.sideCollapsed, collapsedItems, opts...).Width(52)
				ui.Text(c, "Collapsed").FontSize(12).TextColor(app.note(t))
			})

			ui.Column(c).Gap(7).AlignItems(ui.Start).Children(func() {
				roundedItems := []sidebar.Item{
					{Label: "Inbox", Leading: iconGrid, Badge: "3"},
					{Label: "Projects", Leading: iconCard},
					{Label: "Analytics", Leading: iconChart},
					{Label: "Settings", Leading: iconSettings},
				}
				opts := append(app.sidebarOptions(), sidebar.MD, sidebar.Pill(false), sidebar.Name("Rounded sidebar"))
				sidebar.New(c, &app.sideChoices[1], roundedItems, opts...).Width(176)
				ui.Text(c, "Pill(false)").FontSize(12).TextColor(app.note(t))
			})
		})
	})

	section(c, t, app.note(t), "Sizes", "SM (28), MD (32) and LG (36) DIP item heights.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			for i, size := range sidebar.Sizes {
				name := upper(size.String())
				ui.Column(c).Gap(7).AlignItems(ui.Start).Children(func() {
					opts := append(app.sidebarOptions(), size, sidebar.Name(name+" sidebar"))
					sidebar.New(c, &app.sideSizes[i], []sidebar.Item{
						{Label: "Overview", Leading: iconGrid},
						{Label: "Settings", Leading: iconSettings},
					}, opts...).Width(156)
					ui.Text(c, name).FontSize(12).TextColor(app.note(t))
				})
			}
		})
	})
}

// sidebarSample is one rail of the showcase, with its caption beneath it. Its
// items differ from the gallery's navigation so that assistive technology can
// tell them apart.
func (app *demo) sidebarSample(c *ui.Context, t theme.Theme, name string, slot int, opts []sidebar.Option) {
	opts = append(append([]sidebar.Option{}, opts...), sidebar.MD, sidebar.Name(name+" sidebar"))
	items := []sidebar.Item{
		{Label: "Inbox", Leading: iconGrid},
		{Label: "Projects", Leading: iconCard, DefaultOpen: true, Children: []sidebar.Item{
			{Label: "Website", Leading: iconField},
			{Label: "Mobile", Leading: iconTabs},
		}},
		{Label: "Archive", Leading: iconChart},
		{Label: "Trash", Leading: iconTrash, Disabled: true},
	}
	ui.Column(c).Gap(7).AlignItems(ui.Start).Children(func() {
		sidebar.New(c, &app.sideChoices[slot], items, opts...).Width(168)
		ui.Text(c, name).FontSize(12).TextColor(app.note(t))
	})
}

// sidebarLensFace is the Lens rail's two materials: a frosted rail with a
// clearer pane lying on it, with the full optics an offline snapshot asks for.
func (app *demo) sidebarLensFace(t theme.Theme) (ui.Material, ui.Material) {
	rail := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 30, Bezel: 16, Specular: true, Interactive: true,
	}
	pane := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 22, Bezel: 14, Specular: true, Nested: true,
	}
	return rail, pane
}

func (app *demo) states(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "States", "Disabled, loading with spinner, strong glass and link.", func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			app.button(c, "Disabled", button.Primary, button.MD, button.Disabled(true))
			app.button(c, "Disabled", button.Outline, button.MD, button.Disabled(true))
			app.button(c, "Save", button.Primary, button.MD, button.Loading(true), button.LoadingLabel("Saving…"))
			app.button(c, "", button.Icon, button.Outline, button.Loading(true), button.Name("Loading icon"))
			app.button(c, "Strong glass", button.Glass, button.MD, button.Strong(true))
			app.button(c, "Read the docs", button.Link, button.MD, button.Trailing(iconChevron))
			ui.Spacer(c)
			ui.Text(c, "Tab to see the focus ring").FontSize(12).TextColor(app.note(t))
		})
	})
}

func (app *demo) pressExample(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Press feedback", "Hold either button to compare the default press growth with a 3% shrink.", func() {
		ui.Row(c).Gap(8).Children(func() {
			app.button(c, "Default press", button.Primary)
			app.button(c, "Press scale 97%", button.Primary, button.PressScale(0.97))
		})
	})
}

func (app *demo) live(c *ui.Context, t theme.Theme) {
	ui.Box(c).Height(1).FillWidth().Background(t.Border)
	ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
		if app.button(c, fmt.Sprintf("Clicked %d times", app.clicks), button.Primary, button.MD,
			button.Leading(iconPlus)).Clicked() {
			app.clicks++
		}
		if app.button(c, "Reset", button.Ghost, button.MD, button.Disabled(app.clicks == 0)).Clicked() {
			app.clicks = 0
		}
		ui.Spacer(c)
		ui.Text(c, "goglass · MIT").FontSize(12).TextColor(app.note(t))
	})
}

// section builds a titled group of controls.
func section(c *ui.Context, t theme.Theme, noteColor ui.Color, title, note string, body func()) {
	ui.Column(c).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(t.Foreground)
			ui.Text(c, note).FontSize(12).TextColor(noteColor).SingleLine()
		})
		body()
	})
}

// note is the color of the small hints: the theme's muted text, but firmer over
// a photograph, where a pale grey would sink into it.
func (app *demo) note(t theme.Theme) ui.Color {
	if app.backdrop == backdropPhoto {
		return t.MutedText.MixOklab(t.Foreground, 0.45)
	}
	return t.MutedText
}

// modules shows the module navigator: the glass spines with their names set
// down their edges, the one open showing its module, in the face the mode bar
// chose.
func (app *demo) modules(c *ui.Context, t theme.Theme) {
	opts := []navigator.Option{navigator.Name("Module navigator")}
	switch app.skin {
	case skinLiquid:
		opts = append(opts, navigator.Liquid(true))
	case skinLens:
		opts = append(opts, navigator.Lens(true))
	}
	body := func(note string, stats ...string) func() {
		return func() {
			ui.Column(c).Gap(10).Children(func() {
				ui.Text(c, note).FontSize(14).TextColor(t.MutedText)
				ui.Row(c).Wrap().Gap(8).Children(func() {
					for _, s := range stats {
						ui.Column(c).Padding(8, 12).Radius(8).Background(t.Muted).Children(func() {
							ui.Text(c, s).FontSize(12.5).TextColor(t.Foreground).SingleLine()
						})
					}
				})
			})
		}
	}
	section(c, t, app.note(t), "Navigator",
		"Modules stand as glass spines, their names set vertically; a click folds one and opens another, the panes trading their widths.",
		func() {
			navigator.New(c, &app.module, []navigator.Item{
				{Label: "Overview", Icon: iconGrid, Body: body("Deployments, services and their health.",
					"12 services", "98.9% uptime", "3 deploys")},
				{Label: "Reports", Icon: iconChart, Body: body("The week's numbers, gathered.",
					"24 builds", "6 hours saved")},
				{Label: "Settings", Icon: iconSettings, Body: body("Who may ship, and where it ships to.",
					"4 members", "2 environments")},
				{Label: "Audit", Icon: iconCard, Body: body("Every change, and who made it.",
					"128 events")},
				{Label: "Help", Icon: iconPlus, Body: body("Ask us anything about the channel.")},
			}, opts...).Height(340)
		})

	section(c, t, app.note(t), "Compact & lazy", "Small(true), Lazy(true) and custom Height(240) skip building closed module bodies.", func() {
		compact := append([]navigator.Option{
			navigator.Name("Compact navigator"),
			navigator.Small(true),
			navigator.Lazy(true),
			navigator.Height(240),
		}, opts[1:]...)
		navigator.New(c, &app.moduleSmall, []navigator.Item{
			{Label: "Build", Icon: iconGrid, Body: body("Incremental builds run on push.", "12s avg")},
			{Label: "Tests", Icon: iconChart, Body: body("All suites green across platforms.", "148 passed")},
			{Label: "Deploy", Icon: iconSettings, Body: body("Zero-downtime rolling releases.", "v1.4.2")},
		}, compact...)
	})

	// The same navigator with more modules than the row holds: the spines lie
	// down in a deck, each keeping the icon and the first glyph of its name.
	section(c, t, app.note(t), "Navigator, stacked",
		"Nine modules in the same room: the closed spines slide under one another, and the open pane stands above the deck.",
		func() {
			deck := []struct {
				label string
				icon  *ui.SVG
			}{
				{"总览", iconGrid}, {"报表", iconChart}, {"设置", iconSettings},
				{"审计", iconCard}, {"成员", iconPointer}, {"通知", iconPlus},
				{"主题", iconField}, {"队列", iconProgress}, {"关于", iconTabs},
			}
			items := make([]navigator.Item, len(deck))
			for i, d := range deck {
				items[i] = navigator.Item{Label: d.label, Icon: d.icon,
					Body: body("This module's own content.", "one", "two")}
			}
			// The face the mode bar chose, under a name of its own.
			stacked := append([]navigator.Option{navigator.Name("Stacked modules")}, opts[1:]...)
			navigator.New(c, &app.deck, items, stacked...).Height(300)
		})
}

func (app *demo) drawerFace() drawer.Option {
	switch app.skin {
	case skinLiquid:
		return drawer.Liquid(true)
	case skinLens:
		return drawer.Lens(true)
	default:
		return drawer.Solid(true)
	}
}

func (app *demo) commandFace() command.Option {
	switch app.skin {
	case skinLiquid:
		return command.Liquid(true)
	case skinLens:
		return command.Lens(true)
	default:
		return command.Solid(true)
	}
}

func (app *demo) stepperFace() stepper.Option {
	switch app.skin {
	case skinLiquid:
		return stepper.Liquid(true)
	case skinLens:
		return stepper.Lens(true)
	default:
		return stepper.Solid(true)
	}
}

func (app *demo) stepsFace() steps.Option {
	switch app.skin {
	case skinLiquid:
		return steps.Liquid(true)
	case skinLens:
		return steps.Lens(true)
	default:
		return steps.Solid(true)
	}
}

func (app *demo) routeFace() route.Option {
	switch app.skin {
	case skinLiquid:
		return route.Liquid(true)
	case skinLens:
		return route.Lens(true)
	default:
		return route.Solid(true)
	}
}

func (app *demo) tableFace() table.Option {
	switch app.skin {
	case skinLiquid:
		return table.Liquid(true)
	case skinLens:
		return table.Lens(true)
	default:
		return table.Solid(true)
	}
}

func (app *demo) listboxFace() listbox.Option {
	switch app.skin {
	case skinLiquid:
		return listbox.Liquid(true)
	case skinLens:
		return listbox.Lens(true)
	default:
		return listbox.Solid(true)
	}
}

func (app *demo) emptyFace() empty.Option {
	switch app.skin {
	case skinLiquid:
		return empty.Liquid(true)
	case skinLens:
		return empty.Lens(true)
	default:
		return empty.Solid(true)
	}
}

func (app *demo) paginationFace() pagination.Option {
	switch app.skin {
	case skinLiquid:
		return pagination.Liquid(true)
	case skinLens:
		return pagination.Lens(true)
	default:
		return pagination.Solid(true)
	}
}

func (app *demo) lineChartFace() linechart.Option {
	switch app.skin {
	case skinLiquid:
		return linechart.Liquid(true)
	case skinLens:
		return linechart.Lens(true)
	default:
		return linechart.Solid(true)
	}
}

func (app *demo) barChartFace() barchart.Option {
	switch app.skin {
	case skinLiquid:
		return barchart.Liquid(true)
	case skinLens:
		return barchart.Lens(true)
	default:
		return barchart.Solid(true)
	}
}

func (app *demo) pieChartFace() piechart.Option {
	switch app.skin {
	case skinLiquid:
		return piechart.Liquid(true)
	case skinLens:
		return piechart.Lens(true)
	default:
		return piechart.Solid(true)
	}
}

func (app *demo) gaugeFace() gauge.Option {
	switch app.skin {
	case skinLiquid:
		return gauge.Liquid(true)
	case skinLens:
		return gauge.Lens(true)
	default:
		return gauge.Solid(true)
	}
}

func (app *demo) drawers(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Slide-over drawers", "Right inspector and left navigation sheets wearing the selected skin.", func() {
		ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
			if app.button(c, "Open right drawer", button.Primary, button.MD, button.Leading(iconDrawer)).Clicked() {
				app.drawerRightOpen = true
			}
			if app.button(c, "Open left drawer", button.Outline, button.MD).Clicked() {
				app.drawerLeftOpen = true
			}
		})
	})

	drawer.New(c, &app.drawerRightOpen,
		drawer.Right,
		drawer.Width(380),
		drawer.Title("Layer Inspector"),
		drawer.Description("Adjust surface refraction and edge highlights."),
		app.drawerFace(),
		drawer.Content(func() {
			ui.Text(c, "Opacity").FontSize(12.5).FontWeight(600).TextColor(t.MutedText)
			stepper.New(c, &app.stepperOpacity, 0, 1, stepper.Step(0.1), stepper.Format(func(v float64) string {
				return fmt.Sprintf("%.0f%%", v*100)
			}), app.stepperFace())
			separator.New(c)
			ui.Text(c, "Notes").FontSize(12.5).FontWeight(600).TextColor(t.MutedText)
			textarea.New(c, &app.promptText, textarea.Rows(3)).FillWidth()
		}),
		drawer.Footer(func() {
			if app.button(c, "Cancel", button.Ghost, button.SM).Clicked() {
				app.drawerRightOpen = false
			}
			if app.button(c, "Apply", button.Primary, button.SM).Clicked() {
				app.drawerRightOpen = false
			}
		}),
	)

	drawer.New(c, &app.drawerLeftOpen,
		drawer.Left,
		drawer.Width(300),
		drawer.Title("Workspace"),
		drawer.Description("Quick links and recent branches."),
		app.drawerFace(),
		drawer.Content(func() {
			for _, label := range []string{"main", "feat/glass-components", "release/v0.4", "docs/tokens"} {
				ui.Row(c).Padding(8, 10).Radius(8).Background(t.Muted.Alpha(0.5)).Children(func() {
					ui.Text(c, label).FontSize(13).TextColor(t.Foreground)
				})
			}
		}),
	)
}

func (app *demo) commands(c *ui.Context, t theme.Theme) {
	section(c, t, app.note(t), "Command palette", "Launch the ⌘K glass modal to search and run actions.", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			if app.button(c, "Open command palette", button.Primary, button.MD, button.Leading(iconCommand)).Clicked() {
				app.cmdOpen = true
			}
			if app.cmdLast != "" {
				badge.New(c, "Last: "+app.cmdLast, badge.Primary, badge.Dot(true))
			}
		})
	})

	items := []command.Item{
		{Group: "Navigation", Label: "Go to Overview", Leading: iconGrid, Shortcut: "⌘1", OnSelect: func() { app.cmdLast = "Go to Overview"; app.page = pageOverview }},
		{Group: "Navigation", Label: "Go to Buttons", Leading: iconPointer, Shortcut: "⌘2", OnSelect: func() { app.cmdLast = "Go to Buttons"; app.page = pageButtons }},
		{Group: "Appearance", Label: "Light appearance", Description: "Switch gallery theme to Light", Shortcut: "⌘L", OnSelect: func() { app.cmdLast = "Light appearance"; app.appearance = appearanceLight }},
		{Group: "Appearance", Label: "Dark appearance", Description: "Switch gallery theme to Dark", Shortcut: "⌘D", OnSelect: func() { app.cmdLast = "Dark appearance"; app.appearance = appearanceDark }},
		{Group: "Glass", Label: "Switch to Lens", Description: "Enable Liquid Glass refraction", Shortcut: "⌘3", OnSelect: func() { app.cmdLast = "Switch to Lens"; app.skin = skinLens }},
		{Group: "Actions", Label: "Clear cache", Description: "Disabled in demo mode", Disabled: true},
	}

	command.New(c, &app.cmdOpen, items,
		command.Placeholder("Search commands, pages or themes…"),
		app.commandFace(),
	)
}

func (app *demo) steppers(c *ui.Context, t theme.Theme) {
	faceOpt := app.stepperFace()
	section(c, t, app.note(t), "Sizes", "Small, medium and large numeric steppers.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
			stepper.New(c, &app.stepperQty, 1, 20, stepper.SM, faceOpt)
			stepper.New(c, &app.stepperQty, 1, 20, stepper.MD, faceOpt)
			stepper.New(c, &app.stepperQty, 1, 20, stepper.LG, faceOpt)
		})
	})

	section(c, t, app.note(t), "Steps, formatting & states", "Decimal steps with custom percentage/zoom formatting and disabled state.", func() {
		ui.Row(c).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "Zoom (step 0.25)").FontSize(12).TextColor(app.note(t))
				stepper.New(c, &app.stepperZoom, 0.5, 3.0, stepper.Step(0.25), stepper.Format(func(v float64) string {
					return fmt.Sprintf("%.0f%%", v*100)
				}), faceOpt)
			})
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "Opacity (step 0.1)").FontSize(12).TextColor(app.note(t))
				stepper.New(c, &app.stepperOpacity, 0, 1, stepper.Step(0.1), faceOpt)
			})
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "Disabled").FontSize(12).TextColor(app.note(t))
				locked := 5.0
				stepper.New(c, &locked, 0, 10, stepper.Disabled(true), faceOpt)
			})
		})
	})

	section(c, t, app.note(t), "Pill shape", "Pill(true) rounds numeric steppers into capsules.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
			stepper.New(c, &app.stepperQty, 1, 20, stepper.SM, stepper.Pill(true), faceOpt)
			stepper.New(c, &app.stepperQty, 1, 20, stepper.MD, stepper.Pill(true), faceOpt)
			stepper.New(c, &app.stepperQty, 1, 20, stepper.LG, stepper.Pill(true), faceOpt)
		})
	})
}

func (app *demo) stepsPage(c *ui.Context, t theme.Theme) {
	faceOpt := app.stepsFace()
	cities := []dropdown.Item{
		{Label: "San Francisco"},
		{Label: "New York"},
		{Label: "London"},
		{Label: "Tokyo"},
		{Label: "Singapore"},
	}

	section(c, t, app.note(t), "Interactive Callout Wizard", "Click any step or press Continue — the glass callout pointer glides smoothly to the active step.", func() {
		items := []steps.Item{
			{
				Title: "Profile Info",
				Content: func() {
					ui.Column(c).FillWidth().Gap(12).Children(func() {
						ui.Text(c, "Full Name").FontSize(13).FontWeight(500).TextColor(t.Foreground)
						input.New(c, &app.stepsName, input.Placeholder("Enter your name"))
						if button.New(c, "Continue", button.Primary, button.MD).FillWidth().Radius(999).Clicked() {
							app.stepsActive = 1
						}
					})
				},
			},
			{
				Title: "Experience",
				Content: func() {
					ui.Column(c).FillWidth().Gap(12).Children(func() {
						ui.Text(c, "Current Role").FontSize(13).FontWeight(500).TextColor(t.Foreground)
						input.New(c, &app.stepsRole, input.Placeholder("e.g. Product Engineer"))
						ui.Row(c).FillWidth().Gap(10).Children(func() {
							if button.New(c, "Back", button.Outline, button.MD).Grow(1).Radius(999).Clicked() {
								app.stepsActive = 0
							}
							if button.New(c, "Continue", button.Primary, button.MD).Grow(2).Radius(999).Clicked() {
								app.stepsActive = 2
							}
						})
					})
				},
			},
			{
				Title: "Preferences",
				Content: func() {
					ui.Column(c).FillWidth().Gap(14).Children(func() {
						ui.Column(c).FillWidth().Gap(10).Children(func() {
							ui.Text(c, "Job Types").FontSize(13).FontWeight(500).TextColor(t.Foreground)
							ui.Row(c).Gap(22).AlignItems(ui.Center).Children(func() {
								ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
									toggle.New(c, &app.stepsFullTime, toggle.Label("Full-time"), toggle.Tint(t.Progress))
									ui.Text(c, "Full-time").FontSize(13).TextColor(t.Foreground)
								})
								ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
									toggle.New(c, &app.stepsRemote, toggle.Label("Remote"), toggle.Tint(t.Progress))
									ui.Text(c, "Remote").FontSize(13).TextColor(t.Foreground)
								})
							})
						})
						ui.Column(c).FillWidth().Gap(8).Children(func() {
							ui.Text(c, "Preferred Location").FontSize(13).FontWeight(500).TextColor(t.Foreground)
							dropdown.New(c, &app.stepsCity, cities, dropdown.Placeholder("Select City")).FillWidth()
						})
						if button.New(c, "Continue", button.Primary, button.MD).FillWidth().Radius(999).Clicked() {
							app.stepsActive = 3
						}
					})
				},
			},
			{
				Title: "Finish",
				Content: func() {
					cityLabel := "Any location"
					if app.stepsCity >= 0 && app.stepsCity < len(cities) {
						cityLabel = cities[app.stepsCity].Label
					}
					ui.Column(c).FillWidth().Gap(12).Children(func() {
						ui.Text(c, "Ready to submit").FontSize(14).FontWeight(600).TextColor(t.Foreground)
						ui.Text(c, fmt.Sprintf("%s · %s · %s", app.stepsName, app.stepsRole, cityLabel)).
							FontSize(12.5).TextColor(t.MutedText)
						if button.New(c, "Restart Wizard", button.Outline, button.MD).FillWidth().Radius(999).Clicked() {
							app.stepsActive = 0
						}
					})
				},
			},
		}

		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(8, 0).Children(func() {
			steps.New(c, &app.stepsActive, items,
				steps.Clickable(true),
				steps.CardWidth(360),
				steps.CardPadding(20),
				steps.Label("Onboarding wizard"),
				faceOpt,
			).MaxWidth(580)
		})
	})

	section(c, t, app.note(t), "Liquid Popup Mode", "Card stays hidden by default; click any step circle to morph open a Liquid Glass popup card beneath it.", func() {
		popupItems := []steps.Item{
			{
				Title: "Account",
				Icon:  iconAvatar,
				Content: func() {
					ui.Column(c).FillWidth().Gap(10).Children(func() {
						ui.Text(c, "Account Setup").FontSize(14).FontWeight(600).TextColor(t.Foreground)
						ui.Text(c, "Verify your handle and workspace credentials.").FontSize(12.5).TextColor(t.MutedText)
						if button.New(c, "Next Step", button.Primary, button.SM).FillWidth().Radius(999).Clicked() {
							app.stepsPopupStep = 1
						}
					})
				},
			},
			{
				Title: "Preferences",
				Icon:  iconSparkle,
				Content: func() {
					ui.Column(c).FillWidth().Gap(10).Children(func() {
						ui.Text(c, "Preferences").FontSize(14).FontWeight(600).TextColor(t.Foreground)
						ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
							toggle.New(c, &app.stepsRemote, toggle.Label("Remote"), toggle.Tint(t.Progress))
							ui.Text(c, "Enable remote sync").FontSize(13).TextColor(t.Foreground)
						})
						if button.New(c, "Continue", button.Primary, button.SM).FillWidth().Radius(999).Clicked() {
							app.stepsPopupStep = 2
						}
					})
				},
			},
			{
				Title: "Launch",
				Label: "GO",
				Content: func() {
					ui.Column(c).FillWidth().Gap(10).Children(func() {
						ui.Text(c, "Ready to Launch").FontSize(14).FontWeight(600).TextColor(t.Foreground)
						ui.Text(c, "All checks passed. Click outside or press Esc to re-merge.").FontSize(12.5).TextColor(t.MutedText)
					})
				},
			},
		}

		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(8, 0).Children(func() {
			steps.New(c, &app.stepsPopupStep, popupItems,
				steps.CardPopup,
				steps.CardWidth(300),
				steps.CardPadding(18),
				steps.Label("Popup wizard"),
				faceOpt,
			).MaxWidth(520)
		})
	})

	section(c, t, app.note(t), "Sizes & States", "Small, medium and large tracks, custom tints and error status overrides.", func() {
		simple := []steps.Item{
			{Title: "Account", Description: "Create ID"},
			{Title: "Verify", Description: "Email check"},
			{Title: "Deploy", Description: "Go live"},
		}
		errItems := []steps.Item{
			{Title: "Upload", Status: steps.StatusCompleted},
			{Title: "Validate", Status: steps.StatusError, Description: "Schema mismatch"},
			{Title: "Publish", Status: steps.StatusPending},
		}
		errStep := 1

		ui.Column(c).FillWidth().Gap(24).Children(func() {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, "Small (SM)").FontSize(12).TextColor(app.note(t))
				steps.New(c, &app.stepsSizeStep, simple, steps.SM, steps.Clickable(true), faceOpt).MaxWidth(540)
			})
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, "Large (LG) · Custom emerald tint").FontSize(12).TextColor(app.note(t))
				steps.New(c, &app.stepsSizeStep, simple, steps.LG, steps.Clickable(true),
					steps.Tint(ui.Oklch(0.62, 0.16, 155)), faceOpt).MaxWidth(540)
			})
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, "Error status override").FontSize(12).TextColor(app.note(t))
				steps.New(c, &errStep, errItems, steps.MD, faceOpt).MaxWidth(540)
			})
		})
	})
}

func (app *demo) routePage(c *ui.Context, t theme.Theme) {
	faceOpt := app.routeFace()

	section(c, t, app.note(t), "Interactive Route Chain", "Active flowing pulse connectors, selectable hops, hop indices and semantic latency badges.", func() {
		nodes := []route.Node{
			{
				ID:       "local",
				Title:    "Local",
				Subtitle: "Shanghai · Direct",
				Kind:     route.KindOrigin,
				Status:   route.StatusActive,
				Tooltip:  "Local workstation origin",
			},
			{
				ID:        "entry",
				Title:     "HK IPLC 01",
				Subtitle:  "VLESS",
				Badge:     "24 ms",
				BadgeTint: ui.Oklch(0.55, 0.16, 150),
				Kind:      route.KindHop,
				Status:    route.StatusActive,
				Tooltip:   "Hong Kong IPLC ingress node",
			},
			{
				ID:        "exit",
				Title:     "Tokyo Exit",
				Subtitle:  "Shadowsocks",
				Badge:     "48 ms",
				BadgeTint: ui.Oklch(0.55, 0.16, 150),
				Kind:      route.KindTerminal,
				Status:    route.StatusActive,
				Tooltip:   "Tokyo landing node",
			},
		}
		edges := []route.Edge{
			{Label: "TLS", Status: route.StatusActive},
			{Label: "IPLC", Status: route.StatusActive},
		}
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			route.New(c, nodes,
				route.Direction(route.Auto),
				route.Edges(edges),
				route.ShowIndex(true),
				route.Animated(true),
				route.Selected(app.routeSelected),
				route.OnSelect(func(idx int) { app.routeSelected = idx }),
				route.Name("Proxy Chain"),
				faceOpt,
			)
			if app.routeSelected >= 0 && app.routeSelected < len(nodes) {
				ui.Text(c, fmt.Sprintf("Selected hop: %s (%s)", nodes[app.routeSelected].Title, nodes[app.routeSelected].Subtitle)).
					FontSize(12).TextColor(app.note(t))
			}
		})
	})

	section(c, t, app.note(t), "Collapsed Multi-Hop Chain", "MaxVisible collapses middle hops into a clickable +K capsule with smooth expand/collapse animation.", func() {
		longNodes := []route.Node{
			{ID: "c0", Title: "Client", Subtitle: "iOS", Kind: route.KindOrigin, Status: route.StatusActive},
			{ID: "c1", Title: "Edge PoP", Subtitle: "SG", Kind: route.KindHop, Status: route.StatusActive},
			{ID: "c2", Title: "Auth Proxy", Subtitle: "mTLS", Kind: route.KindHop, Status: route.StatusWarning},
			{ID: "c3", Title: "Mesh Relay", Subtitle: "gRPC", Kind: route.KindHop, Status: route.StatusActive},
			{ID: "c4", Title: "Origin API", Subtitle: "us-west", Badge: "92 ms", Kind: route.KindTerminal, Status: route.StatusActive},
		}
		maxVis := 2
		if app.routeExpanded {
			maxVis = 0
		}
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			route.New(c, longNodes,
				route.SM,
				route.MaxVisible(maxVis),
				route.OnExpand(func() { app.routeExpanded = true }),
				route.Animated(true),
				route.Name("Request Trace"),
				faceOpt,
			)
			toggleLabel := "Expand All Hops"
			if app.routeExpanded {
				toggleLabel = "Collapse Middle Hops"
			}
			button.New(c, toggleLabel, button.Outline, button.SM, button.OnClick(func() {
				app.routeExpanded = !app.routeExpanded
			}))
		})
	})

	section(c, t, app.note(t), "Vertical Pipeline & Fault States", "Vertical orientation for narrow containers with Pending, Warning and Error edges.", func() {
		pipeNodes := []route.Node{
			{ID: "p0", Title: "Commit", Subtitle: "main @ 9b9be78", Kind: route.KindOrigin, Status: route.StatusActive},
			{ID: "p1", Title: "Build & Test", Subtitle: "go test ./...", Badge: "running", Kind: route.KindHop, Status: route.StatusPending},
			{ID: "p2", Title: "Canary Rollout", Subtitle: "10% traffic", Badge: "degraded", BadgeTint: ui.Oklch(0.62, 0.16, 75), Kind: route.KindHop, Status: route.StatusWarning},
			{ID: "p3", Title: "Production", Subtitle: "timeout", Badge: "failed", BadgeTint: t.Destructive, Kind: route.KindTerminal, Status: route.StatusError},
		}
		pipeEdges := []route.Edge{
			{Label: "trigger", Status: route.StatusActive},
			{Label: "probe", Status: route.StatusPending},
			{Label: "blocked", Status: route.StatusError, Dashed: true},
		}
		route.New(c, pipeNodes,
			route.Direction(route.Vertical),
			route.Edges(pipeEdges),
			route.ShowIndex(true),
			route.MaxNodeWidth(380),
			route.Name("Release Pipeline"),
			faceOpt,
		)
	})
}

func (app *demo) tables(c *ui.Context, t theme.Theme) {
	faceOpt := app.tableFace()
	type svcRow struct {
		id, name, region, status, latency, version, endpoint string
		disabled                                             bool
	}
	catalog := []svcRow{
		{"svc-api", "api-gateway", "us-west-2", "Healthy", "12 ms", "v2.14.0", "https://api.us-west.internal", false},
		{"svc-auth", "auth-service", "eu-central-1", "Healthy", "18 ms", "v1.9.3", "https://auth.eu-central.internal", false},
		{"svc-bill", "billing-worker", "us-east-1", "Degraded", "84 ms", "v3.2.1", "https://billing.us-east.internal", false},
		{"svc-search", "search-index", "ap-northeast-1", "Healthy", "26 ms", "v2.4.8", "https://search.ap-ne.internal", false},
		{"svc-edge", "edge-cache", "eu-west-1", "Maintenance", "41 ms", "v1.11.0", "https://edge.eu-west.internal", true},
	}

	if len(app.tableOrder) != len(catalog) {
		app.tableOrder = []int{0, 1, 2, 3, 4}
	}
	if len(app.tableChecked) != len(catalog) {
		app.tableChecked = make([]bool, len(catalog))
	}

	ordered := make([]svcRow, len(app.tableOrder))
	for i, idx := range app.tableOrder {
		ordered[i] = catalog[idx]
	}

	cols := []table.Column{
		{Title: "Service", Width: 170, MinWidth: 110, Sortable: true},
		{Title: "Region", Width: 130, MinWidth: 90, Sortable: true},
		{Title: "Status", Width: 120, MinWidth: 90, Render: func(c *ui.Context, row int) {
			st := ordered[row].status
			v := badge.Success
			switch st {
			case "Degraded":
				v = badge.Warning
			case "Maintenance":
				v = badge.Secondary
			}
			badge.New(c, st, append(app.badgeOptions(), v, badge.SM, badge.Dot(true))...)
		}},
		{Title: "Latency", Width: 96, MinWidth: 72, Align: ui.End, Sortable: true},
	}

	rows := make([]table.Row, len(ordered))
	for i, s := range ordered {
		item := s
		rows[i] = table.Row{
			ID:       item.id,
			Cells:    []string{item.name, item.region, item.status, item.latency},
			Disabled: item.disabled,
			Expand: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Endpoint: "+item.endpoint).FontSize(12).TextColor(t.MutedText)
					ui.Text(c, "Version: "+item.version).FontSize(12).TextColor(t.MutedText)
				})
			},
		}
	}

	checkedCount := 0
	for _, v := range app.tableChecked {
		if v {
			checkedCount++
		}
	}

	section(c, t, app.note(t), "Interactive data table", "Drag the grip handle (or Alt+↑/↓) to reorder rows, drag header dividers to resize columns, check rows, expand details, or filter live.", func() {
		ui.Column(c).Gap(10).FillWidth().Children(func() {
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				app.field(c, &app.tableFilter,
					input.Placeholder("Filter services or regions…"),
					input.Name("Filter table"),
					input.Leading(iconPointer),
					input.Clearable(true),
					input.Pill(true),
					input.SM,
				).Width(240)
				ui.Text(c, fmt.Sprintf("%d checked", checkedCount)).FontSize(12).TextColor(app.note(t))
			})
			table.New(c, cols, rows,
				table.Selected(&app.tableRow),
				table.Checked(&app.tableChecked),
				table.SortBy(&app.tableSortCol, &app.tableSortAsc),
				table.OnSort(func(col int, asc bool) {
					sort.SliceStable(app.tableOrder, func(i, j int) bool {
						a, b := catalog[app.tableOrder[i]], catalog[app.tableOrder[j]]
						var va, vb string
						switch col {
						case 0:
							va, vb = a.name, b.name
						case 1:
							va, vb = a.region, b.region
						case 3:
							va, vb = a.latency, b.latency
						}
						if asc {
							return va < vb
						}
						return va > vb
					})
				}),
				table.Reorderable(true),
				table.OnReorder(func(from, to int) {
					table.Reorder(app.tableOrder, from, to)
					table.Reorder(app.tableChecked, from, to)
					if app.tableRow == from {
						app.tableRow = to
					}
					app.tableSortCol = -1
				}),
				table.Resizable(true),
				table.Filter(app.tableFilter),
				table.MaxHeight(260),
				table.Striped(true),
				faceOpt,
			)
		})
	})

	section(c, t, app.note(t), "Compact & empty", "Compact row density and built-in empty fallback.", func() {
		table.New(c, cols[:3], nil,
			table.Small(true),
			table.EmptyText("No matching clusters in this region"),
			faceOpt,
		)
	})
}

func (app *demo) listboxPage(c *ui.Context, t theme.Theme) {
	faceOpt := app.listboxFace()

	regions := []struct {
		code  string
		name  string
		count int
		base  int
	}{
		{"SG", "Singapore", 6, 355},
		{"HK", "Hong Kong", 8, 348},
		{"JP", "Japan", 6, 356},
		{"US", "United States", 6, 362},
		{"MY", "Malaysia", 4, 369},
	}

	items := make([]listbox.Item, 0, 30)
	for _, reg := range regions {
		for n := 1; n <= reg.count; n++ {
			ms := reg.base + n*2
			var mc ui.Color
			if ms < 358 {
				if t.Dark {
					mc = ui.Oklch(0.72, 0.16, 150)
				} else {
					mc = ui.Oklch(0.55, 0.16, 150)
				}
			} else if ms >= 370 {
				if t.Dark {
					mc = ui.Oklch(0.78, 0.15, 78)
				} else {
					mc = ui.Oklch(0.62, 0.16, 75)
				}
			}
			items = append(items, listbox.Item{
				ID:        fmt.Sprintf("%s-%02d", reg.code, n),
				Label:     fmt.Sprintf("%s %02d", reg.name, n),
				Badge:     reg.code,
				Meta:      fmt.Sprintf("%d ms", ms),
				MetaColor: mc,
				Disabled:  reg.code == "JP" && n == 5,
			})
		}
	}

	sz := listbox.MD
	switch app.listboxSize {
	case 0:
		sz = listbox.SM
	case 2:
		sz = listbox.LG
	}

	section(c, t, app.note(t), "Compact multi-column node grid", "Noise-free unselected rows with responsive columns, live filtering, and virtualized scrolling.", func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
				app.field(c, &app.listboxFilter,
					input.SM,
					input.Placeholder("Filter nodes or latency…"),
					input.Name("Filter nodes"),
					input.Clearable(true),
					input.Pill(true),
				).Width(240)
				tabOpts := []tabs.Option{tabs.SM}
				switch app.skin {
				case skinLiquid:
					tabOpts = append(tabOpts, tabs.Liquid(true))
				case skinLens:
					tabOpts = append(tabOpts, tabs.LiquidWith(app.tabLensFace))
				}
				tabs.New(c, &app.listboxSize, []tabs.Item{
					{Label: "SM"}, {Label: "MD"}, {Label: "LG"},
				}, tabOpts...)
				ui.Spacer(c)
				if app.listboxSel >= 0 && app.listboxSel < len(items) {
					cur := items[app.listboxSel]
					ui.Text(c, fmt.Sprintf("Selected: %s (%s)", cur.Label, cur.Meta)).
						FontSize(12.5).TextColor(app.note(t))
				}
			})

			listbox.New(c, &app.listboxSel, items,
				faceOpt,
				sz,
				listbox.Name("Proxy nodes"),
				listbox.MinColumnWidth(185),
				listbox.MaxHeight(260),
				listbox.Filter(app.listboxFilter),
				listbox.EmptyText("No matching nodes"),
			)
		})
	})

	section(c, t, app.note(t), "Pill & custom slots (badges + favorite)", "Full-pill selection with Trailing badges and interactive star favorite buttons that toggle independently of row selection.", func() {
		if app.listboxFavs == nil {
			app.listboxFavs = map[string]bool{}
		}
		favColor := ui.Oklch(0.62, 0.16, 75)
		if t.Dark {
			favColor = ui.Oklch(0.78, 0.15, 78)
		}
		mini := make([]listbox.Item, 6)
		copy(mini, items[:6])
		favCount := 0
		for i := range mini {
			id := mini[i].ID
			label := mini[i].Label
			isFav := app.listboxFavs[id]
			if isFav {
				favCount++
			}
			idx := i
			mini[i].Trailing = func(c *ui.Context) {
				if idx == 0 {
					badge.New(c, "IPLC", append(app.badgeOptions(), badge.SM, badge.Success)...)
				} else if idx == 1 {
					badge.New(c, "2x", append(app.badgeOptions(), badge.SM, badge.Warning)...)
				}
				icon := iconStarOutline
				tip := "Add to favorites"
				starColor := t.MutedText
				if isFav {
					icon = iconStarFilled
					tip = "Remove from favorites"
					starColor = favColor
				}
				favBtn := button.New(c, "",
					button.Ghost,
					button.IconXS,
					button.Circle(true),
					button.Leading(icon),
					button.IconSize(13),
					button.Name("Favorite "+label),
					button.Tooltip(tip),
				).TextColor(starColor)
				if favBtn.Clicked() {
					if app.listboxFavs[id] {
						delete(app.listboxFavs, id)
					} else {
						app.listboxFavs[id] = true
					}
				}
			}
		}
		miniSel := min(app.listboxSel, len(mini)-1)
		if miniSel < 0 {
			miniSel = 0
		}
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, fmt.Sprintf("Favorites: %d", favCount)).FontSize(12).TextColor(app.note(t))
			listbox.New(c, &miniSel, mini,
				faceOpt,
				listbox.MD,
				listbox.Columns(2),
				listbox.Pill(true),
				listbox.Name("Quick picks"),
				listbox.OnSelect(func(i int) { app.listboxSel = i }),
			).MaxWidth(580)
		})
	})

	section(c, t, app.note(t), "PhotoCard grid with sticky section headers", "Frameless listbox with sticky pill headers matching the active skin, Solid scroll-safe PhotoCards, and Highlight(false).", func() {
		photoItems := make([]listbox.Item, len(app.listboxPhotos))
		for i := range app.listboxPhotos {
			sample := app.listboxPhotos[i]
			photoItems[i] = listbox.Item{
				ID:      sample.id,
				Section: sample.section,
				Label:   sample.title,
				Badge:   sample.badge,
				Meta:    sample.meta,
				Render: func(c *ui.Context, selected bool) {
					photocard.New(c, sample.bmp,
						photocard.Solid(true),
						photocard.MD,
						photocard.PhotoHeight(165),
						photocard.Title(sample.title),
						photocard.Subtitle(sample.subtitle),
						photocard.Badge(sample.badge),
						photocard.Meta(sample.meta),
						photocard.Selected(selected),
						photocard.Favorite(sample.favorite),
					).FillWidth()
				},
			}
		}
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if app.listboxPhotoSel >= 0 && app.listboxPhotoSel < len(photoItems) {
				cur := photoItems[app.listboxPhotoSel]
				ui.Text(c, fmt.Sprintf("Selected photo: %s · %s (%s · %s)", cur.Section, cur.Label, cur.Badge, cur.Meta)).
					FontSize(12).TextColor(app.note(t))
			}
			listbox.New(c, &app.listboxPhotoSel, photoItems,
				faceOpt,
				listbox.LG,
				listbox.Frameless(true),
				listbox.Pill(true),
				listbox.Highlight(false),
				listbox.StickyHeaders(true),
				listbox.SectionHeaderOffset(10),
				listbox.MinColumnWidth(250),
				listbox.RowHeight(224),
				listbox.MaxHeight(480),
				listbox.Name("Photo library"),
			)
		})
	})
}

func (app *demo) empties(c *ui.Context, t theme.Theme) {
	faceOpt := app.emptyFace()
	section(c, t, app.note(t), "Standard empty state", "Framed glass card with icon, description and action buttons.", func() {
		empty.New(c, "No deployments yet",
			empty.Description("Connect a repository or trigger your first build to populate this timeline."),
			empty.Action(func() {
				app.button(c, "New deployment", button.Primary, button.SM, button.Leading(iconPlus))
				app.button(c, "Read guide", button.Ghost, button.SM)
			}),
			faceOpt,
		)
	})

	section(c, t, app.note(t), "Compact & unframed", "Tighter padding for side panels, or bare without a card frame.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(240).Children(func() {
				empty.New(c, "Inbox zero",
					empty.Description("All notifications have been cleared."),
					empty.Small(true),
					faceOpt,
				)
			})
			ui.Column(c).Grow(1).MinWidth(240).Children(func() {
				empty.New(c, "No matching files",
					empty.Description("Unframed variant for inline list containers."),
					empty.Small(true),
					empty.Framed(false),
				)
			})
		})
	})
}

func (app *demo) paginations(c *ui.Context, t theme.Theme) {
	faceOpt := app.paginationFace()
	section(c, t, app.note(t), "Ellipsis & interactive paging", "Smart collapsing for larger page counts with live page readout.", func() {
		ui.Column(c).Gap(10).AlignItems(ui.Start).Children(func() {
			pagination.New(c, &app.pageNum, 16, pagination.MD, faceOpt)
			ui.Text(c, fmt.Sprintf("Showing page %d of 16", app.pageNum)).FontSize(12.5).TextColor(app.note(t))
		})
	})

	section(c, t, app.note(t), "Sizes", "Small, medium and large glass pagination bars.", func() {
		ui.Column(c).Gap(10).AlignItems(ui.Start).Children(func() {
			pagination.New(c, &app.pageCompact, 7, pagination.SM, faceOpt)
			pagination.New(c, &app.pageCompact, 7, pagination.MD, faceOpt)
			pagination.New(c, &app.pageCompact, 7, pagination.LG, faceOpt)
		})
	})

	section(c, t, app.note(t), "Pill & rounded shapes", "Pill(true) is the default capsule bar; Pill(false) switches to concentric rounded rectangles.", func() {
		ui.Column(c).Gap(10).AlignItems(ui.Start).Children(func() {
			pagination.New(c, &app.pageCompact, 7, pagination.MD, pagination.Pill(true), faceOpt)
			pagination.New(c, &app.pageCompact, 7, pagination.MD, pagination.Pill(false), faceOpt)
		})
	})
}

func (app *demo) lineCharts(c *ui.Context, t theme.Theme) {
	faceOpt := app.lineChartFace()

	section(c, t, app.note(t), "Multi-series area & interactive legend", "Hover to inspect values, click legend items to toggle series, or click a point.", func() {
		months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug"}
		series := []linechart.Series{
			{Name: "Revenue", Data: []float64{124, 148, 139, 176, 204, 196, 238, 265}},
			{Name: "Forecast", Data: []float64{118, 136, 152, 168, 190, 212, 230, 255}, Dashed: true, ShowArea: linechart.Bool(false)},
			{Name: "Cost", Data: []float64{82, 88, 91, 98, 108, 112, 118, 124}},
		}
		ui.Column(c).Gap(8).Children(func() {
			linechart.New(c, series,
				linechart.Title("Monthly Revenue vs Cost"),
				linechart.Description("USD thousands · Click any legend pill to filter"),
				linechart.HeaderAction(func() {
					label := "Smooth"
					if !app.lineChartSmooth {
						label = "Linear"
					}
					if app.button(c, label, button.Secondary, button.SM).Clicked() {
						app.lineChartSmooth = !app.lineChartSmooth
					}
				}),
				linechart.Labels(months),
				linechart.Smooth(app.lineChartSmooth),
				linechart.AreaFill(true),
				linechart.ShowPoints(true),
				linechart.ReferenceLines(linechart.ReferenceLine{
					Value:  200,
					Label:  "Target $200k",
					Dashed: true,
				}),
				linechart.YLabelFormatter(func(v float64) string {
					return fmt.Sprintf("$%.0fk", v)
				}),
				linechart.OnPointClick(func(si, pi int, v float64) {
					if si >= 0 && si < len(series) && pi >= 0 && pi < len(months) {
						app.lineChartClick = fmt.Sprintf("Clicked %s (%s): $%.0fk", series[si].Name, months[pi], v)
					}
				}),
				faceOpt,
			)
			if app.lineChartClick != "" {
				ui.Text(c, app.lineChartClick).FontSize(12.5).TextColor(app.note(t))
			}
		})
	})

	section(c, t, app.note(t), "Stepped, gaps & value labels", "Stepped interpolation, NaN gap handling, bottom legend and compact empty fallback.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(280).Children(func() {
				linechart.New(c, []linechart.Series{
					{Name: "CPU %", Data: []float64{28, 42, 38, math.NaN(), 64, 52, 46}},
				},
					linechart.Title("Cluster Utilization"),
					linechart.Labels([]string{"00:00", "04:00", "08:00", "12:00", "16:00", "20:00", "24:00"}),
					linechart.Stepped(true),
					linechart.ShowValues(true),
					linechart.ShowPoints(true),
					linechart.YRange(0, 100),
					linechart.LegendPosition(linechart.LegendBottom),
					linechart.Small(true),
					faceOpt,
				)
			})
			ui.Column(c).Grow(1).MinWidth(240).Children(func() {
				linechart.New(c, nil,
					linechart.Title("Error Rate"),
					linechart.Description("No telemetry ingested yet"),
					linechart.EmptyText("Waiting for data points…"),
					linechart.Small(true),
					faceOpt,
				)
			})
		})
	})
}

func (app *demo) barCharts(c *ui.Context, t theme.Theme) {
	faceOpt := app.barChartFace()

	section(c, t, app.note(t), "Grouped, stacked & percent modes", "Switch layout mode from the header, toggle series in the legend, or click a category.", func() {
		cats := []string{"Q1", "Q2", "Q3", "Q4", "Q5", "Q6"}
		series := []barchart.Series{
			{Name: "Desktop", Values: []float64{62, 78, 71, 92, 85, 108}},
			{Name: "Mobile", Values: []float64{48, 64, 74, 86, 94, 112}},
			{Name: "Tablet", Values: []float64{18, 22, 26, 24, 30, 34}},
		}
		modeNames := []string{"Grouped", "Stacked", "Percent"}
		mode := barchart.Mode(app.barChartMode)

		ui.Column(c).Gap(8).Children(func() {
			barchart.New(c, series,
				barchart.Title("Active Users by Platform"),
				barchart.Description("Thousands · Click bars to select a quarter"),
				barchart.HeaderAction(func() {
					ui.Row(c).Gap(4).Children(func() {
						for i, name := range modeNames {
							v := button.Ghost
							if app.barChartMode == i {
								v = button.Secondary
							}
							if app.button(c, name, v, button.XS).Clicked() {
								app.barChartMode = i
							}
						}
					})
				}),
				barchart.Categories(cats),
				barchart.BarMode(mode),
				barchart.Selected(&app.barChartSel),
				barchart.ReferenceLines(barchart.ReferenceLine{
					Value:  80,
					Label:  "Target",
					Dashed: true,
				}),
				barchart.OnBarClick(func(si, ci int, v float64) {
					if si >= 0 && si < len(series) && ci >= 0 && ci < len(cats) {
						app.barChartClick = fmt.Sprintf("Selected %s — %s: %.0fk", cats[ci], series[si].Name, v)
					}
				}),
				faceOpt,
			)
			if app.barChartClick != "" {
				ui.Text(c, app.barChartClick).FontSize(12.5).TextColor(app.note(t))
			}
		})
	})

	section(c, t, app.note(t), "Horizontal, signed delta & empty", "Horizontal bars with outside value labels, positive/negative delta and empty state.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(280).Children(func() {
				barchart.New(c, []barchart.Series{
					{Name: "Latency (ms)", Values: []float64{18, 34, 26, 52, 41}},
				},
					barchart.Title("Service P95 Latency"),
					barchart.Categories([]string{"Auth", "Search", "Billing", "Ingest", "Edge"}),
					barchart.BarOrientation(barchart.Horizontal),
					barchart.ShowValues(true),
					barchart.ValueFormatter(func(v float64) string { return fmt.Sprintf("%.0fms", v) }),
					barchart.Small(true),
					faceOpt,
				)
			})
			ui.Column(c).Grow(1).MinWidth(260).Children(func() {
				barchart.New(c, []barchart.Series{
					{
						Name:   "Net Delta",
						Values: []float64{24, -12, 38, -18, 46},
						BarColors: []ui.Color{
							ui.Oklch(0.62, 0.16, 160),
							ui.Oklch(0.60, 0.20, 20),
							ui.Oklch(0.62, 0.16, 160),
							ui.Oklch(0.60, 0.20, 20),
							ui.Oklch(0.62, 0.16, 160),
						},
					},
				},
					barchart.Title("Weekly Net Change"),
					barchart.Categories([]string{"W1", "W2", "W3", "W4", "W5"}),
					barchart.ShowValues(true),
					barchart.Small(true),
					faceOpt,
				)
			})
		})
	})
}

func (app *demo) pieCharts(c *ui.Context, t theme.Theme) {
	faceOpt := app.pieChartFace()

	section(c, t, app.note(t), "Donut, pie & Nightingale rose", "Hover slices or legend items to explode sectors, click legend pills to morph angles, or click a slice to pin selection.", func() {
		slices := []piechart.Slice{
			{Label: "Compute", Value: 440},
			{Label: "Storage", Value: 280},
			{Label: "Database", Value: 195},
			{Label: "Network", Value: 135},
			{Label: "Observability", Value: 90},
		}
		modeNames := []string{"Donut", "Pie", "Rose"}

		opts := []piechart.Option{
			piechart.Title("Cloud Infrastructure Spend"),
			piechart.Description("Monthly breakdown (USD) · Interactive hover & angular morphing"),
			piechart.HeaderAction(func() {
				ui.Row(c).Gap(4).Children(func() {
					for i, name := range modeNames {
						v := button.Ghost
						if app.pieChartMode == i {
							v = button.Secondary
						}
						if app.button(c, name, v, button.XS).Clicked() {
							app.pieChartMode = i
						}
					}
				})
			}),
			piechart.Selected(&app.pieChartSel),
			piechart.ShowLabels(true),
			piechart.ValueFormatter(func(v float64) string { return fmt.Sprintf("$%.0f", v) }),
			piechart.OnSliceClick(func(idx int, s piechart.Slice) {
				app.pieChartClick = fmt.Sprintf("Selected %s: $%.0f", s.Label, s.Value)
			}),
			faceOpt,
		}
		switch app.pieChartMode {
		case 0:
			opts = append(opts, piechart.Donut(true), piechart.CenterTitle("Monthly"))
		case 2:
			opts = append(opts, piechart.Rose(true), piechart.InnerRadius(0.28))
		}

		ui.Column(c).Gap(8).Children(func() {
			piechart.New(c, slices, opts...)
			if app.pieChartClick != "" {
				ui.Text(c, app.pieChartClick).FontSize(12.5).TextColor(app.note(t))
			}
		})
	})

	section(c, t, app.note(t), "Compact pie & empty state", "Bottom legend with in-slice percentages alongside an empty fallback card.", func() {
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(260).Children(func() {
				piechart.New(c, []piechart.Slice{
					{Label: "macOS", Value: 52},
					{Label: "Linux", Value: 31},
					{Label: "Windows", Value: 17},
				},
					piechart.Title("Client OS Share"),
					piechart.ShowLabels(true),
					piechart.LegendPosition(piechart.LegendBottom),
					piechart.Small(true),
					faceOpt,
				)
			})
			ui.Column(c).Grow(1).MinWidth(240).Children(func() {
				piechart.New(c, nil,
					piechart.Title("Region Breakdown"),
					piechart.Description("No active traffic yet"),
					piechart.EmptyText("Waiting for slice data…"),
					piechart.Small(true),
					faceOpt,
				)
			})
		})
	})
}

func (app *demo) gauges(c *ui.Context, t theme.Theme) {
	faceOpt := app.gaugeFace()
	green := ui.Oklch(0.56, 0.16, 158)
	amber := ui.Oklch(0.68, 0.17, 70)
	red := ui.Oklch(0.54, 0.22, 25)

	section(c, t, app.note(t), "Glass arc dials", "Circular needleless glass dials with recessed grooves, luminous arc tips, and bottom status labels.", func() {
		low, mid, critical := 29.0, 51.0, 70.0
		cyan := ui.Oklch(0.75, 0.15, 220)
		bloom := gauge.LightBloomWidth(app.lineLighting.glowWidthScale())
		ui.Row(c).Wrap().Gap(20).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Width(190).Children(func() {
				gauge.New(c, &low, 0, 100,
					gauge.Arc,
					bloom,
					gauge.Label("Low"),
					gauge.Tint(cyan),
					gauge.Height(190),
					faceOpt,
				)
			})
			ui.Column(c).Width(190).Children(func() {
				gauge.New(c, &mid, 0, 100,
					gauge.Arc,
					bloom,
					gauge.Label("Mid"),
					gauge.Tint(amber),
					gauge.Height(190),
					faceOpt,
				)
			})
			ui.Column(c).Width(190).Children(func() {
				gauge.New(c, &critical, 0, 100,
					gauge.Arc,
					bloom,
					gauge.Label("Critical"),
					gauge.Tint(red),
					gauge.Height(190),
					faceOpt,
				)
			})
		})
	})

	section(c, t, app.note(t), "Speedometer", "A frosted center readout, a springing needle and three speed zones.", func() {
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).Width(460).Children(func() {
				gauge.New(c, &app.gaugeSpeed, 0, 240,
					gauge.Title("Speedometer"),
					gauge.Description("Caution from 160 km/h · redline from 200 km/h"),
					gauge.Caption("SPEED"),
					gauge.Unit("km/h"),
					gauge.Ticks(7),
					gauge.MinorTicks(3),
					gauge.Zones(
						gauge.Zone{From: 0, To: 160, Color: green},
						gauge.Zone{From: 160, To: 200, Color: amber},
						gauge.Zone{From: 200, To: 240, Color: red},
					),
					gauge.Height(280),
					faceOpt,
				)
			})
		})
	})

	section(c, t, app.note(t), "Dashboard cluster", "Speed zones, tachometer redline and low fuel reserve.", func() {
		ui.Row(c).Wrap().Gap(14).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Width(198).Children(func() {
				gauge.New(c, &app.gaugeSpeed, 0, 240,
					gauge.Title("Speed"),
					gauge.Caption("SPEED"),
					gauge.Unit("km/h"),
					gauge.Small(true),
					gauge.Zones(
						gauge.Zone{From: 0, To: 160, Color: green},
						gauge.Zone{From: 160, To: 200, Color: amber},
						gauge.Zone{From: 200, To: 240, Color: red},
					),
					gauge.Height(190),
					faceOpt,
				)
			})
			ui.Column(c).Width(198).Children(func() {
				gauge.New(c, &app.gaugeRevs, 0, 8,
					gauge.Title("Revolutions"),
					gauge.Caption("RPM"),
					gauge.Unit("×1000"),
					gauge.Small(true),
					gauge.Ticks(9),
					gauge.MinorTicks(1),
					gauge.Redline(6.5),
					gauge.Height(190),
					faceOpt,
				)
			})
			ui.Column(c).Width(198).Children(func() {
				gauge.New(c, &app.gaugeFuel, 0, 100,
					gauge.Title("Fuel"),
					gauge.Caption("FUEL"),
					gauge.Unit("%"),
					gauge.Small(true),
					gauge.Zones(gauge.Zone{From: 0, To: 15, Color: red}),
					gauge.Progress(true),
					gauge.Height(190),
					faceOpt,
				)
			})
		})
	})

	section(c, t, app.note(t), "Drag or use the keys", "Hover to preview a setting, then click or drag to set it.", func() {
		ui.Row(c).Wrap().Gap(24).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Width(300).Children(func() {
				gauge.New(c, &app.gaugeThrottle, 0, 100,
					gauge.Title("Throttle"),
					gauge.Caption("THROTTLE"),
					gauge.Unit("%"),
					gauge.Interactive(true),
					gauge.Step(5),
					gauge.Tint(ui.Oklch(0.63, 0.19, 255)),
					gauge.Height(216),
					gauge.OnChange(func(v float64) {
						app.gaugeNote = fmt.Sprintf("The gauge set %.0f%%", v)
					}),
					faceOpt,
				)
			})
			ui.Column(c).Grow(1).MinWidth(220).MaxWidth(340).Gap(10).Children(func() {
				ui.Text(c, fmt.Sprintf("%.0f%% throttle", app.gaugeThrottle)).
					FontSize(13).FontWeight(600).TextColor(t.Foreground)
				sliderOpts := append(app.sliderOptions(),
					slider.Step(5), slider.Label("Throttle slider"))
				slider.New(c, &app.gaugeThrottle, 0, 100, sliderOpts...)
				ui.Text(c, "Use the arrow keys, Home, or End to adjust the focused gauge.").
					FontSize(12).TextColor(t.MutedText)
				if app.gaugeNote != "" {
					ui.Text(c, app.gaugeNote).FontSize(12).TextColor(app.note(t))
				}
			})
		})
	})

	section(c, t, app.note(t), "Angles, format & a bare dial", "A half dial of degrees, a custom tick format, and a dial that shows only its needle.", func() {
		temp := 21.5
		load := 0.72
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Width(300).Children(func() {
				gauge.New(c, &temp, -10, 40,
					gauge.Title("Temperature"),
					gauge.Caption("AMBIENT"),
					gauge.Unit("°C"),
					gauge.Angles(180, 180),
					gauge.Ticks(6),
					gauge.MinorTicks(2),
					gauge.Format(func(v float64) string { return fmt.Sprintf("%.0f", v) }),
					gauge.Height(188),
					faceOpt,
				)
			})
			ui.Column(c).Width(300).Children(func() {
				gauge.New(c, &load, 0, 1,
					gauge.Title("Utilization"),
					gauge.Description("A dial with only its needle and scale"),
					gauge.Readout(false),
					gauge.TickLabels(false),
					gauge.Ticks(7),
					gauge.MinorTicks(3),
					gauge.Format(func(v float64) string { return fmt.Sprintf("%.0f%%", v*100) }),
					gauge.Height(188),
					faceOpt,
				)
			})
		})
	})
}

// backdrop paints what is behind the glass: a mesh of colored light, a grid, a
// photograph, or a sheet of black glitter. Over a flat page a glass button
// reads as a plain tinted rectangle: the blur only tells from what it bends,
// and the tint from what it lets through.
func backdrop(p *ui.Painter, r ui.Rect, t theme.Theme, mode int, photo, sparkle *ui.Bitmap) {
	switch mode {
	case backdropPhoto:
		if photo != nil {
			p.Image(photo, r, ui.Cover)
			// A light veil of the page's own color, so text over the picture
			// stays legible while letting the desert light and shadows breathe.
			veil := float32(0.24)
			if t.Dark {
				veil = 0.28
			}
			p.Fill(r, t.Background.Alpha(veil), 0)
			return
		}
		fallthrough
	case backdropGrid:
		grid(p, r, t)
		return
	case backdropGlitter:
		if sparkle != nil {
			p.Image(sparkle, r, ui.Cover)
			return
		}
		p.Fill(r, ui.Hex("#08080b"), 0)
		return
	}
	mesh(p, r, t)
}

// mesh paints four sources of light in the design system's own hues: brand
// green, the blue of its links, a violet and a warm one.
func mesh(p *ui.Painter, r ui.Rect, t theme.Theme) {
	lit := func(c ui.Color, x, y, radius float32) {
		box := ui.Rect{X: r.X + x - radius, Y: r.Y + y - radius, W: 2 * radius, H: 2 * radius}
		p.FillRadialGradient(box, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: radius,
			Oklab:  true,
			Stops:  []ui.GradientStop{{Color: c, At: 0}, {Color: ui.Transparent, At: 1}},
		}, 0)
	}
	light := float32(1)
	if t.Dark {
		light = 1.5 // the same pigments over a dark page need more of them
	}
	lit(ui.Oklch(0.68, 0.13, 165).Alpha(0.24*light), r.W*0.16, r.H*0.02, r.W*0.52)
	lit(ui.Oklch(0.62, 0.14, 252).Alpha(0.21*light), r.W*0.88, r.H*0.10, r.W*0.46)
	lit(ui.Oklch(0.66, 0.11, 305).Alpha(0.16*light), r.W*0.52, r.H*0.98, r.W*0.50)
	lit(ui.Oklch(0.75, 0.10, 70).Alpha(0.14*light), r.W*0.30, r.H*0.55, r.W*0.34)
}

// grid paints lines 32 DIPs apart, which the backdrop blur of a pane smears.
func grid(p *ui.Painter, r ui.Rect, t theme.Theme) {
	step := float32(32)
	line := t.Foreground.Alpha(0.075)
	if t.Dark {
		line = t.Foreground.Alpha(0.09)
	}
	start := func(v float32) float32 { return v - float32(int(v/step))*step }
	p.Clip(r, 0, func() {
		for x := start(r.X); x < r.W; x += step {
			p.Line(r.X+x, r.Y, r.X+x, r.Y+r.H, 1, line)
		}
		for y := start(r.Y); y < r.H; y += step {
			p.Line(r.X, r.Y+y, r.X+r.W, r.Y+y, 1, line)
		}
	})
}

// title upper-cases the first letter of a variant's name.
func title(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}

func upper(s string) string {
	out := []byte(s)
	for i := range out {
		if out[i] >= 'a' && out[i] <= 'z' {
			out[i] = out[i] - 'a' + 'A'
		}
	}
	return string(out)
}
