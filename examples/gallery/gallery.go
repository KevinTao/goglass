package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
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
	"github.com/kevintao/goglass/components/pulsoicon"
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
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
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
	backdropPrism
)

var backdropNames = []string{"Mesh", "Grid", "Photo", "Prism"}

// The faces the gallery offers: the stylesheet's panes, mygo's glass plugin, or
// goglass's own Liquid Glass, drawn with the reference implementation's optics.
const (
	skinSolid = iota
	skinLiquid
	skinLens
)

var skinNames = []string{"Solid", "Liquid", "Lens"}

var (
	feedbackNames   = []string{"Off", "Weak", "Medium", "Strong"}
	feedbackPresets = []feedback.Policy{feedback.Off, feedback.Subtle, feedback.Balanced, feedback.Full}
)

// The pages the sidebar switches between: what the gallery shows.
const (
	pageOverview = iota
	pageShowcase
	pageButtons
	pageGlassPair
	pageCards
	pagePhotoCard
	pageFilmstrip
	pageSiteChecks
	pageFields
	pageSelects
	pageProgress
	pageCapsule
	pageSlider
	pageSwitch
	pageCheckbox
	pageRadio
	pageChoiceCard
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
	pagePicker
	pageTagBar
	pageVerticalText
	pageEtching
	pageTypography
	pageIconsView
	pageTransitions
	pageMotion
	pagePhotoGallery
	pageDatePicker
	pageMagicMotion
)

var pageNames = []string{
	"Overview", "Daily Ritual", "Buttons", "Glass Pair", "Cards", "Photo Card", "Filmstrip", "Site Checks", "Fields", "Selects", "Progress", "Capsule", "Slider",
	"Switch", "Checkbox", "Radio", "Choice Card", "Badge", "Dialog", "Toast",
	"Textarea", "Menu", "Context Menu", "Popover", "Bubble", "Liquid Popup", "Accordion",
	"Alert", "Avatar", "Skeleton", "Breadcrumb", "Separator",
	"Drawer", "Command", "Stepper", "Steps", "Route", "Table", "Listbox", "Empty", "Pagination", "Line Chart", "Bar Chart", "Pie Chart",
	"Gauge", "Tab bars", "Segmented", "Modules", "Time bar", "Sidebar", "3D Glass Lab", "Lighting",
	"Data Browser",
	"Form Settings",
	"Picker",
	"Tag Bar",
	"Vertical Text",
	"Glass Etching",
	"Typography",
	"Icons",
	"Transitions",
	"Motion",
	"Photo Gallery",
	"Date Picker",
	"Magic Motion",
}

var pageNotes = []string{
	"Side-by-side comparison of Solid, Liquid and Lens across every component.",
	"Reference-inspired wellness app composed from cards, glasspair, datepicker, tagbar, picker, gauges, photocard, slider, capsule, choicecard, popup and tabs.",
	"Variants, edge finish, sizes, icons, round buttons, loading and press feedback.",
	"Two closely placed Liquid Glass buttons unified by a smooth-minimum meniscus bridge with sympathetic drag physics.",
	"Standard, compact with header action, and interactive clickable cards.",
	"Concentric darkroom micro-glass photo frames with pointer frame glow, lit-glass selection and Clear lens corner badges.",
	"Floating liquid-glass horizontal thumbnail preview strip with 2,400-photo virtualization, darkroom rim focus and lifted aspheric scrubbing lens.",
	"Sample data for a public egress connection and four site checks.",
	"Sizes, leading/trailing icons, clearable, password toggle and validation states.",
	"Sizes, clearable, searchable with groups & dividers, max height and states.",
	"Animated determinate bars, reversed/tinted variants, sizes and indeterminate state.",
	"Liquid-glass capsule meters with undulating liquid wave, glass meniscus lighting, auto-tint and sizes.",
	"Value tooltip with custom format, step ticks, sizes and states.",
	"Sizes, states, custom tint and interactive settings rows.",
	"Sizes, indeterminate mixed state, descriptions, tint, invalid and disabled.",
	"Vertical with descriptions, horizontal row, sizes, tint and disabled states.",
	"Full-row sliding glass lens option card with dynamic items, elastic travel stretch and stationary text.",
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
	"Round buttons share a glass surface with the value. Press and drag either button to stretch the join.",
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
	"Preview with the pointer, drag to choose or use the arrow keys.",
	"Pick a tag or expand the glass bar to search, combine and manage tags without moving the photo grid.",
	"Short vertical labels, album covers and mixed scripts in a single upright column.",
	"Explore watermarks, engraving and embossing on a Lens card.",
	"Nine text roles for titles, labels, captions and camera settings.",
	"Native Apple SF Symbols, 10,380 micro-animated PulsoIcon glyphs, and standard *ui.SVG icons with unified icon.Spec motion.",
	"Reversible transitions for photos and panels in the same window.",
	"Try springs, gestures and transitions on glass.",
	"Browse 10,000 mixed-format photographs with a virtualized row and a linked index.",
	"Calendar days with photo counts, tooltips and accessible descriptions.",
	"Experimental proximity dock magnification and spring feed list.",
}

var pageIcons = []*ui.SVG{
	iconGrid, iconSun, iconPointer, iconSparkle, iconCard, iconCard, iconCard, iconBadge, iconField, iconSelect, iconProgress, iconCapsule, iconSlider,
	iconSwitch, iconCheckbox, iconRadio, iconCard, iconBadge, iconDialog, iconToast,
	iconTextArea, iconMenu, iconMenu, iconPopover, iconPopover, iconSparkle, iconAccordion,
	iconAlert, iconAvatar, iconSkeleton, iconBreadcrumb, iconSeparator,
	iconDrawer, iconCommand, iconStepper, iconBreadcrumb, iconBreadcrumb, iconTable, iconGrid, iconEmpty, iconPagination, iconChart, iconBarChart, iconPieChart,
	iconGauge, iconTabs, iconTabs, iconModules, iconSlider, iconRail, iconSparkle, iconSun,
	iconTable,
	iconSettings,
	iconStarOutline,
	iconBadge,
	iconTextArea,
	iconSparkle,
	iconTextArea,
	iconSparkle,
	iconModules,
	iconSparkle,
	iconCard, iconGrid, iconSparkle,
}

// backdropLightJPEG and backdropDarkJPEG are the light and dark desert
// photographs for the Photo backdrop. `-photo` overrides both with your own.
//
//go:embed assets/backdrop_light.jpg
var backdropLightJPEG []byte

//go:embed assets/backdrop_dark.jpg
var backdropDarkJPEG []byte

// meshLightJPEG and meshDarkJPEG are fluid ribbon backdrops tailored to show
// Liquid Glass blur and Lens edge refraction in light and dark mode.
//
//go:embed assets/mesh_light.jpg
var meshLightJPEG []byte

//go:embed assets/mesh_dark.jpg
var meshDarkJPEG []byte

// prismLightJPEG and prismDarkJPEG are light and dark geometric crystal prism
// studio backdrops with crisp spectral dispersion beams for Lens refraction.
//
//go:embed assets/prism_light.jpg
var prismLightJPEG []byte

//go:embed assets/prism_dark.jpg
var prismDarkJPEG []byte

// demo is the app's state: what the gallery shows and what it counts.
type demo struct {
	appearance *ui.Signal[int]
	backdrop   *ui.Signal[int]
	skin       *ui.Signal[int]
	surface    *ui.Signal[int]
	page       *ui.Signal[int]
	clicks     *ui.Signal[int]
	// demo state for interactive controls across pages.
	email          *ui.Signal[string]
	name           *ui.Signal[string]
	bad            *ui.Signal[string]
	searchQuery    *ui.Signal[string]
	password       *ui.Signal[string]
	readOnlyVal    *ui.Signal[string]
	cardClicks     *ui.Signal[int]
	cardDragFollow *ui.Signal[bool]
	cardPressGrow  *ui.Signal[bool]
	progressVal    *ui.Signal[float64]
	capsuleValues  []*ui.Signal[float64]
	photo          *ui.Bitmap
	photoDark      *ui.Bitmap
	mesh           *ui.Bitmap
	meshDark       *ui.Bitmap
	prism          *ui.Bitmap
	prismDark      *ui.Bitmap
	tab            *ui.Signal[int]
	tabEqual       *ui.Signal[int]
	highlight      *ui.Signal[theme.HighlightMode]
	tabSizes       []*ui.Signal[int]
	segMode        *ui.Signal[int]
	segPending     *ui.Signal[int]

	segFailNext *ui.Signal[bool]
	segReject   *ui.Signal[int]
	segSizes    []*ui.Signal[int]
	module      *ui.Signal[int]
	moduleSmall *ui.Signal[int]
	moduleFaces []*ui.Signal[int]
	diagnostics diagnosticsDemo
	callouts    calloutsDemo

	// sideChoices are the choices of the sidebar overview & page samples.
	sideChoices     []*ui.Signal[int]
	listboxSel      *ui.Signal[int]
	listboxPhotoSel *ui.Signal[int]
	listboxPhotos   []photoCardSample
	listboxFilter   *ui.Signal[string]
	listboxSize     *ui.Signal[int]
	listboxFavs     map[string]bool
	sideCollapsed   *ui.Signal[int]
	sideSizes       []*ui.Signal[int]
	sideSubOpen     *ui.Signal[bool]

	// selectChoices are the choices of the select overview & page samples.
	selectChoices  []*ui.Signal[int]
	sizeChoices    []*ui.Signal[int]
	stateChoices   []*ui.Signal[int]
	featureChoices []*ui.Signal[int]

	// tbDays are the days of the four rails, each with the page it drives;
	// tbDay is the floating rail's, and tbWideDay the long range's.
	tbDays       []*ui.Signal[time.Time]
	tbDay        *ui.Signal[time.Time]
	tbWideDay    *ui.Signal[time.Time]
	tbAutoDay    *ui.Signal[time.Time]
	tbDiscreteID *ui.Signal[string]
	tbScrolls    [4]*ui.ScrollState
	tbAutoScroll *ui.ScrollState

	// sliderValues are the values of the slider overview & page samples.
	sliderValues []*ui.Signal[float64]
	sliderTipVal *ui.Signal[float64]
	sliderSizes  []*ui.Signal[float64]
	sliderStates []*ui.Signal[float64]

	// switchFaces, switchSizes and switchStates hold the switch samples.
	switchFaces    []*ui.Signal[bool]
	switchSizes    []*ui.Signal[bool]
	switchStates   []*ui.Signal[bool]
	switchSettings []*ui.Signal[bool]

	// checkbox, radio, badge, dialog and toast demo states.
	cbFaces    []*ui.Signal[bool]
	cbSizes    []*ui.Signal[bool]
	cbStates   []*ui.Signal[bool]
	radioFaces []*ui.Signal[int]
	radioVert  *ui.Signal[int]
	radioHoriz *ui.Signal[int]
	radioSizes []*ui.Signal[int]
	badgeTags  *ui.Signal[[]string]
	dialogOpen *ui.Signal[bool]
	alertOpen  *ui.Signal[bool]
	toastPos   *ui.Signal[int]
	toasts     toast.Stack

	// textarea, menu, popover and accordion demo states.
	notesText    *ui.Signal[string]
	promptText   *ui.Signal[string]
	menuGrid     *ui.Signal[bool]
	menuRulers   *ui.Signal[bool]
	popoverOpen  *ui.Signal[bool]
	popoverRight *ui.Signal[bool]
	popupMode    *ui.Signal[int]
	popupShare   *ui.Signal[bool]
	popupRight   *ui.Signal[bool]
	popupCircle  *ui.Signal[bool]
	popupTinted  *ui.Signal[bool]
	popupGroups  *ui.Signal[bool]
	popupTune    popupTuneState
	popupLast    *popup.Popup
	iosPopup     calendarPopup
	cardPull     cardPullDemo
	morphLab     morphLab

	// alert and breadcrumb demo states.
	alertDismissed *ui.Signal[bool]
	crumbDepth     *ui.Signal[int]

	// drawer, command, stepper, table and pagination demo states.
	drawerRightOpen *ui.Signal[bool]
	drawerLeftOpen  *ui.Signal[bool]
	cmdOpen         *ui.Signal[bool]
	cmdLast         *ui.Signal[string]
	stepperFaces    []*ui.Signal[float64]
	stepperQty      *ui.Signal[float64]
	stepperZoom     *ui.Signal[float64]
	stepperOpacity  *ui.Signal[float64]
	stepsFaces      []*ui.Signal[int]
	stepsActive     *ui.Signal[int]
	stepsPopupStep  *ui.Signal[int]
	stepsFullTime   *ui.Signal[bool]
	stepsRemote     *ui.Signal[bool]
	stepsCity       *ui.Signal[int]
	stepsName       *ui.Signal[string]
	stepsRole       *ui.Signal[string]
	stepsSizeStep   *ui.Signal[int]
	routeSelected   *ui.Signal[int]
	routeExpanded   *ui.Signal[bool]
	tableRow        *ui.Signal[int]
	tableSortCol    *ui.Signal[int]
	tableSortAsc    *ui.Signal[bool]
	tableOrder      []int
	tableChecked    *ui.Signal[[]bool]
	tableFilter     *ui.Signal[string]
	dataBrowser     dataBrowserDemo
	settingsForm    settingsFormDemo
	picker          pickerDemo
	pageFaces       []*ui.Signal[int]
	pageNum         *ui.Signal[int]
	pageCompact     *ui.Signal[int]
	lineChartClick  *ui.Signal[string]
	lineChartSmooth *ui.Signal[bool]
	barChartMode    *ui.Signal[int]
	barChartSel     *ui.Signal[int]
	barChartClick   *ui.Signal[string]
	pieChartMode    *ui.Signal[int]
	pieChartSel     *ui.Signal[int]
	pieChartClick   *ui.Signal[string]

	// gaugeValues are the dashboard gauges' readings, and gaugeThrottle the
	// one an app can set with the pointer and the keys.
	gaugeSpeed    *ui.Signal[float64]
	gaugeRevs     *ui.Signal[float64]
	gaugeFuel     *ui.Signal[float64]
	gaugeThrottle *ui.Signal[float64]
	gaugeNote     *ui.Signal[string]

	// deck is the choice of the navigator page's stacked sample.
	deck *ui.Signal[int]

	// iridescent holds the interactive parameters for the 3D Glass Lab page.
	iridescent iridescentState

	// lighting holds the interactive specular tuning parameters for the Lighting page.
	lighting     lightingState
	lineLighting lineLightingState
	etching      etchingState

	// showcase holds the interactive state for the Daily Ritual app demo page.
	showcase   showcaseState
	photoCards photoCardDemo
	filmstrip  filmstripDemo
	glassPair  glassPairDemo
	motionLab   motionDemo
	magicMotion magicMotionDemo
	iconsTab    *ui.Signal[int]
	choiceCard choiceCardDemo
	tags       *tagDemo

	softwareLens bool // full optics for offline snapshots
	feedbackIdx  *ui.Signal[int]

	light, dark *ui.Theme
}

func newDemo() *demo {
	day := time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local)
	d := &demo{
		skin:            ui.NewSignal(skinSolid),
		surface:         ui.NewSignal(int(theme.SurfaceAuto)),
		page:            ui.NewSignal(pageOverview),
		clicks:          ui.NewSignal(0),
		email:           ui.NewSignal(""),
		name:            ui.NewSignal(""),
		bad:             ui.NewSignal(""),
		searchQuery:     ui.NewSignal(""),
		password:        ui.NewSignal("hunter2"),
		readOnlyVal:     ui.NewSignal("Read-only glass field"),
		cardClicks:      ui.NewSignal(0),
		cardDragFollow:  ui.NewSignal(true),
		cardPressGrow:   ui.NewSignal(true),
		progressVal:     ui.NewSignal(0.62),
		capsuleValues:   signals[float64](0.78, 0.89, 0.67, 0.83, 0.79),
		tab:             ui.NewSignal(0),
		tabEqual:        ui.NewSignal(0),
		highlight:       ui.NewSignal(theme.HighlightFlat),
		tabSizes:        signals(0, 0, 0),
		segMode:         ui.NewSignal(1),
		segPending:      ui.NewSignal(-1),
		segFailNext:     ui.NewSignal(false),
		segReject:       ui.NewSignal(0),
		segSizes:        signals(0, 0, 0),
		module:          ui.NewSignal(0),
		moduleSmall:     ui.NewSignal(0),
		moduleFaces:     signals(0, 0, 0),
		sideChoices:     signals(0, 0, 0),
		listboxSel:      ui.NewSignal(0),
		listboxPhotoSel: ui.NewSignal(0),
		listboxFilter:   ui.NewSignal(""),
		listboxSize:     ui.NewSignal(1),
		sideCollapsed:   ui.NewSignal(0),
		sideSizes:       signals(0, 0, 0),
		sideSubOpen:     ui.NewSignal(true),
		selectChoices:   signals(0, 0, 0),
		sizeChoices:     signals(0, 0, 0),
		stateChoices:    signals(-1, 0, 0),
		featureChoices:  signals(1, 0, 2),
		tbDays:          signals(day, day, day, day),
		tbDay:           ui.NewSignal(day),
		tbWideDay:       ui.NewSignal(time.Date(2024, 6, 15, 0, 0, 0, 0, time.Local)),
		tbAutoDay:       ui.NewSignal(day),
		tbDiscreteID:    ui.NewSignal("2026-12-11"),
		sliderValues:    signals[float64](35, 60, 80),
		sliderTipVal:    ui.NewSignal(64.0),
		sliderSizes:     signals[float64](25, 50, 75),
		sliderStates:    signals[float64](40, 70, 55, 50),
		switchFaces:     signals(true, true, true),
		switchSizes:     signals(true, true, true),
		switchStates:    signals(false, true, true, true),
		switchSettings:  signals(true, false, true),
		cbFaces:         signals(true, true, true),
		cbSizes:         signals(true, true, true),
		cbStates:        signals(true, false, true, false),
		radioFaces:      signals(0, 1, 0),
		radioVert:       ui.NewSignal(1),
		radioHoriz:      ui.NewSignal(0),
		radioSizes:      signals(0, 0, 0),
		badgeTags:       ui.NewSignalFunc([]string{"Go", "Liquid Glass", "Native UI"}, slices.Equal[[]string]),
		dialogOpen:      ui.NewSignal(false),
		alertOpen:       ui.NewSignal(false),
		toastPos:        ui.NewSignal(0),
		notesText:       ui.NewSignal("Write release notes or a multi-line prompt…"),
		promptText:      ui.NewSignal("Summarize the changes in this pull request."),
		menuGrid:        ui.NewSignal(true),
		menuRulers:      ui.NewSignal(false),
		popoverOpen:     ui.NewSignal(false),
		popoverRight:    ui.NewSignal(false),
		popupMode:       ui.NewSignal(0),
		popupShare:      ui.NewSignal(false),
		popupRight:      ui.NewSignal(false),
		popupCircle:     ui.NewSignal(false),
		popupTinted:     ui.NewSignal(false),
		popupGroups:     ui.NewSignal(false),
		alertDismissed:  ui.NewSignal(false),
		crumbDepth:      ui.NewSignal(3),
		drawerRightOpen: ui.NewSignal(false),
		drawerLeftOpen:  ui.NewSignal(false),
		cmdOpen:         ui.NewSignal(false),
		cmdLast:         ui.NewSignal(""),
		stepperFaces:    signals[float64](2, 4, 8),
		stepperQty:      ui.NewSignal(3.0),
		stepperZoom:     ui.NewSignal(1.0),
		stepperOpacity:  ui.NewSignal(0.8),
		stepsFaces:      signals(2, 2, 2),
		stepsActive:     ui.NewSignal(2),
		stepsPopupStep:  ui.NewSignal(1),
		stepsFullTime:   ui.NewSignal(false),
		stepsRemote:     ui.NewSignal(true),
		stepsCity:       ui.NewSignal(-1),
		stepsName:       ui.NewSignal("Alex Chen"),
		stepsRole:       ui.NewSignal("Staff Designer"),
		stepsSizeStep:   ui.NewSignal(1),
		routeSelected:   ui.NewSignal(1),
		routeExpanded:   ui.NewSignal(false),
		tableRow:        ui.NewSignal(0),
		tableSortCol:    ui.NewSignal(-1),
		tableSortAsc:    ui.NewSignal(true),
		tableChecked:    ui.NewSignalFunc(make([]bool, 5), slices.Equal[[]bool]),
		tableFilter:     ui.NewSignal(""),
		pageFaces:       signals(2, 2, 2),
		pageNum:         ui.NewSignal(4),
		picker:          newPickerDemo(),
		pageCompact:     ui.NewSignal(1),
		lineChartClick:  ui.NewSignal(""),
		lineChartSmooth: ui.NewSignal(true),
		barChartMode:    ui.NewSignal(0),
		barChartSel:     ui.NewSignal(-1),
		barChartClick:   ui.NewSignal(""),
		pieChartMode:    ui.NewSignal(0),
		pieChartSel:     ui.NewSignal(-1),
		pieChartClick:   ui.NewSignal(""),
		gaugeSpeed:      ui.NewSignal(128.0),
		gaugeRevs:       ui.NewSignal(4.6),
		gaugeFuel:       ui.NewSignal(72.0),
		gaugeThrottle:   ui.NewSignal(55.0),
		gaugeNote:       ui.NewSignal(""),
		deck:            ui.NewSignal(0),
		appearance:      ui.NewSignal(appearanceAuto),
		backdrop:        ui.NewSignal(backdropPhoto),
		feedbackIdx:     ui.NewSignal(3), // Strong (feedback.Full) by default
		light:           theme.Light().UI(),
		dark:            theme.Dark().UI(),
	}
	d.listboxFavs = map[string]bool{"SG-01": true, "SG-03": true}
	d.tbAutoScroll = ui.NewScrollState()
	for i := range d.tbDays {
		d.tbScrolls[i] = ui.NewScrollState()
	}
	d.callouts = newCalloutsDemo()
	d.dataBrowser = newDataBrowserDemo()
	d.tableOrder = []int{0, 1, 2, 3, 4}
	d.popupTune = defaultPopupTune()
	d.cardPull.init()
	d.iosPopup.init()
	d.morphLab = defaultMorphLab()
	d.iridescent = newIridescentState()
	d.lighting = newLightingState()
	d.lineLighting = lineLightingState{glowHalo: ui.NewSignal(100.0), sweepHalo: ui.NewSignal(100.0), incidence: ui.NewSignal(54.0)}
	d.etching = newEtchingState()
	d.showcase = newShowcaseState()
	if photo, err := ui.DecodeBitmap(backdropLightJPEG); err == nil {
		d.photo = photo
	}
	if photo, err := ui.DecodeBitmap(backdropDarkJPEG); err == nil {
		d.photoDark = photo
	}
	if mesh, err := ui.DecodeBitmap(meshLightJPEG); err == nil {
		d.mesh = mesh
	}
	if mesh, err := ui.DecodeBitmap(meshDarkJPEG); err == nil {
		d.meshDark = mesh
	}
	if prism, err := ui.DecodeBitmap(prismLightJPEG); err == nil {
		d.prism = prism
	}
	if prism, err := ui.DecodeBitmap(prismDarkJPEG); err == nil {
		d.prismDark = prism
	}
	d.photoCards = newPhotoCardDemo(d.photo, d.photoDark)
	d.filmstrip = newFilmstripDemo(d.photo, d.photoDark)
	d.glassPair = newGlassPairDemo()
	d.motionLab = newMotionDemo()
	d.magicMotion = newMagicMotionDemo()
	d.iconsTab = ui.NewSignal(0)
	d.choiceCard = newChoiceCardDemo()
	d.tags = newTagDemo()
	d.listboxPhotos = newListboxPhotoSamples(d.photo, d.photoDark)
	d.light = theme.WithSurface(d.light, d.surfaceMode)
	d.dark = theme.WithSurface(d.dark, d.surfaceMode)
	return d
}

func (app *demo) surfaceMode() theme.SurfaceMode {
	return theme.SurfaceMode(app.surface.Get())
}

// activePhoto returns the backdrop bitmap for the resolved theme appearance.
func (app *demo) activePhoto(dark bool) *ui.Bitmap {
	if dark && app.photoDark != nil {
		return app.photoDark
	}
	return app.photo
}

// activeMesh returns the fluid mesh bitmap for the resolved theme appearance.
func (app *demo) activeMesh(dark bool) *ui.Bitmap {
	if dark && app.meshDark != nil {
		return app.meshDark
	}
	return app.mesh
}

// activePrism returns the geometric prism bitmap for the resolved appearance.
func (app *demo) activePrism(dark bool) *ui.Bitmap {
	if dark && app.prismDark != nil {
		return app.prismDark
	}
	return app.prism
}

// view builds the window: the page, and the gallery on it.
//
// The gallery always builds with goglass's theme, so mygo's own widgets and the
// focus ring match the design system; Auto follows the desktop's appearance.
func (app *demo) view() {
	c := ui.Current()
	// Keep the window read outside the local scope. Only the appearance
	// signal changes when Auto follows the desktop or a user chooses a mode.
	appearance := ui.NewMemo(func() *ui.Theme {
		switch app.appearance.Get() {
		case appearanceDark:
			return app.dark
		case appearanceLight:
			return app.light
		}
		if c.Theme().Dark {
			return app.dark
		}
		return app.light
	})
	ui.Themed(appearance).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
		// Only backdrop rebuilds the outer shell; skin updates in place via
		// reactive Skin(app.themeSkin) so the top-right modeTabs spring,
		// sidebar rail, and page ScrollView are never interrupted.
		ui.DynamicOn(func() [2]int {
			if app.softwareLens {
				return [2]int{app.skin.Get(), app.backdrop.Get()}
			}
			return [2]int{0, app.backdrop.Get()}
		}, func(_ [2]int) { app.gallery(c) })
	})
}

func (app *demo) themeSkin() theme.Skin {
	switch app.skin.Get() {
	case skinLiquid:
		return theme.SkinLiquid
	case skinLens:
		return theme.SkinLens
	default:
		return theme.SkinSolid
	}
}

func pageRebuildsOnSkin(page int) bool {
	switch page {
	case pageIridescent, pageLighting, pageEtching, pageMagicMotion:
		return true
	}
	return false
}

func (app *demo) gallery(c *ui.Context) {
	app.diagnostics.update(c)
	mode := app.backdrop.Peek()
	canvas := ui.Column()
	canvas.Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.Palette.Background)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			dark := p.Theme().Dark
			backdrop(p, r, theme.FromUI(p.Theme()), mode, app.activeMesh(dark), app.activePhoto(dark), app.activePrism(dark))
		}).Style(sty.Overflow(sty.Clip)).Children(func() {
		ui.Column().Style(sty.Padding(28, 40, 0, 40)).Children(func() { app.header(c) })
		ui.Row().Style(sty.Grow(1), sty.Width(sty.Fill), sty.Align(sty.Start), sty.Gap(26), sty.Padding(20, 40, 30, 40)).Children(func() {
			app.sidebarRail(c)
			ui.DynamicOn(func() [3]int {
				page := app.page.Get()
				sub := 0
				if page == pagePopup {
					sub = app.popupMode.Get()
				}
				sk := 0
				if app.softwareLens || pageRebuildsOnSkin(page) {
					sk = app.skin.Get()
				}
				return [3]int{page, sub, sk}
			}, func(_ [3]int) {
				ui.ScrollView().Style(sty.Grow(1), sty.Height(sty.Fill)).Children(func() {
					ui.Column().Style(sty.Gap(22), sty.Padding(0, 0, 8, 0)).Children(func() {
						app.pageIntro(c)
						app.pageContent(c)
						if app.page.Peek() != pagePopup || app.popupMode.Peek() != popupDrop {
							app.live(c)
						}
					})
				})
			})
		})
	})
	ui.Dynamic(func() {
		app.toastPos.Get()
		toast.Show(&app.toasts, append(app.toastOptions(), toast.Position(app.toastPos.Peek()))...)
	})
}

// pageIntro names the page the sidebar chose, and says what it shows.
func (app *demo) pageIntro(c *ui.Context) {
	if app.page.Peek() == pagePopup {
		app.popupIntro(c)
		return
	}
	ui.Column().Style(sty.Gap(4)).Children(func() {
		ui.Text(pageNames[app.page.Peek()]).Style(sty.FontSize(20), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
		ui.Text(pageNotes[app.page.Peek()]).Style(sty.FontSize(13), sty.TextColor(app.note()), sty.SingleLine(true))
	})
}

// pageContent builds the sections of the page the sidebar chose. Overview
// compares Solid, Liquid and Lens side by side with representative samples;
// each dedicated component page follows only the top-right skin switcher and
// demonstrates the component's configurable parameters.
func (app *demo) pageContent(c *ui.Context) {
	switch app.page.Peek() {
	case pageButtons:
		app.variants(c)
		app.finish(c)
		app.sizes(c)
		app.icons(c)
		app.pillButtons(c)
		app.roundButtons(c)
		app.states(c)
		ui.Show(func() bool { return app.skin.Get() == skinSolid }, func() {
			app.pressExample(c)
		})
	case pageGlassPair:
		app.glassPairPage(c)
	case pageCards:
		app.panels(c)
	case pagePhotoCard:
		app.photoCardsPage(c)
	case pageFilmstrip:
		app.filmstripPage(c)
	case pageSiteChecks:
		app.siteCheckCard(c)
		app.siteCheckRows(c)
	case pageFields:
		app.fields(c)
	case pageSelects:
		app.selects(c)
	case pageProgress:
		app.progressBars(c)
	case pageCapsule:
		app.capsules(c)
	case pageSlider:
		app.sliders(c)
	case pageSwitch:
		app.switches(c)
	case pageCheckbox:
		app.checkboxes(c)
	case pageRadio:
		app.radios(c)
	case pageChoiceCard:
		app.choiceCardPage(c)
	case pageTypography:
		app.typographyPage(c)
	case pageIconsView:
		app.iconsPage(c)
	case pagePhotoGallery:
		app.photoGalleryPage(c)
	case pageDatePicker:
		app.datePickerPage(c)
	case pageTransitions:
		app.transitionPage(c)
	case pageMotion:
		app.motionPage(c)
	case pageVerticalText:
		app.verticalTextPage(c)
	case pageTagBar:
		app.tagBarPage(c)
	case pageBadge:
		app.badges(c)
	case pageDialog:
		app.dialogs(c)
	case pageToast:
		app.toastShowcase(c)
	case pageTextArea:
		app.textareas(c)
	case pageMenu:
		app.menus(c)
	case pageContextMenu:
		app.contextMenusPage(c)
	case pagePopover:
		app.popovers(c)
	case pageBubble:
		app.bubblesPage(c)
	case pagePopup:
		switch app.popupMode.Peek() {
		case popupDrop:
			app.cardPullPage(c)
		case popupIOS:
			app.iosPopupPage(c)
		default:
			app.popups(c)
		}
		app.morphExamples(c)
	case pageAccordion:
		app.accordions(c)
	case pageAlert:
		app.alerts(c)
	case pageAvatar:
		app.avatars(c)
	case pageSkeleton:
		app.skeletons(c)
	case pageBreadcrumb:
		app.breadcrumbs(c)
	case pageSeparator:
		app.separators(c)
	case pageDrawer:
		app.drawers(c)
	case pageCommand:
		app.commands(c)
	case pageStepper:
		app.steppers(c)
	case pageSteps:
		app.stepsPage(c)
	case pageRoute:
		app.routePage(c)
	case pageTable:
		app.tables(c)
	case pageDataBrowser:
		app.dataBrowserPage(c)
	case pageSettingsForm:
		app.settingsFormPage(c)
	case pagePicker:
		app.pickerPage(c)
	case pageListbox:
		app.listboxPage(c)
	case pageEmpty:
		app.empties(c)
	case pagePagination:
		app.paginations(c)
	case pageLineChart:
		app.lineCharts(c)
	case pageBarChart:
		app.barCharts(c)
	case pagePieChart:
		app.pieCharts(c)
	case pageGauge:
		app.gauges(c)
	case pageTimeBar:
		app.timeBars(c)
	case pageTabBars:
		app.tabBars(c)
	case pageSegmented:
		app.segmentedShowcase(c)
	case pageSidebar:
		app.sidebarShowcase(c)
	case pageIridescent:
		app.iridescentLab(c)
	case pageLighting:
		app.lightingPage(c)
	case pageEtching:
		app.etchingLab(c)
	case pageMagicMotion:
		app.magicMotionPage(c)
	case pageShowcase:
		app.showcasePage(c)
	case pageModules:
		app.modules(c)
	default: // pageOverview
		app.overview(c)
	}
}

func (app *demo) feedbackPolicy() feedback.Policy {
	if app.feedbackIdx == nil {
		return feedback.Full
	}
	idx := app.feedbackIdx.Get()
	if idx < 0 || idx >= len(feedbackPresets) {
		return feedback.Full
	}
	return feedbackPresets[idx]
}

// modeTabs is the mode bar in the header's top-right corner: the three faces of
// the glass. It wears the face it chooses, so the whole gallery turns at once.
func (app *demo) modeTabs(c *ui.Context) {
	opts := append(app.baseTabOptions(), tabs.MD, tabs.Name("Glass"))
	tabs.New(app.skin, tabs.Labels(skinNames...), opts...)
}

func (app *demo) header(c *ui.Context) {
	header := ui.Row().Style(sty.Align(sty.Start))
	header.Style(sty.When(func() bool { return c.Size().Get().Width < 720 }, sty.Direction(sty.Vertical), sty.Gap(12)))
	header.Children(func() {
		ui.Column().Style(sty.Grow(1), sty.Gap(10)).Children(func() {
			ui.Column().Style(sty.Gap(4)).Children(func() {
				ui.Text("Solid Glass").Style(sty.FontSize(26), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
				ui.Text("Glass for mygo's native UI.").Style(sty.FontSize(13), sty.TextColor(app.note()), sty.SingleLine(true))
			})
			ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Center)).Children(func() {
				app.switcher(c, backdropNames, app.backdrop.Peek(), func(i int) { app.backdrop.Set(i) })
				ui.DynamicOn(app.appearance.Get, func(chosen int) { app.switcher(c, appearanceNames, chosen, app.appearance.Set) })
				ui.DynamicOn(app.feedbackIdx.Get, func(chosen int) { app.switcher(c, feedbackNames, chosen, app.feedbackIdx.Set) })
			})
		})
		ui.Column().Style(sty.Align(sty.End), sty.Gap(12), sty.Shrink(0)).Children(func() {
			app.modeTabs(c)
			ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
				ui.Text("Surface").Style(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
				segmented.New(app.surface, segmented.Labels("Auto", "Flat", "Glass"),
					segmented.Name("Surface"), segmented.SM, segmented.Equal(true),
					segmented.Skin(app.themeSkin), segmented.Feedback(app.feedbackPolicy),
					segmented.OnSelect(func(i int) { app.surface.Set(i) })).Style(sty.Width(171))
			})
		})
	})
}

// button builds a gallery button with the face the mode bar chose. The demo's
// chrome follows it too, so the whole gallery turns at once.
func (app *demo) button(c *ui.Context, label string, opts ...button.Option) button.Button {
	return button.New(label, app.buttonOptions(opts...)...)
}

func (app *demo) buttonOptions(opts ...button.Option) []button.Option {
	opts = append([]button.Option{button.Feedback(app.feedbackPolicy)}, opts...)
	if !app.softwareLens {
		return append(opts, button.Skin(app.themeSkin))
	}
	switch app.skin.Peek() {
	case skinLiquid:
		opts = append(opts, button.Liquid(true))
	case skinLens:
		opts = append(opts, button.LiquidWith(app.lensFace))
	}
	return opts
}

// card builds a card with the pane the mode bar chose.
func (app *demo) card(c *ui.Context, opts ...card.Option) card.Card {
	opts = append([]card.Option{card.Feedback(app.feedbackPolicy)}, opts...)
	if !app.softwareLens {
		opts = append(opts, card.Skin(app.themeSkin))
		return card.New(opts...)
	}
	switch app.skin.Peek() {
	case skinLiquid:
		opts = append(opts, card.Liquid(true))
	case skinLens:
		opts = append(opts, card.LiquidWith(app.cardLensFace()))
	}
	return card.New(opts...)
}

func (app *demo) cardLensFace() liquid.Material {
	return liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular, Refraction: 44, Bezel: 20, Specular: true,
	}
}

// field builds a text field with the pane the mode bar chose.
func (app *demo) field(c *ui.Context, value *ui.Signal[string], opts ...input.Option) input.Input {
	opts = append([]input.Option{input.Feedback(app.feedbackPolicy)}, opts...)
	if !app.softwareLens {
		opts = append(opts, input.Skin(app.themeSkin))
		return input.New(value, opts...)
	}
	switch app.skin.Peek() {
	case skinLiquid:
		opts = append(opts, input.Liquid(true))
	case skinLens:
		opts = append(opts, input.LiquidWith(liquid.Material{
			SoftwareLens: app.softwareLens, Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true,
		}))
	}
	return input.New(value, opts...)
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
func (app *demo) overview(c *ui.Context) {
	// Buttons: Primary, Outline, and a round Glass button in each face.
	section(c, app.note(), "Buttons", "Primary, outline and round clear glass side by side in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(24), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				opts []button.Option
			}{
				{"Solid", []button.Option{button.Solid(true)}},
				{"Liquid", []button.Option{button.Liquid(true)}},
				{"Lens", []button.Option{button.LiquidWith(app.lensFace)}},
			} {
				ui.Column().Style(sty.Gap(8), sty.Align(sty.Start)).Children(func() {
					ui.Text(f.name).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(app.note()))
					ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
						button.New("Primary", append([]button.Option{button.Primary, button.MD}, f.opts...)...)
						button.New("Outline", append([]button.Option{button.Outline, button.MD}, f.opts...)...)
						button.New("", append([]button.Option{button.Icon, button.Glass, button.Circle(true), button.Name(f.name + " round"), button.Leading(iconPlus)}, f.opts...)...)
					})
				})
			}
		})
	})

	// Cards: one compact card per face.
	section(c, app.note(), "Cards", "Smoked glass, glass plugin and Liquid Glass panes side by side.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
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
						ui.Spacer()
						app.button(c, "Action", button.Secondary, button.SM)
					}),
				}, f.opts...)
				card.New(opts...).Style(sty.Width(200))
			}
		})
	})

	app.siteCheckCard(c)

	// Fields: one clearable field per face.
	section(c, app.note(), "Fields", "Text inputs in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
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
				ui.Column().Style(sty.Gap(6), sty.Align(sty.Start)).Children(func() {
					ui.Text(f.name).Style(sty.FontSize(12), sty.TextColor(app.note()))
					opts := append([]input.Option{
						input.Placeholder("you@example.com"),
						input.Name(f.name + " field"),
						input.Clearable(true),
					}, f.opts...)
					input.New(app.email, opts...).Style(sty.Width(190))
				})
			}
		})
	})

	// Selects: one dropdown per face.
	section(c, app.note(), "Selects", "Trigger and popup in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(18), sty.Align(sty.Start)).Children(func() {
			for i, f := range []struct {
				name string
				opts []dropdown.Option
			}{
				{"Solid", []dropdown.Option{dropdown.Solid(true)}},
				{"Liquid", []dropdown.Option{dropdown.Liquid(true)}},
				{"Lens", []dropdown.Option{dropdown.LiquidWith(app.selectLensFace)}},
			} {
				app.selectSample(c, f.name, app.selectChoices[i], f.opts)
			}
		})
	})

	// Progress bars: one determinate bar per face.
	section(c, app.note(), "Progress", "Determinate 62% fill in Solid, Liquid and Lens.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			for _, f := range app.progressFaces() {
				progressRow(app.note(), f.name, f.name+" progress", 0.62, "62%", f.opts)
			}
		})
	})

	// Capsule meters: one liquid-glass capsule per face.
	section(c, app.note(), "Capsule", "Liquid-glass capsule meters in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(24), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name  string
				value float64
				phase float64
				opt   capsule.Option
			}{
				{"Solid", 0.89, 0.4, capsule.Solid(true)},
				{"Liquid", 0.67, 1.9, capsule.Liquid(true)},
				{"Lens", 0.83, 3.3, capsule.LiquidWith(app.capsuleLensFace)},
			} {

				capsule.New(f.value, capsule.Caption(f.name), capsule.Phase(f.phase), f.opt)
			}
		})
	})

	// Sliders: one slider per face.
	section(c, app.note(), "Slider", "Sliding glass knob in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(24), sty.Align(sty.Start)).Children(func() {
			for i, f := range []struct {
				name string
				opts []slider.Option
			}{
				{"Solid", []slider.Option{slider.Solid(true)}},
				{"Liquid", []slider.Option{slider.Liquid(true)}},
				{"Lens", []slider.Option{slider.LiquidWith(app.sliderLensFace), slider.Highlight(slider.Flat)}},
			} {
				app.sliderSample(c, f.name, app.sliderValues[i], 190, f.opts)
			}
		})
	})

	// Switches: one switch per face.
	section(c, app.note(), "Switch", "Toggle switches in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(24), sty.Align(sty.Start)).Children(func() {
			for i, f := range []struct {
				name string
				opts []toggle.Option
			}{
				{"Solid", []toggle.Option{toggle.Solid(true)}},
				{"Liquid", []toggle.Option{toggle.Liquid(true)}},
				{"Lens", []toggle.Option{toggle.LiquidWith(app.switchLensFace), toggle.Highlight(toggle.Flat)}},
			} {
				app.switchSample(c, f.name, app.switchFaces[i], f.opts)
			}
		})
	})

	// Checkbox & Radio: one per face side by side.
	section(c, app.note(), "Checkbox & Radio", "Checkboxes and radio groups in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(28), sty.Align(sty.Start)).Children(func() {
			for i, f := range []struct {
				name  string
				cbOpt checkbox.Option
				rOpt  radio.Option
			}{
				{"Solid", checkbox.Solid(true), radio.Solid(true)},
				{"Liquid", checkbox.Liquid(true), radio.Liquid(true)},
				{"Lens", checkbox.Lens(true), radio.Lens(true)},
			} {
				ui.Column().Style(sty.Gap(8), sty.Align(sty.Start)).Children(func() {
					ui.Text(f.name).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(app.note()))
					checkbox.New(app.cbFaces[i], checkbox.Label(f.name+" check"), f.cbOpt)
					radio.New(app.radioFaces[i], radio.Labels("Option A", "Option B"), radio.Horizontal(true), radio.Name(f.name+" radio"), f.rOpt)
				})
			}
		})
	})

	// Badges: representative pills in each face.
	section(c, app.note(), "Badge", "Status pills in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(24), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				opt  badge.Option
			}{
				{"Solid", badge.Solid(true)},
				{"Liquid", badge.Liquid(true)},
				{"Lens", badge.Lens(true)},
			} {
				ui.Column().Style(sty.Gap(6), sty.Align(sty.Start)).Children(func() {
					ui.Text(f.name).Style(sty.FontSize(12), sty.TextColor(app.note()))
					ui.Row().Style(sty.Gap(6)).Children(func() {
						badge.New("Primary", badge.Primary, f.opt)
						badge.New("Online", badge.Success, badge.Dot(true), f.opt)
						badge.New("Alert", badge.Destructive, f.opt)
					})
				})
			}
		})
	})

	section(c, app.note(), "Photo albums", "Vertical Text, illustrated Empty and a seasonal Time bar.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Center)).Children(func() {
			ui.Column().Style(sty.Width(40)).Children(func() { albumLabel("江南纪行") })
			ui.Column().Style(sty.Width(260)).Children(app.illustratedEmpty)
		})
		app.seasonalTimeline()
	})
	app.albumTools(c)
	app.photoLibraryOverview(c)
	section(c, app.note(), "Tag Bar", "Expand the row to search or combine tags.", func() {
		app.tags.bar(app.themeSkin)
	})

	// Toasts: one inline notification per face.
	section(c, app.note(), "Toast", "Glass notification banners in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				opt  toast.Option
			}{
				{"Solid", toast.Solid(true)},
				{"Liquid", toast.Liquid(true)},
				{"Lens", toast.Lens(true)},
			} {
				toast.New(f.name+" toast", toast.Description("Synced just now."), toast.Success, toast.Width(210), f.opt)
			}
		})
	})

	// Textarea & Accordion: compact 3-skin comparisons.
	section(c, app.note(), "Textarea", "Multiline glass inputs in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				opt  textarea.Option
			}{
				{"Solid", textarea.Solid(true)},
				{"Liquid", textarea.Liquid(true)},
				{"Lens", textarea.Lens(true)},
			} {
				ui.Column().Style(sty.Gap(6)).Children(func() {
					ui.Text(f.name).Style(sty.FontSize(12), sty.TextColor(app.note()))
					textarea.New(app.promptText, textarea.Name(f.name+" textarea"), textarea.Rows(2), f.opt).Style(sty.Width(200))
				})
			}
		})
	})

	section(c, app.note(), "Accordion", "Collapsible glass panels in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				opt  accordion.Option
			}{
				{"Solid", accordion.Solid(true)},
				{"Liquid", accordion.Liquid(true)},
				{"Lens", accordion.Lens(true)},
			} {
				accordion.New([]accordion.Item{
					{Title: f.name + " details", DefaultOpen: true, Body: func() {
						ui.Text("Expandable glass section.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
					}},
					{Title: "More info", Body: func() { ui.Text("Hidden by default.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted)) }},
				}, accordion.Small(true), f.opt).Style(sty.Width(205))
			}
		})
	})

	section(c, app.note(), "Alert & Avatar", "Inline callouts and presence avatars in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				aOpt alert.Option
				vOpt avatar.Option
			}{
				{"Solid", alert.Solid(true), avatar.Solid(true)},
				{"Liquid", alert.Liquid(true), avatar.Liquid(true)},
				{"Lens", alert.Lens(true), avatar.Lens(true)},
			} {
				ui.Column().Style(sty.Gap(8), sty.Width(210)).Children(func() {
					alert.New(f.name+" callout", alert.Info, alert.Description("Inline status banner."), f.aOpt).Style(sty.Width(sty.Fill))
					ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
						avatar.New("Ada Lovelace", avatar.SM, avatar.Status(avatar.Online), f.vOpt)
						avatar.Group([]avatar.Member{{Name: "Grace"}, {Name: "Linus"}, {Name: "Ken"}}, 2, avatar.SM, f.vOpt)
					})
				})
			}
		})
	})

	section(c, app.note(), "Skeleton & Breadcrumb", "Loading placeholders and breadcrumb pills in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				sOpt skeleton.Option
				bOpt breadcrumb.Option
			}{
				{"Solid", skeleton.Solid(true), breadcrumb.Solid(true)},
				{"Liquid", skeleton.Liquid(true), breadcrumb.Liquid(true)},
				{"Lens", skeleton.Lens(true), breadcrumb.Lens(true)},
			} {
				ui.Column().Style(sty.Gap(8), sty.Width(210)).Children(func() {
					breadcrumb.New(breadcrumb.Labels("App", f.name), breadcrumb.SM, f.bOpt)
					skeleton.Lines(2, f.sOpt)
				})
			}
		})
	})

	section(c, app.note(), "Stepper & Pagination", "Numeric steppers and pagination pills in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Start)).Children(func() {
			for i, f := range []struct {
				name string
				sOpt stepper.Option
				pOpt pagination.Option
			}{
				{"Solid", stepper.Solid(true), pagination.Solid(true)},
				{"Liquid", stepper.Liquid(true), pagination.Liquid(true)},
				{"Lens", stepper.Lens(true), pagination.Lens(true)},
			} {
				ui.Column().Style(sty.Gap(8), sty.Align(sty.Start)).Children(func() {
					ui.Text(f.name).Style(sty.FontSize(12), sty.TextColor(app.note()))
					stepper.New(app.stepperFaces[i], 0, 20, stepper.SM, f.sOpt)
					pagination.New(app.pageFaces[i], 5, pagination.SM, f.pOpt)
				})
			}
		})
	})

	section(c, app.note(), "Steps", "Multi-step glass progress indicators in Solid, Liquid and Lens.", func() {
		items := []steps.Item{
			{Title: "Profile"},
			{Title: "Experience"},
			{Title: "Prefs"},
			{Title: "Finish"},
		}
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(14)).Children(func() {
			for i, f := range []struct {
				name string
				opt  steps.Option
			}{
				{"Solid", steps.Solid(true)},
				{"Liquid", steps.Liquid(true)},
				{"Lens", steps.Lens(true)},
			} {
				ui.Column().Style(sty.Width(sty.Fill), sty.Gap(6)).Children(func() {
					ui.Text(f.name).Style(sty.FontSize(12), sty.TextColor(app.note()))
					steps.New(app.stepsFaces[i], items, steps.SM, steps.Clickable(true), f.opt)
				})
			}
		})
	})

	section(c, app.note(), "Table & Empty", "Glass data tables and empty states in Solid, Liquid and Lens.", func() {
		cols := []table.Column{{Title: "Service"}, {Title: "Status", Width: 76, Align: sty.End}}
		rows := []table.Row{
			{Cells: []string{"api-edge", "Online"}},
			{Cells: []string{"worker", "Idle"}},
		}
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				tOpt table.Option
				eOpt empty.Option
			}{
				{"Solid", table.Solid(true), empty.Solid(true)},
				{"Liquid", table.Liquid(true), empty.Liquid(true)},
				{"Lens", table.Lens(true), empty.Lens(true)},
			} {
				ui.Column().Style(sty.Gap(8), sty.Width(210)).Children(func() {
					table.New(cols, rows, table.Small(true), f.tOpt)
					empty.New(f.name+" empty", empty.Small(true), f.eOpt)
				})
			}
		})
	})

	// Line Chart: compact 3-skin comparison.
	section(c, app.note(), "Line Chart", "Smooth area line charts in Solid, Liquid and Lens.", func() {
		sampleSeries := []linechart.Series{
			{Name: "Requests", Data: []float64{32, 48, 42, 66, 59, 84}},
			{Name: "Errors", Data: []float64{8, 12, 9, 14, 11, 16}, Dashed: true},
		}
		sampleLabels := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				opt  linechart.Option
			}{
				{"Solid", linechart.Solid(true)},
				{"Liquid", linechart.Liquid(true)},
				{"Lens", linechart.Lens(true)},
			} {
				ui.Column().Style(sty.Width(240)).Children(func() {
					linechart.New(sampleSeries,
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
	section(c, app.note(), "Bar Chart", "Grouped glass bar charts in Solid, Liquid and Lens.", func() {
		sampleSeries := []barchart.Series{
			{Name: "Q1", Values: []float64{42, 68, 54, 82}},
			{Name: "Q2", Values: []float64{56, 74, 62, 94}},
		}
		sampleCats := []string{"N", "S", "E", "W"}
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				opt  barchart.Option
			}{
				{"Solid", barchart.Solid(true)},
				{"Liquid", barchart.Liquid(true)},
				{"Lens", barchart.Lens(true)},
			} {
				ui.Column().Style(sty.Width(240)).Children(func() {
					barchart.New(sampleSeries,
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
	section(c, app.note(), "Pie Chart", "Interactive donut charts in Solid, Liquid and Lens.", func() {
		sampleSlices := []piechart.Slice{
			{Label: "Compute", Value: 44},
			{Label: "Storage", Value: 28},
			{Label: "Network", Value: 18},
			{Label: "Other", Value: 10},
		}
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				opt  piechart.Option
			}{
				{"Solid", piechart.Solid(true)},
				{"Liquid", piechart.Liquid(true)},
				{"Lens", piechart.Lens(true)},
			} {
				ui.Column().Style(sty.Width(240)).Children(func() {
					piechart.New(sampleSlices,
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
	section(c, app.note(), "Gauge", "Dashboard dials in the face the switcher chose.", func() {
		faceOpt := app.gaugeFace()
		green := sty.Oklch(0.56, 0.16, 158)
		amber := sty.Oklch(0.68, 0.17, 70)
		red := sty.Oklch(0.54, 0.22, 25)
		speed := 128.0
		revs := 4.6
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Width(240)).Children(func() {
				gauge.New(ui.NewSignal(speed), 0, 240,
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
			ui.Column().Style(sty.Width(240)).Children(func() {
				gauge.New(ui.NewSignal(revs), 0, 8,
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
	section(c, app.note(), "Tab bar", "Sliding pane in Solid, Liquid and Lens.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			for _, f := range []struct {
				name string
				opts []tabs.Option
			}{
				{"Solid", []tabs.Option{tabs.Solid(true)}},
				{"Liquid", []tabs.Option{tabs.Liquid(true)}},
				{"Lens", []tabs.Option{tabs.Lens(true)}},
			} {
				app.tabRow(c, f.name, f.opts, false)
			}
		})
	})

	// Sidebar: one compact rail per face.
	section(c, app.note(), "Sidebar", "Navigation rail in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(18), sty.Align(sty.Start)).Children(func() {
			for i, f := range []struct {
				name string
				opts []sidebar.Option
			}{
				{"Solid", []sidebar.Option{sidebar.Solid(true)}},
				{"Liquid", []sidebar.Option{sidebar.Liquid(true)}},
				{"Lens", []sidebar.Option{sidebar.LiquidWith(app.sidebarLensFace), sidebar.Highlight(sidebar.Flat)}},
			} {
				app.sidebarSample(c, f.name, i, f.opts)
			}
		})
	})

	// Navigator: compact 3-module navigators in Solid, Liquid and Lens.
	section(c, app.note(), "Navigator", "Folding module panes in Solid, Liquid and Lens.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for i, f := range []struct {
				name string
				opts []navigator.Option
			}{
				{"Solid", []navigator.Option{navigator.Solid(true)}},
				{"Liquid", []navigator.Option{navigator.Liquid(true)}},
				{"Lens", []navigator.Option{navigator.Lens(true)}},
			} {
				ui.Column().Style(sty.Gap(6), sty.Width(240)).Children(func() {
					ui.Text(f.name).Style(sty.FontSize(12), sty.TextColor(app.note()))
					opts := append([]navigator.Option{
						navigator.Name(f.name + " navigator"),
						navigator.Small(true),
						navigator.Height(160),
					}, f.opts...)
					navigator.New(app.moduleFaces[i], []navigator.Item{
						{Label: "Home", Icon: iconGrid, Body: func() { ui.Text(f.name+" glass.").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted)) }},
						{Label: "Stats", Icon: iconChart, Body: func() { ui.Text("24 builds.").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted)) }},
						{Label: "Prefs", Icon: iconSettings, Body: func() { ui.Text("All set.").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted)) }},
					}, opts...)
				})
			}
		})
	})
	app.pickerOverview(c)
}

// panels shows the card in the selected skin: standard, compact with Action,
// and an interactive clickable card.
func (app *demo) panels(c *ui.Context) {
	section(c, app.note(), "Card", "Header, content and footer on the selected glass face.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			app.card(c,
				card.Title("Deploy"),
				card.Description("Ship the build to everyone on the channel."),
				card.Content(func() {
					ui.Column().Style(sty.Gap(8)).Children(func() {
						app.field(c, app.email, input.Placeholder("you@example.com"), input.Name("Email"))
						app.field(c, app.name, input.Placeholder("Release name"), input.Name("Release name"))
					})
				}),
				card.Footer(func() {
					ui.Spacer()
					app.button(c, "Cancel", button.Ghost, button.SM)
					app.button(c, "Deploy", button.Primary, button.SM)
				}),
			).Style(sty.Width(360))

			app.card(c,
				card.Title("Storage"),
				card.Description("12 GB of 50 GB used."),
				card.Small(true),
				card.Action(func() {
					app.button(c, "Upgrade", button.Outline, button.XS)
				}),
				card.Content(func() {
					ui.Text("Releases older than ninety days are dropped.").Style(sty.FontSize(13.5), sty.TextColor(sty.Palette.TextMuted))
				}),
				card.Footer(func() {
					app.button(c, "Manage", button.Secondary, button.SM)
				}),
			).Style(sty.Width(260))
		})
	})

	section(c, app.note(), "Interactive card", "Clickable and keyboard-focusable card with hover tint and focus ring.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			app.card(c,
				card.Title("Open workspace"),
				card.Description(func() string {
					return fmt.Sprintf("Clicked %d times — click or press Space when focused.", app.cardClicks.Get())
				}),
				card.Small(true),
				card.OnClick(func() { app.cardClicks.Set(app.cardClicks.Peek() + 1) }),
			).Style(sty.Width(320))
		})
	})

	section(c, app.note(), "Press motion", "DragFollow(bool) and PressGrow(bool) control press-drag following and press scaling independently.", func() {
		ui.Column().Style(sty.Gap(14)).Children(func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Center)).Children(func() {
				toggle.New(app.cardDragFollow, append(app.switchOptions(), toggle.SM, toggle.Label("DragFollow"))...)
				toggle.New(app.cardPressGrow, append(app.switchOptions(), toggle.SM, toggle.Label("PressGrow"))...)
			})
			ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
				ui.DynamicOn(func() [2]bool { return [2]bool{app.cardDragFollow.Get(), app.cardPressGrow.Get()} }, func(_ [2]bool) {
					app.card(c,
						card.Title("Live playground"),
						card.Description(fmt.Sprintf("DragFollow(%v) · PressGrow(%v) — press and drag this card.", app.cardDragFollow.Peek(), app.cardPressGrow.Peek())),
						card.Small(true),
						card.DragFollow(app.cardDragFollow.Peek()),
						card.PressGrow(app.cardPressGrow.Peek()),
					).Style(sty.Width(280))

				})

				app.card(c,
					card.Title("No drag follow"),
					card.Description("DragFollow(false) — scales on press, stays put on drag."),
					card.Small(true),
					card.DragFollow(false),
				).Style(sty.Width(240))

				app.card(c,
					card.Title("No press grow"),
					card.Description("PressGrow(false) — follows drag without scaling up."),
					card.Small(true),
					card.PressGrow(false),
				).Style(sty.Width(240))

				app.card(c,
					card.Title("Static pane"),
					card.Description("DragFollow(false) + PressGrow(false) — stays completely still."),
					card.Small(true),
					card.DragFollow(false),
					card.PressGrow(false),
				).Style(sty.Width(240))
			})
		})
	})
}

// fields shows the text field in the selected skin: sizes, adornments, and states.
func (app *demo) fields(c *ui.Context) {
	section(c, app.note(), "Sizes", "SM (28), MD (32) and LG (36) DIPs tall.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			for _, size := range input.Sizes {
				label := upper(size.String()) + " field"
				app.field(c, app.name, size, input.Placeholder(label), input.Name(label)).Style(sty.Width(180))
			}
		})
	})

	section(c, app.note(), "Adornments", "Leading/trailing icons, clearable button and password visibility toggle.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			app.field(c, app.searchQuery,
				input.Placeholder("Search components…"),
				input.Name("Search"),
				input.Leading(iconPointer),
				input.Clearable(true),
			).Style(sty.Width(220))
			app.field(c, app.password,
				input.Placeholder("Password"),
				input.Name("Password"),
				input.Password(true),
				input.PasswordToggle(true),
			).Style(sty.Width(200))
			app.field(c, app.email,
				input.Placeholder("you@example.com"),
				input.Name("With trailing"),
				input.Trailing(iconChevron),
				input.Clearable(true),
			).Style(sty.Width(220))
		})
	})

	section(c, app.note(), "States", "Read-only, disabled and invalid fields with animated validation ring.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			app.field(c, app.readOnlyVal, input.Name("ReadOnly"), input.ReadOnly(true)).Style(sty.Width(190))
			app.field(c, app.email, input.Placeholder("Disabled"), input.Name("Disabled"), input.Disabled(true)).Style(sty.Width(160))
			app.field(c, app.bad, input.Placeholder("you@example"), input.Name("Invalid"), input.Invalid(true)).Style(sty.Width(190))
		})
	})

	section(c, app.note(), "Pill shape", "Pill(true) rounds single-line fields and search bars into capsules.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			app.field(c, app.searchQuery,
				input.Placeholder("Search components…"),
				input.Name("Pill search"),
				input.Leading(iconPointer),
				input.Clearable(true),
				input.Pill(true),
			).Style(sty.Width(240))
			app.field(c, app.email,
				input.Placeholder("you@example.com"),
				input.Name("Pill field"),
				input.Pill(true),
			).Style(sty.Width(210))
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Input supports LeadingIcon and TrailingIcon with animated SVG, SF Symbol, and PulsoIcon specs.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			s1 := ui.NewSignal("")
			s2 := ui.NewSignal("")
			app.field(c, s1,
				input.Placeholder("Search with PulsoIcon…"),
				input.LeadingIcon(icon.Pulso(icons.Search())),
				input.TrailingIcon(icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))),
			).Style(sty.Width(230))
			app.field(c, s2,
				input.Placeholder("Spinning SVG + SF Bell…"),
				input.LeadingIcon(icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate))),
				input.TrailingIcon(icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle))),
			).Style(sty.Width(230))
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
	return append(app.baseSelectOptions(), dropdown.Highlight(app.highlight))
}

func (app *demo) baseSelectOptions() []dropdown.Option {
	if !app.softwareLens {
		return []dropdown.Option{dropdown.Skin(app.themeSkin)}
	}
	switch app.skin.Peek() {
	case skinLiquid:
		return []dropdown.Option{dropdown.Liquid(true)}
	case skinLens:
		return []dropdown.Option{dropdown.LiquidWith(app.selectLensFace)}
	}
	return []dropdown.Option{dropdown.Solid(true)}
}

// selects shows the select in the selected skin: features (clearable,
// searchable with groups & dividers, custom max height), sizes and states.
func (app *demo) selects(c *ui.Context) {
	section(c, app.note(), "Features", "Clearable selection, searchable popup with groups & dividers, and custom max height.", func() {
		app.highlightPicker(c)
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Gap(6)).Children(func() {
				ui.Text("Clearable").Style(sty.FontSize(12), sty.TextColor(app.note()))
				opts := append(app.selectOptions(), dropdown.Name("Clearable select"),
					dropdown.Placeholder("Choose a size"), dropdown.Clearable(true))
				dropdown.New(app.featureChoices[0], selectItems, opts...).Style(sty.Width(180))
			})
			ui.Column().Style(sty.Gap(6)).Children(func() {
				ui.Text("Searchable & grouped").Style(sty.FontSize(12), sty.TextColor(app.note()))
				opts := append(app.selectOptions(), dropdown.Name("Searchable select"),
					dropdown.Placeholder("Pick a tier"), dropdown.Searchable(true),
					dropdown.SearchPlaceholder("Filter tiers…"))
				dropdown.New(app.featureChoices[1], groupedSelectItems, opts...).Style(sty.Width(200))
			})
			ui.Column().Style(sty.Gap(6)).Children(func() {
				ui.Text("MaxHeight 140").Style(sty.FontSize(12), sty.TextColor(app.note()))
				opts := append(app.selectOptions(), dropdown.Name("Short popup select"),
					dropdown.MaxHeight(140))
				dropdown.New(app.featureChoices[2], groupedSelectItems, opts...).Style(sty.Width(170))
			})
		})
	})
	section(c, app.note(), "Sizes", "28, 32 and 36 DIPs tall; the type, the padding and the options follow.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			for i, size := range dropdown.Sizes {
				opts := append(app.selectOptions(), dropdown.Name(upper(size.String())+" size"), size)
				dropdown.New(app.sizeChoices[i], selectItems, opts...).Style(sty.Width(150))
			}
		})
	})
	section(c, app.note(), "States", "Placeholder while nothing is chosen, disabled, and invalid.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			dropdown.New(app.stateChoices[0], selectItems,
				append(app.selectOptions(), dropdown.Name("Placeholder"), dropdown.Placeholder("Choose a size"))...).Style(sty.Width(170))
			dropdown.New(app.stateChoices[1], selectItems,
				append(app.selectOptions(), dropdown.Name("Disabled"), dropdown.Disabled(true), dropdown.Placeholder("Disabled"))...).Style(sty.Width(150))
			dropdown.New(app.stateChoices[2], selectItems,
				append(app.selectOptions(), dropdown.Name("Invalid"), dropdown.Invalid(true), dropdown.Placeholder("Invalid"))...).Style(sty.Width(150))
		})
	})
	section(c, app.note(), "Pill shape", "Pill(true) rounds the trigger, popup rows and outer panel into concentric capsules.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			dropdown.New(app.selectChoices[0], selectItems,
				append(app.selectOptions(), dropdown.Name("Pill select"), dropdown.Pill(true))...).Style(sty.Width(180))
			dropdown.New(app.selectChoices[1], groupedSelectItems,
				append(app.selectOptions(), dropdown.Name("Pill searchable"), dropdown.Searchable(true), dropdown.Clearable(true), dropdown.Pill(true))...).Style(sty.Width(200))
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Dropdown items accept icon.Pulso, icon.SF, and animated icon.SVG via Item.LeadingIcon.", func() {
		animSel := ui.NewSignal(0)
		animItems := []dropdown.Item{
			{Label: "PulsoIcon Bell", LeadingIcon: icon.Pulso(icons.Bell())},
			{Label: "PulsoIcon Heart", LeadingIcon: icon.Pulso(icons.Heart(), pulsoicon.Solid(true))},
			{Label: "SF Symbol Sparkles", LeadingIcon: icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))},
			{Label: "SVG Rotate", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))},
		}
		dropdown.New(animSel, animItems, append(app.selectOptions(), dropdown.Name("Animated icon select"))...).Style(sty.Width(230))
	})
}

// selectSample is one select of the face showcase, with its caption beneath it.
func (app *demo) selectSample(c *ui.Context, name string, selected *ui.Signal[int], opts []dropdown.Option) {
	opts = append(append([]dropdown.Option{}, opts...),
		dropdown.Name(name+" select"), dropdown.Placeholder("Choose a size"))
	ui.Column().Style(sty.Gap(7), sty.Align(sty.Start)).Children(func() {
		dropdown.New(selected, selectItems, opts...).Style(sty.Width(168))
		ui.Text(name).Style(sty.FontSize(12), sty.TextColor(app.note()))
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
	return append(app.baseProgressOptions(), progress.Highlight(app.highlight))
}

func (app *demo) baseProgressOptions() []progress.Option {
	if !app.softwareLens {
		return []progress.Option{progress.Skin(app.themeSkin)}
	}
	switch app.skin.Peek() {
	case skinLiquid:
		return []progress.Option{progress.Liquid(true)}
	case skinLens:
		return []progress.Option{progress.LiquidWith(app.progressLensFace)}
	}
	return []progress.Option{progress.Solid(true)}
}

// progressBars shows progress bar variations in the selected skin: animated
// interactive bar, sizes, reverse & tint options, and unknown length.
func (app *demo) progressBars(c *ui.Context) {
	section(c, app.note(), "Animated", "Smooth spring transition when the determinate value updates.", func() {
		app.highlightPicker(c)
		ui.Column().Style(sty.Gap(10)).Children(func() {
			progressRow(app.note(), "Animated", "Animated progress", app.progressVal, func() string { return fmt.Sprintf("%.0f%%", app.progressVal.Get()*100) }, append(app.progressOptions(), progress.Animated(true)))
			ui.Row().Style(sty.Gap(8)).Children(func() {
				app.button(c, "-20%", button.Outline, button.SM).OnClick(func() {
					app.progressVal.Set(max(0, app.progressVal.Peek()-0.2))
				})
				app.button(c, "+20%", button.Outline, button.SM).OnClick(func() {
					app.progressVal.Set(min(1, app.progressVal.Peek()+0.2))
				})
			})
		})
	})
	section(c, app.note(), "Variants", "Reversed fill direction, custom tint, and indeterminate unknown length.", func() {
		ui.Column().Style(sty.Gap(12)).Children(func() {
			progressRow(app.note(), "Reverse", "Reversed progress", 0.62, "62%",
				append(app.progressOptions(), progress.Reverse(true)))
			progressRow(app.note(), "Tinted", "Tinted progress", 0.78, "78%",
				append(app.progressOptions(), progress.Tint(galleryDanger)))
			progressRow(app.note(), "Unknown", "Unknown progress", -1, "…", app.progressOptions())
		})
	})
	section(c, app.note(), "Sizes", "4, 8 and 12 DIPs thick; the track and the fill round into a pill.", func() {
		ui.Column().Style(sty.Gap(12)).Children(func() {
			for _, size := range progress.Sizes {
				name := upper(size.String())
				progressRow(app.note(), name, name+" progress", 0.62, "62%",
					append(app.progressOptions(), size))
			}
		})
	})
}

// progressRow is one bar over its face's name, with the value beside it. The
// bar itself is named for assistive technology, and grows to the row's width.
func progressRow[V ui.FloatValue, S ui.StringValue](note sty.Color, name, label string, value V, valueText S, opts []progress.Option) {
	ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
		ui.Text(name).Style(sty.FontSize(12), sty.Width(56), sty.TextColor(note), sty.SingleLine(true))
		opts = append(append([]progress.Option{}, opts...), progress.Label(label))
		progress.New(value, opts...).Style(sty.Grow(1))
		ui.Text(valueText).Style(sty.FontSize(12), sty.Width(36), sty.TextColor(note), sty.SingleLine(true))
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
	opts := []capsule.Option{capsule.Feedback(app.feedbackPolicy), capsule.Highlight(app.highlight)}
	if !app.softwareLens {
		return append(opts, capsule.Skin(app.themeSkin))
	}
	switch app.skin.Peek() {
	case skinLiquid:
		return append(opts, capsule.Liquid(true))
	case skinLens:
		return append(opts, capsule.LiquidWith(app.capsuleLensFace))
	}
	return append(opts, capsule.Solid(true))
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
func (app *demo) capsules(c *ui.Context) {
	days := [5]string{"T", "T", "W", "T", "F"}
	phases := [5]float64{0.2, 1.4, 2.7, 4.0, 5.2}

	section(c, app.note(), "Weekly activity", "Single-layer undulating liquid fill with glass meniscus lighting and spring level transitions.", func() {
		app.highlightPicker(c)
		ui.Column().Style(sty.Gap(14)).Children(func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.End)).Children(func() {
				for i, day := range days {

					opts := append([]capsule.Option{
						capsule.Caption(day),
						capsule.Label(fmt.Sprintf("Day %d", i+1)),
						capsule.Phase(phases[i]),
						capsule.Tooltip(func() string {
							return fmt.Sprintf("Day %d: %d%%", i+1, int(math.Round(app.capsuleValues[i].Get()*100)))
						}),
					}, app.capsuleOptions()...)
					capsule.New(app.capsuleValues[i], opts...)
				}
			})
			ui.Row().Style(sty.Wrap(true), sty.Gap(8)).Children(func() {
				app.button(c, "-15%", button.Outline, button.SM).OnClick(func() {
					for i := range app.capsuleValues {
						app.capsuleValues[i].Set(max(0, app.capsuleValues[i].Peek()-0.15))
					}
				})
				app.button(c, "+15%", button.Outline, button.SM).OnClick(func() {
					for i := range app.capsuleValues {
						app.capsuleValues[i].Set(min(1, app.capsuleValues[i].Peek()+0.15))
					}
				})
				app.button(c, "Reset", button.Ghost, button.SM).OnClick(func() {
					for i, v := range [5]float64{0.78, 0.89, 0.67, 0.83, 0.79} {
						app.capsuleValues[i].Set(v)
					}
				})
			})
		})
	})

	section(c, app.note(), "Auto-tint & tints", "AutoTint shifts to amber at <=20% and destructive at <=5%; custom tints color the liquid directly.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(18), sty.Align(sty.End)).Children(func() {
			samples := []struct {
				val     float64
				caption string
				phase   float64
				extra   capsule.Option
			}{
				{0.84, "Healthy", 0.5, capsule.AutoTint(true)},
				{0.18, "Low", 1.8, capsule.AutoTint(true)},
				{0.04, "Critical", 3.1, capsule.AutoTint(true)},
				{0.72, "Emerald", 4.3, capsule.Tint(sty.Oklch(0.66, 0.16, 155))},
				{0.58, "Violet", 5.5, capsule.Tint(sty.Oklch(0.64, 0.19, 295))},
			}
			for _, s := range samples {

				opts := append([]capsule.Option{
					capsule.Caption(s.caption),
					capsule.Phase(s.phase),
					s.extra,
				}, app.capsuleOptions()...)
				capsule.New(s.val, opts...)
			}
		})
	})

	section(c, app.note(), "Sizes & custom readout", "SM (44×76), MD (54×94), LG (66×114), custom dimensions and custom value text.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.End)).Children(func() {
			for i, size := range capsule.Sizes {

				name := upper(size.String())
				opts := append([]capsule.Option{
					size,
					capsule.Caption(name),
					capsule.Phase(float64(i) * 1.4),
				}, app.capsuleOptions()...)
				capsule.New(0.74, opts...)
			}

			customOpts := append([]capsule.Option{
				capsule.Dimensions(72, 128),
				capsule.Caption("Custom"),
				capsule.ValueText("4.2h"),
				capsule.Phase(3.8),
			}, app.capsuleOptions()...)
			capsule.New(0.64, customOpts...)
		})
	})

	section(c, app.note(), "States", "Empty (0%), full (100%), unknown (NaN) and static (Animated false).", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.End)).Children(func() {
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
			for _, s := range states {

				opts := append([]capsule.Option{capsule.Caption(s.caption)}, s.extra...)
				opts = append(opts, app.capsuleOptions()...)
				capsule.New(s.val, opts...)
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
	return []timebar.Option{timebar.Skin(app.themeSkin)}
}

// timeBars shows date ranges and controlled ticks on rails.
func (app *demo) timeBars(c *ui.Context) {
	section(c, app.note(), "Four edges", "A year of days on each border; the pointer previews a day, a press or a drag takes the entries there.", func() {
		ui.Row().Style(sty.Gap(16)).Children(func() {
			app.timeBarPanel(c, timebar.Left, 0)
			app.timeBarPanel(c, timebar.Right, 1)
		})
		ui.Row().Style(sty.Gap(16)).Children(func() {
			app.timeBarPanel(c, timebar.Top, 2)
			app.timeBarPanel(c, timebar.Bottom, 3)
		})
	})
	section(c, app.note(), "A long range", "Three years on one rail: the days the rail has no room for are left out, and the months carry it.", func() {
		ui.Row().Style(sty.Gap(16)).Children(func() {
			opt := append([]timebar.Option{timebar.Bottom, timebar.Floating(true)}, app.timeBarOptions()...)
			timebar.New(app.tbWideDay, app.timeBarWideRange(), opt...).Style(sty.Width(400))
		})
	})
	section(c, app.note(), "Date preview", "Adjust the glass, then hover over the marks to preview a date.", func() {
		blur, gap := ui.NewSignal(26.0), ui.NewSignal(12.0)
		dips := func(v float64) string { return fmt.Sprintf("%g DIP", v) }
		ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(20), sty.Wrap(true)).Children(func() {
			ui.Row().Style(sty.Width(260), sty.Height(164)).Children(func() {
				opts := append(app.timeBarOptions(), timebar.Left, timebar.Label("Date preview rail"),
					timebar.PreviewBlur(blur), timebar.PreviewGap(gap),
					timebar.TickStyle{Length: 7, MonthLength: 12, ActiveLength: 18, MinGap: 6},
					timebar.Preview{Style: []sty.Attr{sty.Padding(6, 12), sty.Radius(16)}, Content: func(preview ui.Reader[timebar.PreviewValue]) {
						ui.Row().Style(sty.Align(sty.Center), sty.Gap(6)).Children(func() {
							ui.Icon(iconCalendar).Style(sty.Width(15), sty.Height(15))
							ui.Text(func() string { return preview.Get().Text }).Style(sty.SingleLine(true), sty.FontSize(12), sty.FontWeight(600), sty.FontFeatures("tnum"))
						})
					}},
				)
				timebar.New(app.tbDay, app.timeBarRange(), opts...)
			})
			ui.Column().Style(sty.MinWidth(200), sty.Grow(1), sty.Gap(14)).Children(func() {
				app.popupSliderRow(c, "Backdrop blur", blur, 0, 40, 1, dips)
				app.popupSliderRow(c, "Preview gap", gap, 0, 30, 1, dips)
			})
		})
	})
	section(c, app.note(), "Auto-hide", "Out of the way until the page scrolls or the pointer finds it; two seconds after both stop, it goes.", func() {
		app.timeBarAutoPanel(c)
	})
	section(c, app.note(), "Seasonal timeline", "365 dates, four seasons and a dot for each month.", app.seasonalTimeline)
	section(c, app.note(), "Discrete ticks", "The app supplies a sparse list of dates and the current highlight.", func() {
		app.timeBarDiscrete(c)
	})
}

func (app *demo) timeBarDiscrete(c *ui.Context) {
	ticks := []timebar.Tick{
		{ID: "2026-12-11", Label: "December 11, 2026", Level: timebar.TickMonth},
		{ID: "2026-12-02", Label: "December 2, 2026"},
		{ID: "2026-10-07", Label: "October 7, 2026", Level: timebar.TickMonth},
		{ID: "2025-08-19", Label: "August 19, 2025", Level: timebar.TickMonth},
		{ID: "undated", Label: "Capture time unavailable"},
	}
	selectTick := func(id string) { app.tbDiscreteID.Set(id) }
	opts := append([]timebar.Option{
		timebar.Label("Photo dates"),
		timebar.OnSeekID(selectTick),
		timebar.OnDrag(func(ev timebar.DragEvent) {
			if ev.Phase != timebar.DragCancel {
				selectTick(ev.ID)
			}
		}),
	}, app.timeBarOptions()...)
	ui.Row().Style(sty.Width(sty.Fill), sty.Height(160), sty.Align(sty.Center), sty.Background(sty.Palette.Surface), sty.Radius(12)).Children(func() {
		ui.Column().Style(sty.Grow(1), sty.Padding(16)).Children(func() {
			ui.DynamicOn(app.tbDiscreteID.Get, func(_ string) {
				for _, tick := range ticks {
					if tick.ID == app.tbDiscreteID.Peek() {
						ui.Text(tick.Label).Style(sty.TextColor(sty.Palette.Text))
						break
					}
				}

			})
		})
		timebar.NewDiscrete(ticks, app.tbDiscreteID, opts...)
	})
}

// timeBarAutoPanel is a rail that keeps out of sight until it is needed.
func (app *demo) timeBarAutoPanel(c *ui.Context) {
	readTheme := theme.Track(c)
	start := app.timeBarRange().Start
	opts := append([]timebar.Option{
		timebar.Right,
		timebar.Scroll(app.tbAutoScroll),
		timebar.AutoHide(true),
		timebar.Label("Timeline auto"),
	}, app.timeBarOptions()...)
	ui.Box().Style(sty.Height(220), sty.Radius(12), sty.Overflow(sty.Clip), sty.Background(sty.Palette.Surface), sty.BorderWidth(func() float32 { return readTheme().Hairline }), sty.BorderColor(galleryEdge)).Children(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			ui.ScrollView().Style(sty.Grow(1), sty.Height(sty.Fill)).TrackScroll(app.tbAutoScroll).Children(func() {
				ui.Column().Style(sty.Padding(10, 12, 10, 12), sty.Gap(6)).Children(func() {
					for k := 0; k < 183; k++ {
						d := start.AddDate(0, 0, k*2)
						ui.Text(fmt.Sprintf("%s · entry %03d", d.Format("Mon, Jan 2"), k+1)).Style(sty.FontSize(11), sty.TextColor(app.note()), sty.SingleLine(true))
					}
				})
			})
			timebar.New(app.tbAutoDay, app.timeBarRange(), opts...)
		})
	})
}

// timeBarPanel is one card of the four: a page of entries with the rail on the
// border the dock names.
func (app *demo) timeBarPanel(c *ui.Context, dock timebar.Dock, i int) {
	readTheme := theme.Track(c)
	start := app.timeBarRange().Start
	// A row a day, so that a rail dragged across the year has a long page to
	// carry with it.
	entries := func() {

		ui.Column().Style(sty.Padding(10, 12, 10, 12), sty.Gap(6)).Children(func() {
			for k := 0; k < 365; k++ {
				d := start.AddDate(0, 0, k)
				ui.Text(fmt.Sprintf("%s · entry %03d", d.Format("Mon, Jan 2"), k+1)).Style(sty.FontSize(11), sty.TextColor(app.note()), sty.SingleLine(true))
			}
		})
	}
	page := func() {

		ui.ScrollView().Style(sty.Grow(1), sty.Height(sty.Fill)).TrackScroll(app.tbScrolls[i]).Children(func() { entries() })
	}
	opts := []timebar.Option{
		dock,
		timebar.Scroll(app.tbScrolls[i]),
		timebar.Label("Timeline " + dock.String()),
	}
	if dock == timebar.Top || dock == timebar.Bottom {
		opts = append(opts, timebar.AxisY)
	}
	opts = append(opts, app.timeBarOptions()...)
	rail := func() {

		timebar.New(app.tbDays[i], app.timeBarRange(), opts...)
	}

	ui.Box().Style(sty.Grow(1), sty.Height(240), sty.Radius(12), sty.Overflow(sty.Clip), sty.Background(sty.Palette.Surface), sty.BorderWidth(func() float32 { return readTheme().Hairline }), sty.BorderColor(galleryEdge)).Children(func() {
		switch dock {
		case timebar.Left:
			ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() { rail(); page() })
		case timebar.Right:
			ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() { page(); rail() })
		case timebar.Top:
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() { rail(); page() })
		case timebar.Bottom:
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() { page(); rail() })
		}
	})
}

func (app *demo) sliderOptions() []slider.Option {
	opts := []slider.Option{slider.Feedback(app.feedbackPolicy)}
	if !app.softwareLens {
		return append(opts, slider.Skin(app.themeSkin))
	}
	switch app.skin.Peek() {
	case skinLiquid:
		return append(opts, slider.Liquid(true))
	case skinLens:
		return append(opts, slider.LiquidWith(app.sliderLensFace))
	}
	return append(opts, slider.Solid(true))
}

// sliders shows the slider in the selected skin: value tooltip with custom
// format, sizes, ticks on stepped/levelled tracks, disabled and tinted states.
func (app *demo) sliders(c *ui.Context) {
	base := append(app.sliderOptions(), slider.Highlight(app.highlight))
	optsForDemo := func(extra ...slider.Option) []slider.Option {
		return slices.Concat(base, extra)
	}
	section(c, app.note(), "Value tooltip", "Hold or focus the slider to show a floating formatted value bubble above the knob.", func() {
		app.highlightPicker(c)
		opts := optsForDemo(
			slider.ValueTooltip(true),
			slider.Format(func(v float64) string { return fmt.Sprintf("%.0f%%", v) }),
		)
		app.sliderSample(c, "Brightness", app.sliderTipVal, 260, opts)
	})
	section(c, app.note(), "Sizes", "24, 32 and 38 DIPs tall; the track, the knob and the padding follow.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(18), sty.Align(sty.Start)).Children(func() {
			for i, size := range slider.Sizes {
				opts := optsForDemo(size)
				app.sliderSample(c, upper(size.String())+" size", app.sliderSizes[i], 180, opts)
			}
		})
	})
	section(c, app.note(), "Steps, ticks & states", "Stepped sliders with track tick marks, disabled, and custom tint.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(18), sty.Align(sty.Start)).Children(func() {
			stepped := optsForDemo(slider.Step(10), slider.Ticks(true), slider.ValueTooltip(true))
			app.sliderSample(c, "Step 10", app.sliderStates[1], 180, stepped)
			stepped25 := optsForDemo(slider.Step(25), slider.Ticks(true), slider.ValueTooltip(true))
			app.sliderSample(c, "Step 25", app.sliderStates[3], 180, stepped25)
			disabled := optsForDemo(slider.Disabled(true))
			app.sliderSample(c, "Disabled", app.sliderStates[0], 180, disabled)
			tinted := optsForDemo(slider.Tint(galleryDanger))
			if app.softwareLens && app.skin.Peek() == skinLens {
				tinted = append(tinted, slider.LiquidWith(app.sliderLensFaceTinted(galleryDanger)))
			}
			app.sliderSample(c, "Tinted", app.sliderStates[2], 180, tinted)
		})
	})
}

func (app *demo) switchOptions() []toggle.Option {
	opts := []toggle.Option{toggle.Feedback(app.feedbackPolicy)}
	if !app.softwareLens {
		return append(opts, toggle.Skin(app.themeSkin))
	}
	switch app.skin.Peek() {
	case skinLiquid:
		return append(opts, toggle.Liquid(true))
	case skinLens:
		return append(opts, toggle.LiquidWith(app.switchLensFace))
	}
	return append(opts, toggle.Solid(true))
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

func (app *demo) switches(c *ui.Context) {
	base := append(app.switchOptions(), toggle.Highlight(app.highlight))
	optsForDemo := func(extra ...toggle.Option) []toggle.Option {
		return slices.Concat(base, extra)
	}
	section(c, app.note(), "Sizes", "SM (36×20), MD (44×24) and LG (52×28) DIPs on the selected face.", func() {
		app.highlightPicker(c)
		ui.Row().Style(sty.Wrap(true), sty.Gap(24), sty.Align(sty.Center)).Children(func() {
			for i, size := range toggle.Sizes {
				opts := optsForDemo(size)
				app.switchSample(c, upper(size.String())+" size", app.switchSizes[i], opts)
			}
		})
	})
	section(c, app.note(), "States", "Off, on, disabled at half opacity, and tinted in the failure color.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(24), sty.Align(sty.Center)).Children(func() {
			app.switchSample(c, "Off", app.switchStates[0], base)
			app.switchSample(c, "On", app.switchStates[1], base)
			app.switchSample(c, "Disabled", app.switchStates[2], optsForDemo(toggle.Disabled(true)))
			tinted := optsForDemo(toggle.Tint(galleryDanger))
			if app.softwareLens && app.skin.Peek() == skinLens {
				tinted = append(tinted, toggle.LiquidWith(func(t theme.Theme, on bool) (ui.Material, ui.Material) {
					t.Progress = galleryDanger
					return app.switchLensFace(t, on)
				}))
			}
			app.switchSample(c, "Tinted", app.switchStates[3], tinted)
		})
	})
	section(c, app.note(), "Settings group", "Labeled rows inside a glass card, following the selected face.", func() {
		rows := []string{"Notifications", "Auto-update", "Reduce blur"}
		app.card(c,
			card.Title("Preferences"),
			card.Small(true),
			card.Content(func() {
				ui.Column().Style(sty.Gap(10)).Children(func() {
					for i, name := range rows {
						ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).Children(func() {
							ui.Text(name).Style(sty.FontSize(13.5), sty.TextColor(sty.Palette.Text), sty.SingleLine(true))
							ui.Spacer()
							toggle.New(app.switchSettings[i], optsForDemo(toggle.SM, toggle.Label(name))...)
						})
					}
				})
			}),
		).Style(sty.Width(280))
	})
}

func (app *demo) switchSample(c *ui.Context, name string, on *ui.Signal[bool], opts []toggle.Option) {
	opts = append(append([]toggle.Option{}, opts...), toggle.Label(name+" switch"))
	stateText := func() string {
		if on.Get() {
			return "On"
		}
		return "Off"
	}
	ui.Column().Style(sty.Gap(6)).Children(func() {
		ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			ui.Text(name).Style(sty.FontSize(12), sty.TextColor(app.note()), sty.SingleLine(true))
			ui.Text(stateText).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(sty.Palette.Text), sty.SingleLine(true))
		})
		toggle.New(on, opts...)
	})
}

func (app *demo) checkboxOptions() []checkbox.Option {
	return []checkbox.Option{checkbox.Skin(app.themeSkin), checkbox.Feedback(app.feedbackPolicy)}
}

func (app *demo) checkboxes(c *ui.Context) {
	section(c, app.note(), "Sizes", "SM (14), MD (16) and LG (20) DIP boxes on the selected face.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Center)).Children(func() {
			for i, size := range checkbox.Sizes {
				label := upper(size.String()) + " checkbox"
				opts := append(app.checkboxOptions(), size, checkbox.Label(label))
				checkbox.New(app.cbSizes[i], opts...)
			}
		})
	})
	section(c, app.note(), "States & descriptions", "Description line, indeterminate mixed state, custom tint, invalid and disabled.", func() {
		ui.Column().Style(sty.Gap(12), sty.Align(sty.Start)).Children(func() {
			checkbox.New(app.cbStates[0], append(app.checkboxOptions(),
				checkbox.Label("Email notifications"),
				checkbox.Description("Receive build summaries and release alerts."))...)
			checkbox.New(app.cbStates[1], append(app.checkboxOptions(),
				checkbox.Label("Select all (indeterminate)"),
				checkbox.Indeterminate(true))...)
			checkbox.New(app.cbStates[2], append(app.checkboxOptions(),
				checkbox.Label("Destructive tint"),
				checkbox.Tint(galleryDanger))...)
			checkbox.New(app.cbStates[3], append(app.checkboxOptions(),
				checkbox.Label("Invalid required option"),
				checkbox.Invalid(true))...)
			disabled := true
			checkbox.New(ui.NewSignal(disabled), append(app.checkboxOptions(),
				checkbox.Label("Disabled option"),
				checkbox.Disabled(true))...)
		})
	})
}

func (app *demo) radioOptions() []radio.Option {
	return []radio.Option{radio.Skin(app.themeSkin), radio.Feedback(app.feedbackPolicy)}
}

func (app *demo) radios(c *ui.Context) {
	section(c, app.note(), "Vertical with descriptions", "One stop of Tab; arrows move among options.", func() {
		opts := append(app.radioOptions(), radio.Name("Plan"))
		radio.New(app.radioVert, []radio.Item{
			{Label: "Starter", Description: "For personal projects and prototypes."},
			{Label: "Pro", Description: "Shared workspaces, previews and priority builds."},
			{Label: "Enterprise", Description: "Custom SLAs and dedicated runners.", Disabled: true},
		}, opts...)
	})
	section(c, app.note(), "Horizontal & tinted", "Horizontal(true) lays options in a row with custom Tint.", func() {
		opts := append(app.radioOptions(), radio.Horizontal(true), radio.Tint(galleryDanger), radio.Name("Priority"))
		radio.New(app.radioHoriz, radio.Labels("Low", "Medium", "High"), opts...)
	})
	section(c, app.note(), "Sizes", "SM (14), MD (16) and LG (20) DIP rings.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(28), sty.Align(sty.Start)).Children(func() {
			for i, size := range radio.Sizes {
				name := upper(size.String())
				ui.Column().Style(sty.Gap(6)).Children(func() {
					ui.Text(name).Style(sty.FontSize(12), sty.TextColor(app.note()))
					opts := append(app.radioOptions(), size, radio.Name(name+" radio"))
					radio.New(app.radioSizes[i], radio.Labels("First", "Second"), opts...)
				})
			}
		})
	})
}

func (app *demo) badgeOptions() []badge.Option {
	return []badge.Option{badge.Skin(app.themeSkin)}
}

func (app *demo) badges(c *ui.Context) {
	section(c, app.note(), "Variants", "All seven semantic variants on the selected face.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			for _, v := range badge.Variants {
				opts := append(app.badgeOptions(), v)
				badge.New(title(v.String()), opts...)
			}
		})
	})
	section(c, app.note(), "Dots, icons & shapes", "Status Dot(true), Leading icon, and Pill(false) rounded chips.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			badge.New("Online", append(app.badgeOptions(), badge.Success, badge.Dot(true))...)
			badge.New("Degraded", append(app.badgeOptions(), badge.Warning, badge.Dot(true))...)
			badge.New("Offline", append(app.badgeOptions(), badge.Destructive, badge.Dot(true))...)
			badge.New("Settings", append(app.badgeOptions(), badge.Outline, badge.Leading(iconSettings), badge.Pill(false))...)
		})
	})
	section(c, app.note(), "Sizes & removable tags", "SM, MD, LG sizes and OnDismiss removable chips.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
				for _, sz := range badge.Sizes {
					badge.New(upper(sz.String()), append(app.badgeOptions(), badge.Primary, sz)...)
				}
			})
			ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
				ui.Dynamic(func() {
					app.badgeTags.Get()
					for i, tag := range app.badgeTags.Peek() {
						idx := i
						badge.New(tag, append(app.badgeOptions(), badge.Outline, badge.OnDismiss(func() {
							app.badgeTags.Set(slices.Delete(slices.Clone(app.badgeTags.Peek()), idx, idx+1))
						}))...)
					}
					if len(app.badgeTags.Peek()) < 3 {
						app.button(c, "Restore tags", button.Ghost, button.XS).OnClick(func() {
							app.badgeTags.Set([]string{"Go", "Liquid Glass", "Native UI"})
						})
					}

				})
			})
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Badge supports LeadingIcon and TrailingIcon with animated SVG, SF Symbol, and PulsoIcon specs.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			badge.New("PulsoIcon", append(app.badgeOptions(), badge.Primary, badge.LeadingIcon(icon.Pulso(icons.Bell())))...)
			badge.New("SF Breathe", append(app.badgeOptions(), badge.Secondary, badge.LeadingIcon(icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))))...)
			badge.New("Liked", append(app.badgeOptions(), badge.Destructive, badge.LeadingIcon(icon.Pulso(icons.Heart(), pulsoicon.Solid(true))))...)
			badge.New("SVG Spin", append(app.badgeOptions(), badge.Outline, badge.TrailingIcon(icon.SVG(iconSparkle).With(icon.Animate(icon.EffectRotate))))...)
		})
	})
}

func (app *demo) dialogOptions() []dialog.Option {
	return []dialog.Option{dialog.Skin(app.themeSkin)}
}

func (app *demo) dialogs(c *ui.Context) {
	section(c, app.note(), "Modal dialogs", "Glass dialogs centered over a dimmed backdrop; press Escape or click outside to dismiss.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(10)).Children(func() {
			app.button(c, "Open dialog", button.Primary, button.MD).OnClick(func() {
				app.dialogOpen.Set(true)
			})
			app.button(c, "Open alert dialog", button.Destructive, button.MD).OnClick(func() {
				app.alertOpen.Set(true)
			})
		})
	})

	dialog.New(app.dialogOpen, append(app.dialogOptions(),
		dialog.Title("Edit profile"),
		dialog.Description("Changes take effect immediately across your workspace."),
		dialog.Content(func() {
			app.field(c, app.name, input.Placeholder("Display name"), input.Name("Dialog name"))
			app.field(c, app.email, input.Placeholder("you@example.com"), input.Name("Dialog email"))
		}),
		dialog.Footer(func() {
			app.button(c, "Cancel", button.Ghost, button.SM).OnClick(func() {
				app.dialogOpen.Set(false)
			})
			app.button(c, "Save changes", button.Primary, button.SM).OnClick(func() {
				app.dialogOpen.Set(false)
				app.toasts.Success("Profile saved", "Your display name has been updated.")
			})
		}),
	)...)

	dialog.New(app.alertOpen, append(app.dialogOptions(),
		dialog.Title("Delete deployment?"),
		dialog.Description("This permanently removes the release and cannot be undone."),
		dialog.Alert(true),
		dialog.Width(360),
		dialog.Footer(func() {
			app.button(c, "Keep", button.Outline, button.SM).OnClick(func() {
				app.alertOpen.Set(false)
			})
			app.button(c, "Delete", button.Destructive, button.SM).OnClick(func() {
				app.alertOpen.Set(false)
				app.toasts.Error("Deployment deleted", "Release v1.4.2 was removed.")
			})
		}),
	)...)
}

func (app *demo) toastOptions() []toast.Option {
	return []toast.Option{toast.Skin(app.themeSkin)}
}

func (app *demo) toastShowcase(c *ui.Context) {
	section(c, app.note(), "Live overlay stack", "Trigger auto-dismissing overlay notifications and choose where they anchor.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(8)).Children(func() {
				app.button(c, "Info toast", button.Outline, button.SM).OnClick(func() {
					app.toasts.Info("Sync started", "Fetching latest glass tokens.")
				})
				app.button(c, "Success toast", button.Primary, button.SM).OnClick(func() {
					app.toasts.Success("Build deployed", "v1.5.0 is live on production.")
				})
				app.button(c, "Warning toast", button.Secondary, button.SM).OnClick(func() {
					app.toasts.Warning("Storage 85% full", "Consider pruning old snapshots.")
				})
				app.button(c, "Error toast", button.Destructive, button.SM).OnClick(func() {
					app.toasts.Error("Upload failed", "Connection timed out after 10s.")
				})
			})
			posNames := []string{"Bottom right", "Top right", "Bottom center", "Top center"}
			ui.DynamicOn(app.toastPos.Get, func(_ int) {
				app.switcher(c, posNames, app.toastPos.Peek(), func(i int) { app.toastPos.Set(i) })

			})
		})
	})

	section(c, app.note(), "Inline variants", "All five semantic variants rendered inline on the selected face.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			toast.New("Default notification", append(app.toastOptions(), toast.Description("Quiet glass surface without semantic tint."))...)
			toast.New("Update available", append(app.toastOptions(), toast.Info, toast.Description("Version 2.1 is ready to install."), toast.Action("Install", func() {}))...)
			toast.New("Changes saved", append(app.toastOptions(), toast.Success, toast.Description("All settings synced to disk."))...)
			toast.New("Rate limit approaching", append(app.toastOptions(), toast.Warning, toast.Description("90% of hourly quota used."))...)
			toast.New("Connection lost", append(app.toastOptions(), toast.Destructive, toast.Description("Retrying automatically…"), toast.Action("Retry", func() {}))...)
		})
	})

	section(c, app.note(), "Pill shape", "Pill(true) renders floating capsule toasts for compact single-line status feedback.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			toast.New("Link copied to clipboard", append(app.toastOptions(), toast.Info, toast.Pill(true))...)
			toast.New("Changes saved", append(app.toastOptions(), toast.Success, toast.Pill(true), toast.Action("Undo", func() {}))...)
		})
	})
}

func (app *demo) textareaOptions() []textarea.Option {
	return []textarea.Option{textarea.Skin(app.themeSkin), textarea.Feedback(app.feedbackPolicy)}
}

func (app *demo) textareas(c *ui.Context) {
	section(c, app.note(), "Multiline & character counter", "Configurable Rows and MaxLength counter on the selected face.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			textarea.New(app.notesText, append(app.textareaOptions(),
				textarea.Name("Notes"),
				textarea.Placeholder("Write a note…"),
				textarea.Rows(4),
			)...).Style(sty.Width(280))
			textarea.New(app.promptText, append(app.textareaOptions(),
				textarea.Name("Prompt"),
				textarea.Rows(4),
				textarea.MaxLength(160),
			)...).Style(sty.Width(280))
		})
	})
	section(c, app.note(), "States", "Read-only, disabled and invalid multiline fields.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ro := "This prompt template is read-only."
			textarea.New(ui.NewSignal(ro), append(app.textareaOptions(), textarea.Name("ReadOnly textarea"), textarea.Rows(2), textarea.ReadOnly(true))...).Style(sty.Width(200))
			dis := "Disabled notes."
			textarea.New(ui.NewSignal(dis), append(app.textareaOptions(), textarea.Name("Disabled textarea"), textarea.Rows(2), textarea.Disabled(true))...).Style(sty.Width(190))
			inv := "Too short"
			textarea.New(ui.NewSignal(inv), append(app.textareaOptions(), textarea.Name("Invalid textarea"), textarea.Rows(2), textarea.Invalid(true))...).Style(sty.Width(190))
		})
	})
}

func (app *demo) menuOptions() []menu.Option {
	return []menu.Option{menu.Skin(app.themeSkin)}
}

func (app *demo) menus(c *ui.Context) {
	items := []menu.Item{
		{Label: "New file", Group: "Workspace", Leading: iconPlus, Shortcut: "⌘N", OnSelect: func() {
			app.toasts.Info("New file", "Created untitled.go")
		}},
		{Label: "Settings", Group: "Workspace", Leading: iconSettings, Shortcut: "⌘,", OnSelect: func() {
			app.toasts.Info("Settings", "Opened workspace preferences")
		}},
		{Label: "Show grid", Group: "View", Divider: true, Checked: app.menuGrid},
		{Label: "Show rulers", Group: "View", Checked: app.menuRulers},
		{Label: "Delete project", Divider: true, Destructive: true, Leading: iconTrash, Shortcut: "⌘⌫", OnSelect: func() {
			app.toasts.Error("Deleted", "Project moved to trash")
		}},
	}
	section(c, app.note(), "Action menu", "Groups, icons, shortcuts, checkable items and destructive actions on the selected face.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			menu.New("Actions", items, append(app.menuOptions(), menu.Leading(iconSettings))...)
			menu.New("Disabled", items, append(app.menuOptions(), menu.Disabled(true))...)
		})
	})
	section(c, app.note(), "Sizes", "SM (28), MD (32) and LG (36) DIP triggers.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			for _, sz := range menu.Sizes {
				menu.New(upper(sz.String())+" menu", items, append(app.menuOptions(), sz)...)
			}
		})
	})
	section(c, app.note(), "Pill shape", "Pill(true) rounds the trigger and popup menu rows into concentric capsules.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			menu.New("Pill actions", items, append(app.menuOptions(), menu.Leading(iconSettings), menu.Pill(true))...)
			menu.New("Pill LG", items, append(app.menuOptions(), menu.LG, menu.Pill(true))...)
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Menu trigger and items accept icon.Pulso, icon.SF, and animated icon.SVG via LeadingIcon.", func() {
		animItems := []menu.Item{
			{Label: "Notifications (PulsoIcon)", LeadingIcon: icon.Pulso(icons.Bell()), OnSelect: func() { app.toasts.Info("Menu", "PulsoIcon Bell") }},
			{Label: "Favorite (PulsoIcon Solid)", LeadingIcon: icon.Pulso(icons.Heart(), pulsoicon.Solid(true)), OnSelect: func() { app.toasts.Info("Menu", "PulsoIcon Heart") }},
			{Label: "Sparkle (SF Breathe)", LeadingIcon: icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe)), OnSelect: func() { app.toasts.Info("Menu", "SF Sparkles") }},
			{Label: "Settings (SVG Spin)", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true)), OnSelect: func() { app.toasts.Info("Menu", "SVG Settings") }},
		}
		menu.New("Animated menu", animItems, append(app.menuOptions(), menu.LeadingIcon(icon.Pulso(icons.Sparkles())))...)
	})
}

func (app *demo) popoverOptions() []popover.Option {
	return []popover.Option{popover.Skin(app.themeSkin)}
}

func (app *demo) popovers(c *ui.Context) {
	section(c, app.note(), "Anchored popovers", "Click a trigger to open custom glass content anchored below or beside it.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Center)).Children(func() {
			btn1 := app.button(c, "Quick filters", button.Outline, button.MD, button.Leading(iconSettings))
			btn1.OnClick(func() {
				app.popoverOpen.Set(!app.popoverOpen.Peek())
			})
			popover.New(btn1.Element, app.popoverOpen, func() {
				checkbox.New(app.menuGrid, append(app.checkboxOptions(), checkbox.Label("Show grid"))...)
				checkbox.New(app.menuRulers, append(app.checkboxOptions(), checkbox.Label("Show rulers"))...)
			}, append(app.popoverOptions(),
				popover.Title("View filters"),
				popover.Description("Toggle overlays on the canvas."),
				popover.Width(240),
				popover.BottomStart,
			)...)

			btn2 := app.button(c, "Open to right", button.Secondary, button.MD, button.Trailing(iconChevron))
			btn2.OnClick(func() {
				app.popoverRight.Set(!app.popoverRight.Peek())
			})
			popover.New(btn2.Element, app.popoverRight, func() {
				ui.Text("Anchored with popover.RightStart.").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted))
				app.button(c, "Done", button.Primary, button.XS).OnClick(func() {
					app.popoverRight.Set(false)
				})
			}, append(app.popoverOptions(),
				popover.Title("Side panel"),
				popover.Width(220),
				popover.RightStart,
			)...)
		})
	})
}

type popupTuneState struct {
	openMs        *ui.Signal[float64]
	closeMs       *ui.Signal[float64]
	bounce        *ui.Signal[float64]
	gap           *ui.Signal[float64]
	merge         *ui.Signal[float64]
	pinchStart    *ui.Signal[float64]
	pinchEnd      *ui.Signal[float64]
	leadPower     *ui.Signal[float64]
	sizeStart     *ui.Signal[float64]
	refraction    *ui.Signal[float64]
	bezel         *ui.Signal[float64]
	dispersion    *ui.Signal[float64]
	radius        *ui.Signal[float64]
	excludeAnchor *ui.Signal[bool]
	groups        *ui.Signal[bool]
	scrub         *ui.Signal[bool]
	scrubVal      *ui.Signal[float64]
}

func defaultPopupTune() popupTuneState {
	return popupTuneState{
		openMs:     ui.NewSignal[float64](550),
		closeMs:    ui.NewSignal[float64](350),
		bounce:     ui.NewSignal[float64](0.24),
		gap:        ui.NewSignal[float64](20),
		merge:      ui.NewSignal[float64](56),
		pinchStart: ui.NewSignal[float64](0.60),
		pinchEnd:   ui.NewSignal[float64](0.95),
		leadPower:  ui.NewSignal[float64](0.88),
		sizeStart:  ui.NewSignal[float64](0.10),
		refraction: ui.NewSignal[float64](38),
		bezel:      ui.NewSignal[float64](18),
		dispersion: ui.NewSignal[float64](0.18),
		radius:     ui.NewSignal[float64](20),
		groups:     ui.NewSignal[bool](false), excludeAnchor: ui.NewSignal[bool](true),
		scrub:    ui.NewSignal[bool](false),
		scrubVal: ui.NewSignal[float64](0.45),
	}
}

func (app *demo) popupOptions() []popup.Option {
	p := app.popupTune
	opts := []popup.Option{
		popup.OpenDuration(time.Duration(p.openMs.Get()) * time.Millisecond),
		popup.CloseDuration(time.Duration(p.closeMs.Get()) * time.Millisecond),
		popup.Bounce(p.bounce.Get()),
		popup.Gap(float32(p.gap.Get())),
		popup.Merge(float32(p.merge.Get())),
		popup.PinchStart(float32(p.pinchStart.Get())),
		popup.PinchEnd(float32(p.pinchEnd.Get())),
		popup.LeadPower(float32(p.leadPower.Get())),
		popup.SizeStart(float32(p.sizeStart.Get())),
		popup.Refraction(float32(p.refraction.Get())),
		popup.Bezel(float32(p.bezel.Get())),
		popup.Dispersion(float32(p.dispersion.Get())),
		popup.Radius(float32(p.radius.Get())),
		popup.ExcludeAnchor(p.excludeAnchor.Get()),
		popup.Groups(p.groups.Get()),
	}
	switch app.skin.Peek() {
	case skinLiquid:
		opts = append(opts, popup.Liquid(true))
	case skinSolid:
		opts = append(opts, popup.Solid(true))
	default:
		opts = append(opts, popup.Lens(true))
	}
	return opts
}

func (app *demo) popupSliderRow(c *ui.Context, label string, val *ui.Signal[float64], lo, hi, step float64, format func(float64) string) {
	ui.Column().Style(sty.Gap(4), sty.Grow(1), sty.Shrink(1)).Children(func() {
		ui.Row().Style(sty.Align(sty.Center), sty.Justify(sty.SpaceBetween), sty.Gap(8)).Children(func() {
			ui.Text(label).Style(sty.FontSize(12), sty.FontWeight(500), sty.TextColor(sty.Palette.Text), sty.SingleLine(true))
			ui.Text(func() string { return format(val.Get()) }).Style(sty.FontSize(11.5), sty.TextColor(sty.Palette.TextMuted), sty.SingleLine(true))
		})
		opts := append(app.sliderOptions(), slider.SM, slider.Step(step), slider.Label(label))
		slider.New(val, lo, hi, opts...).Style(sty.Width(sty.Fill))
	})
}

func (app *demo) popups(c *ui.Context) {
	p := &app.popupTune
	status := ui.NewSignal("t = 0.00s  ·  travel = 0.00  ·  merge = 0.0 DIP")
	track := func(pop *popup.Popup) {
		type metrics struct {
			elapsed         time.Duration
			progress, merge float32
		}
		ui.Watch(func() metrics { return metrics{pop.Elapsed(), pop.Progress(), pop.MergeRadius()} }, func(v, old metrics) {
			if v.progress > 0 || old.progress > 0 {
				app.popupLast = pop
				status.Set(fmt.Sprintf("t = %.2fs  ·  travel = %.2f  ·  merge = %.1f DIP", v.elapsed.Seconds(), v.progress, v.merge))
			}
		})
	}
	section(c, app.note(), "Liquid separation from buttons", "Use the slow-motion presets to compare how the panel moves and the liquid bridge lets go.", func() {
		// Live telemetry readout + quick slow-mo speed presets.
		ui.Row().Style(sty.Wrap(true), sty.Gap(10), sty.Align(sty.Center)).Children(func() {
			badge.New(status, badge.Outline, badge.SM)
			app.button(c, "0.70s", button.Ghost, button.XS).OnClick(func() {
				p.openMs.Set(700)
				p.closeMs.Set(400)
				p.scrub.Set(false)
			})
			app.button(c, "2.0s Slow", button.Ghost, button.XS).OnClick(func() {
				p.openMs.Set(2000)
				p.closeMs.Set(1500)
				p.scrub.Set(false)
			})
			app.button(c, "4.0s Ultra-Slow", button.Ghost, button.XS).OnClick(func() {
				p.openMs.Set(4000)
				p.closeMs.Set(3000)
				p.scrub.Set(false)
			})
			app.button(c, "Reset defaults", button.Outline, button.XS).OnClick(func() {
				defaults := defaultPopupTune()
				p.openMs.Set(defaults.openMs.Peek())
				p.closeMs.Set(defaults.closeMs.Peek())
				p.bounce.Set(defaults.bounce.Peek())
				p.gap.Set(defaults.gap.Peek())
				p.merge.Set(defaults.merge.Peek())
				p.pinchStart.Set(defaults.pinchStart.Peek())
				p.pinchEnd.Set(defaults.pinchEnd.Peek())
				p.leadPower.Set(defaults.leadPower.Peek())
				p.sizeStart.Set(defaults.sizeStart.Peek())
				p.refraction.Set(defaults.refraction.Peek())
				p.bezel.Set(defaults.bezel.Peek())
				p.dispersion.Set(defaults.dispersion.Peek())
				p.radius.Set(defaults.radius.Peek())
				p.excludeAnchor.Set(defaults.excludeAnchor.Peek())
				p.groups.Set(defaults.groups.Peek())
				p.scrub.Set(defaults.scrub.Peek())
				p.scrubVal.Set(defaults.scrubVal.Peek())
			})
		})

		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Center)).Children(func() {
			ui.Dynamic(func() {
				btnShare := app.button(c, "Share", button.Glass, button.MD, button.Leading(iconSparkle))
				btnShare.OnClick(func() {
					app.popupShare.Set(!app.popupShare.Peek())
				})
				shareOpts := append(app.popupOptions(),
					popup.Title("Share document"),
					popup.Description("Emerges from the button without covering it."),
					popup.Closable(true),
					popup.Width(270),
					popup.BottomStart,
					popup.Footer(func() {
						app.button(c, "Cancel", button.Ghost, button.XS).OnClick(func() {
							app.popupShare.Set(false)
						})
						app.button(c, "Copy link", button.Primary, button.XS).OnClick(func() {
							app.popupShare.Set(false)
							app.toasts.Success("Link copied", "Ready to paste anywhere.")
						})
					}),
				)
				if p.scrub.Get() {
					shareOpts = append(shareOpts, popup.ManualProgress(p.scrubVal))
				}
				track(popup.New(btnShare, app.popupShare, func() {
					checkbox.New(app.menuGrid, append(app.checkboxOptions(), checkbox.Label("Allow editing"))...)
					checkbox.New(app.menuRulers, append(app.checkboxOptions(), checkbox.Label("Notify collaborators"))...)
				}, shareOpts...))

				btnRight := app.button(c, "Expand right", button.Outline, button.MD, button.Trailing(iconChevron))
				btnRight.OnClick(func() {
					app.popupRight.Set(!app.popupRight.Peek())
				})
				track(popup.New(btnRight, app.popupRight, func() {
					ui.Text("Separates horizontally with popup.RightStart.").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted))
					app.button(c, "Close", button.Secondary, button.XS).OnClick(func() {
						app.popupRight.Set(false)
					})
				}, append(app.popupOptions(),
					popup.Title("Inspector"),
					popup.Width(240),
					popup.RightStart,
				)...))

				btnCircle := app.button(c, "", button.Glass, button.IconLG, button.Circle(true), button.Name("Quick controls"), button.Leading(iconSettings))
				btnCircle.OnClick(func() {
					app.popupCircle.Set(!app.popupCircle.Peek())
				})
				track(popup.New(btnCircle, app.popupCircle, func() {
					checkbox.New(app.menuGrid, append(app.checkboxOptions(), checkbox.Label("Snap to grid"))...)
					checkbox.New(app.menuRulers, append(app.checkboxOptions(), checkbox.Label("Show guides"))...)
				}, append(app.popupOptions(),
					popup.Title("Quick controls"),
					popup.Description("Morphed from a circular icon button."),
					popup.Width(240),
					popup.BottomCenter,
				)...))

				btnTint := app.button(c, "Tinted glass", button.Primary, button.MD, button.Circle(true))
				btnTint.OnClick(func() {
					app.popupTinted.Set(!app.popupTinted.Peek())
				})
				track(popup.New(btnTint, app.popupTinted, func() {
					ui.Text("Luminance-modulated tint matching Glass-HQ/liquid-glass optics.").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted))
				}, append(app.popupOptions(),
					popup.Title("Accent surface"),
					popup.Closable(true),
					popup.Width(250),
					popup.Tint(galleryPrimary.Alpha(0.28)),
					popup.BottomStart,
				)...))

				// The Liquidum GlassGroup union, copied for comparison: the same
				// Share popup, but the smooth-minimum width follows only the angle
				// between the facing normals and Merge.
				btnGroups := app.button(c, "Groups fusion", button.Glass, button.MD, button.Leading(iconSparkle))
				btnGroups.OnClick(func() {
					app.popupGroups.Set(!app.popupGroups.Peek())
				})
				track(popup.New(btnGroups, app.popupGroups, func() {
					ui.Text("The whole facing edge melts together; there is no localized liquid neck.").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted))
				}, append(app.popupOptions(),
					popup.Groups(true),
					popup.Title("Groups fusion"),
					popup.Description("Liquidum's broad GlassGroup union, copied for comparison."),
					popup.Width(270),
					popup.BottomStart,
				)...))
			})

		})
		ui.Text("Groups fusion uses popup.Groups(true): the blend width follows only the facing normals and Merge; the bridge window, root meniscus and neck bias are bypassed.").Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
	})

	section(c, app.note(), "Parameter tuning lab", "Adjust timing, separation trajectory, adhesion pinch-off and glass optics live. Enable Manual scrub to freeze and drag Share's progress.", func() {
		app.card(c, card.Content(func() {
			ui.Column().Style(sty.Gap(12)).Children(func() {
				// Toggles row: ExcludeAnchor + Manual scrub.
				ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Center)).Children(func() {
					toggle.New(p.excludeAnchor, append(app.switchOptions(), toggle.SM, toggle.Label("Exclude button interior"))...)
					toggle.New(p.groups, append(app.switchOptions(), toggle.SM, toggle.Label("Liquidum Groups union"))...)
					toggle.New(p.scrub, append(app.switchOptions(), toggle.SM, toggle.Label("Manual scrub (Share)"))...)
				})
				ui.Show(p.scrub, func() {
					app.popupSliderRow(c, "Scrub progress (Share)", p.scrubVal, 0, 1, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
				})

				// Row 1: Timing & Spring
				ui.Row().Style(sty.Gap(16)).Children(func() {
					app.popupSliderRow(c, "Open duration", p.openMs, 200, 5000, 50, func(v float64) string {
						return fmt.Sprintf("%.2fs", v/1000)
					})
					app.popupSliderRow(c, "Close duration", p.closeMs, 200, 4000, 50, func(v float64) string {
						return fmt.Sprintf("%.2fs", v/1000)
					})
					app.popupSliderRow(c, "Spring bounce", p.bounce, 0, 0.45, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
				})

				// Row 2: Gap, Merge, PinchStart, PinchEnd
				ui.Row().Style(sty.Gap(16)).Children(func() {
					app.popupSliderRow(c, "Gap (distance)", p.gap, 4, 80, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
					app.popupSliderRow(c, "Merge (adhesion)", p.merge, 0, 120, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
				})
				ui.Row().Style(sty.Gap(16)).Children(func() {
					app.popupSliderRow(c, "Pinch start", p.pinchStart, 0.20, 0.95, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
					app.popupSliderRow(c, "Pinch end", p.pinchEnd, 0.40, 1.00, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
				})

				// Row 3: Trajectory curves
				ui.Row().Style(sty.Gap(16)).Children(func() {
					app.popupSliderRow(c, "Lead power (pull curve)", p.leadPower, 0.25, 1.50, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
					app.popupSliderRow(c, "Size grow start", p.sizeStart, 0.00, 0.60, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
				})

				// Row 4: Optics
				ui.Row().Style(sty.Gap(16)).Children(func() {
					app.popupSliderRow(c, "Refraction", p.refraction, 0, 80, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
					app.popupSliderRow(c, "Bezel depth", p.bezel, 4, 40, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
					app.popupSliderRow(c, "Dispersion", p.dispersion, 0, 0.45, 0.01, func(v float64) string {
						return fmt.Sprintf("%.2f", v)
					})
					app.popupSliderRow(c, "Corner radius", p.radius, 6, 36, 1, func(v float64) string {
						return fmt.Sprintf("%.0f DIP", v)
					})
				})
			})
		})).Style(sty.Width(sty.Fill))
	})
}

func (app *demo) accordionOptions() []accordion.Option {
	return []accordion.Option{accordion.Skin(app.themeSkin)}
}

func (app *demo) accordions(c *ui.Context) {
	section(c, app.note(), "Single-open accordion", "Opening one section collapses the others; supports icons, subtitles and badges.", func() {
		accordion.New([]accordion.Item{
			{
				Title: "Reasoning trace", Subtitle: "3 steps · 420 ms", Leading: iconChart, DefaultOpen: true,
				Body: func() {
					ui.Text("1. Resolved design tokens from theme.\n2. Sampled backdrop blur.\n3. Rendered hairline rim.").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted))
				},
			},
			{
				Title: "Tool calls", Badge: "2", Leading: iconSettings,
				Body: func() {
					ui.Text("read_file(gallery.go), run_command(go test)").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted))
				},
			},
			{
				Title: "Disabled section", Disabled: true,
				Body: func() { ui.Text("Unavailable") },
			},
		}, app.accordionOptions()...).Style(sty.Width(440))
	})
	section(c, app.note(), "Multi-open compact", "Multiple(true) + Small(true) lets several sections remain expanded together.", func() {
		accordion.New([]accordion.Item{
			{Title: "Appearance", DefaultOpen: true, Body: func() {
				ui.Text("Follows system light and dark mode automatically.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
			}},
			{Title: "Accessibility", DefaultOpen: true, Body: func() {
				ui.Text("Respects ReduceMotion, ReduceTransparency and HighContrast.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
			}},
		}, append(app.accordionOptions(), accordion.Multiple(true), accordion.Small(true))...).Style(sty.Width(440))
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Hover accordion headers to trigger PulsoIcon, SF Symbol, and animated SVG leading icons.", func() {
		accordion.New([]accordion.Item{
			{Title: "PulsoIcon Bell", Subtitle: "Hover header to ring", LeadingIcon: icon.Pulso(icons.Bell()), Body: func() {
				ui.Text("Accordion headers automatically coordinate hover playback with PulsoIcon.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
			}},
			{Title: "SF Symbol Wiggle", Subtitle: "Hover header to wiggle", LeadingIcon: icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true)), Body: func() {
				ui.Text("SF Symbols support hover, continuous, trigger, and controller animations.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
			}},
			{Title: "SVG Rotate", Subtitle: "Hover header to spin", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true)), Body: func() {
				ui.Text("Static *ui.SVG icons gain unified GPU transform animations via icon.SVG.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
			}},
		}, app.accordionOptions()...).Style(sty.Width(440))
	})
}

func (app *demo) alertOptions() []alert.Option {
	return []alert.Option{alert.Skin(app.themeSkin)}
}

func (app *demo) alerts(c *ui.Context) {
	section(c, app.note(), "Semantic variants", "Default, Info, Success, Warning and Destructive callouts on the selected face.", func() {
		ui.Column().Style(sty.Gap(10), sty.Width(460)).Children(func() {
			alert.New("Neutral callout", append(app.alertOptions(), alert.Description("Quiet glass surface for general notes."))...).Style(sty.Width(sty.Fill))
			alert.New("New version available", append(app.alertOptions(), alert.Info, alert.Description("goglass v0.2 includes 24 glass components."))...).Style(sty.Width(sty.Fill))
			alert.New("Deployment succeeded", append(app.alertOptions(), alert.Success, alert.Description("All health checks passed across 3 regions."))...).Style(sty.Width(sty.Fill))
			alert.New("Storage at 90%", append(app.alertOptions(), alert.Warning, alert.Description("Prune old artifacts to free disk space."), alert.Action("Manage", func() {
				app.toasts.Info("Storage", "Opened storage manager.")
			}))...).Style(sty.Width(sty.Fill))
			alert.New("Authentication expired", append(app.alertOptions(), alert.Destructive, alert.Description("Sign in again to resume syncing."))...).Style(sty.Width(sty.Fill))
		})
	})
	section(c, app.note(), "Dismissible", "Inline alert with OnDismiss close button.", func() {
		ui.DynamicOn(app.alertDismissed.Get, func(_ bool) {
			if !app.alertDismissed.Peek() {
				alert.New("Tip: press Tab to inspect focus rings", append(app.alertOptions(),
					alert.Info,
					alert.OnDismiss(func() { app.alertDismissed.Set(true) }),
				)...).Style(sty.Width(460))
			} else {
				app.button(c, "Restore alert", button.Outline, button.SM).OnClick(func() {
					app.alertDismissed.Set(false)
				})
			}

		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Override alert icons with animated SF Symbol, PulsoIcon, or SVG specs via alert.IconSpec.", func() {
		ui.Column().Style(sty.Gap(10), sty.Width(460)).Children(func() {
			alert.New("SF Symbol Breathe", append(app.alertOptions(), alert.Info,
				alert.IconSpec(icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))),
				alert.Description("Continuous breathing animation via icon.SF."))...).Style(sty.Width(sty.Fill))
			alert.New("PulsoIcon Heart", append(app.alertOptions(), alert.Success,
				alert.IconSpec(icon.Pulso(icons.Heart(), pulsoicon.Solid(true))),
				alert.Description("Hover the icon to play its native PulsoIcon micro-animation."))...).Style(sty.Width(sty.Fill))
			alert.New("SVG Spin", append(app.alertOptions(), alert.Warning,
				alert.IconSpec(icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate))),
				alert.Description("Classic *ui.SVG icon animated via icon.SVG + EffectRotate."))...).Style(sty.Width(sty.Fill))
		})
	})
}

func (app *demo) avatarOptions() []avatar.Option {
	return []avatar.Option{avatar.Skin(app.themeSkin)}
}

func (app *demo) avatars(c *ui.Context) {
	section(c, app.note(), "Sizes & presence", "SM (28), MD (36), LG (44) and XL (56) DIPs with Online, Away, Busy and Offline dots.", func() {
		presences := []avatar.Presence{avatar.Online, avatar.Away, avatar.Busy, avatar.Offline}
		ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Center)).Children(func() {
			for i, sz := range avatar.Sizes {
				avatar.New("Ada Lovelace", append(app.avatarOptions(), sz, avatar.Status(presences[i]))...)
			}
			if app.photo != nil {
				avatar.New("Lake photo", append(app.avatarOptions(), avatar.LG, avatar.Image(app.photo), avatar.Status(avatar.Online))...)
			}
		})
	})
	section(c, app.note(), "Shapes, tints & overlapping group", "Square(true), custom Tint and avatar.Group with overflow counter.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Center)).Children(func() {
			avatar.New("Design System", append(app.avatarOptions(), avatar.MD, avatar.Square(true), avatar.Tint(galleryProgress))...)
			avatar.New("Alert Bot", append(app.avatarOptions(), avatar.MD, avatar.Square(true), avatar.Tint(galleryDanger))...)
			avatar.Group([]avatar.Member{
				{Name: "Ada Lovelace", Status: avatar.Online},
				{Name: "Grace Hopper", Tint: galleryProgress},
				{Name: "Linus Torvalds"},
				{Name: "Ken Thompson"},
				{Name: "Rob Pike"},
			}, 3, append(app.avatarOptions(), avatar.MD)...)
		})
	})
}

func (app *demo) skeletonOptions() []skeleton.Option {
	return []skeleton.Option{skeleton.Skin(app.themeSkin)}
}

func (app *demo) skeletons(c *ui.Context) {
	section(c, app.note(), "Card skeleton", "Circle avatar, title bar and multi-line shimmer placeholders on the selected face.", func() {
		app.card(c,
			card.Small(true),
			card.Content(func() {
				ui.Column().Style(sty.Gap(12)).Children(func() {
					ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
						skeleton.New(40, 40, append(app.skeletonOptions(), skeleton.Circle(true))...)
						ui.Column().Style(sty.Grow(1), sty.Gap(6)).Children(func() {
							skeleton.New(140, 14, app.skeletonOptions()...)
							skeleton.New(96, 10, app.skeletonOptions()...)
						})
					})
					skeleton.Lines(3, app.skeletonOptions()...)
				})
			}),
		).Style(sty.Width(320))
	})
	section(c, app.note(), "Static (unanimated)", "Animated(false) renders a still glass placeholder.", func() {
		ui.Column().Style(sty.Gap(8), sty.Width(280)).Children(func() {
			skeleton.New(220, 14, append(app.skeletonOptions(), skeleton.Animated(false))...)
			skeleton.New(160, 14, append(app.skeletonOptions(), skeleton.Animated(false))...)
		})
	})
}

func (app *demo) breadcrumbOptions() []breadcrumb.Option {
	return []breadcrumb.Option{breadcrumb.Skin(app.themeSkin)}
}

func (app *demo) breadcrumbs(c *ui.Context) {
	all := []breadcrumb.Item{
		{Label: "Workspace", Leading: iconGrid},
		{Label: "goglass"},
		{Label: "Components"},
		{Label: "Breadcrumb"},
	}
	ui.DynamicOn(app.crumbDepth.Get, func(_ int) {
		depth := max(1, min(app.crumbDepth.Peek()+1, len(all)))
		section(c, app.note(), "Interactive pill & bare trail", "Click any ancestor crumb to navigate up; reset restores the full path.", func() {
			ui.Column().Style(sty.Gap(10), sty.Align(sty.Start)).Children(func() {
				breadcrumb.New(all[:depth], append(app.breadcrumbOptions(),
					breadcrumb.OnSelect(func(i int) { app.crumbDepth.Set(i) }),
				)...)
				breadcrumb.New(all[:depth], append(app.breadcrumbOptions(),
					breadcrumb.Pill(false),
					breadcrumb.Separator("/"),
					breadcrumb.OnSelect(func(i int) { app.crumbDepth.Set(i) }),
				)...)
				if depth < len(all) {
					app.button(c, "Reset path", button.Ghost, button.XS).OnClick(func() {
						app.crumbDepth.Set(len(all) - 1)
					})
				}
			})
		})

	})
	section(c, app.note(), "Sizes", "SM, MD and LG glass pills.", func() {
		ui.Column().Style(sty.Gap(8), sty.Align(sty.Start)).Children(func() {
			for _, sz := range breadcrumb.Sizes {
				breadcrumb.New(breadcrumb.Labels("Home", "Docs", upper(sz.String())),
					append(app.breadcrumbOptions(), sz)...)
			}
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Breadcrumb items accept animated PulsoIcon, SF Symbol, and SVG icons via Item.LeadingIcon.", func() {
		breadcrumb.New([]breadcrumb.Item{
			{Label: "Library", LeadingIcon: icon.Pulso(icons.Folder()), OnClick: func() {}},
			{Label: "Favorites", LeadingIcon: icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe)), OnClick: func() {}},
			{Label: "Settings", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))},
		}, app.breadcrumbOptions()...)
	})
}

func (app *demo) separators(c *ui.Context) {
	section(c, app.note(), "Horizontal & labeled", "Two-tone glass bevel hairline, plain or with a centered label.", func() {
		app.card(c,
			card.Small(true),
			card.Content(func() {
				ui.Column().Style(sty.Gap(12)).Children(func() {
					ui.Text("Account settings").Style(sty.FontSize(13.5), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
					separator.New(separator.Skin(app.themeSkin))
					ui.Text("Notifications & security").Style(sty.FontSize(13), sty.TextColor(sty.Palette.TextMuted))
					separator.New(separator.Skin(app.themeSkin), separator.Label("OR"))
					ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
						ui.Text("Docs").Style(sty.FontSize(13), sty.TextColor(sty.Palette.Text))
						separator.New(separator.Skin(app.themeSkin), separator.Vertical(true), separator.Length(16))
						ui.Text("Changelog").Style(sty.FontSize(13), sty.TextColor(sty.Palette.Text))
						separator.New(separator.Skin(app.themeSkin), separator.Vertical(true), separator.Length(16))
						ui.Text("License").Style(sty.FontSize(13), sty.TextColor(sty.Palette.Text))
					})
				})
			}),
		).Style(sty.Width(360))
	})
}

// sliderSample is one slider with its face's name and value above it.
func (app *demo) sliderSample(c *ui.Context, name string, value *ui.Signal[float64], width float32, opts []slider.Option) {
	opts = append(append([]slider.Option{}, opts...), slider.Label(name+" slider"))
	ui.Column().Style(sty.Gap(8), sty.Width(width)).Children(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).Children(func() {
			ui.Text(name).Style(sty.FontSize(12), sty.TextColor(app.note()), sty.SingleLine(true))
			ui.Spacer()
			ui.Text(func() string { return fmt.Sprintf("%.0f", value.Get()) }).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(sty.Palette.Text), sty.SingleLine(true))
		})
		slider.New(value, 0, 100, opts...).Style(sty.Width(sty.Fill))
	})
}

// sliderLensFace is the Lens slider's three materials: a frosted track, a
// clearer tinted fill lying in it, and a knob of the clearest glass on top,
// both in the progress bar's azure, with the full optics an offline snapshot
// asks for. A thin track's lens band is thin, so the optics stay small.
func (app *demo) sliderLensFace(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
	return app.sliderLensFaceTinted(sty.Transparent)(t)
}

func (app *demo) sliderLensFaceTinted(tint sty.Color) slider.Face {
	return func(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
		if tint.A == 0 {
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
	ui.Row().Style(sty.Shrink(0), sty.Gap(2)).Children(func() {
		for i, name := range names {
			variant := button.Ghost
			if chosen == i {
				variant = button.Secondary
			}
			app.button(c, name, variant, button.SM).OnClick(func() {
				set(i)
			})
		}
	})
}

func (app *demo) variants(c *ui.Context) {
	section(c, app.note(), "Variants", "Every look is one pane: the finish is at the edge, never across the face.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(8)).Children(func() {
			for _, v := range button.Variants {
				app.button(c, title(v.String()), v, button.MD)
			}
		})
	})
}

func (app *demo) finish(c *ui.Context) {
	section(c, app.note(), "Edge light", "Solid rims taper to 55% at the ends. EdgeEnds(1) keeps the rim uniform.", func() {
		ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			app.button(c, "Uniform", button.Primary, button.MD, button.EdgeEnds(1))
			app.button(c, "100", button.Primary, button.MD)
			app.button(c, "75", button.Primary, button.MD, button.Edge(0.75))
			app.button(c, "40", button.Primary, button.MD, button.Edge(0.4))
			app.button(c, "Glass", button.Glass, button.MD)
			app.button(c, "Outline", button.Outline, button.MD)
		})
	})
}

func (app *demo) sizes(c *ui.Context) {
	section(c, app.note(), "Sizes", "24, 28, 32 and 36 DIPs tall; the radius follows the size.", func() {
		ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			for _, s := range button.Sizes {
				app.button(c, upper(s.String()), button.Outline, s)
			}
			ui.Spacer()
			for _, s := range button.IconSizes {
				app.button(c, "", s, button.Outline, button.Name("Settings"), button.Leading(iconSettings))
			}
		})
	})
}

func (app *demo) icons(c *ui.Context) {
	section(c, app.note(), "Icons", "The padding narrows on the side an icon sits on, as the stylesheet does.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			app.button(c, "New file", button.Primary, button.MD, button.Leading(iconPlus))
			app.button(c, "Continue", button.Secondary, button.MD, button.Trailing(iconChevron))
			app.button(c, "Move up", button.Outline, button.MD, button.Leading(iconArrowUp))
			app.button(c, "Delete", button.Destructive, button.MD, button.Leading(iconTrash))
			app.button(c, "Add", button.Glass, button.Icon, button.Name("Add"), button.Leading(iconPlus))
			app.button(c, "Settings", button.Ghost, button.IconSM, button.Name("Settings"), button.Leading(iconSettings))
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Hover or click to see PulsoIcon, SF Symbol, and animated SVG icons inside buttons.", func() {
		ctrl := icon.NewController()
		ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			app.button(c, "Save (PulsoIcon)", button.Primary, button.MD, button.LeadingIcon(icon.Pulso(icons.Save())))
			app.button(c, "Notify (SF Wiggle)", button.Secondary, button.MD, button.LeadingIcon(icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))))
			app.button(c, "Sync (SVG Spin)", button.Outline, button.MD, button.LeadingIcon(icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))))
			app.button(c, "Play Controller", button.Glass, button.MD, button.LeadingIcon(icon.Pulso(icons.Heart(), pulsoicon.Solid(true)).With(icon.WithController(ctrl))), button.OnClick(ctrl.Play))
		})
	})
}

// pillButtons shows Pill(true) across variants in the selected skin.
func (app *demo) pillButtons(c *ui.Context) {
	section(c, app.note(), "Pill buttons", "Pill(true) rounds buttons into capsules with extra horizontal padding on the selected face.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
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
func (app *demo) roundButtons(c *ui.Context) {
	section(c, app.note(), "Round buttons", "Circle(true) rounds icon buttons into circles on the selected face.", func() {
		ui.Row().Style(sty.Gap(14), sty.Align(sty.Center)).Children(func() {
			app.button(c, "", button.IconLG, button.Glass, button.Circle(true), button.Name("Round glass"), button.Leading(iconPlus))
			app.button(c, "", button.IconLG, button.Primary, button.Circle(true), button.Name("Round primary"), button.Leading(iconArrowUp))
			app.button(c, "", button.IconLG, button.Outline, button.Circle(true), button.Name("Round outline"), button.Leading(iconSettings))
			app.button(c, "", button.IconLG, button.Destructive, button.Circle(true), button.Name("Round destructive"), button.Leading(iconTrash))
		})
	})
}

func (app *demo) tabOptions() []tabs.Option {
	return append(app.baseTabOptions(), tabs.Highlight(app.highlight))
}

func (app *demo) baseTabOptions() []tabs.Option {
	return []tabs.Option{tabs.Feedback(app.feedbackPolicy), tabs.Skin(app.themeSkin)}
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

// The live selection demos share a single highlight preference.
func (app *demo) highlightPicker(c *ui.Context) {
	ui.Row().Style(sty.Align(sty.Center), sty.Gap(10)).Children(func() {
		ui.Text("Highlight").Style(sty.FontSize(12), sty.TextColor(app.note()))
		ui.DynamicOn(app.highlight.Get, func(mode theme.HighlightMode) {
			modes := []theme.HighlightMode{theme.HighlightFlat, theme.HighlightGlass}
			app.switcher(c, []string{"Flat", "Glass"}, slices.Index(modes, mode), func(i int) { app.highlight.Set(modes[i]) })
		})
	})
}

// tabBars shows tab bar layouts, badges, equal width and sizes in the selected skin.
func (app *demo) tabBars(c *ui.Context) {
	section(c, app.note(), "Layouts", "Horizontal row and icon-above-label stacked mode sharing one choice.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			app.highlightPicker(c)
			opts := app.tabOptions()
			app.tabRow(c, "Row", opts, false)
			app.tabRow(c, "Stacked", opts, true)
			ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
				ui.Text("Showing").Style(sty.FontSize(12), sty.TextColor(app.note()))
				ui.Text(func() string { return tabLabels[app.tab.Get()] }).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
			})
		})
	})
	section(c, app.note(), "Badges & equal width", "Equal(true) distributes tabs evenly across a fixed width, with optional Badge pills.", func() {
		badgeItems := []tabs.Item{
			{Label: "Inbox", Badge: "3"},
			{Label: "Review", Badge: "12"},
			{Label: "Archive"},
		}
		opts := append(app.tabOptions(), tabs.Equal(true), tabs.Name("Equal tabs"))
		tabs.New(app.tabEqual, badgeItems, opts...).Style(sty.Width(360))
	})
	section(c, app.note(), "Sizes", "SM (28), MD (32) and LG (36) DIPs tall.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			for i, size := range tabs.Sizes {
				ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
					name := upper(size.String())
					ui.Text(name).Style(sty.FontSize(12), sty.Width(48), sty.TextColor(app.note()))
					opts := append(app.tabOptions(), size, tabs.Name(name+" tabs"))
					tabs.New(app.tabSizes[i], tabs.Labels("Overview", "Metrics", "Settings"), opts...)
				})
			}
		})
	})
	section(c, app.note(), "Pill & rounded shapes", "Pill(true) and Pill(false) explicitly choose capsule or rounded-rect bars on any skin.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
				ui.Text("Pill(true)").Style(sty.FontSize(12), sty.Width(68), sty.TextColor(app.note()))
				tabs.New(app.tabSizes[1], tabs.Labels("Overview", "Metrics", "Settings"), append(app.tabOptions(), tabs.Pill(true), tabs.Name("Pill tabs"))...)
			})
			ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
				ui.Text("Pill(false)").Style(sty.FontSize(12), sty.Width(68), sty.TextColor(app.note()))
				tabs.New(app.tabSizes[1], tabs.Labels("Overview", "Metrics", "Settings"), append(app.tabOptions(), tabs.Pill(false), tabs.Name("Rounded tabs"))...)
			})
		})
	})
	section(c, app.note(), "Selection on glass", "Hold a tab to compare the two selections as they lift.", func() {
		ui.Column().Style(sty.Gap(14)).Children(func() {
			app.tabRow(c, "Flat", []tabs.Option{tabs.Lens(true), tabs.Highlight(tabs.Flat), tabs.Feedback(app.feedbackPolicy)}, true)
			app.tabRow(c, "Glass", []tabs.Option{tabs.Lens(true), tabs.Highlight(tabs.Glass), tabs.Feedback(app.feedbackPolicy)}, true)
		})
	})
	section(c, app.note(), "Docked", "The selected tab expands inward at the top and bottom edges.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(18), sty.Align(sty.Start)).Children(func() {
			for _, f := range []struct {
				name string
				side tabs.Side
			}{
				{"Top docked tabs", tabs.Top},
				{"Bottom docked tabs", tabs.Bottom},
			} {
				app.dockedWindow(c, f.name, f.side)
			}
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Hover tabs to trigger PulsoIcon, SF Symbol, and animated SVG icons via Item.LeadingIcon.", func() {
		animTab := ui.NewSignal(0)
		tabs.New(animTab, []tabs.Item{
			{Label: "Inbox", LeadingIcon: icon.Pulso(icons.Mail())},
			{Label: "Alerts", LeadingIcon: icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))},
			{Label: "Sparkles", LeadingIcon: icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))},
			{Label: "Settings", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))},
		}, app.tabOptions()...)
	})
}

// dockedWindow is a window frame with the bar fused to its top or bottom
// border: the bar runs border to corner, and the frame clips the corners the
// window itself rounds, as a real one would.
func (app *demo) dockedWindow(c *ui.Context, name string, side tabs.Side) {
	readTheme := theme.Track(c)
	ui.Column().Style(sty.Width(440), sty.Radius(func() float32 { return readTheme().Radius }), sty.BorderWidth(func() float32 { return readTheme().Hairline }), sty.BorderColor(sty.Palette.Border), sty.Overflow(sty.Clip), sty.Background(galleryPanel)).Children(func() {
		if side == tabs.Bottom {
			app.mockWindowContent(c)
		}
		// The bar keeps its own width inside the frame's sides and stands
		// flush with the border itself; a row centers it when the frame is
		// wider.
		ui.Row().Style(sty.Justify(sty.Center), sty.Padding(0, 30)).Children(func() {
			opts := append(app.tabOptions(), side, tabs.Name(name))
			tabs.New(app.tab, tabItems, opts...)
		})
		if side == tabs.Top {
			app.mockWindowContent(c)
		}
	})
}

// mockWindowContent is the page behind a docked bar: a few lines of a report,
// so the window reads as one.
func (app *demo) mockWindowContent(c *ui.Context) {
	ui.Column().Style(sty.Grow(1), sty.Padding(16, 16), sty.Gap(7)).Children(func() {
		ui.Text(func() string { return tabLabels[app.tab.Get()] }).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.Palette.Text), sty.SingleLine(true))
		ui.Text("Updated a moment ago by the nightly build.").Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted), sty.SingleLine(true))
		ui.Text("All services are healthy.").Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted), sty.SingleLine(true))
	})
}

func (app *demo) tabRow(c *ui.Context, name string, opts []tabs.Option, stacked bool) {
	ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
		ui.Text(name).Style(sty.FontSize(12), sty.Width(48), sty.TextColor(app.note()))
		label := name + " tabs"
		if stacked {
			label = name + " stacked tabs"
			opts = append(opts, tabs.Stacked(true))
		}
		opts = append(append([]tabs.Option{}, opts...), tabs.Name(label))
		tabs.New(app.tab, tabItems, opts...)
	})
}

type solidTrayMaterial struct {
	t theme.Theme
}

func (m solidTrayMaterial) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	fill := m.t.Panel
	if m.t.Dark {
		fill = m.t.Card
	}
	face.Pane(m.t.Blur, fill).PaintMaterial(p, r, radii)
	face.TrayEdge(p, r, radii, m.t)
}

func segmentedTint(t theme.Theme, tint sty.Color) sty.Color {
	if tint.A == 0 {
		return sty.Transparent
	}
	a := float32(0.24)
	if t.Dark {
		a = 0.32
	}
	return tint.Alpha(a * float32(tint.A) / 255)
}

func (app *demo) segmentedLensFace(t theme.Theme, tint sty.Color) (ui.Material, ui.Material) {
	bar := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 30, Bezel: 16, Specular: true,
	}
	pane := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Clear, Tint: segmentedTint(t, tint),
		Refraction: 24, Bezel: 14, Specular: true,
	}
	return bar, pane
}

// segmentedHybridSolidLens pairs the exact Solid baseline tray (face.Pane +
// face.TrayEdge) with a Clear Lens optical capsule.
func (app *demo) segmentedHybridSolidLens(t theme.Theme, tint sty.Color) (ui.Material, ui.Material) {
	bar := solidTrayMaterial{t: t}
	pane := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Clear, Tint: segmentedTint(t, tint),
		Refraction: 24, Bezel: 14, Specular: true,
	}
	return bar, pane
}

// segmentedHybridLiquidLens pairs a soft frosted Liquid rail with a Clear Lens
// optical capsule — the size-tiered layering pattern.
func (app *demo) segmentedHybridLiquidLens(t theme.Theme, tint sty.Color) (ui.Material, ui.Material) {
	bar := glass.Glass{Style: glass.Regular, Interactive: true}
	pane := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Clear, Tint: segmentedTint(t, tint),
		Refraction: 24, Bezel: 14, Specular: true,
	}
	return bar, pane
}

// iosFlatToLensPane implements the iOS 26 resting-flat -> lifted-lens pattern:
// at rest it draws a borderless, zero-blur translucent capsule (0 backdrop
// passes, no glass-on-glass rim clutter), and on press/slide lifted.Paint
// unwraps NativeGlass() to wake it up into a clear refractive lens.
type iosFlatToLensPane struct {
	fill sty.Color
	tint sty.Color
}

func (m iosFlatToLensPane) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	p.FillRadii(r, radii, m.fill)
}

func (m iosFlatToLensPane) PaintStrength(p *ui.Painter, r ui.Rect, radii [4]float32, strength float32) {
	if strength <= 0 {
		return
	}
	p.FillRadii(r, radii, m.fill.Alpha(strength*float32(m.fill.A)/255))
}

func (m iosFlatToLensPane) NativeGlass() glass.Glass {
	return glass.Glass{Style: glass.Clear, Tint: m.tint}
}

func iosFlatPaneFor(t theme.Theme, tint sty.Color) iosFlatToLensPane {
	fill := sty.RGB(255, 255, 255).Alpha(0.76)
	if t.Dark {
		fill = sty.RGB(18, 18, 22).Alpha(0.56)
	}
	if tint.A > 0 {
		ta := float32(tint.A) / 255
		mixAmt := float32(0.42) * ta
		targetAlpha := float32(0.82)
		if t.Dark {
			mixAmt = 0.56 * ta
			targetAlpha = 0.68
		}
		tinted := sty.RGBA(tint.R, tint.G, tint.B, targetAlpha)
		fill = fill.MixOklab(tinted, mixAmt)
	}
	return iosFlatToLensPane{fill: fill, tint: segmentedTint(t, tint)}
}

// segmentedIOSLensFlat pairs a Lens outer bar with an iOS 26 flat resting
// capsule that wakes into a Clear Lens droplet while pressed or sliding.
func (app *demo) segmentedIOSLensFlat(t theme.Theme, tint sty.Color) (ui.Material, ui.Material) {
	bar := liquid.Material{
		SoftwareLens: app.softwareLens, Style: liquid.Regular,
		Refraction: 30, Bezel: 16, Specular: true,
	}
	return bar, iosFlatPaneFor(t, tint)
}

// segmentedIOSLiquidFlat pairs a Liquid frosted outer bar with an iOS 26 flat
// resting capsule that wakes into a Clear Lens droplet while pressed or sliding.
func (app *demo) segmentedIOSLiquidFlat(t theme.Theme, tint sty.Color) (ui.Material, ui.Material) {
	bar := glass.Glass{Style: glass.Regular, Interactive: true}
	return bar, iosFlatPaneFor(t, tint)
}

func (app *demo) segmentedOptions() []segmented.Option {
	return []segmented.Option{segmented.Feedback(app.feedbackPolicy), segmented.Skin(app.themeSkin), segmented.Highlight(app.highlight)}
}

func (app *demo) segmentedShowcase(c *ui.Context) {
	var cancel func()
	section(c, app.note(), "Hybrid layering experiment", "Drag to compare the built-in selection with custom materials.", func() {
		expItems := []segmented.Item{
			{Label: "Overview"},
			{Label: "Analytics", Tint: sty.RGB(16, 185, 129)},
			{Label: "Reports", Tint: sty.RGB(99, 102, 241)},
			{Label: "Settings"},
		}
		onPick := segmented.OnSelect(func(sel int) { app.segSizes[1].Set(sel) })
		row := func(label string, opts ...segmented.Option) segmented.Segmented {
			var seg segmented.Segmented
			ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
				ui.Text(label).Style(sty.FontSize(12), sty.Width(148), sty.TextColor(app.note()), sty.SingleLine(true))
				allOpts := append([]segmented.Option{segmented.MD, segmented.Feedback(app.feedbackPolicy), onPick}, opts...)
				seg = segmented.New(app.segSizes[1], expItems, allOpts...)
			})
			return seg
		}
		readTheme := theme.Track(c)
		ui.Column().Style(sty.Gap(10)).Children(func() {
			app.highlightPicker(c)
			row("Lens (built-in)", segmented.Name("Built-in lens selection"), segmented.Lens(true), segmented.Highlight(app.highlight))
			row("iOS: Lens + Flat→Lens", segmented.Name("Hybrid iOS lens flat"), segmented.LiquidWith(app.segmentedIOSLensFlat))
			row("iOS: Liquid + Flat→Lens", segmented.Name("Hybrid iOS liquid flat"), segmented.LiquidWith(app.segmentedIOSLiquidFlat))
			hybridSolid := row("Solid + Lens", segmented.Name("Hybrid solid lens"), segmented.LiquidWith(app.segmentedHybridSolidLens))
			hybridSolid.Style(sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Shadow(
					sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact},
					sty.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -14, Color: t.Shade},
				)
			}))
			row("Liquid + Lens", segmented.Name("Hybrid liquid lens"), segmented.LiquidWith(app.segmentedHybridLiquidLens))
			row("Full Lens (baseline)", segmented.Name("Baseline full lens"), segmented.LiquidWith(app.segmentedLensFace))
			row("Solid (baseline)", segmented.Name("Baseline solid"), segmented.Solid(true))
		})
	})

	section(c, app.note(), "Selection on glass", "Hold or drag a segment to compare Flat and Glass selections side by side.", func() {
		cmpItems := []segmented.Item{
			{Label: "Overview"},
			{Label: "Analytics", Tint: sty.RGB(16, 185, 129)},
			{Label: "Reports", Tint: sty.RGB(99, 102, 241)},
			{Label: "Settings"},
		}
		onPick := segmented.OnSelect(func(sel int) { app.segSizes[1].Set(sel) })
		ui.Column().Style(sty.Gap(12)).Children(func() {
			for _, mode := range []struct {
				label string
				hl    segmented.HighlightMode
			}{
				{"Flat", segmented.Flat},
				{"Glass", segmented.Glass},
			} {
				ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
					ui.Text(mode.label).Style(sty.FontSize(12), sty.Width(52), sty.TextColor(app.note()))
					segmented.New(app.segSizes[1], cmpItems,
						segmented.MD,
						segmented.Lens(true),
						segmented.Highlight(mode.hl),
						segmented.Feedback(app.feedbackPolicy),
						segmented.Name("Segmented "+mode.label),
						onPick,
					)
				})
			}
		})
	})

	section(c, app.note(), "Async controlled mode & semantic tint", "Click a mode to preview an async switch. Toggle failure to see the 220ms shake, red edge flash, toast and spring rebound.", func() {
		ui.Column().Style(sty.Gap(12)).Children(func() {
			items := []segmented.Item{
				{Label: "关闭"},
				{Label: "系统代理", Tint: sty.RGB(16, 185, 129)},
				{Label: "TUN", Tint: sty.RGB(168, 85, 247)},
			}
			opts := append(app.segmentedOptions(),
				segmented.SM,
				segmented.Equal(true),
				segmented.Pending(app.segPending),
				segmented.Rejected(app.segReject),
				segmented.Name("接管方式"),
				segmented.OnSelect(func(i int) {
					app.segPending.Set(i)
					if cancel != nil {
						cancel()
					}
					cancel = c.After(700*time.Millisecond, func() {
						target := app.segPending.Peek()
						app.segPending.Set(-1)
						if app.segFailNext.Peek() {
							app.segReject.Set(app.segReject.Peek() + 1)
							app.toasts.Push(toast.Item{
								Title:       "Switch failed",
								Description: "Kernel rejected mode change; reverted to previous state.",
								Variant:     toast.Destructive,
							})
						} else {
							app.segMode.Set(target)
						}
					})
				}),
			)
			segmented.New(app.segMode, items, opts...).Style(sty.Width(320))
			ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
				toggle.New(app.segFailNext, toggle.SM, toggle.Label("Simulate failure"))
				ui.Text("Simulate backend failure").Style(sty.FontSize(12), sty.TextColor(app.note()))
			})
		})
	})

	section(c, app.note(), "Sizes", "SM (28), MD (32) and LG (36) DIPs tall.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			for i, size := range segmented.Sizes {
				idx := i
				ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
					name := upper(size.String())
					ui.Text(name).Style(sty.FontSize(12), sty.Width(48), sty.TextColor(app.note()))
					opts := append(app.segmentedOptions(), size,
						segmented.Name(name+" segmented"),
						segmented.OnSelect(func(sel int) { app.segSizes[idx].Set(sel) }),
					)
					segmented.New(app.segSizes[idx], []segmented.Item{
						{Label: "Auto"},
						{Label: "Light", Tint: sty.RGB(245, 158, 11)},
						{Label: "Dark", Tint: sty.RGB(99, 102, 241)},
					}, opts...)
				})
			}
		})
	})

	section(c, app.note(), "Pill & rounded shapes", "Pill(true) and Pill(false) explicitly choose capsule or rounded-rect segments on any skin.", func() {
		ui.Column().Style(sty.Gap(10)).Children(func() {
			ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
				ui.Text("Pill(true)").Style(sty.FontSize(12), sty.Width(68), sty.TextColor(app.note()))
				segmented.New(app.segSizes[1], segmented.Labels("Auto", "Light", "Dark"),
					append(app.segmentedOptions(), segmented.Pill(true), segmented.Name("Pill segmented"),
						segmented.OnSelect(func(sel int) { app.segSizes[1].Set(sel) }))...)
			})
			ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
				ui.Text("Pill(false)").Style(sty.FontSize(12), sty.Width(68), sty.TextColor(app.note()))
				segmented.New(app.segSizes[1], segmented.Labels("Auto", "Light", "Dark"),
					append(app.segmentedOptions(), segmented.Pill(false), segmented.Name("Rounded segmented"),
						segmented.OnSelect(func(sel int) { app.segSizes[1].Set(sel) }))...)
			})
		})
	})

	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Hover segments to trigger PulsoIcon, SF Symbol, and animated SVG leading icons.", func() {
		animSeg := ui.NewSignal(0)
		segmented.New(animSeg, []segmented.Item{
			{Label: "Pulso", LeadingIcon: icon.Pulso(icons.Bell())},
			{Label: "SF Wiggle", LeadingIcon: icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))},
			{Label: "SVG Spin", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))},
		}, append(app.segmentedOptions(), segmented.Name("Animated icon segmented"), segmented.OnSelect(animSeg.Set))...)
	})
}

func (app *demo) sidebarOptions() []sidebar.Option {
	opts := []sidebar.Option{sidebar.Feedback(app.feedbackPolicy), sidebar.Highlight(app.highlight)}
	if !app.softwareLens {
		return append(opts, sidebar.Skin(app.themeSkin))
	}
	switch app.skin.Peek() {
	case skinLiquid:
		return append(opts, sidebar.Liquid(true))
	case skinLens:
		return append(opts, sidebar.LiquidWith(app.sidebarLensFace))
	}
	return append(opts, sidebar.Solid(true))
}

// sidebarShowcase shows sidebar features in the selected skin: badges and
// externally controlled submenu open state, collapsed icon-only rail, and sizes.
func (app *demo) sidebarShowcase(c *ui.Context) {
	section(c, app.note(), "Sidebar layouts", "Compare the selection in a tree, an icon rail and a rounded list.", func() {
		app.highlightPicker(c)
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Gap(8), sty.Align(sty.Start)).Children(func() {
				items := []sidebar.Item{
					{Label: "Inbox", Leading: iconGrid, Badge: "3"},
					{Label: "Projects", Leading: iconCard, Open: app.sideSubOpen, Children: []sidebar.Item{
						{Label: "Website", Leading: iconField},
						{Label: "Mobile", Leading: iconTabs, Badge: "NEW"},
					}},
					{Label: "Archive", Leading: iconChart},
					{Label: "Trash", Leading: iconTrash, Disabled: true},
				}
				opts := append(app.sidebarOptions(), sidebar.MD, sidebar.Name("Full sidebar"))
				sidebar.NewSections(app.sideChoices[0], []sidebar.Section{
					{Title: "Workspace", Items: items},
				}, opts...).Style(sty.Width(196))
				app.button(c, "Toggle Projects", button.Outline, button.XS).OnClick(func() {
					app.sideSubOpen.Set(!app.sideSubOpen.Peek())
				})
			})

			ui.Column().Style(sty.Gap(7), sty.Align(sty.Start)).Children(func() {
				collapsedItems := []sidebar.Item{
					{Label: "Inbox", Leading: iconGrid},
					{Label: "Projects", Leading: iconCard},
					{Label: "Analytics", Leading: iconChart},
					{Label: "Settings", Leading: iconSettings},
				}
				opts := append(app.sidebarOptions(), sidebar.MD, sidebar.Collapsed(true), sidebar.Name("Collapsed sidebar"))
				sidebar.New(app.sideCollapsed, collapsedItems, opts...).Style(sty.Width(52))
				ui.Text("Collapsed").Style(sty.FontSize(12), sty.TextColor(app.note()))
			})

			ui.Column().Style(sty.Gap(7), sty.Align(sty.Start)).Children(func() {
				roundedItems := []sidebar.Item{
					{Label: "Inbox", Leading: iconGrid, Badge: "3"},
					{Label: "Projects", Leading: iconCard},
					{Label: "Analytics", Leading: iconChart},
					{Label: "Settings", Leading: iconSettings},
				}
				opts := append(app.sidebarOptions(), sidebar.MD, sidebar.Pill(false), sidebar.Name("Rounded sidebar"))
				sidebar.New(app.sideChoices[1], roundedItems, opts...).Style(sty.Width(176))
				ui.Text("Pill(false)").Style(sty.FontSize(12), sty.TextColor(app.note()))
			})
		})
	})

	section(c, app.note(), "Selection on glass", "Hold or drag an item to compare Flat and Glass selections side by side.", func() {
		cmpItems := []sidebar.Item{
			{Label: "Inbox", Leading: iconGrid, Badge: "3"},
			{Label: "Projects", Leading: iconCard},
			{Label: "Analytics", Leading: iconChart},
			{Label: "Settings", Leading: iconSettings},
		}
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Start)).Children(func() {
			for _, mode := range []struct {
				label string
				hl    sidebar.HighlightMode
			}{
				{"Flat", sidebar.Flat},
				{"Glass", sidebar.Glass},
			} {
				ui.Column().Style(sty.Gap(7), sty.Align(sty.Start)).Children(func() {
					sidebar.New(app.sideChoices[1], cmpItems,
						sidebar.MD,
						sidebar.Lens(true),
						sidebar.Highlight(mode.hl),
						sidebar.Feedback(app.feedbackPolicy),
						sidebar.Name("Sidebar "+mode.label),
					).Style(sty.Width(176))
					ui.Text(mode.label).Style(sty.FontSize(12), sty.TextColor(app.note()))
				})
			}
		})
	})

	section(c, app.note(), "Sizes", "SM (28), MD (32) and LG (36) DIP item heights.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			for i, size := range sidebar.Sizes {
				name := upper(size.String())
				ui.Column().Style(sty.Gap(7), sty.Align(sty.Start)).Children(func() {
					opts := append(app.sidebarOptions(), size, sidebar.Name(name+" sidebar"))
					sidebar.New(app.sideSizes[i], []sidebar.Item{
						{Label: "Overview", Leading: iconGrid},
						{Label: "Settings", Leading: iconSettings},
					}, opts...).Style(sty.Width(156))
					ui.Text(name).Style(sty.FontSize(12), sty.TextColor(app.note()))
				})
			}
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Hover sidebar rows to animate PulsoIcon, SF Symbol, and SVG leading icons.", func() {
		animSide := ui.NewSignal(0)
		sidebar.New(animSide, []sidebar.Item{
			{Label: "Inbox", LeadingIcon: icon.Pulso(icons.Mail())},
			{Label: "Favorites", LeadingIcon: icon.Pulso(icons.Heart(), pulsoicon.Solid(true))},
			{Label: "Alerts", LeadingIcon: icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))},
			{Label: "Settings", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))},
		}, append(app.sidebarOptions(), sidebar.MD, sidebar.Name("Animated icon sidebar"))...).Style(sty.Width(200))
	})
}

// sidebarSample is one rail of the showcase, with its caption beneath it. Its
// items differ from the gallery's navigation so that assistive technology can
// tell them apart.
func (app *demo) sidebarSample(c *ui.Context, name string, slot int, opts []sidebar.Option) {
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
	ui.Column().Style(sty.Gap(7), sty.Align(sty.Start)).Children(func() {
		sidebar.New(app.sideChoices[slot], items, opts...).Style(sty.Width(168))
		ui.Text(name).Style(sty.FontSize(12), sty.TextColor(app.note()))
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

func (app *demo) states(c *ui.Context) {
	section(c, app.note(), "States", "Disabled, loading with spinner, strong glass and link.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(8), sty.Align(sty.Center)).Children(func() {
			app.button(c, "Disabled", button.Primary, button.MD, button.Disabled(true))
			app.button(c, "Disabled", button.Outline, button.MD, button.Disabled(true))
			app.button(c, "Save", button.Primary, button.MD, button.Loading(true), button.LoadingLabel("Saving…"))
			app.button(c, "", button.Icon, button.Outline, button.Loading(true), button.Name("Loading icon"))
			app.button(c, "Strong glass", button.Glass, button.MD, button.Strong(true))
			app.button(c, "Read the docs", button.Link, button.MD, button.Trailing(iconChevron))
			ui.Spacer()
			ui.Text("Tab to see the focus ring").Style(sty.FontSize(12), sty.TextColor(app.note()))
		})
	})
}

func (app *demo) pressExample(c *ui.Context) {
	section(c, app.note(), "Press feedback", "Hold either button to compare the default press growth with a 3% shrink.", func() {
		ui.Row().Style(sty.Gap(8)).Children(func() {
			app.button(c, "Default press", button.Primary)
			app.button(c, "Press scale 97%", button.Primary, button.PressScale(0.97))
		})
	})
}

func (app *demo) live(c *ui.Context) {
	ui.Box().Style(sty.Height(1), sty.Width(sty.Fill), sty.Background(sty.Palette.Border))
	ui.Row().Style(sty.Align(sty.Center), sty.Gap(10)).Children(func() {
		button.New(func() string { return fmt.Sprintf("Clicked %d times", app.clicks.Get()) }, app.buttonOptions(button.Primary, button.MD, button.Leading(iconPlus))...).OnClick(func() {
			app.clicks.Set(app.clicks.Peek() + 1)
		})
		app.button(c, "Reset", button.Ghost, button.MD, button.Disabled(func() bool { return app.clicks.Get() == 0 })).OnClick(func() {
			app.clicks.Set(0)
		})
		ui.Spacer()
		ui.Text("goglass · MIT").Style(sty.FontSize(12), sty.TextColor(app.note()))
	})
}

// section builds a titled group of controls.
func section(c *ui.Context, noteColor sty.Color, title, note string, body func()) {
	ui.Column().Style(sty.Gap(10)).Children(func() {
		ui.Row().Style(sty.Align(sty.Center), sty.Gap(10)).Children(func() {
			ui.Text(title).Style(sty.FontSize(12), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
			ui.Text(note).Style(sty.FontSize(12), sty.TextColor(noteColor), sty.SingleLine(true))
		})
		body()
	})
}

// note is the color of the small hints: the theme's muted text, but firmer over
// a photograph, where a pale grey would sink into it.
func (app *demo) note() sty.Color {
	if app.backdrop.Peek() == backdropPhoto {
		return photoNote
	}
	return sty.Palette.TextMuted
}

// modules shows the module navigator: the glass spines with their names set
// down their edges, the one open showing its module, in the face the mode bar
// chose.
func (app *demo) modules(c *ui.Context) {
	opts := []navigator.Option{navigator.Name("Module navigator"), navigator.Skin(app.themeSkin)}
	body := func(note string, stats ...string) func() {
		return func() {
			ui.Column().Style(sty.Gap(10)).Children(func() {
				ui.Text(note).Style(sty.FontSize(14), sty.TextColor(sty.Palette.TextMuted))
				ui.Row().Style(sty.Wrap(true), sty.Gap(8)).Children(func() {
					for _, s := range stats {
						ui.Column().Style(sty.Padding(8, 12), sty.Radius(8), sty.Background(sty.Palette.SurfaceHover)).Children(func() {
							ui.Text(s).Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.Text), sty.SingleLine(true))
						})
					}
				})
			})
		}
	}
	section(c, app.note(), "Navigator",
		"Modules stand as glass spines, their names set vertically; a click folds one and opens another, the panes trading their widths.",
		func() {
			navigator.New(app.module, []navigator.Item{
				{Label: "Overview", Icon: iconGrid, Body: body("Deployments, services and their health.",
					"12 services", "98.9% uptime", "3 deploys")},
				{Label: "Reports", Icon: iconChart, Body: body("The week's numbers, gathered.",
					"24 builds", "6 hours saved")},
				{Label: "Settings", Icon: iconSettings, Body: body("Who may ship, and where it ships to.",
					"4 members", "2 environments")},
				{Label: "Audit", Icon: iconCard, Body: body("Every change, and who made it.",
					"128 events")},
				{Label: "Help", Icon: iconPlus, Body: body("Ask us anything about the channel.")},
			}, opts...).Style(sty.Height(340))
		})

	section(c, app.note(), "Compact & lazy", "Small(true), Lazy(true) and custom Height(240) skip building closed module bodies.", func() {
		compact := append([]navigator.Option{
			navigator.Name("Compact navigator"),
			navigator.Small(true),
			navigator.Lazy(true),
			navigator.Height(240),
		}, opts[1:]...)
		navigator.New(app.moduleSmall, []navigator.Item{
			{Label: "Build", Icon: iconGrid, Body: body("Incremental builds run on push.", "12s avg")},
			{Label: "Tests", Icon: iconChart, Body: body("All suites green across platforms.", "148 passed")},
			{Label: "Deploy", Icon: iconSettings, Body: body("Zero-downtime rolling releases.", "v1.4.2")},
		}, compact...)
	})

	// The same navigator with more modules than the row holds: the spines lie
	// down in a deck, each keeping the icon and the first glyph of its name.
	section(c, app.note(), "Navigator, stacked",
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
			navigator.New(app.deck, items, stacked...).Style(sty.Height(300))
		})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Navigator spines accept icon.Pulso, icon.SF, and animated icon.SVG via Item.IconSpec.", func() {
		animNav := ui.NewSignal(0)
		navItems := []navigator.Item{
			{Label: "Inbox", IconSpec: icon.Pulso(icons.Mail()), Body: body("PulsoIcon micro-animation on spine hover.", "Mail", "Unread")},
			{Label: "Alerts", IconSpec: icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true)), Body: body("SF Symbol Wiggle on hover.", "Critical", "Digest")},
			{Label: "Settings", IconSpec: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true)), Body: body("Animated SVG rotation on hover.", "General", "Sync")},
		}
		navigator.New(animNav, navItems, append([]navigator.Option{navigator.Name("Animated icon modules")}, opts[1:]...)...).Style(sty.Height(220))
	})
}

func (app *demo) drawerFace() drawer.Option {
	return drawer.Skin(app.themeSkin)
}

func (app *demo) commandFace() command.Option {
	return command.Skin(app.themeSkin)
}

func (app *demo) stepperFace() stepper.Option {
	return stepper.Skin(app.themeSkin)
}

func (app *demo) stepsFace() steps.Option {
	return steps.Skin(app.themeSkin)
}

func (app *demo) routeFace() route.Option {
	return route.Skin(app.themeSkin)
}

func (app *demo) tableFace() table.Option {
	return table.Skin(app.themeSkin)
}

func (app *demo) listboxFace() listbox.Option {
	return listbox.Skin(app.themeSkin)
}

func (app *demo) emptyFace() empty.Option {
	return empty.Skin(app.themeSkin)
}

func (app *demo) paginationFace() pagination.Option {
	return pagination.Skin(app.themeSkin)
}

func (app *demo) lineChartFace() linechart.Option {
	return linechart.Skin(app.themeSkin)
}

func (app *demo) barChartFace() barchart.Option {
	return barchart.Skin(app.themeSkin)
}

func (app *demo) pieChartFace() piechart.Option {
	return piechart.Skin(app.themeSkin)
}

func (app *demo) gaugeFace() gauge.Option {
	return gauge.Skin(app.themeSkin)
}

func (app *demo) drawers(c *ui.Context) {
	section(c, app.note(), "Slide-over drawers", "Right inspector and left navigation sheets wearing the selected skin.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(10), sty.Align(sty.Center)).Children(func() {
			app.button(c, "Open right drawer", button.Primary, button.MD, button.Leading(iconDrawer)).OnClick(func() {
				app.drawerRightOpen.Set(true)
			})
			app.button(c, "Open left drawer", button.Outline, button.MD).OnClick(func() {
				app.drawerLeftOpen.Set(true)
			})
		})
	})

	drawer.New(app.drawerRightOpen,
		drawer.Right,
		drawer.Width(380),
		drawer.Title("Layer Inspector"),
		drawer.Description("Adjust surface refraction and edge highlights."),
		app.drawerFace(),
		drawer.Content(func() {
			ui.Text("Opacity").Style(sty.FontSize(12.5), sty.FontWeight(600), sty.TextColor(sty.Palette.TextMuted))
			stepper.New(app.stepperOpacity, 0, 1, stepper.Step(0.1), stepper.Format(func(v float64) string {
				return fmt.Sprintf("%.0f%%", v*100)
			}), app.stepperFace())
			separator.New(separator.Skin(app.themeSkin))
			ui.Text("Notes").Style(sty.FontSize(12.5), sty.FontWeight(600), sty.TextColor(sty.Palette.TextMuted))
			textarea.New(app.promptText, textarea.Rows(3)).Style(sty.Width(sty.Fill))
		}),
		drawer.Footer(func() {
			app.button(c, "Cancel", button.Ghost, button.SM).OnClick(func() {
				app.drawerRightOpen.Set(false)
			})
			app.button(c, "Apply", button.Primary, button.SM).OnClick(func() {
				app.drawerRightOpen.Set(false)
			})
		}),
	)

	drawer.New(app.drawerLeftOpen,
		drawer.Left,
		drawer.Width(300),
		drawer.Title("Workspace"),
		drawer.Description("Quick links and recent branches."),
		app.drawerFace(),
		drawer.Content(func() {
			for _, label := range []string{"main", "feat/glass-components", "release/v0.4", "docs/tokens"} {
				ui.Row().Style(sty.Padding(8, 10), sty.Radius(8), sty.Background(sty.Palette.SurfaceHover.Alpha(0.5))).Children(func() {
					ui.Text(label).Style(sty.FontSize(13), sty.TextColor(sty.Palette.Text))
				})
			}
		}),
	)
}

func (app *demo) commands(c *ui.Context) {
	section(c, app.note(), "Command palette", "Launch the ⌘K glass modal to search and run actions.", func() {
		app.highlightPicker(c)
		ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
			app.button(c, "Open command palette", button.Primary, button.MD, button.Leading(iconCommand)).OnClick(func() {
				app.cmdOpen.Set(true)
			})
			ui.DynamicOn(app.cmdLast.Get, func(_ string) {
				if app.cmdLast.Peek() != "" {
					badge.New("Last: "+app.cmdLast.Peek(), badge.Primary, badge.Dot(true))
				}

			})
		})
	})

	items := []command.Item{
		{Group: "Navigation", Label: "Go to Overview", LeadingIcon: icon.Pulso(icons.Compass()), Shortcut: "⌘1", OnSelect: func() { app.cmdLast.Set("Go to Overview"); app.page.Set(pageOverview) }},
		{Group: "Navigation", Label: "Go to Buttons", LeadingIcon: icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe)), Shortcut: "⌘2", OnSelect: func() { app.cmdLast.Set("Go to Buttons"); app.page.Set(pageButtons) }},
		{Group: "Appearance", Label: "Light appearance", Description: "Switch gallery theme to Light", LeadingIcon: icon.Pulso(icons.Sun()), Shortcut: "⌘L", OnSelect: func() { app.cmdLast.Set("Light appearance"); app.appearance.Set(appearanceLight) }},
		{Group: "Appearance", Label: "Dark appearance", Description: "Switch gallery theme to Dark", LeadingIcon: icon.SF("moon.fill").With(icon.Animate(icon.EffectBounce), icon.OnHover(true)), Shortcut: "⌘D", OnSelect: func() { app.cmdLast.Set("Dark appearance"); app.appearance.Set(appearanceDark) }},
		{Group: "Glass", Label: "Switch to Lens", Description: "Enable Liquid Glass refraction", LeadingIcon: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true)), Shortcut: "⌘3", OnSelect: func() { app.cmdLast.Set("Switch to Lens"); app.skin.Set(skinLens) }},
		{Group: "Actions", Label: "Clear cache", Description: "Disabled in demo mode", Disabled: true},
	}

	command.New(app.cmdOpen, items,
		command.Placeholder("Search commands, pages or themes…"),
		app.commandFace(), command.Highlight(app.highlight),
	)
}

func (app *demo) steppers(c *ui.Context) {
	faceOpt := app.stepperFace()
	feedbackOpt := stepper.Feedback(app.feedbackPolicy)
	section(c, app.note(), "Sizes", "Small, medium and large numeric steppers.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Center)).Children(func() {
			stepper.New(app.stepperQty, 1, 20, stepper.SM, faceOpt, feedbackOpt)
			stepper.New(app.stepperQty, 1, 20, stepper.MD, faceOpt, feedbackOpt)
			stepper.New(app.stepperQty, 1, 20, stepper.LG, faceOpt, feedbackOpt)
		})
	})

	section(c, app.note(), "Steps, formatting & states", "Decimal steps with custom percentage/zoom formatting and disabled state.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Center)).Children(func() {
			ui.Column().Style(sty.Gap(6)).Children(func() {
				ui.Text("Zoom (step 0.25)").Style(sty.FontSize(12), sty.TextColor(app.note()))
				stepper.New(app.stepperZoom, 0.5, 3.0, stepper.Step(0.25), stepper.Format(func(v float64) string {
					return fmt.Sprintf("%.0f%%", v*100)
				}), faceOpt, feedbackOpt)
			})
			ui.Column().Style(sty.Gap(6)).Children(func() {
				ui.Text("Opacity (step 0.1)").Style(sty.FontSize(12), sty.TextColor(app.note()))
				stepper.New(app.stepperOpacity, 0, 1, stepper.Step(0.1), faceOpt, feedbackOpt)
			})
			ui.Column().Style(sty.Gap(6)).Children(func() {
				ui.Text("Disabled").Style(sty.FontSize(12), sty.TextColor(app.note()))
				locked := 5.0
				stepper.New(ui.NewSignal(locked), 0, 10, stepper.Disabled(true), faceOpt, feedbackOpt)
			})
		})
	})

	section(c, app.note(), "Glass bridges", "Adjust the gap and merge radius. Set merge to zero to separate the controls.", func() {
		gap, merge := ui.NewSignal(5.0), ui.NewSignal(14.0)
		dips := func(v float64) string { return fmt.Sprintf("%g DIP", v) }
		ui.Row().Style(sty.Width(sty.Fill), sty.Wrap(true), sty.Align(sty.Center), sty.Gap(24)).Children(func() {
			ui.Column().Style(sty.Width(200), sty.Align(sty.Center)).Children(func() {
				stepper.New(app.stepperQty, 1, 20, stepper.LG, faceOpt, feedbackOpt, stepper.Label("Bridge preview"), stepper.Gap(gap), stepper.Merge(merge))
			})
			ui.Row().Style(sty.MinWidth(280), sty.Grow(1), sty.Gap(20)).Children(func() {
				app.popupSliderRow(c, "Gap", gap, 0, 16, .5, dips)
				app.popupSliderRow(c, "Merge", merge, 0, 32, 1, dips)
			})
		})
	})
	section(c, app.note(), "Custom parts", "Change the readout, emphasize an action or use the theme corner radius.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Center)).Children(func() {
			stepper.New(app.stepperQty, 1, 20, faceOpt, feedbackOpt, stepper.Label("Copies"),
				stepper.Decrease(stepper.Part{Label: "Remove a copy"}),
				stepper.Readout(stepper.Part{
					Style: []sty.Attr{sty.MinWidth(94), sty.Gap(5)},
					Content: func(state stepper.State) {
						ui.Text(state.Text)
						ui.Text(func() string {
							if state.Value() == 1 {
								return "copy"
							}
							return "copies"
						}).Style(sty.FontSize(12), sty.TextColor(app.note()))
					},
				}),
				stepper.Increase(stepper.Part{
					Label:    "Add a copy",
					TintFunc: func() sty.Color { return theme.Resolve(c).Progress },
					Style:    []sty.Attr{sty.TextColor(sty.RGB(255, 255, 255))},
				}),
			)
			stepper.New(app.stepperQty, 1, 20, faceOpt, feedbackOpt, stepper.Pill(false), stepper.GroupBlend(false), stepper.Gap(4))
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Hover the decrease/increase buttons to animate custom SF Symbol and SVG specs via stepper.IconSpecs.", func() {
		animQty := ui.NewSignal(3.0)
		stepper.New(animQty, 1, 20, faceOpt, feedbackOpt, stepper.Label("Animated icon stepper"),
			stepper.IconSpecs(
				icon.SF("minus").With(icon.Animate(icon.EffectBounce), icon.OnHover(true)),
				icon.SF("plus").With(icon.Animate(icon.EffectRotate), icon.OnHover(true)),
			),
		)
	})
}

func (app *demo) stepsPage(c *ui.Context) {
	faceOpt := app.stepsFace()
	cities := []dropdown.Item{
		{Label: "San Francisco"},
		{Label: "New York"},
		{Label: "London"},
		{Label: "Tokyo"},
		{Label: "Singapore"},
	}

	section(c, app.note(), "Interactive Callout Wizard", "Click any step or press Continue — the glass callout pointer glides smoothly to the active step.", func() {
		items := []steps.Item{
			{
				Title: "Profile Info",
				Content: func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Gap(12)).Children(func() {
						ui.Text("Full Name").Style(sty.FontSize(13), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
						input.New(app.stepsName, input.Placeholder("Enter your name"))
						button.New("Continue", button.Primary, button.MD).Style(sty.Width(sty.Fill), sty.Radius(999)).OnClick(func() {
							app.stepsActive.Set(1)
						})
					})
				},
			},
			{
				Title: "Experience",
				Content: func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Gap(12)).Children(func() {
						ui.Text("Current Role").Style(sty.FontSize(13), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
						input.New(app.stepsRole, input.Placeholder("e.g. Product Engineer"))
						ui.Row().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
							button.New("Back", button.Outline, button.MD).Style(sty.Grow(1), sty.Radius(999)).OnClick(func() {
								app.stepsActive.Set(0)
							})
							button.New("Continue", button.Primary, button.MD).Style(sty.Grow(2), sty.Radius(999)).OnClick(func() {
								app.stepsActive.Set(2)
							})
						})
					})
				},
			},
			{
				Title: "Preferences",
				Content: func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Gap(14)).Children(func() {
						ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
							ui.Text("Job Types").Style(sty.FontSize(13), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
							ui.Row().Style(sty.Gap(22), sty.Align(sty.Center)).Children(func() {
								ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
									toggle.New(app.stepsFullTime, toggle.Label("Full-time"))
									ui.Text("Full-time").Style(sty.FontSize(13), sty.TextColor(sty.Palette.Text))
								})
								ui.Row().Style(sty.Gap(8), sty.Align(sty.Center)).Children(func() {
									toggle.New(app.stepsRemote, toggle.Label("Remote"))
									ui.Text("Remote").Style(sty.FontSize(13), sty.TextColor(sty.Palette.Text))
								})
							})
						})
						ui.Column().Style(sty.Width(sty.Fill), sty.Gap(8)).Children(func() {
							ui.Text("Preferred Location").Style(sty.FontSize(13), sty.FontWeight(500), sty.TextColor(sty.Palette.Text))
							dropdown.New(app.stepsCity, cities, dropdown.Placeholder("Select City")).Style(sty.Width(sty.Fill))
						})
						button.New("Continue", button.Primary, button.MD).Style(sty.Width(sty.Fill), sty.Radius(999)).OnClick(func() {
							app.stepsActive.Set(3)
						})
					})
				},
			},
			{
				Title: "Finish",
				Content: func() {
					cityLabel := "Any location"
					if app.stepsCity.Peek() >= 0 && app.stepsCity.Peek() < len(cities) {
						cityLabel = cities[app.stepsCity.Peek()].Label
					}
					ui.Column().Style(sty.Width(sty.Fill), sty.Gap(12)).Children(func() {
						ui.Text("Ready to submit").Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
						ui.Text(func() string {
							return fmt.Sprintf("%s · %s · %s", app.stepsName.Get(), app.stepsRole.Get(), cityLabel)
						}).Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
						button.New("Restart Wizard", button.Outline, button.MD).Style(sty.Width(sty.Fill), sty.Radius(999)).OnClick(func() {
							app.stepsActive.Set(0)
						})
					})
				},
			},
		}

		ui.Column().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Padding(8, 0)).Children(func() {
			steps.New(app.stepsActive, items,
				steps.Clickable(true),
				steps.CardWidth(360),
				steps.CardPadding(20),
				steps.Label("Onboarding wizard"),
				faceOpt,
			).Style(sty.MaxWidth(580))
		})
	})

	section(c, app.note(), "Liquid Popup Mode", "Card stays hidden by default; click any step circle to morph open a Liquid Glass popup card beneath it.", func() {
		popupItems := []steps.Item{
			{
				Title: "Account",
				Icon:  iconAvatar,
				Content: func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
						ui.Text("Account Setup").Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
						ui.Text("Verify your handle and workspace credentials.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
						button.New("Next Step", button.Primary, button.SM).Style(sty.Width(sty.Fill), sty.Radius(999)).OnClick(func() {
							app.stepsPopupStep.Set(1)
						})
					})
				},
			},
			{
				Title: "Preferences",
				Icon:  iconSparkle,
				Content: func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
						ui.Text("Preferences").Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
						ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
							toggle.New(app.stepsRemote, toggle.Label("Remote"))
							ui.Text("Enable remote sync").Style(sty.FontSize(13), sty.TextColor(sty.Palette.Text))
						})
						button.New("Continue", button.Primary, button.SM).Style(sty.Width(sty.Fill), sty.Radius(999)).OnClick(func() {
							app.stepsPopupStep.Set(2)
						})
					})
				},
			},
			{
				Title: "Launch",
				Label: "GO",
				Content: func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
						ui.Text("Ready to Launch").Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
						ui.Text("All checks passed. Click outside or press Esc to re-merge.").Style(sty.FontSize(12.5), sty.TextColor(sty.Palette.TextMuted))
					})
				},
			},
		}

		ui.Column().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Padding(8, 0)).Children(func() {
			steps.New(app.stepsPopupStep, popupItems,
				steps.CardPopup,
				steps.CardWidth(300),
				steps.CardPadding(18),
				steps.Label("Popup wizard"),
				faceOpt,
			).Style(sty.MaxWidth(520))
		})
	})

	section(c, app.note(), "Sizes & States", "Small, medium and large tracks, custom tints and error status overrides.", func() {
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

		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(24)).Children(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(6)).Children(func() {
				ui.Text("Small (SM)").Style(sty.FontSize(12), sty.TextColor(app.note()))
				steps.New(app.stepsSizeStep, simple, steps.SM, steps.Clickable(true), faceOpt).Style(sty.MaxWidth(540))
			})
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(6)).Children(func() {
				ui.Text("Large (LG) · Custom emerald tint").Style(sty.FontSize(12), sty.TextColor(app.note()))
				steps.New(app.stepsSizeStep, simple, steps.LG, steps.Clickable(true),
					steps.Tint(sty.Oklch(0.62, 0.16, 155)), faceOpt).Style(sty.MaxWidth(540))
			})
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(6)).Children(func() {
				ui.Text("Error status override").Style(sty.FontSize(12), sty.TextColor(app.note()))
				steps.New(ui.NewSignal(errStep), errItems, steps.MD, faceOpt).Style(sty.MaxWidth(540))
			})
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Customize step badges with animated SF Symbol, PulsoIcon, and SVG specs.", func() {
		animStep := ui.NewSignal(1)
		steps.New(animStep, []steps.Item{
			{Title: "Saved", Description: "PulsoIcon Check", CompletedIconSpec: icon.Pulso(icons.Check())},
			{Title: "Syncing", Description: "SF Symbol Breathe", IconSpec: icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))},
			{Title: "Deploy", Description: "SVG Spin", IconSpec: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate))},
		}, steps.MD, steps.Clickable(true), faceOpt).Style(sty.MaxWidth(540))
	})
}

func (app *demo) routePage(c *ui.Context) {
	faceOpt := app.routeFace()

	section(c, app.note(), "Interactive Route Chain", "Active flowing pulse connectors, selectable hops, hop indices and semantic latency badges.", func() {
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
				BadgeTint: sty.Oklch(0.55, 0.16, 150),
				Kind:      route.KindHop,
				Status:    route.StatusActive,
				Tooltip:   "Hong Kong IPLC ingress node",
			},
			{
				ID:        "exit",
				Title:     "Tokyo Exit",
				Subtitle:  "Shadowsocks",
				Badge:     "48 ms",
				BadgeTint: sty.Oklch(0.55, 0.16, 150),
				Kind:      route.KindTerminal,
				Status:    route.StatusActive,
				Tooltip:   "Tokyo landing node",
			},
		}
		edges := []route.Edge{
			{Label: "TLS", Status: route.StatusActive},
			{Label: "IPLC", Status: route.StatusActive},
		}
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
			route.New(nodes,
				route.Direction(route.Auto),
				route.Edges(edges),
				route.ShowIndex(true),
				route.Animated(true),
				route.Selected(app.routeSelected),
				route.OnSelect(func(idx int) { app.routeSelected.Set(idx) }),
				route.Name("Proxy Chain"),
				faceOpt,
			)
			if app.routeSelected.Peek() >= 0 && app.routeSelected.Peek() < len(nodes) {
				ui.Text(func() string {
					return fmt.Sprintf("Selected hop: %s (%s)", nodes[app.routeSelected.Get()].Title, nodes[app.routeSelected.Get()].Subtitle)
				}).Style(sty.FontSize(12), sty.TextColor(app.note()))
			}
		})
	})

	section(c, app.note(), "Collapsed Multi-Hop Chain", "MaxVisible collapses middle hops into a clickable +K capsule with smooth expand/collapse animation.", func() {
		longNodes := []route.Node{
			{ID: "c0", Title: "Client", Subtitle: "iOS", Kind: route.KindOrigin, Status: route.StatusActive},
			{ID: "c1", Title: "Edge PoP", Subtitle: "SG", Kind: route.KindHop, Status: route.StatusActive},
			{ID: "c2", Title: "Auth Proxy", Subtitle: "mTLS", Kind: route.KindHop, Status: route.StatusWarning},
			{ID: "c3", Title: "Mesh Relay", Subtitle: "gRPC", Kind: route.KindHop, Status: route.StatusActive},
			{ID: "c4", Title: "Origin API", Subtitle: "us-west", Badge: "92 ms", Kind: route.KindTerminal, Status: route.StatusActive},
		}
		maxVis := ui.NewSignal(2)
		ui.Watch(app.routeExpanded.Get, func(expanded, _ bool) {
			if expanded {
				maxVis.Set(0)
			} else {
				maxVis.Set(2)
			}
		})
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
			route.New(longNodes,
				route.SM,
				route.MaxVisible(maxVis),
				route.OnExpand(func() { app.routeExpanded.Set(true) }),
				route.Animated(true),
				route.Name("Request Trace"),
				faceOpt,
			)
			toggleLabel := func() string {
				if app.routeExpanded.Get() {
					return "Collapse Middle Hops"
				}
				return "Expand All Hops"
			}
			button.New(toggleLabel, button.Outline, button.SM, button.OnClick(func() {
				app.routeExpanded.Set(!app.routeExpanded.Peek())
			}))
		})
	})

	section(c, app.note(), "Vertical Pipeline & Fault States", "Vertical orientation for narrow containers with Pending, Warning and Error edges.", func() {
		pipeNodes := []route.Node{
			{ID: "p0", Title: "Commit", Subtitle: "main @ 9b9be78", Kind: route.KindOrigin, Status: route.StatusActive},
			{ID: "p1", Title: "Build & Test", Subtitle: "go test ./...", Badge: "running", Kind: route.KindHop, Status: route.StatusPending},
			{ID: "p2", Title: "Canary Rollout", Subtitle: "10% traffic", Badge: "degraded", BadgeTint: sty.Oklch(0.62, 0.16, 75), Kind: route.KindHop, Status: route.StatusWarning},
			{ID: "p3", Title: "Production", Subtitle: "timeout", Badge: "failed", BadgeTint: galleryDanger, Kind: route.KindTerminal, Status: route.StatusError},
		}
		pipeEdges := []route.Edge{
			{Label: "trigger", Status: route.StatusActive},
			{Label: "probe", Status: route.StatusPending},
			{Label: "blocked", Status: route.StatusError, Dashed: true},
		}
		route.New(pipeNodes,
			route.Direction(route.Vertical),
			route.Edges(pipeEdges),
			route.ShowIndex(true),
			route.MaxNodeWidth(380),
			route.Name("Release Pipeline"),
			faceOpt,
		)
	})
}

func (app *demo) tables(c *ui.Context) {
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
	if len(app.tableChecked.Peek()) != len(catalog) {
		app.tableChecked.Set(make([]bool, len(catalog)))
	}

	ordered := make([]svcRow, len(app.tableOrder))
	for i, idx := range app.tableOrder {
		ordered[i] = catalog[idx]
	}

	cols := []table.Column{
		{Title: "Service", Width: 170, MinWidth: 110, Sortable: true},
		{Title: "Region", Width: 130, MinWidth: 90, Sortable: true},
		{Title: "Status", Width: 120, MinWidth: 90, Render: func(row int) {
			st := catalog[app.tableOrder[row]].status
			v := badge.Success
			switch st {
			case "Degraded":
				v = badge.Warning
			case "Maintenance":
				v = badge.Secondary
			}
			badge.New(st, append(app.badgeOptions(), v, badge.SM, badge.Dot(true))...)
		}},
		{Title: "Latency", Width: 96, MinWidth: 72, Align: sty.End, Sortable: true},
	}

	rows := make([]table.Row, len(ordered))
	for i, s := range ordered {
		item := s
		rows[i] = table.Row{
			ID:       item.id,
			Cells:    []string{item.name, item.region, item.status, item.latency},
			Disabled: item.disabled,
			Expand: func() {

				ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Align(sty.Center)).Children(func() {
					ui.Text("Endpoint: "+item.endpoint).Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
					ui.Text("Version: "+item.version).Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
				})
			},
		}
	}

	checkedCount := func() string {
		checkedCount := 0
		for _, v := range app.tableChecked.Get() {
			if v {
				checkedCount++
			}
		}

		return fmt.Sprintf("%d checked", checkedCount)
	}

	section(c, app.note(), "Interactive data table", "Drag a grip to reorder rows or a divider to resize columns.", func() {
		ui.Column().Style(sty.Gap(10), sty.Width(sty.Fill)).Children(func() {
			ui.Row().Style(sty.Wrap(true), sty.Gap(10), sty.Align(sty.Center)).Children(func() {
				app.field(c, app.tableFilter,
					input.Placeholder("Filter services or regions…"),
					input.Name("Filter table"),
					input.Leading(iconPointer),
					input.Clearable(true),
					input.Pill(true),
					input.SM,
				).Style(sty.Width(240))
				ui.Text(checkedCount).Style(sty.FontSize(12), sty.TextColor(app.note()))
				app.highlightPicker(c)
			})
			var grid table.Table
			grid = table.New(cols, rows,
				table.Selected(app.tableRow),
				table.Highlight(app.highlight),
				table.Checked(app.tableChecked),
				table.SortBy(app.tableSortCol, app.tableSortAsc),
				table.OnSort(func(col int, asc bool) {
					oldOrder := slices.Clone(app.tableOrder)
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

					next := make([]table.Row, len(rows))
					checked := make([]bool, len(rows))
					selected := app.tableRow.Peek()
					for to, id := range app.tableOrder {
						from := slices.Index(oldOrder, id)
						next[to] = rows[from]
						checked[to] = app.tableChecked.Peek()[from]
						if selected == from {
							app.tableRow.Set(to)
						}
					}
					rows = next
					app.tableChecked.Set(checked)
					grid.SetRows(rows)
				}),
				table.Reorderable(true),
				table.OnReorder(func(from, to int) {
					table.Reorder(app.tableOrder, from, to)
					table.Reorder(rows, from, to)
					checked := slices.Clone(app.tableChecked.Peek())
					table.Reorder(checked, from, to)
					app.tableChecked.Set(checked)
					selected := app.tableRow.Peek()
					switch {
					case selected == from:
						app.tableRow.Set(to)
					case from < selected && selected <= to:
						app.tableRow.Set(selected - 1)
					case to <= selected && selected < from:
						app.tableRow.Set(selected + 1)
					}
					app.tableSortCol.Set(-1)
				}),
				table.Resizable(true),
				table.Filter(app.tableFilter),
				table.MaxHeight(260),
				table.Striped(true),
				faceOpt,
			)
		})
	})

	section(c, app.note(), "Compact & empty", "Compact row density and built-in empty fallback.", func() {
		table.New(cols[:3], nil,
			table.Small(true),
			table.EmptyText("No matching clusters in this region"),
			faceOpt,
		)
	})
}

func (app *demo) listboxPage(c *ui.Context) {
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
			var mc sty.Color
			if ms < 358 {
				mc = fastRegion
			} else if ms >= 370 {
				mc = slowRegion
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

	liveItems := ui.NewSignalFunc(items, func(_, _ []listbox.Item) bool { return false })
	liveCols := ui.NewSignal(0) // 0=Auto, 2, 3
	nextInserted := 1

	section(c, app.note(), "Compact multi-column node grid", "Noise-free unselected rows with iOS-style spring reflow on insert, delete, filter, and column resize.", func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(12)).Children(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Gap(10), sty.Align(sty.Center), sty.Wrap(true)).Children(func() {
				app.field(c, app.listboxFilter,
					input.SM,
					input.Placeholder("Filter nodes or latency…"),
					input.Name("Filter nodes"),
					input.Clearable(true),
					input.Pill(true),
				).Style(sty.Width(190))
				tabOpts := append([]tabs.Option{tabs.SM}, app.baseTabOptions()...)
				tabs.New(app.listboxSize, []tabs.Item{
					{Label: "SM"}, {Label: "MD"}, {Label: "LG"},
				}, tabOpts...)
				app.highlightPicker(c)
				app.button(c, "+ Insert", button.Secondary, button.SM, button.OnClick(func() {
					cur := liveItems.Peek()
					id := fmt.Sprintf("NEW-%02d", nextInserted)
					nextInserted++
					item := listbox.Item{
						ID:        id,
						Label:     fmt.Sprintf("Edge %s", id),
						Badge:     "NEW",
						Meta:      "24 ms",
						MetaColor: fastRegion,
					}
					next := make([]listbox.Item, 0, len(cur)+1)
					next = append(next, item)
					next = append(next, cur...)
					liveItems.Set(next)
				}))
				app.button(c, "− Remove", button.Ghost, button.SM, button.OnClick(func() {
					cur := liveItems.Peek()
					if len(cur) > 1 {
						liveItems.Set(cur[1:])
					}
				}))
				button.New(func() string {
					switch liveCols.Get() {
					case 2:
						return "Cols: 2"
					case 3:
						return "Cols: 3"
					default:
						return "Cols: Auto"
					}
				}, app.buttonOptions(button.Ghost, button.SM, button.OnClick(func() {
					switch liveCols.Peek() {
					case 0:
						liveCols.Set(2)
					case 2:
						liveCols.Set(3)
					default:
						liveCols.Set(0)
					}
				}))...)
			})

			ui.DynamicOn(app.listboxSize.Get, func(_ int) {
				sz := listbox.MD
				switch app.listboxSize.Peek() {
				case 0:
					sz = listbox.SM
				case 2:
					sz = listbox.LG
				}

				listbox.New(app.listboxSel, nil,
					listbox.Items(liveItems),
					listbox.Columns(liveCols),
					listbox.SelectionHighlight(app.highlight),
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
	})

	section(c, app.note(), "Pill & custom slots (badges + favorite)", "Full-pill selection with Trailing badges and interactive star favorite buttons that toggle independently of row selection.", func() {
		if app.listboxFavs == nil {
			app.listboxFavs = map[string]bool{}
		}
		mini := make([]listbox.Item, 6)
		copy(mini, items[:6])
		favCount := ui.NewSignal(len(app.listboxFavs))
		for i := range mini {
			id := mini[i].ID
			label := mini[i].Label
			isFav := ui.NewSignal(app.listboxFavs[id])
			idx := i
			mini[i].Trailing = func() {

				switch idx {
				case 0:
					badge.New("IPLC", append(app.badgeOptions(), badge.SM, badge.Success)...)
				case 1:
					badge.New("2x", append(app.badgeOptions(), badge.SM, badge.Warning)...)
				}
				ui.DynamicOn(isFav.Get, func(active bool) {
					icon := iconStarOutline
					tip := "Add to favorites"
					starColor := sty.Palette.TextMuted
					if active {
						icon = iconStarFilled
						tip = "Remove from favorites"
						starColor = slowRegion
					}
					favBtn := button.New("",
						button.Ghost,
						button.IconXS,
						button.Circle(true),
						button.Leading(icon),
						button.IconSize(13),
						button.Name("Favorite "+label),
						button.Tooltip(tip),
					).Style(sty.TextColor(starColor))
					favBtn.OnClick(func() {
						if app.listboxFavs[id] {
							delete(app.listboxFavs, id)
						} else {
							app.listboxFavs[id] = true
						}
						isFav.Set(!active)
						favCount.Set(len(app.listboxFavs))
					})

				})
			}
		}
		quickPick := ui.NewSignal(0)
		ui.Watch(app.listboxSel.Get, func(_, _ int) {
			miniSel := min(app.listboxSel.Peek(), len(mini)-1)
			if miniSel < 0 {
				miniSel = 0
			}

			quickPick.Set(miniSel)
		})
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(8)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("Favorites: %d", favCount.Get()) }).Style(sty.FontSize(12), sty.TextColor(app.note()))
			listbox.New(quickPick, mini,
				listbox.SelectionHighlight(app.highlight),
				faceOpt,
				listbox.MD,
				listbox.Columns(2),
				listbox.Pill(true),
				listbox.Name("Quick picks"),
				listbox.OnSelect(func(i int) { app.listboxSel.Set(i) }),
			).Style(sty.MaxWidth(580))
		})
	})

	section(c, app.note(), "PhotoCard grid with sticky section headers", "Frameless listbox with sticky pill headers matching the active skin, Solid scroll-safe PhotoCards, and Highlight(false).", func() {
		photoItems := make([]listbox.Item, len(app.listboxPhotos))
		for i := range app.listboxPhotos {
			sample := app.listboxPhotos[i]
			photoItems[i] = listbox.Item{
				ID:      sample.id,
				Section: sample.section,
				Label:   sample.title,
				Badge:   sample.badge,
				Meta:    sample.meta,
				Render: func(selected bool) {
					photocard.New(sample.bmp,
						photocard.Solid(true),
						photocard.MD,
						photocard.PhotoHeight(165),
						photocard.Title(sample.title),
						photocard.Subtitle(sample.subtitle),
						photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) {
							photocard.Pill(sample.badge)
						}),
						photocard.Layer(photocard.AnchorBottomRight, func(*photocard.State) {
							photocard.Pill(sample.meta, photocard.PillNumeric(true))
						}),
						photocard.Selected(selected),
					).Style(sty.Width(sty.Fill))
				},
			}
		}
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(8)).Children(func() {
			ui.DynamicOn(app.listboxPhotoSel.Get, func(_ int) {
				if app.listboxPhotoSel.Peek() >= 0 && app.listboxPhotoSel.Peek() < len(photoItems) {
					cur := photoItems[app.listboxPhotoSel.Peek()]
					ui.Text(fmt.Sprintf("Selected photo: %s · %s (%s · %s)", cur.Section, cur.Label, cur.Badge, cur.Meta)).Style(sty.FontSize(12), sty.TextColor(app.note()))
				}

			})
			listbox.New(app.listboxPhotoSel, photoItems,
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

	section(c, app.note(), "Custom Section Headers & Skins",
		"SectionHeader preserves the glass surface by default, supports independent Solid / Liquid / Lens skins, or hides the built-in frame with SectionHeaderFramed(false) for edge-to-edge custom headers.", func() {
			hdrSkinIdx := ui.NewSignal(2)
			hdrFramed := ui.NewSignal(true)
			hdrSel := ui.NewSignal(0)
			hdrActionNote := ui.NewSignal("Click a section action button or toggle framed mode.")
			hdrSkinSig := ui.NewMemo(func() theme.Skin {
				switch hdrSkinIdx.Get() {
				case 0:
					return theme.SkinSolid
				case 1:
					return theme.SkinLiquid
				default:
					return theme.SkinLens
				}
			})
			hdrItems := []listbox.Item{
				{ID: "s1", Section: "立春", Label: "湖畔晨雾", Meta: "24 photos"},
				{ID: "s2", Section: "立春", Label: "青石长桥", Meta: "18 photos"},
				{ID: "s3", Section: "谷雨", Label: "雨后茶山", Meta: "31 photos"},
				{ID: "s4", Section: "谷雨", Label: "竹林微光", Meta: "12 photos"},
			}
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
				ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center)).Children(func() {
					segmented.New(hdrSkinIdx, segmented.Labels("Solid", "Liquid", "Lens"), segmented.SM,
						segmented.Name("Section header skin"),
						segmented.OnSelect(func(i int) { hdrSkinIdx.Set(i) }))
					ui.Row().Style(sty.Gap(6), sty.Align(sty.Center)).Children(func() {
						toggle.New(hdrFramed, toggle.SM, toggle.Label("Built-in header frame"))
						ui.Text("Built-in frame").Style(sty.FontSize(12), sty.TextColor(sty.Palette.Text))
					})
					ui.Text(hdrActionNote).Style(sty.FontSize(12), sty.TextColor(app.note()))
				})
				listbox.New(hdrSel, hdrItems,
					listbox.Frameless(true),
					listbox.Columns(2),
					listbox.MaxHeight(220),
					listbox.StickyHeaders(true),
					listbox.SectionHeaderFramed(hdrFramed),
					listbox.SectionHeaderSkin(hdrSkinSig),
					listbox.SectionHeader(func(title string, count int) {
						ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Gap(8), sty.Dynamic(func() sty.Attr {
							if hdrFramed.Get() {
								return sty.Attr{}
							}
							return sty.Of(sty.Padding(0, 12), sty.Radius(10), sty.Background(sty.RGB(24, 34, 46).Alpha(.86)))
						})).Children(func() {
							ui.Text("节气 · "+title).Style(sty.FontSize(12.5), sty.FontWeight(600), sty.Grow(1), sty.Shrink(1),
								sty.TextColor(func() sty.Color {
									if !hdrFramed.Get() {
										return sty.RGB(248, 245, 238)
									}
									return theme.Resolve(c).Foreground
								}))
							ui.Text(fmt.Sprintf("%d 项", count)).Style(sty.FontSize(11), sty.TextColor(func() sty.Color {
								if !hdrFramed.Get() {
									return sty.RGB(200, 214, 224)
								}
								return theme.Resolve(c).MutedText
							}))
							app.button(c, "全部", button.XS, button.Ghost, button.OnClick(func() {
								hdrActionNote.Set("Opened section · " + title)
							}))
						})
					}),
				)
			})
		})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Hover listbox cells to animate PulsoIcon, SF Symbol, and SVG specs via Item.IconSpec.", func() {
		animLB := ui.NewSignal(0)
		listbox.New(animLB, []listbox.Item{
			{Label: "PulsoIcon Bell", Meta: "12 ms", IconSpec: icon.Pulso(icons.Bell())},
			{Label: "PulsoIcon Heart", Meta: "24 ms", IconSpec: icon.Pulso(icons.Heart(), pulsoicon.Solid(true))},
			{Label: "SF Wiggle", Meta: "31 ms", IconSpec: icon.SF("bell.fill").With(icon.Animate(icon.EffectWiggle), icon.OnHover(true))},
			{Label: "SVG Rotate", Meta: "18 ms", IconSpec: icon.SVG(iconSettings).With(icon.Animate(icon.EffectRotate), icon.OnHover(true))},
		}, app.listboxFace(), listbox.Columns(2), listbox.Name("Animated icon listbox")).Style(sty.MaxWidth(480))
	})
}

func (app *demo) empties(c *ui.Context) {
	faceOpt := app.emptyFace()
	section(c, app.note(), "Standard empty state", "Framed glass card with icon, description and action buttons.", func() {
		empty.New("No deployments yet",
			empty.Description("Connect a repository or trigger your first build to populate this timeline."),
			empty.Action(func() {
				app.button(c, "New deployment", button.Primary, button.SM, button.Leading(iconPlus))
				app.button(c, "Read guide", button.Ghost, button.SM)
			}),
			faceOpt,
		)
	})

	section(c, app.note(), "Landscape illustration", "A 156 × 64 DIP SVG with local title and description styles.", app.illustratedEmpty)
	section(c, app.note(), "Compact & unframed", "Tighter padding for side panels, or bare without a card frame.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Grow(1), sty.MinWidth(240)).Children(func() {
				empty.New("Inbox zero",
					empty.Description("All notifications have been cleared."),
					empty.Small(true),
					faceOpt,
				)
			})
			ui.Column().Style(sty.Grow(1), sty.MinWidth(240)).Children(func() {
				empty.New("No matching files",
					empty.Description("Unframed variant for inline list containers."),
					empty.Small(true),
					empty.Framed(false),
				)
			})
		})
	})
	section(c, app.note(), "Animated Icons (SVG · SF Symbol · PulsoIcon)", "Empty states support animated SF Symbol, PulsoIcon, and SVG specs via empty.IconSpec.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Grow(1), sty.MinWidth(240)).Children(func() {
				empty.New("SF Symbol Breathe",
					empty.Description("Continuous breathing SF Symbol inside the glass badge."),
					empty.IconSpec(icon.SF("sparkles").With(icon.Animate(icon.EffectBreathe))),
					empty.Small(true),
					faceOpt,
				)
			})
			ui.Column().Style(sty.Grow(1), sty.MinWidth(240)).Children(func() {
				empty.New("PulsoIcon Folder",
					empty.Description("Hover the icon badge to play PulsoIcon's folder motion."),
					empty.IconSpec(icon.Pulso(icons.Folder())),
					empty.Small(true),
					faceOpt,
				)
			})
		})
	})
}

func (app *demo) paginations(c *ui.Context) {
	faceOpt := app.paginationFace()
	highlight := pagination.Highlight(app.highlight)
	section(c, app.note(), "Ellipsis & interactive paging", "Smart collapsing for larger page counts with live page readout.", func() {
		ui.Column().Style(sty.Gap(10), sty.Align(sty.Start)).Children(func() {
			app.highlightPicker(c)
			pagination.New(app.pageNum, 16, pagination.MD, faceOpt, highlight)
			ui.Text(func() string { return fmt.Sprintf("Showing page %d of 16", app.pageNum.Get()) }).Style(sty.FontSize(12.5), sty.TextColor(app.note()))
		})
	})

	section(c, app.note(), "Sizes", "Small, medium and large glass pagination bars.", func() {
		ui.Column().Style(sty.Gap(10), sty.Align(sty.Start)).Children(func() {
			pagination.New(app.pageCompact, 7, pagination.SM, faceOpt, highlight)
			pagination.New(app.pageCompact, 7, pagination.MD, faceOpt, highlight)
			pagination.New(app.pageCompact, 7, pagination.LG, faceOpt, highlight)
		})
	})

	section(c, app.note(), "Pill & rounded shapes", "Pill(true) is the default capsule bar; Pill(false) switches to concentric rounded rectangles.", func() {
		ui.Column().Style(sty.Gap(10), sty.Align(sty.Start)).Children(func() {
			pagination.New(app.pageCompact, 7, pagination.MD, pagination.Pill(true), faceOpt, highlight)
			pagination.New(app.pageCompact, 7, pagination.MD, pagination.Pill(false), faceOpt, highlight)
		})
	})

	section(c, app.note(), "Selection on glass", "Hold or drag a page number to compare Flat and Glass selections side by side.", func() {
		ui.Column().Style(sty.Gap(12), sty.Align(sty.Start)).Children(func() {
			for _, mode := range []struct {
				label string
				hl    pagination.HighlightMode
			}{
				{"Flat", pagination.Flat},
				{"Glass", pagination.Glass},
			} {
				ui.Row().Style(sty.Gap(12), sty.Align(sty.Center)).Children(func() {
					ui.Text(mode.label).Style(sty.FontSize(12), sty.Width(52), sty.TextColor(app.note()))
					pagination.New(app.pageCompact, 7, pagination.MD, pagination.Lens(true), pagination.Highlight(mode.hl))
				})
			}
		})
	})
}

func (app *demo) lineCharts(c *ui.Context) {
	faceOpt := app.lineChartFace()

	section(c, app.note(), "Multi-series area & interactive legend", "Hover to inspect values, click legend items to toggle series, or click a point.", func() {
		months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug"}
		series := []linechart.Series{
			{Name: "Revenue", Data: []float64{124, 148, 139, 176, 204, 196, 238, 265}},
			{Name: "Forecast", Data: []float64{118, 136, 152, 168, 190, 212, 230, 255}, Dashed: true, ShowArea: linechart.Bool(false)},
			{Name: "Cost", Data: []float64{82, 88, 91, 98, 108, 112, 118, 124}},
		}
		ui.Column().Style(sty.Gap(8)).Children(func() {
			ui.DynamicOn(app.lineChartSmooth.Get, func(_ bool) {
				linechart.New(series,
					linechart.Title("Monthly Revenue vs Cost"),
					linechart.Description("USD thousands · Click any legend pill to filter"),
					linechart.HeaderAction(func() {
						label := "Smooth"
						if !app.lineChartSmooth.Peek() {
							label = "Linear"
						}
						app.button(c, label, button.Secondary, button.SM).OnClick(func() {
							app.lineChartSmooth.Set(!app.lineChartSmooth.Peek())
						})
					}),
					linechart.Labels(months),
					linechart.Smooth(app.lineChartSmooth.Peek()),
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
							app.lineChartClick.Set(fmt.Sprintf("Clicked %s (%s): $%.0fk", series[si].Name, months[pi], v))
						}
					}),
					faceOpt,
				)

			})
			ui.Show(func() bool { return app.lineChartClick.Get() != "" }, func() {
				ui.Text(app.lineChartClick).Style(sty.FontSize(12.5), sty.TextColor(app.note()))
			})
		})
	})

	section(c, app.note(), "Stepped, gaps & value labels", "Stepped interpolation, NaN gap handling, bottom legend and compact empty fallback.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Grow(1), sty.MinWidth(280)).Children(func() {
				linechart.New([]linechart.Series{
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
			ui.Column().Style(sty.Grow(1), sty.MinWidth(240)).Children(func() {
				linechart.New(nil,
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

func (app *demo) barCharts(c *ui.Context) {
	faceOpt := app.barChartFace()

	section(c, app.note(), "Grouped, stacked & percent modes", "Switch layout mode from the header, toggle series in the legend, or click a category.", func() {
		cats := []string{"Q1", "Q2", "Q3", "Q4", "Q5", "Q6"}
		series := []barchart.Series{
			{Name: "Desktop", Values: []float64{62, 78, 71, 92, 85, 108}},
			{Name: "Mobile", Values: []float64{48, 64, 74, 86, 94, 112}},
			{Name: "Tablet", Values: []float64{18, 22, 26, 24, 30, 34}},
		}
		modeNames := []string{"Grouped", "Stacked", "Percent"}
		ui.DynamicOn(app.barChartMode.Get, func(_ int) {
			mode := barchart.Mode(app.barChartMode.Peek())

			ui.Column().Style(sty.Gap(8)).Children(func() {
				barchart.New(series,
					barchart.Title("Active Users by Platform"),
					barchart.Description("Thousands · Click bars to select a quarter"),
					barchart.HeaderAction(func() {
						ui.Row().Style(sty.Gap(4)).Children(func() {
							for i, name := range modeNames {
								v := button.Ghost
								if app.barChartMode.Peek() == i {
									v = button.Secondary
								}
								app.button(c, name, v, button.XS).OnClick(func() {
									app.barChartMode.Set(i)
								})
							}
						})
					}),
					barchart.Categories(cats),
					barchart.BarMode(mode),
					barchart.Selected(app.barChartSel),
					barchart.ReferenceLines(barchart.ReferenceLine{
						Value:  80,
						Label:  "Target",
						Dashed: true,
					}),
					barchart.OnBarClick(func(si, ci int, v float64) {
						if si >= 0 && si < len(series) && ci >= 0 && ci < len(cats) {
							app.barChartClick.Set(fmt.Sprintf("Selected %s — %s: %.0fk", cats[ci], series[si].Name, v))
						}
					}),
					faceOpt,
				)
				ui.Show(func() bool { return app.barChartClick.Get() != "" }, func() {
					ui.Text(app.barChartClick).Style(sty.FontSize(12.5), sty.TextColor(app.note()))
				})
			})

		})
	})

	section(c, app.note(), "Horizontal, signed delta & empty", "Horizontal bars with outside value labels, positive/negative delta and empty state.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Grow(1), sty.MinWidth(280)).Children(func() {
				barchart.New([]barchart.Series{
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
			ui.Column().Style(sty.Grow(1), sty.MinWidth(260)).Children(func() {
				barchart.New([]barchart.Series{
					{
						Name:   "Net Delta",
						Values: []float64{24, -12, 38, -18, 46},
						BarColors: []sty.Color{
							sty.Oklch(0.62, 0.16, 160),
							sty.Oklch(0.60, 0.20, 20),
							sty.Oklch(0.62, 0.16, 160),
							sty.Oklch(0.60, 0.20, 20),
							sty.Oklch(0.62, 0.16, 160),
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

func (app *demo) pieCharts(c *ui.Context) {
	faceOpt := app.pieChartFace()

	section(c, app.note(), "Donut, pie & Nightingale rose", "Hover slices or legend items to explode sectors, click legend pills to morph angles, or click a slice to pin selection.", func() {
		slices := []piechart.Slice{
			{Label: "Compute", Value: 440},
			{Label: "Storage", Value: 280},
			{Label: "Database", Value: 195},
			{Label: "Network", Value: 135},
			{Label: "Observability", Value: 90},
		}
		modeNames := []string{"Donut", "Pie", "Rose"}

		ui.DynamicOn(app.pieChartMode.Get, func(_ int) {
			opts := []piechart.Option{
				piechart.Title("Cloud Infrastructure Spend"),
				piechart.Description("Monthly breakdown (USD) · Interactive hover & angular morphing"),
				piechart.HeaderAction(func() {
					ui.Row().Style(sty.Gap(4)).Children(func() {
						for i, name := range modeNames {
							v := button.Ghost
							if app.pieChartMode.Peek() == i {
								v = button.Secondary
							}
							app.button(c, name, v, button.XS).OnClick(func() {
								app.pieChartMode.Set(i)
							})
						}
					})
				}),
				piechart.Selected(app.pieChartSel),
				piechart.ShowLabels(true),
				piechart.ValueFormatter(func(v float64) string { return fmt.Sprintf("$%.0f", v) }),
				piechart.OnSliceClick(func(idx int, s piechart.Slice) {
					app.pieChartClick.Set(fmt.Sprintf("Selected %s: $%.0f", s.Label, s.Value))
				}),
				faceOpt,
			}
			switch app.pieChartMode.Peek() {
			case 0:
				opts = append(opts, piechart.Donut(true), piechart.CenterTitle("Monthly"))
			case 2:
				opts = append(opts, piechart.Rose(true), piechart.InnerRadius(0.28))
			}

			ui.Column().Style(sty.Gap(8)).Children(func() {
				piechart.New(slices, opts...)
				ui.Show(func() bool { return app.pieChartClick.Get() != "" }, func() {
					ui.Text(app.pieChartClick).Style(sty.FontSize(12.5), sty.TextColor(app.note()))
				})
			})

		})
	})

	section(c, app.note(), "Compact pie & empty state", "Bottom legend with in-slice percentages alongside an empty fallback card.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Grow(1), sty.MinWidth(260)).Children(func() {
				piechart.New([]piechart.Slice{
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
			ui.Column().Style(sty.Grow(1), sty.MinWidth(240)).Children(func() {
				piechart.New(nil,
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

func (app *demo) gauges(c *ui.Context) {
	faceOpt := app.gaugeFace()
	green := sty.Oklch(0.56, 0.16, 158)
	amber := sty.Oklch(0.68, 0.17, 70)
	red := sty.Oklch(0.54, 0.22, 25)

	section(c, app.note(), "Glass arc dials", "Circular needleless glass dials with recessed grooves, luminous arc tips, and bottom status labels.", func() {
		low, mid, critical := 29.0, 51.0, 70.0
		cyan := sty.Oklch(0.75, 0.15, 220)
		ui.DynamicOn(app.lineLighting.glowHalo.Get, func(halo float64) {
			bloom := gauge.LightBloomWidth(float32(halo / 100))
			ui.Row().Style(sty.Wrap(true), sty.Gap(20), sty.Justify(sty.Center), sty.Align(sty.Center)).Children(func() {
				ui.Column().Style(sty.Width(190)).Children(func() {
					gauge.New(ui.NewSignal(low), 0, 100,
						gauge.Arc,
						bloom,
						gauge.Label("Low"),
						gauge.Tint(cyan),
						gauge.Height(190),
						faceOpt,
					)
				})
				ui.Column().Style(sty.Width(190)).Children(func() {
					gauge.New(ui.NewSignal(mid), 0, 100,
						gauge.Arc,
						bloom,
						gauge.Label("Mid"),
						gauge.Tint(amber),
						gauge.Height(190),
						faceOpt,
					)
				})
				ui.Column().Style(sty.Width(190)).Children(func() {
					gauge.New(ui.NewSignal(critical), 0, 100,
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
	})

	section(c, app.note(), "Speedometer", "A frosted center readout, a springing needle and three speed zones.", func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Justify(sty.Center)).Children(func() {
			ui.Column().Style(sty.Width(460)).Children(func() {
				gauge.New(app.gaugeSpeed, 0, 240,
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

	section(c, app.note(), "Dashboard cluster", "Speed zones, tachometer redline and low fuel reserve.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(14), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Width(198)).Children(func() {
				gauge.New(app.gaugeSpeed, 0, 240,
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
			ui.Column().Style(sty.Width(198)).Children(func() {
				gauge.New(app.gaugeRevs, 0, 8,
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
			ui.Column().Style(sty.Width(198)).Children(func() {
				gauge.New(app.gaugeFuel, 0, 100,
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

	section(c, app.note(), "Drag or use the keys", "Hover to preview a setting, then click or drag to set it.", func() {
		ui.Row().Style(sty.Wrap(true), sty.Gap(24), sty.Align(sty.Center)).Children(func() {
			ui.Column().Style(sty.Width(300)).Children(func() {
				gauge.New(app.gaugeThrottle, 0, 100,
					gauge.Title("Throttle"),
					gauge.Caption("THROTTLE"),
					gauge.Unit("%"),
					gauge.Interactive(true),
					gauge.Step(5),
					gauge.Tint(sty.Oklch(0.63, 0.19, 255)),
					gauge.Height(216),
					gauge.OnChange(func(v float64) {
						app.gaugeNote.Set(fmt.Sprintf("The gauge set %.0f%%", v))
					}),
					faceOpt,
				)
			})
			ui.Column().Style(sty.Grow(1), sty.MinWidth(220), sty.MaxWidth(340), sty.Gap(10)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%.0f%% throttle", app.gaugeThrottle.Get()) }).Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(sty.Palette.Text))
				sliderOpts := append(app.sliderOptions(),
					slider.Step(5), slider.Label("Throttle slider"))
				slider.New(app.gaugeThrottle, 0, 100, sliderOpts...)
				ui.Text("Use the arrow keys, Home, or End to adjust the focused gauge.").Style(sty.FontSize(12), sty.TextColor(sty.Palette.TextMuted))
				ui.Show(func() bool { return app.gaugeNote.Get() != "" }, func() {
					ui.Text(app.gaugeNote).Style(sty.FontSize(12), sty.TextColor(app.note()))
				})
			})
		})
	})

	section(c, app.note(), "Angles, format & a bare dial", "A half dial of degrees, a custom tick format, and a dial that shows only its needle.", func() {
		temp := 21.5
		load := 0.72
		ui.Row().Style(sty.Wrap(true), sty.Gap(16), sty.Align(sty.Start)).Children(func() {
			ui.Column().Style(sty.Width(300)).Children(func() {
				gauge.New(ui.NewSignal(temp), -10, 40,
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
			ui.Column().Style(sty.Width(300)).Children(func() {
				gauge.New(ui.NewSignal(load), 0, 1,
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

// backdrop paints what is behind the glass: a fluid ribbon mesh, a grid, a
// photograph, or a dark optical prism caustic field. Over a flat page a glass
// button reads as a plain tinted rectangle: the blur only tells from what it
// bends, and the tint from what it lets through.
func backdrop(p *ui.Painter, r ui.Rect, t theme.Theme, mode int, meshImg, photo, prismImg *ui.Bitmap) {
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
	case backdropPrism:
		if prismImg != nil {
			p.Image(prismImg, r, ui.Cover)
			veil := float32(0.16)
			if t.Dark {
				veil = 0.26
			}
			p.Fill(r, t.Background.Alpha(veil), 0)
			return
		}
		p.Fill(r, t.Background, 0)
		return
	}
	if meshImg != nil {
		p.Image(meshImg, r, ui.Cover)
		// A gentle veil keeps foreground typography crisp over the ribbons
		// while preserving the curved color boundaries for Lens refraction.
		veil := float32(0.18)
		if t.Dark {
			veil = 0.14
		}
		p.Fill(r, t.Background.Alpha(veil), 0)
		return
	}
	mesh(p, r, t)
}

// mesh paints four sources of light in the design system's own hues: brand
// green, the blue of its links, a violet and a warm one.
func mesh(p *ui.Painter, r ui.Rect, t theme.Theme) {
	lit := func(c sty.Color, x, y, radius float32) {
		box := ui.Rect{X: r.X + x - radius, Y: r.Y + y - radius, W: 2 * radius, H: 2 * radius}
		p.FillRadialGradient(box, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: radius,
			Oklab:  true,
			Stops:  []ui.GradientStop{{Color: c, At: 0}, {Color: sty.Transparent, At: 1}},
		}, 0)
	}
	light := float32(1)
	if t.Dark {
		light = 1.5 // the same pigments over a dark page need more of them
	}
	lit(sty.Oklch(0.68, 0.13, 165).Alpha(0.24*light), r.W*0.16, r.H*0.02, r.W*0.52)
	lit(sty.Oklch(0.62, 0.14, 252).Alpha(0.21*light), r.W*0.88, r.H*0.10, r.W*0.46)
	lit(sty.Oklch(0.66, 0.11, 305).Alpha(0.16*light), r.W*0.52, r.H*0.98, r.W*0.50)
	lit(sty.Oklch(0.75, 0.10, 70).Alpha(0.14*light), r.W*0.30, r.H*0.55, r.W*0.34)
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

func signals[T comparable](values ...T) []*ui.Signal[T] {
	items := make([]*ui.Signal[T], len(values))
	for i, v := range values {
		items[i] = ui.NewSignal(v)
	}
	return items
}
