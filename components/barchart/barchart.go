// Package barchart draws Solid Glass's vertical and horizontal bar chart
// component for mygo's native UI, supporting Grouped, Stacked, and
// StackedPercent modes across Solid, Liquid, and Lens skins.
//
//	barchart.New([]barchart.Series{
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

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/chart"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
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
	Color  sty.Color
	Dashed bool
}

// TooltipItem describes one visible series entry inside a tooltip.
type TooltipItem struct {
	SeriesIndex int
	Name        string
	Value       float64
	Formatted   string
	Color       sty.Color
}

// Series defines one data series in a bar chart.
type Series struct {
	Name      string
	Values    []float64   // math.NaN() is skipped
	Color     sty.Color   // zero picks automatically from the palette
	BarColors []sty.Color // optional per-category colors (e.g. for single-series charts)
	Hidden    bool        // initial visibility (user can toggle via legend)
}

// Option configures a bar chart before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Title sets the chart header title.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Title[V ui.StringValue](title V) Option {
	fn := values.String(title)
	return optionFunc(func(cfg *config) { cfg.title = fn })
}

// Description sets the muted subtitle shown beneath Title.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Description[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.description = fn })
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
// Accepts a static float32, *ui.Signal[float32], *ui.Memo[float32], or func() float32.
func Height[V values.Float32Value](dip V) Option {
	fn := values.Float32(dip)
	return optionFunc(func(cfg *config) { cfg.height = fn })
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
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func EmptyText[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.emptyText = fn })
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
// on Liquid or Lens. Defaults to true only for a frameless chart.
func GlassBars(glassBars bool) Option {
	return optionFunc(func(cfg *config) { cfg.glassBars, cfg.glassBarsSet = glassBars, true })
}

// Palette overrides the default OKLCH series color palette.
func Palette(colors []sty.Color) Option {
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

// Selected binds a signal to the selected category index (-1 for
// none). Clicking a category updates it.
func Selected(index *ui.Signal[int]) Option {
	return optionFunc(func(cfg *config) { cfg.selected = index })
}

// OnBarClick runs fn when a bar or category is clicked. A category click
// between bars uses the first visible series with a finite value there.
// Empty categories and the margins outside the plot are ignored.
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
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Name[V ui.StringValue](name V) Option {
	fn := values.String(name)
	return optionFunc(func(cfg *config) { cfg.name = fn })
}

// Skin selects the chart card surface skin (Solid, Liquid, or Lens) and
// updates in place without rebuilding the chart when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.customFace = nil
		cfg.skin = chart.SkinFromTheme(ui.Untrack(fn))
	})
}

// Solid draws the chart card in Solid Glass (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.customFace = nil
		cfg.skin = chart.SkinFromTheme(ui.Untrack(fn))
	})
}

// Liquid draws the chart card with mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.customFace = nil
		cfg.skin = chart.SkinFromTheme(ui.Untrack(fn))
	})
}

// Lens draws the chart card with goglass's Liquid Glass optics.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.customFace = nil
		cfg.skin = chart.SkinFromTheme(ui.Untrack(fn))
	})
}

// LiquidWith draws the chart card with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFn = nil
		cfg.skin = chart.SkinCustom
		cfg.customFace = m
	})
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy             face.SurfacePolicy
	title, description func() string
	headerAction       func()
	frameless          bool
	height             func() float32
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
	emptyText   func() string

	barWidth     float32
	barMaxWidth  float32
	barRadius    float32
	barGap       float32
	categoryGap  float32
	barGradient  bool
	glassBars    bool
	glassBarsSet bool
	palette      []sty.Color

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
	selected     *ui.Signal[int]
	onBarClick   func(int, int, float64)
	onHover      func(int, int)

	animated   bool
	name       func() string
	skin       chart.Skin
	skinFn     func() theme.Skin
	customFace ui.Material
}

func (cfg config) resolveSkin() chart.Skin {
	if cfg.policy.Flat() {
		return chart.SkinSolid
	}
	if cfg.customFace != nil {
		return chart.SkinCustom
	}
	if cfg.skinFn != nil {
		return chart.SkinFromTheme(cfg.skinFn())
	}
	return cfg.skin
}

// Chart is a built bar chart element.
type Chart struct {
	ui.Element
	data                           *ui.Signal[*chart.Dataset[Series]]
	hoveredCategory, hoveredSeries *ui.Signal[int]
}

func (ch Chart) HoveredCategory() int { return ch.hoveredCategory.Get() }
func (ch Chart) HoveredSeries() int   { return ch.hoveredSeries.Get() }

// SetSeries replaces the chart data. Supply stable IDs to keep legend
// visibility across reorders. Omit IDs to track by position.
func (ch Chart) SetSeries(items []Series, ids ...string) {
	ch.hoveredCategory.Set(-1)
	ch.hoveredSeries.Set(-1)
	ch.data.Set(chart.Data(items, ids, func(s Series) bool { return s.Hidden }, ch.data.Peek()))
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
	color     sty.Color
	positive  bool
}

// New builds a glass bar chart displaying series with opts applied in order.
func New(series []Series, opts ...Option) Chart {
	c := ui.Current()

	cfg := config{
		includeZero:  true,
		emptyText:    func() string { return "No data" },
		barMaxWidth:  44,
		barRadius:    6,
		barGap:       4,
		categoryGap:  0.28,
		barGradient:  true,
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
	if !cfg.glassBarsSet {
		cfg.glassBars = cfg.frameless
	}
	cfg.categoryGap = max(0.05, min(0.8, cfg.categoryGap))

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == chart.SkinCustom)
	spacing := float32(14)
	if cfg.small {
		spacing = 10
	}
	plotH := func() float32 {
		if cfg.height != nil {
			if h := cfg.height(); h > 0 {
				return h
			}
		}
		if cfg.small {
			return 156
		}
		return 220
	}
	radius := func(t theme.Theme) float32 {
		if cfg.radius > 0 {
			return cfg.radius
		}
		return t.Radius * 1.4
	}

	el := cfg.policy.Column(func() bool {
		return !cfg.frameless && (cfg.resolveSkin() != chart.SkinSolid || readTheme().Blur > 0)
	}).Style(sty.Width(sty.Fill), sty.Shrink(0), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	if !cfg.frameless {
		chart.ApplyFrameReactive(el, readTheme, radius, cfg.resolveSkin, cfg.customFace)
		el.Style(sty.Padding(spacing), sty.Gap(spacing*0.85), sty.Overflow(sty.Clip))
	} else {
		el.Style(sty.Gap(spacing * 0.75))
	}

	ch := Chart{Element: el, data: ui.NewSignal(chart.Data(series, cfg.seriesIDs, func(s Series) bool { return s.Hidden }, nil)), hoveredCategory: ui.NewSignal(-1), hoveredSeries: ui.NewSignal(-1)}
	animate := cfg.animated
	// Only structural changes replace the chart content. Pointer motion and
	// visibility changes update the retained plot in place.
	el.Children(func() {
		ui.DynamicOn(ch.data.Get, func(data *chart.Dataset[Series]) {
			series, seriesStates := data.Items, data.Flags
			isHidden := func(i int) bool { return seriesStates[i].Value.Peek() }
			colorsFor := func(t theme.Theme) []sty.Color {
				out := make([]sty.Color, len(series))
				for i, s := range series {
					out[i] = chart.SeriesColor(s.Color, cfg.palette, i, t.Dark)
				}
				return out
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

			var catCount int
			var visibleSeries []int
			var valScale chart.Scale
			refresh := func() {
				// Determine category count and visible series list.
				catCount = len(cfg.categories)
				visibleSeries = visibleSeries[:0]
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
			}
			refresh()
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

			revision := ui.NewSignal(0)
			renderLegend := func(vertical bool) {
				if !showLegend || len(series) == 0 {
					return
				}
				var container ui.Element
				if vertical {
					container = ui.Column().Style(sty.Gap(6), sty.Shrink(0), sty.Align(sty.Start))
				} else {
					container = ui.Row().Style(sty.Wrap(true), sty.Gap(12), sty.Align(sty.Center))
				}
				container.Children(func() {
					for i, s := range series {
						label := s.Name
						if label == "" {
							label = fmt.Sprintf("Series %d", i+1)
						}
						btn := ui.ButtonBase().Style(sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.Gap(6), sty.Align(sty.Center), sty.Padding(2, 6), sty.Radius(6)).FocusRing(false).Style(sty.Cursor(sty.CursorPointer)).Label("Toggle " + label).Checked(func() bool { return !seriesStates[i].Value.Get() })
						face.FocusInsetFrom(btn, readTheme, func(theme.Theme) float32 { return 6 })

						hidden := seriesStates[i].Value
						hover := ui.NewAnimated(0, motion.Color)
						btn.OnHover(func(in bool) {
							hover.Set(motion.Bool(in))

						}).Style(sty.Background(func() sty.Color { return readTheme().Hover.Alpha(hover.Get()) }), sty.When(hidden, sty.Opacity(0.45)))
						btn.OnClick(func() {
							hidden.Set(!hidden.Peek())

							refresh()
							revision.Set(revision.Peek() + 1)
						})
						seriesColor := s.Color
						btn.Children(func() {
							ui.Box().Style(sty.Width(8), sty.Height(8), sty.Radius(2.5), sty.Background(func() sty.Color { return chart.SeriesColor(seriesColor, cfg.palette, i, readTheme().Dark) }), sty.Shrink(0))
							sz := float32(12)
							if cfg.small {
								sz = 11
							}
							ui.Text(label).Style(sty.FontSize(sz), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
						})
					}
				})
			}
			if cfg.title != nil || cfg.description != nil || cfg.headerAction != nil {
				titleSz := float32(15.5)
				descSz := float32(12.5)
				if cfg.small {
					titleSz = 13.5
					descSz = 11.5
				}
				ui.Show(func() bool {
					return (cfg.title != nil && cfg.title() != "") || (cfg.description != nil && cfg.description() != "") || cfg.headerAction != nil
				}, func() {
					ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Start), sty.Gap(10)).Children(func() {
						ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(2)).Children(func() {
							if cfg.title != nil {
								ui.Show(func() bool { return cfg.title() != "" }, func() {
									ui.Text(cfg.title).Style(sty.FontSize(titleSz), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
								})
							}
							if cfg.description != nil {
								ui.Show(func() bool { return cfg.description() != "" }, func() {
									ui.Text(cfg.description).Style(sty.FontSize(descSz), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
								})
							}
						})
						if cfg.headerAction != nil {
							cfg.headerAction()
						}
					})
				})
			}

			if len(series) == 0 || catCount == 0 {
				ui.Row().Style(sty.Width(sty.Fill), sty.Height(plotH), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
					ui.Text(cfg.emptyText).Style(sty.FontSize(13), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
				})
				return
			}

			if showLegend && cfg.legendPos == LegendTop {
				renderLegend(false)
			}

			buildPlot := func() {
				var plotEl ui.Element
				if cfg.interactive {
					plotEl = ui.ButtonBase().Style(sty.Width(sty.Fill), sty.Height(plotH)).FocusRing(false).Style(sty.Cursor(sty.CursorPointer))
				} else {
					plotEl = ui.Box().Style(sty.Width(sty.Fill), sty.Height(plotH))
				}
				if cfg.name != nil || cfg.title != nil {
					plotEl.Label(func() string {
						if cfg.name != nil {
							if s := cfg.name(); s != "" {
								return s
							}
						}
						if cfg.title != nil {
							if s := cfg.title(); s != "" {
								return s + " chart"
							}
						}
						return ""
					})
				}

				entry := ui.NewAnimated(1, ui.Smooth)
				if animate {
					entry = motion.Enter(plotEl, ui.Animation{
						Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.08},
					})
				}
				alpha := ui.NewAnimated(0, motion.Color)
				display := -1
				glide := ui.Animation{Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: 0.08}}
				tipX, tipY := ui.NewAnimated(0, glide), ui.NewAnimated(0, glide)
				band := ui.NewAnimated(0, glide)
				clickPulse := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.22}})
				clicked := int64(-1)
				if cfg.interactive {
					firstSeriesAt := func(cat int) int {
						for _, si := range visibleSeries {
							data := series[si].Values
							if cat >= 0 && cat < len(data) && !math.IsNaN(data[cat]) && !math.IsInf(data[cat], 0) {
								return si
							}
						}
						return -1
					}
					chart.Interact(plotEl, func(px, py float32, ok bool) {
						hoveredCat, hoveredSeries := -1, -1
						bounds := plotEl.LayoutBounds()
						plotRect := ui.Rect{
							X: padLeft,
							Y: padTop,
							W: bounds.W - padLeft - padRight,
							H: bounds.H - padTop - padBottom,
						}
						if ok && plotRect.W > 4 && plotRect.H > 4 {
							if px >= plotRect.X && px <= plotRect.X+plotRect.W && py >= plotRect.Y && py <= plotRect.Y+plotRect.H {

								if cfg.orientation == Horizontal {
									slot := plotRect.H / float32(catCount)
									hoveredCat = max(0, min(catCount-1, int((py-plotRect.Y)/slot)))
								} else {
									slot := plotRect.W / float32(catCount)
									hoveredCat = max(0, min(catCount-1, int((px-plotRect.X)/slot)))
								}
								// Match specific bar under pointer when possible.
								bars := computeBars(plotRect, series, visibleSeries, colorsFor(ui.Untrack(readTheme)), catCount, valScale, cfg, 1, nil)
								for _, b := range bars {
									if px >= b.rect.X && px <= b.rect.X+b.rect.W && py >= b.rect.Y && py <= b.rect.Y+b.rect.H {
										hoveredSeries = b.seriesIdx
										hoveredCat = b.catIdx
										break
									}
								}
								if hoveredSeries < 0 {
									hoveredSeries = firstSeriesAt(hoveredCat)
								}
							}
						}

						if hoveredCat >= 0 {
							display = hoveredCat
							if !animate || alpha.Peek() <= 0.01 {
								band.Jump(float32(display))
								tipX.Jump(px)
								tipY.Jump(py)
							} else {
								band.Set(float32(display))
								tipX.Set(px)
								tipY.Set(py)
							}
						}
						if animate {
							alpha.Set(motion.Bool(hoveredCat >= 0))
						} else {
							alpha.Jump(motion.Bool(hoveredCat >= 0))
						}
						if ch.hoveredCategory.Peek() != hoveredCat || ch.hoveredSeries.Peek() != hoveredSeries {
							ch.hoveredCategory.Set(hoveredCat)
							ch.hoveredSeries.Set(hoveredSeries)
							if cfg.onHover != nil {
								cfg.onHover(hoveredSeries, hoveredCat)
							}
						}
					}, func(fromPointer bool) {
						clickCat, clickSeries := ch.hoveredCategory.Peek(), ch.hoveredSeries.Peek()
						if !fromPointer && clickCat < 0 {
							for cat := 0; cat < catCount; cat++ {
								if si := firstSeriesAt(cat); si >= 0 {
									clickCat, clickSeries = cat, si
									break
								}
							}
						}
						if clickCat >= 0 && clickSeries >= 0 {

							if cfg.selected != nil {
								cfg.selected.Set(clickCat)
							}
							clicked = barKey(clickSeries, clickCat)
							if animate {
								clickPulse.Jump(1)
								clickPulse.Set(0)
							}
							val := series[clickSeries].Values[clickCat]
							if cfg.onBarClick != nil {
								cfg.onBarClick(clickSeries, clickCat, val)
							}
						}

					})
				}
				// Keep the springs in the plot's scope. A watch owns and disposes
				// any resources it creates when its inputs change.
				type barMotion struct{ from, to, focus, lift *ui.Animated }
				motions := make(map[int64]barMotion)
				bars := computeBarAnims(series, visibleSeries, catCount, valScale, cfg, -1, -1)
				growth := entry
				if animate {
					morph := ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.08}}
					lift := ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.14}}
					// All bars follow the same entry spring, then morph independently.
					growth = ui.AnimateTo(entry.Get, morph)
					for si, values := range series {
						for ci, value := range values.Values {
							if math.IsNaN(value) || math.IsInf(value, 0) {
								continue
							}
							k := barKey(si, ci)
							b, ok := bars[k]
							if !ok {
								b.focus = .5
							}
							motions[k] = barMotion{
								from:  ui.NewAnimated(b.fromNorm, morph),
								to:    ui.NewAnimated(b.toNorm, morph),
								focus: ui.NewAnimated(b.focus, motion.Color),
								lift:  ui.NewAnimated(b.lift, lift),
							}
						}
					}
				}
				type state struct{ revision, category, series int }
				ui.Watch(func() state { return state{revision.Get(), ch.hoveredCategory.Get(), ch.hoveredSeries.Get()} }, func(s, _ state) {
					bars = computeBarAnims(series, visibleSeries, catCount, valScale, cfg, s.category, s.series)
					for k, b := range bars {
						if v, ok := motions[k]; ok {
							v.from.Set(b.fromNorm)
							v.to.Set(b.toNorm)
							v.focus.Set(b.focus)
							v.lift.Set(b.lift)
						}
					}
					plotEl.Repaint()
				})
				ui.Effect(func() {
					readTheme()
					cfg.resolveSkin()
					revision.Get()
					growth.Get()
					alpha.Get()
					band.Get()
					tipX.Get()
					tipY.Get()
					clickPulse.Get()
					if cfg.selected != nil {
						cfg.selected.Get()
					}
					for _, v := range motions {
						v.from.Get()
						v.to.Get()
						v.focus.Get()
						v.lift.Get()
					}
					plotEl.Repaint()
				})
				frame := make(map[int64]barAnim)
				plotEl.Draw(func(p *ui.Painter, r ui.Rect) {
					t := ui.Untrack(readTheme)
					colors := colorsFor(t)
					grow := growth.Peek()
					clear(frame)
					base := valScale.Norm(math.Max(valScale.Min, math.Min(valScale.Max, 0)))
					for k, b := range bars {
						if v, ok := motions[k]; ok {
							b = barAnim{v.from.Peek(), v.to.Peek(), v.focus.Peek(), v.lift.Peek()}
						}
						b.fromNorm = base + (b.fromNorm-base)*grow
						b.toNorm = base + (b.toNorm-base)*grow
						if k == clicked {
							b.lift += clickPulse.Peek() * 1.4
						}
						frame[k] = b
					}
					selected := -1
					if cfg.selected != nil {
						selected = cfg.selected.Peek()
					}
					drawPlot(p, r, t, cfg, series, visibleSeries, colors, catCount, valScale, padTop, padRight, padBottom, padLeft, fmtCat, fmtVal, grow, frame, display, alpha.Peek(), band.Peek(), selected, tipX.Peek(), tipY.Peek())
				})
			}
			if showLegend && cfg.legendPos == LegendRight {
				ui.Row().Style(sty.Width(sty.Fill), sty.Gap(14), sty.Align(sty.Start)).Children(func() {
					ui.Column().Style(sty.Grow(1), sty.Shrink(1)).Children(buildPlot)
					renderLegend(true)
				})
			} else {
				buildPlot()
				if showLegend && cfg.legendPos == LegendBottom {
					renderLegend(false)
				}
			}

		})
	})
	return ch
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

func computeBarAnims(
	series []Series,
	visible []int,
	catCount int,
	valScale chart.Scale,
	cfg config,
	hoverCat, hoverSeries int,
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

		out[k] = barAnim{targetFrom, targetTo, targetFocus, targetLift}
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
				toN := valScale.Norm(v)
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
				fromV = posAcc
				posAcc += v
				toV = posAcc
			} else {
				fromV = negAcc
				negAcc += v
				toV = negAcc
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
	colors []sty.Color,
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

	colorOf := func(si, ci int) sty.Color {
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
	colors []sty.Color,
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
				tw, _ := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelColor))})
				lx := max(plot.X, min(plot.X+plot.W-tw, x-tw/2))
				p.RichText(lx, plot.Y+plot.H+7, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelColor))})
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
				tw, th := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelColor))})
				p.RichText(plot.X-8-tw, y-th/2, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelColor))})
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
	drawCatBandPos := func(pos float32, col sty.Color) {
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
				tw, th := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(fw), sty.TextColor(tc))})
				p.RichText(plot.X-8-tw, cy-th/2, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(fw), sty.TextColor(tc))})
			}
		} else {
			if cfg.showXAxis {
				cx := plot.X + (float32(ci)+0.5)*slotLen
				tw, _ := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(fw), sty.TextColor(tc))})
				lx := max(plot.X, min(plot.X+plot.W-tw, cx-tw/2))
				p.RichText(lx, plot.Y+plot.H+7, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(fw), sty.TextColor(tc))})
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
				tw, th := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(valSz), sty.FontWeight(600), sty.TextColor(t.PrimaryText))})
				if b.rect.W >= tw+6 && b.rect.H >= th+4 {
					p.RichText(b.rect.X+(b.rect.W-tw)/2, b.rect.Y+(b.rect.H-th)/2, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(valSz), sty.FontWeight(600), sty.TextColor(sty.RGB(255, 255, 255).Alpha(0.95)))})
				}
			} else {
				tw, th := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(valSz), sty.FontWeight(500), sty.TextColor(t.Foreground))})
				if isHoriz {
					vx := b.rect.X + b.rect.W + 5
					if !b.positive {
						vx = b.rect.X - tw - 5
					}
					p.RichText(vx, b.rect.Y+(b.rect.H-th)/2, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(valSz), sty.FontWeight(500), sty.TextColor(t.Foreground.Alpha(0.85)))})
				} else {
					vy := b.rect.Y - th - 4
					if !b.positive {
						vy = b.rect.Y + b.rect.H + 3
					}
					p.RichText(b.rect.X+(b.rect.W-tw)/2, vy, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(valSz), sty.FontWeight(500), sty.TextColor(t.Foreground.Alpha(0.85)))})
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
				p.RichText(x+4, plot.Y+2, 0, ui.Span{Text: rl.Label, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(600), sty.TextColor(rc))})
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
				tw, th := chart.Measure(p, 0, ui.Span{Text: rl.Label, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(600), sty.TextColor(rc))})
				ly := y - th - 3
				if ly < plot.Y {
					ly = y + 3
				}
				p.RichText(plot.X+plot.W-tw-4, ly, 0, ui.Span{Text: rl.Label, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(600), sty.TextColor(rc))})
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
			chart.DrawTooltipAlpha(p, r, anchor, title, chartItems, t, ui.Untrack(cfg.resolveSkin), hoverAlpha)
		}
	}
}

func paintBar(p *ui.Painter, b barGeom, t theme.Theme, cfg config, focus float32) {
	col := b.color
	sk := ui.Untrack(cfg.resolveSkin)
	// Smoothly map focus in [0, 1] -> alpha in [0.46, 0.98] (0.5 -> 0.88).
	var alpha float32
	if focus <= 0.5 {
		alpha = 0.46 + (0.88-0.46)*(focus/0.5)
	} else {
		alpha = 0.88 + (0.98-0.88)*((focus-0.5)/0.5)
	}

	// Liquid & Lens glass bar materials when GlassBars is enabled.
	if sk == chart.SkinLiquid || sk == chart.SkinLens {
		if !cfg.glassBars || p.Preferences().ReduceTransparency || p.Preferences().HighContrast {
			corner.Fill(p, b.rect, b.radii, col.Alpha(alpha))
			return
		}
		switch sk {
		case chart.SkinLiquid:
			face.Liquid{Tint: col.Alpha(alpha * 0.85)}.PaintMaterial(p, b.rect, b.radii)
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
		paint := func() {
			p.FillGradient(b.rect, ui.LinearGradient{
				Angle: angle,
				From:  topCol,
				To:    botCol,
			}, 0)
		}
		if sk == chart.SkinSolid {
			corner.Clip(p, b.rect, b.radii, paint)
		} else {
			p.Clip(b.rect, max(b.radii[0], b.radii[1], b.radii[2], b.radii[3]), paint)
		}
		face.ControlRadii(p, b.rect, b.radii, border, sty.Color{}, hairline, []face.Line{
			{Y: t.Hairline, C: t.PrimaryRim},
			{Y: -t.Hairline, C: t.PrimaryUnder},
		}, t)
		return
	}
	face.ControlRadii(p, b.rect, b.radii, border, col.Alpha(alpha), hairline, []face.Line{
		{Y: t.Hairline, C: t.PrimaryRim},
		{Y: -t.Hairline, C: t.PrimaryUnder},
	}, t)
}
