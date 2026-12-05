// Package barchart draws Solid Glass's vertical and horizontal bar chart
// component for mygo's native UI, supporting Grouped, Stacked, and
// StackedPercent modes across Solid, Liquid, and Lens skins.
//
//	barchart.New(c, []barchart.Series{
//		{Name: "Q1", Values: []float64{42, 68, 54, 82}},
//		{Name: "Q2", Values: []float64{56, 74, 62, 95}},
//	},
//		barchart.Title("Regional Sales"),
//		barchart.Categories([]string{"North", "South", "East", "West"}),
//	)
package barchart

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/chart"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/itemstate"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Mode controls how multiple series are arranged within each category.
type Mode uint8

const (
	// Grouped places series bars side by side within each category (default).
	Grouped Mode = iota
	// Stacked stacks series bars cumulatively per category.
	Stacked
	// StackedPercent normalizes each category's stack to 0–100%.
	StackedPercent
)

// Orientation controls whether bars grow vertically or horizontally.
type Orientation uint8

const (
	Vertical Orientation = iota
	Horizontal
)

// ValuePos controls where value labels appear when ShowValues is enabled.
type ValuePos uint8

const (
	ValueOutside ValuePos = iota
	ValueInside
)

// LegendPos places the legend relative to the plot canvas.
type LegendPos = chart.LegendPos

const (
	LegendTop    = chart.LegendTop
	LegendBottom = chart.LegendBottom
	LegendRight  = chart.LegendRight
)

// ReferenceLine draws a threshold/target line across the value axis.
type ReferenceLine struct {
	Value  float64
	Label  string
	Color  ui.Color
	Dashed bool
}

// TooltipItem describes one visible series entry inside a tooltip.
type TooltipItem struct {
	SeriesIndex int
	Name        string
	Value       float64
	Formatted   string
	Color       ui.Color
}

// Series defines one data series in a bar chart.
type Series struct {
	Name      string
	Values    []float64  // math.NaN() is skipped
	Color     ui.Color   // zero picks automatically from the palette
	BarColors []ui.Color // optional per-category colors (e.g. for single-series charts)
	Hidden    bool       // initial visibility (user can toggle via legend)
}

// Option configures a bar chart before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets the chart header title.
func Title(title string) Option {
	return optionFunc(func(cfg *config) { cfg.title = title })
}

// Description sets the muted subtitle shown beneath Title.
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// HeaderAction places custom controls on the top-right beside the title.
func HeaderAction(build func()) Option {
	return optionFunc(func(cfg *config) { cfg.headerAction = build })
}

// Frameless removes the outer glass card frame so the chart can sit directly
// inside another container.
func Frameless(frameless bool) Option {
	return optionFunc(func(cfg *config) { cfg.frameless = frameless })
}

// Height sets the plot canvas height in DIPs (default 220, or 156 when Small).
func Height(dip float32) Option {
	return optionFunc(func(cfg *config) { cfg.height = dip })
}

// Small uses compact typography, tighter paddings and a shorter default plot.
func Small(small bool) Option {
	return optionFunc(func(cfg *config) { cfg.small = small })
}

// Radius overrides the outer card corner radius (<= 0 uses theme default).
func Radius(dip float32) Option {
	return optionFunc(func(cfg *config) { cfg.radius = dip })
}

// ChartPadding overrides the plot area inset around the axes in DIPs.
func ChartPadding(top, right, bottom, left float32) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasPadding = true
		cfg.padTop, cfg.padRight, cfg.padBottom, cfg.padLeft = top, right, bottom, left
	})
}

// Categories sets the category labels along the category axis.
func Categories(categories []string) Option {
	return optionFunc(func(cfg *config) { cfg.categories = categories })
}

// BarMode sets Grouped (default), Stacked, or StackedPercent layout.
func BarMode(mode Mode) Option {
	return optionFunc(func(cfg *config) { cfg.mode = mode })
}

// BarOrientation sets Vertical (default) or Horizontal bar orientation.
func BarOrientation(o Orientation) Option {
	return optionFunc(func(cfg *config) { cfg.orientation = o })
}

// ValueRange fixes both minimum and maximum bounds of the value axis.
func ValueRange(minVal, maxVal float64) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasValMin, cfg.hasValMax = true, true
		cfg.valMin, cfg.valMax = minVal, maxVal
	})
}

// ValueMin fixes the lower bound of the value axis.
func ValueMin(minVal float64) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasValMin = true
		cfg.valMin = minVal
	})
}

// ValueMax fixes the upper bound of the value axis.
func ValueMax(maxVal float64) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasValMax = true
		cfg.valMax = maxVal
	})
}

// IncludeZero ensures 0 is included in the computed value scale (default true).
func IncludeZero(include bool) Option {
	return optionFunc(func(cfg *config) { cfg.includeZero = include })
}

// ReferenceLines adds threshold/target lines across the value axis.
func ReferenceLines(lines ...ReferenceLine) Option {
	return optionFunc(func(cfg *config) { cfg.refLines = append(cfg.refLines, lines...) })
}

// EmptyText sets the fallback message shown when no series data is present.
func EmptyText(text string) Option {
	return optionFunc(func(cfg *config) { cfg.emptyText = text })
}

// BarWidth fixes each individual bar's thickness in DIPs (0 = auto-fit).
func BarWidth(width float32) Option {
	return optionFunc(func(cfg *config) { cfg.barWidth = width })
}

// BarMaxWidth caps the auto-fitted bar thickness in DIPs (default 44).
func BarMaxWidth(width float32) Option {
	return optionFunc(func(cfg *config) { cfg.barMaxWidth = width })
}

// BarRadius sets the outer corner radius of each bar tip (default 6 DIPs).
func BarRadius(r float32) Option {
	return optionFunc(func(cfg *config) { cfg.barRadius = r })
}

// BarGap sets the gap between adjacent bars inside the same grouped category
// (default 4 DIPs).
func BarGap(gap float32) Option {
	return optionFunc(func(cfg *config) { cfg.barGap = gap })
}

// CategoryGap sets the fraction of each category slot reserved for spacing
// between categories, clamped to [0.05, 0.8] (default 0.28).
func CategoryGap(fraction float32) Option {
	return optionFunc(func(cfg *config) { cfg.categoryGap = fraction })
}

// BarGradient enables a subtle sheen gradient on Solid bars (default true).
func BarGradient(grad bool) Option {
	return optionFunc(func(cfg *config) { cfg.barGradient = grad })
}

// GlassBars renders individual bars with frosted/refractive glass materials
// when using Liquid or Lens skins (default true).
func GlassBars(glassBars bool) Option {
	return optionFunc(func(cfg *config) { cfg.glassBars = glassBars })
}

// Palette overrides the default OKLCH series color palette.
func Palette(colors []ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.palette = colors })
}

// ShowGrid toggles value-axis grid lines (default true).
func ShowGrid(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showGrid = show })
}

// GridDashed draws grid lines with a dashed stroke (default true).
func GridDashed(dashed bool) Option {
	return optionFunc(func(cfg *config) { cfg.gridDashed = dashed })
}

// ShowXAxis toggles X-axis labels and baseline (default true).
func ShowXAxis(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showXAxis = show })
}

// ShowYAxis toggles Y-axis labels (default true).
func ShowYAxis(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showYAxis = show })
}

// Ticks suggests the number of value-axis ticks (default 5).
func Ticks(count int) Option {
	return optionFunc(func(cfg *config) { cfg.ticks = count })
}

// CategoryFormatter customizes category label text.
func CategoryFormatter(fn func(index int, category string) string) Option {
	return optionFunc(func(cfg *config) { cfg.catFormatter = fn })
}

// ValueFormatter customizes value tick, bar value label, and tooltip formatting.
func ValueFormatter(fn func(value float64) string) Option {
	return optionFunc(func(cfg *config) { cfg.valFormatter = fn })
}

// ShowValues renders numeric value labels on or beside each bar.
func ShowValues(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showValues = show })
}

// ValuePosition chooses ValueOutside (default) or ValueInside for value labels.
func ValuePosition(pos ValuePos) Option {
	return optionFunc(func(cfg *config) { cfg.valuePos = pos })
}

// ShowLegend toggles the interactive series legend (default true when >1 named
// series).
func ShowLegend(show bool) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasShowLegend = true
		cfg.showLegend = show
	})
}

// SeriesIDs keeps legend visibility with each series across reorders. IDs
// follow the input series order. Missing, empty, or repeated IDs after the
// first occurrence use the series index.
func SeriesIDs(ids []string) Option {
	return optionFunc(func(cfg *config) { cfg.seriesIDs = ids })
}

// LegendPosition places the legend at LegendTop (default), LegendBottom, or
// LegendRight.
func LegendPosition(pos LegendPos) Option {
	return optionFunc(func(cfg *config) { cfg.legendPos = pos })
}

// Interactive enables hover highlight, tooltips and bar clicks (default true).
func Interactive(interactive bool) Option {
	return optionFunc(func(cfg *config) { cfg.interactive = interactive })
}

// HighlightCategory draws a soft highlight band behind the hovered or selected
// category slot (default true).
func HighlightCategory(highlight bool) Option {
	return optionFunc(func(cfg *config) { cfg.highlightCat = highlight })
}

// ShowTooltip displays a floating glass tooltip while hovering (default true).
func ShowTooltip(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showTooltip = show })
}

// TooltipFormatter overrides the default tooltip title line.
func TooltipFormatter(fn func(index int, category string, items []TooltipItem) string) Option {
	return optionFunc(func(cfg *config) { cfg.tooltipFmt = fn })
}

// Selected binds an external pointer to the selected category index (-1 for
// none). Clicking a category updates it.
func Selected(index *int) Option {
	return optionFunc(func(cfg *config) { cfg.selected = index })
}

// OnBarClick runs fn when a bar or category is clicked.
func OnBarClick(fn func(seriesIdx, categoryIdx int, value float64)) Option {
	return optionFunc(func(cfg *config) { cfg.onBarClick = fn })
}

// OnHover runs fn whenever the hovered bar/category changes.
func OnHover(fn func(seriesIdx, categoryIdx int)) Option {
	return optionFunc(func(cfg *config) { cfg.onHover = fn })
}

// Animated enables smooth bar growth on entry, respecting ReduceMotion
// (default true).
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
}

// Name sets the accessible label of the chart canvas.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Solid draws the chart card in Solid Glass (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = chart.SkinSolid
		}
	})
}

// Liquid draws the chart card with mygo's glass plugin.
func Liquid(liq bool) Option {
	return optionFunc(func(cfg *config) {
		if liq {
			cfg.skin = chart.SkinLiquid
		} else {
			cfg.skin = chart.SkinSolid
		}
	})
}

// Lens draws the chart card with goglass's Liquid Glass optics.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = chart.SkinLens
		} else {
			cfg.skin = chart.SkinSolid
		}
	})
}

// LiquidWith draws the chart card with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = chart.SkinCustom
		cfg.customFace = m
	})
}

type config struct {
	title, description string
	headerAction       func()
	frameless          bool
	height             float32
	small              bool
	radius             float32
	hasPadding         bool
	padTop, padRight   float32
	padBottom, padLeft float32

	categories  []string
	mode        Mode
	orientation Orientation
	hasValMin   bool
	hasValMax   bool
	valMin      float64
	valMax      float64
	includeZero bool
	refLines    []ReferenceLine
	emptyText   string

	barWidth    float32
	barMaxWidth float32
	barRadius   float32
	barGap      float32
	categoryGap float32
	barGradient bool
	glassBars   bool
	palette     []ui.Color

	showGrid     bool
	gridDashed   bool
	showXAxis    bool
	showYAxis    bool
	ticks        int
	catFormatter func(int, string) string
	valFormatter func(float64) string
	showValues   bool
	valuePos     ValuePos

	hasShowLegend bool
	showLegend    bool
	legendPos     LegendPos
	seriesIDs     []string

	interactive  bool
	highlightCat bool
	showTooltip  bool
	tooltipFmt   func(int, string, []TooltipItem) string
	selected     *int
	onBarClick   func(int, int, float64)
	onHover      func(int, int)

	animated   bool
	name       string
	skin       chart.Skin
	customFace ui.Material
}

// Chart is a built bar chart element.
type Chart struct {
	ui.Element
	hoveredCategory int
	hoveredSeries   int
	clicked         bool
}

// HoveredCategory returns the hovered category index, or -1 if none.
func (ch Chart) HoveredCategory() int { return ch.hoveredCategory }

// HoveredSeries returns the hovered series index, or -1 if none.
func (ch Chart) HoveredSeries() int { return ch.hoveredSeries }

// Clicked reports whether a bar was clicked in this frame.
func (ch Chart) Clicked() bool { return ch.clicked }

type localState struct {
	lastHoverCat   int
	lastHoverSerie int
	displayCat     int
	hoverEntered   bool
	clickCat       int
	clickSeries    any
}

type barAnim struct {
	fromNorm float32
	toNorm   float32
	focus    float32 // 0 = dimmed, 0.5 = normal, 1 = emphasized
	lift     float32 // 0..1 hover lift + click bounce
}

type barGeom struct {
	seriesIdx int
	catIdx    int
	rawVal    float64
	dispVal   float64
	rect      ui.Rect
	radii     [4]float32
	color     ui.Color
	positive  bool
}

// New builds a glass bar chart displaying series with opts applied in order.
func New(c *ui.Context, series []Series, opts ...Option) Chart {
	cfg := config{
		includeZero:  true,
		emptyText:    "No data",
		barMaxWidth:  44,
		barRadius:    6,
		barGap:       4,
		categoryGap:  0.28,
		barGradient:  true,
		glassBars:    true,
		showGrid:     true,
		gridDashed:   true,
		showXAxis:    true,
		showYAxis:    true,
		ticks:        5,
		interactive:  true,
		highlightCat: true,
		showTooltip:  true,
		animated:     true,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	cfg.categoryGap = max(0.05, min(0.8, cfg.categoryGap))

	t := theme.Resolve(c)
	spacing := float32(14)
	if cfg.small {
		spacing = 10
	}
	plotH := cfg.height
	if plotH <= 0 {
		if cfg.small {
			plotH = 156
		} else {
			plotH = 220
		}
	}
	radius := cfg.radius
	if radius <= 0 {
		radius = t.Radius * 1.4
	}

	el := ui.Column(c).FillWidth().Shrink(0).TextColor(t.Foreground)
	if !cfg.frameless {
		chart.ApplyFrame(c, el, t, radius, cfg.skin, cfg.customFace)
		el.Padding(spacing).Gap(spacing * 0.85).Clip()
	} else {
		el.Gap(spacing * 0.75)
	}

	st := ui.Local(el, "gg:barchart-state", func() localState {
		return localState{
			lastHoverCat:   -1,
			lastHoverSerie: -1,
			displayCat:     -1,
			clickCat:       -1,
		}
	})
	seriesStates := itemstate.Flags(c, el, series, cfg.seriesIDs, func(s Series) bool { return s.Hidden })
	isHidden := func(i int) bool { return *seriesStates[i].Value }

	colors := make([]ui.Color, len(series))
	for i, s := range series {
		colors[i] = chart.SeriesColor(s.Color, cfg.palette, i, t.Dark)
	}

	showLegend := cfg.showLegend
	if !cfg.hasShowLegend {
		named := 0
		for _, s := range series {
			if s.Name != "" {
				named++
			}
		}
		showLegend = named > 1
	}

	// Determine category count and visible series list.
	catCount := len(cfg.categories)
	var visibleSeries []int
	for i, s := range series {
		if len(s.Values) > catCount {
			catCount = len(s.Values)
		}
		if !isHidden(i) {
			visibleSeries = append(visibleSeries, i)
		}
	}

	// Compute value domain across grouped/stacked/stackedPercent modes.
	dataMin, dataMax, hasValid := computeDomain(series, visibleSeries, catCount, cfg)
	var valScale chart.Scale
	if cfg.mode == StackedPercent && !cfg.hasValMin && !cfg.hasValMax {
		valScale = chart.ComputeScale(0, 100, cfg.ticks, true, true, true, 0, 100)
	} else {
		if hasValid {
			for _, rl := range cfg.refLines {
				if !math.IsNaN(rl.Value) && !math.IsInf(rl.Value, 0) {
					if rl.Value < dataMin {
						dataMin = rl.Value
					}
					if rl.Value > dataMax {
						dataMax = rl.Value
					}
				}
			}
		}
		valScale = chart.ComputeScale(dataMin, dataMax, cfg.ticks, cfg.includeZero, cfg.hasValMin, cfg.hasValMax, cfg.valMin, cfg.valMax)
	}

	fmtVal := cfg.valFormatter
	if fmtVal == nil {
		if cfg.mode == StackedPercent {
			fmtVal = func(v float64) string { return fmt.Sprintf("%.0f%%", v) }
		} else {
			fmtVal = chart.FormatNumber
		}
	}
	fmtCat := cfg.catFormatter
	if fmtCat == nil {
		fmtCat = func(idx int, cat string) string {
			if cat != "" {
				return cat
			}
			return fmt.Sprintf("#%d", idx+1)
		}
	}

	// Plot insets tailored for Vertical vs Horizontal orientation.
	var padTop, padRight, padBottom, padLeft float32
	if cfg.orientation == Horizontal {
		padTop, padRight, padBottom, padLeft = 10, 22, 26, 72
		if cfg.small {
			padTop, padRight, padBottom, padLeft = 8, 18, 22, 58
		}
		if cfg.showValues && cfg.valuePos == ValueOutside {
			padRight = max(padRight, 42)
		}
		if !cfg.showXAxis {
			padBottom = 10
		}
		if !cfg.showYAxis {
			padLeft = 12
		}
	} else {
		padTop, padRight, padBottom, padLeft = 14, 14, 26, 44
		if cfg.small {
			padTop, padRight, padBottom, padLeft = 10, 10, 22, 38
		}
		if cfg.showValues && cfg.valuePos == ValueOutside {
			padTop = max(padTop, 22)
		}
		if !cfg.showXAxis {
			padBottom = 10
		}
		if !cfg.showYAxis {
			padLeft = 12
		}
	}
	if cfg.hasPadding {
		padTop, padRight, padBottom, padLeft = cfg.padTop, cfg.padRight, cfg.padBottom, cfg.padLeft
	}

	toggleLegend := -1
	renderLegend := func(vertical bool) {
		if !showLegend || len(series) == 0 {
			return
		}
		var container ui.Element
		if vertical {
			container = ui.Column(c).Gap(6).Shrink(0).AlignItems(ui.Start)
		} else {
			container = ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center)
		}
		container.Children(func() {
			for i, s := range series {
				label := s.Name
				if label == "" {
					label = fmt.Sprintf("Series %d", i+1)
				}
				hidden := isHidden(i)
				btn := ui.ButtonBase(c.Key(seriesStates[i].Key)).Row().Gap(6).AlignItems(ui.Center).
					Padding(2, 6).Radius(6).FocusRing(false).
					Cursor(ui.CursorPointer).Label("Toggle " + label).Checked(!hidden)
				face.FocusInset(btn, t.FocusLine, 6)
				hov := btn.AnimateTo("gg:bc-leg-hov", motion.Bool(btn.Hovered()), motion.Color)
				if hov > 0.01 {
					btn.Background(t.Hover.Alpha(hov))
				}
				if hidden {
					btn.Opacity(0.45)
				}
				btn.Children(func() {
					ui.Box(c).Size(8, 8).Radius(2.5).Background(colors[i]).Shrink(0)
					sz := float32(12)
					if cfg.small {
						sz = 11
					}
					ui.Text(c, label).FontSize(sz).FontWeight(500).TextColor(t.Foreground)
				})
				if btn.Clicked() {
					toggleLegend = i
				}
			}
		})
	}

	hoveredCat := -1
	hoveredSeries := -1
	clicked := false
	selectedCat := -1
	if cfg.selected != nil {
		selectedCat = *cfg.selected
	}

	el.Children(func() {
		if cfg.title != "" || cfg.description != "" || cfg.headerAction != nil {
			titleSz := float32(15.5)
			descSz := float32(12.5)
			if cfg.small {
				titleSz = 13.5
				descSz = 11.5
			}
			ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(10).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
					if cfg.title != "" {
						ui.Text(c, cfg.title).FontSize(titleSz).FontWeight(600).TextColor(t.Foreground)
					}
					if cfg.description != "" {
						ui.Text(c, cfg.description).FontSize(descSz).TextColor(t.MutedText)
					}
				})
				if cfg.headerAction != nil {
					cfg.headerAction()
				}
			})
		}

		if len(series) == 0 || catCount == 0 {
			ui.Row(c).FillWidth().Height(plotH).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, cfg.emptyText).FontSize(13).TextColor(t.MutedText)
			})
			return
		}

		if showLegend && cfg.legendPos == LegendTop {
			renderLegend(false)
		}

		buildPlot := func() {
			var plotEl ui.Element
			if cfg.interactive {
				plotEl = ui.ButtonBase(c).FillWidth().Height(plotH).FocusRing(false).Cursor(ui.CursorPointer)
			} else {
				plotEl = ui.Box(c).FillWidth().Height(plotH)
			}
			if cfg.name != "" {
				plotEl.Label(cfg.name)
			} else if cfg.title != "" {
				plotEl.Label(cfg.title + " chart")
			}

			grow := float32(1)
			if cfg.animated && !c.Preferences().ReduceMotion {
				grow = motion.Enter(plotEl, "gg:bc-enter", ui.Animation{
					Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.08},
				})
			}

			var hoverPX, hoverPY float32
			if cfg.interactive {
				bounds := plotEl.LayoutBounds()
				plotRect := ui.Rect{
					X: padLeft,
					Y: padTop,
					W: bounds.W - padLeft - padRight,
					H: bounds.H - padTop - padBottom,
				}
				if px, py, ok := plotEl.PointerPosition(); ok && plotRect.W > 4 && plotRect.H > 4 {
					if px >= plotRect.X && px <= plotRect.X+plotRect.W && py >= plotRect.Y && py <= plotRect.Y+plotRect.H {
						hoverPX, hoverPY = px, py
						if cfg.orientation == Horizontal {
							slot := plotRect.H / float32(catCount)
							hoveredCat = max(0, min(catCount-1, int((py-plotRect.Y)/slot)))
						} else {
							slot := plotRect.W / float32(catCount)
							hoveredCat = max(0, min(catCount-1, int((px-plotRect.X)/slot)))
						}
						// Match specific bar under pointer when possible.
						bars := computeBars(plotRect, series, visibleSeries, colors, catCount, valScale, cfg, 1, nil)
						for _, b := range bars {
							if px >= b.rect.X && px <= b.rect.X+b.rect.W && py >= b.rect.Y && py <= b.rect.Y+b.rect.H {
								hoveredSeries = b.seriesIdx
								hoveredCat = b.catIdx
								break
							}
						}
						if hoveredSeries < 0 && len(visibleSeries) > 0 {
							hoveredSeries = visibleSeries[0]
						}
					}
				}

				if st != nil && (st.lastHoverCat != hoveredCat || st.lastHoverSerie != hoveredSeries) {
					st.lastHoverCat = hoveredCat
					st.lastHoverSerie = hoveredSeries
					if cfg.onHover != nil {
						cfg.onHover(hoveredSeries, hoveredCat)
					}
				}

				if plotEl.Clicked() {
					clickCat := hoveredCat
					if clickCat < 0 && catCount > 0 {
						clickCat = 0
					}
					clickSeries := hoveredSeries
					if clickSeries < 0 && len(visibleSeries) > 0 {
						clickSeries = visibleSeries[0]
					}
					if clickCat >= 0 && clickSeries >= 0 {
						clicked = true
						if cfg.selected != nil {
							*cfg.selected = clickCat
							selectedCat = clickCat
						}
						if st != nil {
							st.clickCat = clickCat
							st.clickSeries = seriesStates[clickSeries].Key
							if cfg.animated && !c.Preferences().ReduceMotion {
								plotEl.Jump("gg:bc-pulse", 1)
							}
						}
						var val float64
						if clickSeries < len(series) && clickCat < len(series[clickSeries].Values) {
							val = series[clickSeries].Values[clickCat]
						}
						if cfg.onBarClick != nil {
							cfg.onBarClick(clickSeries, clickCat, val)
						}
					}
				}
			}

			// Compute animated per-bar value norms (smooth mode/legend transitions)
			// and per-bar hover focus & lift.
			var barAnims map[int64]barAnim
			plotEl.Children(func() {
				// Preserve the animation state of bars hidden through the legend.
				if cfg.animated {
					for si, s := range series {
						if isHidden(si) {
							for block := range (len(s.Values) + barsPerAnimationBlock - 1) / barsPerAnimationBlock {
								ui.Box(c.Key(barBlockKey{seriesStates[si].Key, block})).Hidden(true)
							}
						}
					}
				}
				barAnims = computeBarAnims(c, plotEl, series, seriesStates, visibleSeries, catCount, valScale, cfg,
					grow, hoveredCat, hoveredSeries, st, c.Preferences().ReduceMotion)
			})

			// Smoothly gliding hover highlight band & floating tooltip.
			displayCat := hoveredCat
			hoverAlpha := motion.Bool(hoveredCat >= 0)
			bandPos := float32(max(0, hoveredCat))
			glideTipX, glideTipY := hoverPX, hoverPY

			if st != nil {
				if hoveredCat >= 0 {
					st.displayCat = hoveredCat
				}
				displayCat = st.displayCat
				if cfg.interactive && cfg.animated {
					hoverAlpha = plotEl.AnimateTo("gg:bc-hov-a", motion.Bool(hoveredCat >= 0), motion.Color)
					if displayCat >= 0 {
						targetBand := float32(displayCat)
						targetTX, targetTY := hoverPX, hoverPY
						if hoveredCat >= 0 && !st.hoverEntered {
							st.hoverEntered = true
							plotEl.Jump("gg:bc-band-p", targetBand)
							plotEl.Jump("gg:bc-tx", targetTX)
							plotEl.Jump("gg:bc-ty", targetTY)
						}
						glideAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: 0.08}}
						if c.Preferences().ReduceMotion {
							bandPos = targetBand
							glideTipX, glideTipY = targetTX, targetTY
						} else {
							bandPos = plotEl.AnimateTo("gg:bc-band-p", targetBand, glideAnim)
							if hoveredCat >= 0 {
								glideTipX = plotEl.AnimateTo("gg:bc-tx", targetTX, glideAnim)
								glideTipY = plotEl.AnimateTo("gg:bc-ty", targetTY, glideAnim)
							} else {
								glideTipX = plotEl.AnimateTo("gg:bc-tx", glideTipX, glideAnim)
								glideTipY = plotEl.AnimateTo("gg:bc-ty", glideTipY, glideAnim)
							}
						}
					}
					if hoverAlpha <= 0.01 && hoveredCat < 0 {
						st.hoverEntered = false
					}
				} else if displayCat >= 0 {
					bandPos = float32(displayCat)
				}
			}

			visSnap := make([]int, len(visibleSeries))
			copy(visSnap, visibleSeries)
			curDisplayCat := displayCat
			curHoverAlpha := hoverAlpha
			curBandPos := bandPos
			curSelected := selectedCat
			curTX, curTY := glideTipX, glideTipY

			plotEl.Draw(func(p *ui.Painter, r ui.Rect) {
				drawPlot(p, r, t, cfg, series, visSnap, colors, catCount, valScale,
					padTop, padRight, padBottom, padLeft, fmtCat, fmtVal,
					grow, barAnims, curDisplayCat, curHoverAlpha, curBandPos,
					curSelected, curTX, curTY)
			})
		}

		if showLegend && cfg.legendPos == LegendRight {
			ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).Children(buildPlot)
				renderLegend(true)
			})
		} else {
			buildPlot()
			if showLegend && cfg.legendPos == LegendBottom {
				renderLegend(false)
			}
		}
	})

	if toggleLegend >= 0 {
		// Geometry and legend share the visibility state from this build.
		flag := seriesStates[toggleLegend].Value
		*flag = !*flag
		c.AnimationFrame()
	}

	return Chart{
		Element:         el,
		hoveredCategory: hoveredCat,
		hoveredSeries:   hoveredSeries,
		clicked:         clicked,
	}
}

func computeDomain(series []Series, visible []int, catCount int, cfg config) (minV, maxV float64, ok bool) {
	minV = math.Inf(1)
	maxV = math.Inf(-1)
	if cfg.mode == Stacked || cfg.mode == StackedPercent {
		for ci := 0; ci < catCount; ci++ {
			posSum, negSum := 0.0, 0.0
			catHas := false
			for _, si := range visible {
				if ci >= len(series[si].Values) {
					continue
				}
				v := series[si].Values[ci]
				if math.IsNaN(v) || math.IsInf(v, 0) {
					continue
				}
				catHas = true
				if v >= 0 {
					posSum += v
				} else {
					negSum += v
				}
			}
			if catHas {
				ok = true
				if posSum > maxV {
					maxV = posSum
				}
				if negSum < minV {
					minV = negSum
				}
			}
		}
		return minV, maxV, ok
	}

	for _, si := range visible {
		for _, v := range series[si].Values {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			ok = true
			if v < minV {
				minV = v
			}
			if v > maxV {
				maxV = v
			}
		}
	}
	return minV, maxV, ok
}

func barKey(si, ci int) int64 {
	return int64(si)<<32 | int64(uint32(ci))
}

// Scope motion channels to small blocks of bars. A block's state is pruned
// when it leaves the plot, without creating a UI element for every bar.
const barsPerAnimationBlock = 32

type barBlockKey struct {
	series any
	block  int
}

const (
	barFocusChannel = iota
	barFromChannel
	barToChannel
	barLiftChannel
	barChannels
)

func computeBarAnims(
	c *ui.Context,
	plotEl ui.Element,
	series []Series,
	seriesStates []itemstate.Flag,
	visible []int,
	catCount int,
	valScale chart.Scale,
	cfg config,
	grow float32,
	hoverCat, hoverSeries int,
	st *localState,
	reduceMotion bool,
) map[int64]barAnim {
	out := make(map[int64]barAnim, len(visible)*catCount)
	if catCount <= 0 || len(visible) == 0 {
		return out
	}

	zeroVal := math.Max(valScale.Min, math.Min(valScale.Max, 0))
	if valScale.Min > 0 {
		zeroVal = valScale.Min
	} else if valScale.Max < 0 {
		zeroVal = valScale.Max
	}
	zeroNorm := valScale.Norm(zeroVal)

	morphAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.08}}
	liftAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.14}}
	clickPulse := float32(0)
	if cfg.animated && !reduceMotion && st != nil && st.clickCat >= 0 {
		clickPulse = plotEl.AnimateTo("gg:bc-pulse", 0, ui.Animation{
			Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.22},
		})
	}

	var blocks map[int64]ui.Element
	if cfg.animated {
		blocks = make(map[int64]ui.Element)
	}
	animateBar := func(si, ci int, targetFrom, targetTo float32) {
		k := barKey(si, ci)
		targetFocus := float32(0.5)
		targetLift := float32(0)
		if hoverCat >= 0 {
			if ci == hoverCat {
				if hoverSeries < 0 || si == hoverSeries {
					targetFocus = 1.0
					targetLift = 1.0
				} else {
					targetFocus = 0.72
				}
			} else {
				targetFocus = 0.0
			}
		}

		fromN, toN := targetFrom, targetTo
		focus, lift := targetFocus, targetLift
		if cfg.animated {
			blockIndex := ci / barsPerAnimationBlock
			blockKey := barKey(si, blockIndex)
			block := blocks[blockKey]
			if !block.Valid() {
				block = ui.Box(c.Key(barBlockKey{seriesStates[si].Key, blockIndex})).Hidden(true)
				blocks[blockKey] = block
			}
			channel := (ci % barsPerAnimationBlock) * barChannels
			focus = block.AnimateTo(channel+barFocusChannel, targetFocus, motion.Color)
			if !reduceMotion {
				fromN = block.AnimateTo(channel+barFromChannel, targetFrom, morphAnim)
				toN = block.AnimateTo(channel+barToChannel, targetTo, morphAnim)
				lift = block.AnimateTo(channel+barLiftChannel, targetLift, liftAnim)
			}
		}
		if st != nil && st.clickCat == ci && st.clickSeries == seriesStates[si].Key && clickPulse > 0.01 {
			lift += clickPulse * 1.4
		}
		out[k] = barAnim{fromNorm: fromN, toNorm: toN, focus: focus, lift: lift}
	}

	if cfg.mode == Grouped {
		for ci := 0; ci < catCount; ci++ {
			for _, si := range visible {
				if ci >= len(series[si].Values) {
					continue
				}
				v := series[si].Values[ci]
				if math.IsNaN(v) || math.IsInf(v, 0) {
					continue
				}
				toN := zeroNorm + (valScale.Norm(v)-zeroNorm)*grow
				animateBar(si, ci, zeroNorm, toN)
			}
		}
		return out
	}

	// Stacked or StackedPercent
	for ci := 0; ci < catCount; ci++ {
		totalAbs := 0.0
		if cfg.mode == StackedPercent {
			for _, si := range visible {
				if ci < len(series[si].Values) {
					v := series[si].Values[ci]
					if !math.IsNaN(v) && !math.IsInf(v, 0) {
						totalAbs += math.Abs(v)
					}
				}
			}
		}
		posAcc, negAcc := 0.0, 0.0
		for _, si := range visible {
			if ci >= len(series[si].Values) {
				continue
			}
			raw := series[si].Values[ci]
			if math.IsNaN(raw) || math.IsInf(raw, 0) {
				continue
			}
			v := raw
			if cfg.mode == StackedPercent {
				if totalAbs > 0 {
					v = (math.Abs(raw) / totalAbs) * 100
				} else {
					v = 0
				}
			}
			var fromV, toV float64
			if v >= 0 {
				fromV = posAcc * float64(grow)
				posAcc += v
				toV = posAcc * float64(grow)
			} else {
				fromV = negAcc * float64(grow)
				negAcc += v
				toV = negAcc * float64(grow)
			}
			animateBar(si, ci, valScale.Norm(fromV), valScale.Norm(toV))
		}
	}
	return out
}

func computeBars(
	plot ui.Rect,
	series []Series,
	visible []int,
	colors []ui.Color,
	catCount int,
	valScale chart.Scale,
	cfg config,
	grow float32,
	anims map[int64]barAnim,
) []barGeom {
	if catCount <= 0 || len(visible) == 0 || plot.W <= 0 || plot.H <= 0 {
		return nil
	}
	grow = max(0, min(1.08, grow))
	zeroVal := math.Max(valScale.Min, math.Min(valScale.Max, 0))
	if valScale.Min > 0 {
		zeroVal = valScale.Min
	} else if valScale.Max < 0 {
		zeroVal = valScale.Max
	}

	var out []barGeom
	isHoriz := cfg.orientation == Horizontal
	slotLen := plot.W / float32(catCount)
	if isHoriz {
		slotLen = plot.H / float32(catCount)
	}
	groupLen := slotLen * (1 - cfg.categoryGap)

	colorOf := func(si, ci int) ui.Color {
		if ci < len(series[si].BarColors) && series[si].BarColors[ci].A > 0 {
			return series[si].BarColors[ci]
		}
		return colors[si]
	}

	if cfg.mode == Grouped {
		n := len(visible)
		gap := cfg.barGap
		if float32(n-1)*gap > groupLen*0.5 {
			gap = (groupLen * 0.5) / float32(max(1, n-1))
		}
		barThick := cfg.barWidth
		if barThick <= 0 {
			barThick = (groupLen - float32(n-1)*gap) / float32(n)
			if cfg.barMaxWidth > 0 && barThick > cfg.barMaxWidth {
				barThick = cfg.barMaxWidth
			}
		}
		barThick = max(2, barThick)
		totalGroup := float32(n)*barThick + float32(n-1)*gap

		for ci := 0; ci < catCount; ci++ {
			slotStart := plot.X + float32(ci)*slotLen
			if isHoriz {
				slotStart = plot.Y + float32(ci)*slotLen
			}
			groupStart := slotStart + (slotLen-totalGroup)/2

			for vi, si := range visible {
				if ci >= len(series[si].Values) {
					continue
				}
				v := series[si].Values[ci]
				if math.IsNaN(v) || math.IsInf(v, 0) {
					continue
				}
				pos := v >= zeroVal
				var fromN, toN float32
				var lift float32
				if anims != nil {
					if a, ok := anims[barKey(si, ci)]; ok {
						fromN, toN, lift = a.fromNorm, a.toNorm, a.lift
					} else {
						fromN = valScale.Norm(zeroVal)
						toN = valScale.Norm(zeroVal + (v-zeroVal)*float64(grow))
					}
				} else {
					fromN = valScale.Norm(zeroVal)
					toN = valScale.Norm(zeroVal + (v-zeroVal)*float64(grow))
				}
				rect, radii := makeBarRectNorm(plot, isHoriz, groupStart+float32(vi)*(barThick+gap), barThick, fromN, toN, cfg.barRadius, true, lift)
				out = append(out, barGeom{
					seriesIdx: si,
					catIdx:    ci,
					rawVal:    v,
					dispVal:   v,
					rect:      rect,
					radii:     radii,
					color:     colorOf(si, ci),
					positive:  pos,
				})
			}
		}
		return out
	}

	// Stacked or StackedPercent
	barThick := cfg.barWidth
	if barThick <= 0 {
		barThick = groupLen
		if cfg.barMaxWidth > 0 && barThick > cfg.barMaxWidth {
			barThick = cfg.barMaxWidth
		}
	}
	barThick = max(2, barThick)

	for ci := 0; ci < catCount; ci++ {
		slotStart := plot.X + float32(ci)*slotLen
		if isHoriz {
			slotStart = plot.Y + float32(ci)*slotLen
		}
		barPos := slotStart + (slotLen-barThick)/2

		totalAbs := 0.0
		if cfg.mode == StackedPercent {
			for _, si := range visible {
				if ci < len(series[si].Values) {
					v := series[si].Values[ci]
					if !math.IsNaN(v) && !math.IsInf(v, 0) {
						totalAbs += math.Abs(v)
					}
				}
			}
		}

		lastPosIdx, lastNegIdx := -1, -1
		for _, si := range visible {
			if ci < len(series[si].Values) {
				v := series[si].Values[ci]
				if !math.IsNaN(v) && !math.IsInf(v, 0) && v != 0 {
					if v > 0 {
						lastPosIdx = si
					} else {
						lastNegIdx = si
					}
				}
			}
		}

		posAcc, negAcc := 0.0, 0.0
		for _, si := range visible {
			if ci >= len(series[si].Values) {
				continue
			}
			raw := series[si].Values[ci]
			if math.IsNaN(raw) || math.IsInf(raw, 0) {
				continue
			}
			v := raw
			if cfg.mode == StackedPercent {
				if totalAbs > 0 {
					v = (math.Abs(raw) / totalAbs) * 100
				} else {
					v = 0
				}
			}
			var fromV, toV float64
			isCap := false
			pos := v >= 0
			if pos {
				fromV = posAcc * float64(grow)
				posAcc += v
				toV = posAcc * float64(grow)
				isCap = si == lastPosIdx
			} else {
				fromV = negAcc * float64(grow)
				negAcc += v
				toV = negAcc * float64(grow)
				isCap = si == lastNegIdx
			}
			fromN, toN := valScale.Norm(fromV), valScale.Norm(toV)
			lift := float32(0)
			if anims != nil {
				if a, ok := anims[barKey(si, ci)]; ok {
					fromN, toN = a.fromNorm, a.toNorm
					if isCap {
						lift = a.lift * 0.6
					}
				}
			}
			rect, radii := makeBarRectNorm(plot, isHoriz, barPos, barThick, fromN, toN, cfg.barRadius, isCap, lift)
			out = append(out, barGeom{
				seriesIdx: si,
				catIdx:    ci,
				rawVal:    raw,
				dispVal:   v,
				rect:      rect,
				radii:     radii,
				color:     colorOf(si, ci),
				positive:  pos,
			})
		}
	}
	return out
}

func makeBarRectNorm(
	plot ui.Rect,
	isHoriz bool,
	crossStart, crossSize float32,
	fromNorm, toNorm float32,
	capRad float32,
	roundCap bool,
	lift float32,
) (ui.Rect, [4]float32) {
	liftPx := lift * 2.0
	if isHoriz {
		x0 := plot.X + plot.W*fromNorm
		x1 := plot.X + plot.W*toNorm
		if toNorm >= fromNorm {
			x1 += liftPx
		} else {
			x0 -= liftPx
		}
		left := min(x0, x1)
		w := max(0, max(x0, x1)-left)
		r := ui.Rect{X: left, Y: crossStart, W: w, H: crossSize}
		rad := float32(0)
		if roundCap && capRad > 0 {
			rad = min(capRad, min(w, crossSize/2))
		}
		if toNorm >= fromNorm {
			return r, [4]float32{0, rad, rad, 0} // TR, BR rounded
		}
		return r, [4]float32{rad, 0, 0, rad} // TL, BL rounded
	}

	y0 := plot.Y + plot.H*(1-fromNorm)
	y1 := plot.Y + plot.H*(1-toNorm)
	if toNorm >= fromNorm {
		y1 -= liftPx
	} else {
		y0 += liftPx
	}
	top := min(y0, y1)
	h := max(0, max(y0, y1)-top)
	r := ui.Rect{X: crossStart, Y: top, W: crossSize, H: h}
	rad := float32(0)
	if roundCap && capRad > 0 {
		rad = min(capRad, min(h, crossSize/2))
	}
	if toNorm >= fromNorm {
		return r, [4]float32{rad, rad, 0, 0} // TL, TR rounded
	}
	return r, [4]float32{0, 0, rad, rad} // BR, BL rounded
}

func drawPlot(
	p *ui.Painter,
	r ui.Rect,
	t theme.Theme,
	cfg config,
	series []Series,
	visible []int,
	colors []ui.Color,
	catCount int,
	valScale chart.Scale,
	padTop, padRight, padBottom, padLeft float32,
	fmtCat func(int, string) string,
	fmtVal func(float64) string,
	grow float32,
	barAnims map[int64]barAnim,
	hoverCat int,
	hoverAlpha float32,
	bandPos float32,
	selectedCat int,
	hoverPX, hoverPY float32,
) {
	plot := ui.Rect{
		X: r.X + padLeft,
		Y: r.Y + padTop,
		W: r.W - padLeft - padRight,
		H: r.H - padTop - padBottom,
	}
	if plot.W <= 4 || plot.H <= 4 {
		return
	}

	isHoriz := cfg.orientation == Horizontal
	axisFontSz := float32(10.5)
	if cfg.small {
		axisFontSz = 9.5
	}
	gridColor := t.Border.Alpha(0.55)
	axisColor := t.Border.Alpha(0.85)
	labelColor := t.MutedText

	// 1. Grid lines & value axis ticks
	for _, tv := range valScale.Ticks {
		if isHoriz {
			x := plot.X + plot.W*valScale.Norm(tv)
			if x < plot.X-1 || x > plot.X+plot.W+1 {
				continue
			}
			if cfg.showGrid {
				if cfg.gridDashed {
					chart.DrawDashedLine(p, x, plot.Y, x, plot.Y+plot.H, t.Hairline, gridColor, 3, 3)
				} else {
					p.Line(x, plot.Y, x, plot.Y+plot.H, t.Hairline, gridColor)
				}
			}
			if cfg.showXAxis {
				txt := fmtVal(tv)
				tw, _ := p.MeasureText(0, ui.Span{Text: txt, Size: axisFontSz, Color: labelColor})
				lx := max(plot.X, min(plot.X+plot.W-tw, x-tw/2))
				p.RichText(lx, plot.Y+plot.H+7, 0, ui.Span{Text: txt, Size: axisFontSz, Color: labelColor})
			}
		} else {
			y := plot.Y + plot.H*(1-valScale.Norm(tv))
			if y < plot.Y-1 || y > plot.Y+plot.H+1 {
				continue
			}
			if cfg.showGrid {
				if cfg.gridDashed {
					chart.DrawDashedLine(p, plot.X, y, plot.X+plot.W, y, t.Hairline, gridColor, 3, 3)
				} else {
					p.Line(plot.X, y, plot.X+plot.W, y, t.Hairline, gridColor)
				}
			}
			if cfg.showYAxis {
				txt := fmtVal(tv)
				tw, th := p.MeasureText(0, ui.Span{Text: txt, Size: axisFontSz, Color: labelColor})
				p.RichText(plot.X-8-tw, y-th/2, 0, ui.Span{Text: txt, Size: axisFontSz, Color: labelColor})
			}
		}
	}

	// Zero baseline emphasis
	if valScale.Min <= 0 && valScale.Max >= 0 {
		if isHoriz {
			zx := plot.X + plot.W*valScale.Norm(0)
			p.Line(zx, plot.Y, zx, plot.Y+plot.H, t.Hairline, axisColor)
		} else {
			zy := plot.Y + plot.H*(1-valScale.Norm(0))
			p.Line(plot.X, zy, plot.X+plot.W, zy, t.Hairline, axisColor)
		}
	}

	// 2. Category highlight band (selected + smoothly gliding hover band)
	slotLen := plot.W / float32(catCount)
	if isHoriz {
		slotLen = plot.H / float32(catCount)
	}
	drawCatBandPos := func(pos float32, col ui.Color) {
		if pos < -0.5 || pos > float32(catCount)-0.5 {
			return
		}
		var band ui.Rect
		if isHoriz {
			band = ui.Rect{X: plot.X, Y: plot.Y + pos*slotLen + 2, W: plot.W, H: max(0, slotLen-4)}
		} else {
			band = ui.Rect{X: plot.X + pos*slotLen + 2, Y: plot.Y, W: max(0, slotLen-4), H: plot.H}
		}
		p.Fill(band, col, 6)
	}
	if cfg.highlightCat {
		if selectedCat >= 0 {
			drawCatBandPos(float32(selectedCat), t.Accent.Alpha(0.14))
		}
		if hoverAlpha > 0.01 && hoverCat >= 0 {
			drawCatBandPos(bandPos, t.Hover.Alpha(0.75*hoverAlpha))
		}
	}

	// 3. Category axis labels
	for ci := 0; ci < catCount; ci++ {
		raw := ""
		if ci < len(cfg.categories) {
			raw = cfg.categories[ci]
		}
		txt := fmtCat(ci, raw)
		tc := labelColor
		fw := 400
		if (ci == hoverCat && hoverAlpha > 0.35) || ci == selectedCat {
			tc = t.Foreground
			fw = 600
		}
		if isHoriz {
			if cfg.showYAxis {
				cy := plot.Y + (float32(ci)+0.5)*slotLen
				tw, th := p.MeasureText(0, ui.Span{Text: txt, Size: axisFontSz, Weight: fw, Color: tc})
				p.RichText(plot.X-8-tw, cy-th/2, 0, ui.Span{Text: txt, Size: axisFontSz, Weight: fw, Color: tc})
			}
		} else {
			if cfg.showXAxis {
				cx := plot.X + (float32(ci)+0.5)*slotLen
				tw, _ := p.MeasureText(0, ui.Span{Text: txt, Size: axisFontSz, Weight: fw, Color: tc})
				lx := max(plot.X, min(plot.X+plot.W-tw, cx-tw/2))
				p.RichText(lx, plot.Y+plot.H+7, 0, ui.Span{Text: txt, Size: axisFontSz, Weight: fw, Color: tc})
			}
		}
	}

	// 4. Bars
	bars := computeBars(plot, series, visible, colors, catCount, valScale, cfg, grow, barAnims)
	for _, b := range bars {
		if b.rect.W <= 0.2 || b.rect.H <= 0.2 {
			continue
		}
		focus := float32(0.5)
		if a, ok := barAnims[barKey(b.seriesIdx, b.catIdx)]; ok {
			focus = a.focus
		}
		paintBar(p, b, t, cfg, focus)

		if cfg.showValues {
			txt := fmtVal(b.dispVal)
			valSz := axisFontSz
			if cfg.valuePos == ValueInside {
				tw, th := p.MeasureText(0, ui.Span{Text: txt, Size: valSz, Weight: 600, Color: t.PrimaryText})
				if b.rect.W >= tw+6 && b.rect.H >= th+4 {
					p.RichText(b.rect.X+(b.rect.W-tw)/2, b.rect.Y+(b.rect.H-th)/2, 0, ui.Span{
						Text: txt, Size: valSz, Weight: 600, Color: ui.RGB(255, 255, 255).Alpha(0.95),
					})
				}
			} else {
				tw, th := p.MeasureText(0, ui.Span{Text: txt, Size: valSz, Weight: 500, Color: t.Foreground})
				if isHoriz {
					vx := b.rect.X + b.rect.W + 5
					if !b.positive {
						vx = b.rect.X - tw - 5
					}
					p.RichText(vx, b.rect.Y+(b.rect.H-th)/2, 0, ui.Span{
						Text: txt, Size: valSz, Weight: 500, Color: t.Foreground.Alpha(0.85),
					})
				} else {
					vy := b.rect.Y - th - 4
					if !b.positive {
						vy = b.rect.Y + b.rect.H + 3
					}
					p.RichText(b.rect.X+(b.rect.W-tw)/2, vy, 0, ui.Span{
						Text: txt, Size: valSz, Weight: 500, Color: t.Foreground.Alpha(0.85),
					})
				}
			}
		}
	}

	// 5. Reference lines
	for _, rl := range cfg.refLines {
		if math.IsNaN(rl.Value) || math.IsInf(rl.Value, 0) {
			continue
		}
		rc := rl.Color
		if rc.A == 0 {
			rc = t.Destructive.Alpha(0.75)
		}
		if isHoriz {
			x := plot.X + plot.W*valScale.Norm(rl.Value)
			if x < plot.X || x > plot.X+plot.W {
				continue
			}
			if rl.Dashed {
				chart.DrawDashedLine(p, x, plot.Y, x, plot.Y+plot.H, 1.2, rc, 5, 4)
			} else {
				p.Line(x, plot.Y, x, plot.Y+plot.H, 1.2, rc)
			}
			if rl.Label != "" {
				p.RichText(x+4, plot.Y+2, 0, ui.Span{Text: rl.Label, Size: axisFontSz, Weight: 600, Color: rc})
			}
		} else {
			y := plot.Y + plot.H*(1-valScale.Norm(rl.Value))
			if y < plot.Y || y > plot.Y+plot.H {
				continue
			}
			if rl.Dashed {
				chart.DrawDashedLine(p, plot.X, y, plot.X+plot.W, y, 1.2, rc, 5, 4)
			} else {
				p.Line(plot.X, y, plot.X+plot.W, y, 1.2, rc)
			}
			if rl.Label != "" {
				tw, th := p.MeasureText(0, ui.Span{Text: rl.Label, Size: axisFontSz, Weight: 600, Color: rc})
				ly := y - th - 3
				if ly < plot.Y {
					ly = y + 3
				}
				p.RichText(plot.X+plot.W-tw-4, ly, 0, ui.Span{Text: rl.Label, Size: axisFontSz, Weight: 600, Color: rc})
			}
		}
	}

	// 6. Floating glass tooltip on hover (with smooth glide & fade)
	if cfg.interactive && cfg.showTooltip && hoverAlpha > 0.01 && hoverCat >= 0 && hoverCat < catCount {
		var tipItems []TooltipItem
		var chartItems []chart.TooltipItem

		// Compute total for StackedPercent formatting
		totalAbs := 0.0
		if cfg.mode == StackedPercent {
			for _, si := range visible {
				if hoverCat < len(series[si].Values) {
					v := series[si].Values[hoverCat]
					if !math.IsNaN(v) && !math.IsInf(v, 0) {
						totalAbs += math.Abs(v)
					}
				}
			}
		}

		for _, si := range visible {
			if hoverCat >= len(series[si].Values) {
				continue
			}
			v := series[si].Values[hoverCat]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			col := colors[si]
			if hoverCat < len(series[si].BarColors) && series[si].BarColors[hoverCat].A > 0 {
				col = series[si].BarColors[hoverCat]
			}
			name := series[si].Name
			if name == "" {
				name = fmt.Sprintf("Series %d", si+1)
			}
			disp := v
			if cfg.mode == StackedPercent && totalAbs > 0 {
				disp = (math.Abs(v) / totalAbs) * 100
			}
			fv := fmtVal(disp)
			tipItems = append(tipItems, TooltipItem{
				SeriesIndex: si,
				Name:        name,
				Value:       v,
				Formatted:   fv,
				Color:       col,
			})
			chartItems = append(chartItems, chart.TooltipItem{
				Name:  name,
				Value: fv,
				Color: col,
			})
		}

		if len(chartItems) > 0 {
			rawCat := ""
			if hoverCat < len(cfg.categories) {
				rawCat = cfg.categories[hoverCat]
			}
			title := fmtCat(hoverCat, rawCat)
			if cfg.tooltipFmt != nil {
				title = cfg.tooltipFmt(hoverCat, rawCat, tipItems)
			}
			anchor := ui.Point{X: r.X + hoverPX, Y: r.Y + hoverPY}
			if hoverPX <= 0 && hoverPY <= 0 {
				anchor = ui.Point{X: plot.X + plot.W/2, Y: plot.Y + plot.H/2}
			}
			chart.DrawTooltipAlpha(p, r, anchor, title, chartItems, t, cfg.skin, hoverAlpha)
		}
	}
}

func paintBar(p *ui.Painter, b barGeom, t theme.Theme, cfg config, focus float32) {
	col := b.color
	// Smoothly map focus in [0, 1] -> alpha in [0.46, 0.98] (0.5 -> 0.88).
	var alpha float32
	if focus <= 0.5 {
		alpha = 0.46 + (0.88-0.46)*(focus/0.5)
	} else {
		alpha = 0.88 + (0.98-0.88)*((focus-0.5)/0.5)
	}

	// Liquid & Lens glass bar materials when GlassBars is enabled.
	if cfg.glassBars && !p.Preferences().ReduceTransparency {
		switch cfg.skin {
		case chart.SkinLiquid:
			glass.Glass{Tint: col.Alpha(alpha * 0.85)}.PaintMaterial(p, b.rect, b.radii)
			face.DrawRadii(p, b.rect, b.radii, t.Hairline, ui.Color{}, col.Alpha(0.45), []face.Line{
				{Y: t.Hairline, C: t.PrimaryRim.Alpha(0.65)},
			}, 1)
			return
		case chart.SkinLens:
			refrac := min(float32(18), min(b.rect.W, b.rect.H)*0.5)
			bezel := min(float32(10), min(b.rect.W, b.rect.H)*0.35)
			liquid.Material{
				Style:      liquid.Clear,
				Tint:       col.Alpha(alpha * 0.82),
				Refraction: refrac,
				Bezel:      bezel,
				Specular:   true,
			}.PaintMaterial(p, b.rect, b.radii)
			return
		}
	}

	// Solid glass bar: crisp fill (or subtle gradient) + rim highlight + hairline.
	hairline := theme.Mix(col, t.PrimaryEdge, 55)
	border := t.Hairline
	if b.rect.W <= 2*border || b.rect.H <= 2*border {
		border = 0
	}
	if cfg.barGradient {
		angle := float32(180)
		if cfg.orientation == Horizontal {
			angle = 90
		}
		topCol := col.Alpha(alpha)
		botCol := col.Alpha(alpha * 0.72)
		if !b.positive {
			topCol, botCol = botCol, topCol
		}
		p.Clip(b.rect, max(b.radii[0], max(b.radii[1], max(b.radii[2], b.radii[3]))), func() {
			p.FillGradient(b.rect, ui.LinearGradient{
				Angle: angle,
				From:  topCol,
				To:    botCol,
			}, 0)
		})
		face.DrawRadii(p, b.rect, b.radii, border, ui.Color{}, hairline, []face.Line{
			{Y: t.Hairline, C: t.PrimaryRim},
			{Y: -t.Hairline, C: t.PrimaryUnder},
		}, 1)
		return
	}
	face.DrawRadii(p, b.rect, b.radii, border, col.Alpha(alpha), hairline, []face.Line{
		{Y: t.Hairline, C: t.PrimaryRim},
		{Y: -t.Hairline, C: t.PrimaryUnder},
	}, 1)
}
