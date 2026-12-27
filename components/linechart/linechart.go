// Package linechart draws Solid Glass's line and area chart component for
// mygo's native UI, supporting Solid, Liquid and Lens skins alongside rich
// visual, data and interactive configuration.
//
//	linechart.New([]linechart.Series{
//		{Name: "Revenue", Data: []float64{120, 148, 139, 175, 210, 245}},
//		{Name: "Cost", Data: []float64{80, 92, 88, 102, 118, 126}, Dashed: true},
//	},
//		linechart.Title("Monthly Growth"),
//		linechart.Labels([]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}),
//		linechart.Smooth(true),
//		linechart.AreaFill(true),
//	)
package linechart

import (
	"fmt"
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/chart"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// LegendPos places the chart legend relative to the plot canvas.
type LegendPos = chart.LegendPos

const (
	LegendTop    = chart.LegendTop
	LegendBottom = chart.LegendBottom
	LegendRight  = chart.LegendRight
)

// ReferenceLine draws a horizontal threshold, average, or target line across
// the plot area.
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

// Series defines one data line in a line chart.
type Series struct {
	Name        string
	Data        []float64 // math.NaN() represents a missing point
	Color       sty.Color // zero value picks automatically from the palette
	LineWidth   float32   // 0 uses chart default
	Dashed      bool
	DashPattern []float32 // custom dash lengths when Dashed is true (default 6, 4)
	Smooth      *bool     // non-nil overrides chart-level Smooth
	ShowArea    *bool     // non-nil overrides chart-level AreaFill
	AreaOpacity float32   // 0 uses chart default
	ShowPoints  *bool     // non-nil overrides chart-level ShowPoints
	PointRadius float32   // 0 uses chart default
	Hidden      bool      // initial visibility (user can toggle via legend)
}

// Bool returns a pointer to v for optional Series fields such as Smooth,
// ShowArea, and ShowPoints.
func Bool(v bool) *bool { return &v }

// Option configures a line chart before New builds it.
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

// Height sets the plot canvas height in DIPs (default 220, or 150 when Small).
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

// Labels sets the X-axis category/time labels corresponding to data indices.
func Labels(labels []string) Option {
	return optionFunc(func(cfg *config) { cfg.labels = labels })
}

// YRange fixes both the minimum and maximum bounds of the Y axis.
func YRange(minVal, maxVal float64) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasYMin, cfg.hasYMax = true, true
		cfg.yMin, cfg.yMax = minVal, maxVal
	})
}

// YMin fixes the lower bound of the Y axis.
func YMin(minVal float64) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasYMin = true
		cfg.yMin = minVal
	})
}

// YMax fixes the upper bound of the Y axis.
func YMax(maxVal float64) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasYMax = true
		cfg.yMax = maxVal
	})
}

// IncludeZero ensures 0 is included in the computed Y-axis scale (default true).
func IncludeZero(include bool) Option {
	return optionFunc(func(cfg *config) { cfg.includeZero = include })
}

// ConnectNulls connects across NaN values instead of breaking the line.
func ConnectNulls(connect bool) Option {
	return optionFunc(func(cfg *config) { cfg.connectNulls = connect })
}

// ReferenceLines adds horizontal threshold/target lines across the plot.
func ReferenceLines(lines ...ReferenceLine) Option {
	return optionFunc(func(cfg *config) { cfg.refLines = append(cfg.refLines, lines...) })
}

// EmptyText sets the fallback message shown when no series data is present.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func EmptyText[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.emptyText = fn })
}

// Smooth enables monotone cubic spline smoothing between points.
func Smooth(smooth bool) Option {
	return optionFunc(func(cfg *config) { cfg.smooth = smooth })
}

// Stepped renders horizontal-then-vertical step segments between points.
func Stepped(stepped bool) Option {
	return optionFunc(func(cfg *config) { cfg.stepped = stepped })
}

// LineWidth sets the default stroke width for series lines (default 2.2 DIPs).
func LineWidth(width float32) Option {
	return optionFunc(func(cfg *config) { cfg.lineWidth = width })
}

// AreaFill fills the area beneath each series line down to the baseline.
func AreaFill(fill bool) Option {
	return optionFunc(func(cfg *config) { cfg.areaFill = fill })
}

// AreaGradient toggles vertical fade-out gradient on area fills (default true).
func AreaGradient(grad bool) Option {
	return optionFunc(func(cfg *config) { cfg.areaGradient = grad })
}

// AreaOpacity sets the peak opacity for area fills (default 0.24).
func AreaOpacity(alpha float32) Option {
	return optionFunc(func(cfg *config) { cfg.areaOpacity = alpha })
}

// ShowPoints draws circular markers at every data point.
func ShowPoints(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showPoints = show })
}

// PointRadius sets the default radius of data point markers (default 3.5 DIPs).
func PointRadius(r float32) Option {
	return optionFunc(func(cfg *config) { cfg.pointRadius = r })
}

// HollowPoints draws markers with a card-colored inner core and colored stroke
// (default true).
func HollowPoints(hollow bool) Option {
	return optionFunc(func(cfg *config) { cfg.hollowPoints = hollow })
}

// Palette overrides the default OKLCH series color palette.
func Palette(colors []sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.palette = colors })
}

// ShowGrid toggles horizontal grid lines (default true).
func ShowGrid(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.gridH = show })
}

// GridHorizontal toggles horizontal grid lines (default true).
func GridHorizontal(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.gridH = show })
}

// GridVertical toggles vertical grid lines (default false).
func GridVertical(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.gridV = show })
}

// GridDashed draws grid lines with a dashed stroke (default true).
func GridDashed(dashed bool) Option {
	return optionFunc(func(cfg *config) { cfg.gridDashed = dashed })
}

// ShowXAxis toggles X-axis labels and baseline (default true).
func ShowXAxis(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showXAxis = show })
}

// ShowYAxis toggles Y-axis tick labels (default true).
func ShowYAxis(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showYAxis = show })
}

// YTicks suggests the number of Y-axis ticks (default 5).
func YTicks(count int) Option {
	return optionFunc(func(cfg *config) { cfg.yTicks = count })
}

// XLabelFormatter customizes X-axis label text for index and raw label.
func XLabelFormatter(fn func(index int, label string) string) Option {
	return optionFunc(func(cfg *config) { cfg.xFormatter = fn })
}

// YLabelFormatter customizes Y-axis tick label and default tooltip number formatting.
func YLabelFormatter(fn func(value float64) string) Option {
	return optionFunc(func(cfg *config) { cfg.yFormatter = fn })
}

// ShowValues renders formatted numeric values above data points.
func ShowValues(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showValues = show })
}

// ShowLegend toggles the interactive series legend (default true when >1 series
// or any series has a name).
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

// Interactive enables pointer hover crosshair, tooltips and point clicks
// (default true).
func Interactive(interactive bool) Option {
	return optionFunc(func(cfg *config) { cfg.interactive = interactive })
}

// ShowCrosshair draws a vertical guide line at the hovered X index (default true).
func ShowCrosshair(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showCrosshair = show })
}

// ShowTooltip displays a floating glass tooltip while hovering (default true).
func ShowTooltip(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showTooltip = show })
}

// TooltipFormatter overrides the default tooltip title line.
func TooltipFormatter(fn func(index int, label string, items []TooltipItem) string) Option {
	return optionFunc(func(cfg *config) { cfg.tooltipFmt = fn })
}

// HoveredIndex binds a signal updated with the hovered X index (-1
// when not hovering).
func HoveredIndex(index *ui.Signal[int]) Option {
	return optionFunc(func(cfg *config) { cfg.hoveredIndex = index })
}

// OnHover runs fn whenever the hovered X index changes.
func OnHover(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onHover = fn })
}

// OnPointClick runs fn when the user clicks on the plot area, reporting the
// closest visible series index, X index, and value. Plot margins are ignored.
// Keyboard activation without a hover uses the first X index.
func OnPointClick(fn func(seriesIdx, pointIdx int, value float64)) Option {
	return optionFunc(func(cfg *config) { cfg.onPointClick = fn })
}

// Animated enables smooth entry reveal animation, respecting ReduceMotion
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

	labels       []string
	hasYMin      bool
	hasYMax      bool
	yMin, yMax   float64
	includeZero  bool
	connectNulls bool
	refLines     []ReferenceLine
	emptyText    func() string

	smooth       bool
	stepped      bool
	lineWidth    float32
	areaFill     bool
	areaGradient bool
	areaOpacity  float32
	showPoints   bool
	pointRadius  float32
	hollowPoints bool
	palette      []sty.Color

	gridH, gridV bool
	gridDashed   bool
	showXAxis    bool
	showYAxis    bool
	yTicks       int
	xFormatter   func(int, string) string
	yFormatter   func(float64) string
	showValues   bool

	hasShowLegend bool
	showLegend    bool
	legendPos     LegendPos
	seriesIDs     []string

	interactive   bool
	showCrosshair bool
	showTooltip   bool
	tooltipFmt    func(int, string, []TooltipItem) string
	hoveredIndex  *ui.Signal[int]
	onHover       func(int)
	onPointClick  func(int, int, float64)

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

// Chart is a built line chart element.
type Chart struct {
	ui.Element
	data         *ui.Signal[*chart.Dataset[Series]]
	hoveredIndex *ui.Signal[int]
}

// HoveredIndex returns the current index or -1 outside the plot.
func (ch Chart) HoveredIndex() int { return ch.hoveredIndex.Get() }

// SetSeries replaces the chart data. Supply stable IDs to keep legend
// visibility across reorders. Omit IDs to track by position.
func (ch Chart) SetSeries(items []Series, ids ...string) {
	ch.hoveredIndex.Set(-1)
	ch.data.Set(chart.Data(items, ids, func(s Series) bool { return s.Hidden }, ch.data.Peek()))
}

// New builds a glass line chart displaying series with opts applied in order.
func New(series []Series, opts ...Option) Chart {
	c := ui.Current()

	cfg := config{
		includeZero:   true,
		emptyText:     func() string { return "No data" },
		lineWidth:     2.2,
		areaGradient:  true,
		areaOpacity:   0.24,
		pointRadius:   3.5,
		hollowPoints:  true,
		gridH:         true,
		gridDashed:    true,
		showXAxis:     true,
		showYAxis:     true,
		yTicks:        5,
		interactive:   true,
		showCrosshair: true,
		showTooltip:   true,
		animated:      true,
	}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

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
			return 150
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

	ch := Chart{Element: el, data: ui.NewSignal(chart.Data(series, cfg.seriesIDs, func(s Series) bool { return s.Hidden }, nil)), hoveredIndex: ui.NewSignal(-1)}
	if cfg.hoveredIndex != nil {
		ch.hoveredIndex = cfg.hoveredIndex
	}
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

			// Determine whether to show legend.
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

			var pointCount int
			var yScale chart.Scale
			refresh := func() {
				// Compute max point count and Y domain across visible series + reference lines.
				pointCount = 0
				dataMin := math.Inf(1)
				dataMax := math.Inf(-1)
				hasValidData := false
				for i, s := range series {
					if len(s.Data) > pointCount {
						pointCount = len(s.Data)
					}
					if isHidden(i) {
						continue
					}
					for _, v := range s.Data {
						if math.IsNaN(v) || math.IsInf(v, 0) {
							continue
						}
						hasValidData = true
						if v < dataMin {
							dataMin = v
						}
						if v > dataMax {
							dataMax = v
						}
					}
				}
				if hasValidData {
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

				yScale = chart.ComputeScale(dataMin, dataMax, cfg.yTicks, cfg.includeZero, cfg.hasYMin, cfg.hasYMax, cfg.yMin, cfg.yMax)
			}
			refresh()
			fmtY := cfg.yFormatter
			if fmtY == nil {
				fmtY = chart.FormatNumber
			}
			fmtX := cfg.xFormatter
			if fmtX == nil {
				fmtX = func(idx int, lbl string) string {
					if lbl != "" {
						return lbl
					}
					return fmt.Sprintf("%d", idx+1)
				}
			}

			// Compute plot insets.
			padTop, padRight, padBottom, padLeft := float32(12), float32(14), float32(26), float32(44)
			if cfg.small {
				padTop, padRight, padBottom, padLeft = 8, 10, 22, 38
			}
			if !cfg.showXAxis {
				padBottom = 10
			}
			if !cfg.showYAxis {
				padLeft = 12
			}
			if cfg.showValues {
				padTop = max(padTop, 20)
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
							ui.Box().Style(sty.Width(8), sty.Height(8), sty.Radius(4), sty.Background(func() sty.Color { return chart.SeriesColor(seriesColor, cfg.palette, i, readTheme().Dark) }), sty.Shrink(0))
							sz := float32(12)
							if cfg.small {
								sz = 11
							}
							ui.Text(label).Style(sty.FontSize(sz), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
						})
					}
				})
			}
			// Header section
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

			// Empty fallback
			if len(series) == 0 || pointCount == 0 {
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
						Duration: 520 * time.Millisecond,
						Ease:     ui.EaseOut,
					})
				}
				alpha := ui.NewAnimated(0, motion.Color)
				display := -1
				glide := ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.06}}
				tipX, tipY := ui.NewAnimated(0, glide), ui.NewAnimated(0, glide)
				visibility := make([]*ui.Animated, len(series))
				for i := range series {
					visibility[i] = ui.NewAnimated(motion.Bool(!isHidden(i)), motion.Color)
				}
				ui.Watch(revision.Get, func(_, _ int) {
					for i, v := range visibility {
						if animate {
							v.Set(motion.Bool(!isHidden(i)))
						} else {
							v.Jump(motion.Bool(!isHidden(i)))
						}
					}
					plotEl.Repaint()
				})
				ripple := ui.NewAnimated(1, ui.Animation{Duration: 380 * time.Millisecond, Ease: ui.EaseOut})
				clickSeries, clickPoint := -1, -1
				var hoverPY float32
				pointerOver := false
				if cfg.interactive {
					chart.Interact(plotEl, func(px, py float32, ok bool) {
						hoveredIdx := -1
						pointerOver = false
						if ok {
							bounds := plotEl.LayoutBounds()
							if bounds.W > padLeft+padRight && bounds.H > padTop+padBottom {
								plotW := bounds.W - padLeft - padRight
								relX := px - padLeft
								if relX >= 0 && relX <= plotW && py >= padTop && py <= bounds.H-padBottom {
									pointerOver = true
									hoverPY = py
									if pointCount == 1 {
										hoveredIdx = 0
									} else {
										frac := relX / plotW
										idx := int(math.Round(float64(frac) * float64(pointCount-1)))
										idx = max(0, min(pointCount-1, idx))
										hoveredIdx = idx
									}
								}
							}
						}

						if hoveredIdx >= 0 {
							display = hoveredIdx
							norm := float32(0.5)
							if pointCount > 1 {
								norm = float32(display) / float32(pointCount-1)
							}
							if !animate || alpha.Peek() <= 0.01 {
								tipX.Jump(norm)
								tipY.Jump(py)
							} else {
								tipX.Set(norm)
								tipY.Set(py)
							}
						}
						if animate {
							alpha.Set(motion.Bool(hoveredIdx >= 0))
						} else {
							alpha.Jump(motion.Bool(hoveredIdx >= 0))
						}
						if ch.hoveredIndex.Peek() != hoveredIdx {
							ch.hoveredIndex.Set(hoveredIdx)
							if cfg.onHover != nil {
								cfg.onHover(hoveredIdx)
							}
						}
					}, func(fromPointer bool) {
						hoveredIdx := ch.hoveredIndex.Peek()
						clickIdx := hoveredIdx
						if !fromPointer && clickIdx < 0 && pointCount > 0 {
							clickIdx = 0
						}
						if clickIdx >= 0 {
							bounds := plotEl.LayoutBounds()
							plotHAvail := max(bounds.H-padTop-padBottom, 1)
							bestSeries := -1
							bestDist := float32(math.MaxFloat32)
							bestVal := 0.0
							for si, s := range series {
								if isHidden(si) || clickIdx >= len(s.Data) {
									continue
								}
								v := s.Data[clickIdx]
								if math.IsNaN(v) || math.IsInf(v, 0) {
									continue
								}
								py := padTop + plotHAvail*(1-yScale.Norm(v))
								d := float32(math.Abs(float64(py - hoverPY)))
								if !pointerOver || d < bestDist {
									bestDist = d
									bestSeries = si
									bestVal = v
									if !pointerOver {
										break
									}
								}
							}
							if bestSeries >= 0 {

								clickSeries, clickPoint = bestSeries, clickIdx
								if animate {
									ripple.Jump(0)
									ripple.Set(1)
								}
								if cfg.onPointClick != nil {
									cfg.onPointClick(bestSeries, clickIdx, bestVal)
								}
							}
						}

					})
				}
				ui.Effect(func() {
					readTheme()
					alpha.Get()
					tipX.Get()
					tipY.Get()
					ripple.Get()
					for _, v := range visibility {
						v.Get()
					}
					plotEl.Repaint()
				})
				seriesAlpha := make([]float32, len(series))
				plotEl.Draw(func(p *ui.Painter, r ui.Rect) {
					t := ui.Untrack(readTheme)
					colors := colorsFor(t)
					for i, v := range visibility {
						seriesAlpha[i] = v.Peek()
					}
					drawPlot(p, r, t, cfg, series, colors, seriesAlpha, yScale, pointCount,
						padTop, padRight, padBottom, padLeft, fmtX, fmtY, entry.Peek(), display, alpha.Peek(), tipX.Peek(), tipY.Peek(),
						ripple.Peek(), clickSeries, clickPoint)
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
func drawPlot(
	p *ui.Painter,
	r ui.Rect,
	t theme.Theme,
	cfg config,
	series []Series,
	colors []sty.Color,
	seriesAlpha []float32,
	yScale chart.Scale,
	pointCount int,
	padTop, padRight, padBottom, padLeft float32,
	fmtX func(int, string) string,
	fmtY func(float64) string,
	reveal float32,
	hoverIdx int,
	hoverAlpha float32,
	glideNormX, glideTipY float32,
	ripple float32,
	clickSeries, clickPoint int,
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

	xAt := func(i int) float32 {
		if pointCount <= 1 {
			return plot.X + plot.W/2
		}
		return plot.X + plot.W*float32(i)/float32(pointCount-1)
	}
	yAt := func(v float64) float32 {
		return plot.Y + plot.H*(1-yScale.Norm(v))
	}

	axisFontSz := float32(10.5)
	if cfg.small {
		axisFontSz = 9.5
	}
	gridColor := t.Border.Alpha(0.55)
	axisColor := t.Border.Alpha(0.85)
	labelColor := t.MutedText

	// 1. Horizontal grid lines & Y-axis labels
	for _, tv := range yScale.Ticks {
		y := yAt(tv)
		if y < plot.Y-1 || y > plot.Y+plot.H+1 {
			continue
		}
		if cfg.gridH {
			if cfg.gridDashed {
				chart.DrawDashedLine(p, plot.X, y, plot.X+plot.W, y, t.Hairline, gridColor, 3, 3)
			} else {
				p.Line(plot.X, y, plot.X+plot.W, y, t.Hairline, gridColor)
			}
		}
		if cfg.showYAxis {
			txt := fmtY(tv)
			tw, th := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelColor))})
			p.RichText(plot.X-8-tw, y-th/2, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelColor))})
		}
	}

	// 2. Vertical grid lines & X-axis labels (with overlap avoidance)
	if cfg.showXAxis {
		p.Line(plot.X, plot.Y+plot.H, plot.X+plot.W, plot.Y+plot.H, t.Hairline, axisColor)
	}
	if pointCount > 0 && (cfg.gridV || cfg.showXAxis) {
		step := 1
		if pointCount > 1 {
			// Estimate max label count that fits cleanly (~54 DIPs per label).
			maxLabels := max(2, int(plot.W/54))
			if pointCount > maxLabels {
				step = int(math.Ceil(float64(pointCount-1) / float64(maxLabels-1)))
			}
		}
		for i := 0; i < pointCount; i++ {
			x := xAt(i)
			isTick := i%step == 0 || i == pointCount-1
			if cfg.gridV && isTick {
				if cfg.gridDashed {
					chart.DrawDashedLine(p, x, plot.Y, x, plot.Y+plot.H, t.Hairline, gridColor, 3, 3)
				} else {
					p.Line(x, plot.Y, x, plot.Y+plot.H, t.Hairline, gridColor)
				}
			}
			if cfg.showXAxis && isTick {
				// Avoid crowding the last label right against the previous tick.
				if i == pointCount-1 && i%step != 0 && pointCount > 2 {
					prevX := xAt(i - (i % step))
					if x-prevX < 34 {
						continue
					}
				}
				raw := ""
				if i < len(cfg.labels) {
					raw = cfg.labels[i]
				}
				txt := fmtX(i, raw)
				tw, _ := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelColor))})
				lx := x - tw/2
				if lx < plot.X {
					lx = plot.X
				}
				if lx+tw > plot.X+plot.W {
					lx = plot.X + plot.W - tw
				}
				p.RichText(lx, plot.Y+plot.H+7, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.TextColor(labelColor))})
			}
		}
	}

	// 3. Reference lines
	for _, rl := range cfg.refLines {
		if math.IsNaN(rl.Value) || math.IsInf(rl.Value, 0) {
			continue
		}
		y := yAt(rl.Value)
		if y < plot.Y || y > plot.Y+plot.H {
			continue
		}
		rc := rl.Color
		if rc.A == 0 {
			rc = t.Destructive.Alpha(0.75)
		}
		if rl.Dashed {
			chart.DrawDashedLine(p, plot.X, y, plot.X+plot.W, y, 1.2, rc, 5, 4)
		} else {
			p.Line(plot.X, y, plot.X+plot.W, y, 1.2, rc)
		}
		if rl.Label != "" {
			tw, th := chart.Measure(p, 0, ui.Span{Text: rl.Label, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(600), sty.TextColor(rc))})
			lx := plot.X + plot.W - tw - 4
			ly := y - th - 3
			if ly < plot.Y {
				ly = y + 3
			}
			p.RichText(lx, ly, 0, ui.Span{Text: rl.Label, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(600), sty.TextColor(rc))})
		}
	}

	// 4. Series areas, lines, points and optional value labels (clipped for reveal animation)
	revealClip := ui.Rect{
		X: plot.X - 8,
		Y: plot.Y - 16,
		W: (plot.W + 16) * max(0, min(1, reveal)),
		H: plot.H + 32,
	}
	baseY := yAt(math.Max(yScale.Min, math.Min(yScale.Max, 0)))
	if yScale.Min > 0 {
		baseY = plot.Y + plot.H
	}

	p.Clip(revealClip, 0, func() {
		for si, s := range series {
			vis := seriesAlpha[si]
			if vis <= 0.01 || len(s.Data) == 0 {
				continue
			}
			col := colors[si].Alpha(vis)
			lw := s.LineWidth
			if lw <= 0 {
				lw = cfg.lineWidth
			}
			smooth := cfg.smooth
			if s.Smooth != nil {
				smooth = *s.Smooth
			}
			showArea := cfg.areaFill
			if s.ShowArea != nil {
				showArea = *s.ShowArea
			}
			areaAlpha := s.AreaOpacity
			if areaAlpha <= 0 {
				areaAlpha = cfg.areaOpacity
			}
			areaAlpha *= vis
			showPts := cfg.showPoints
			if s.ShowPoints != nil {
				showPts = *s.ShowPoints
			}
			ptRad := s.PointRadius
			if ptRad <= 0 {
				ptRad = cfg.pointRadius
			}

			// Split series into contiguous non-NaN segments (or one merged segment if ConnectNulls).
			segments := splitSegments(s.Data, cfg.connectNulls, xAt, yAt)
			for _, seg := range segments {
				if len(seg) == 0 {
					continue
				}
				if len(seg) >= 2 {
					linePath := buildCurvePath(seg, smooth, cfg.stepped)
					if showArea {
						areaPath := buildAreaPath(seg, baseY, smooth, cfg.stepped)
						if cfg.areaGradient {
							p.FillPathGradient(areaPath, ui.LinearGradient{
								Angle: 180,
								Stops: []ui.GradientStop{
									{Color: colors[si].Alpha(areaAlpha), At: 0},
									{Color: colors[si].Alpha(areaAlpha * 0.18), At: 0.72},
									{Color: colors[si].Alpha(0), At: 1},
								},
							})
						} else {
							p.FillPath(areaPath, colors[si].Alpha(areaAlpha))
						}
					}
					linePath.Cap(ui.RoundCap).Join(ui.RoundJoin)
					if s.Dashed {
						pat := s.DashPattern
						if len(pat) == 0 {
							pat = []float32{6, 4}
						}
						linePath.Dash(0, pat...)
					}
					p.StrokePath(linePath, lw, col)
				}

				// Draw data points & optional value labels
				if showPts || len(seg) == 1 || cfg.showValues {
					for _, pt := range seg {
						if showPts || len(seg) == 1 {
							drawMarker(p, pt.x, pt.y, ptRad, col, cfg.hollowPoints, t)
						}
						if cfg.showValues {
							txt := fmtY(pt.val)
							tw, th := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(500), sty.TextColor(t.Foreground))})
							p.RichText(pt.x-tw/2, pt.y-ptRad-th-4, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(axisFontSz), sty.FontWeight(500), sty.TextColor(t.Foreground.Alpha(0.85*vis)))})
						}
					}
				}
			}
		}
	})

	// 4.5 Click ripple pulse ring on the clicked point
	if ripple < 0.99 && clickSeries >= 0 && clickSeries < len(series) && clickPoint >= 0 && clickPoint < len(series[clickSeries].Data) {
		v := series[clickSeries].Data[clickPoint]
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			cx, cy := xAt(clickPoint), yAt(v)
			ringR := cfg.pointRadius + 2 + ripple*16
			ringAlpha := (1 - ripple) * 0.65
			var ring ui.Path
			ring.Circle(cx, cy, ringR)
			p.StrokePath(&ring, 1.8*(1-ripple*0.5), colors[clickSeries].Alpha(ringAlpha))
		}
	}

	// 5. Interactive hover crosshair, active markers, and floating glass tooltip
	if cfg.interactive && hoverAlpha > 0.01 && hoverIdx >= 0 && hoverIdx < pointCount {
		hx := plot.X + plot.W*glideNormX
		if pointCount <= 1 {
			hx = xAt(0)
		}
		if cfg.showCrosshair {
			chart.DrawDashedLine(p, hx, plot.Y, hx, plot.Y+plot.H, 1, t.Foreground.Alpha(0.28*hoverAlpha), 3, 3)
		}

		var tipItems []TooltipItem
		var chartItems []chart.TooltipItem
		anchorY := r.Y + glideTipY
		if glideTipY <= 0 {
			anchorY = plot.Y + plot.H*0.35
		}

		for si, s := range series {
			vis := seriesAlpha[si]
			if vis <= 0.1 || hoverIdx >= len(s.Data) {
				continue
			}
			v := s.Data[hoverIdx]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			col := colors[si]
			py := yAt(v)
			pointX := xAt(hoverIdx)
			// Outer soft blooming halo + emphasized point marker
			var halo ui.Path
			halo.Circle(pointX, py, (cfg.pointRadius+4.5)*hoverAlpha)
			p.FillPath(&halo, col.Alpha(0.24*hoverAlpha*vis))
			drawMarker(p, pointX, py, cfg.pointRadius+1.4*hoverAlpha, col.Alpha(hoverAlpha*vis), cfg.hollowPoints, t)

			name := s.Name
			if name == "" {
				name = fmt.Sprintf("Series %d", si+1)
			}
			fv := fmtY(v)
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

		if cfg.showTooltip && len(chartItems) > 0 {
			rawLbl := ""
			if hoverIdx < len(cfg.labels) {
				rawLbl = cfg.labels[hoverIdx]
			}
			title := fmtX(hoverIdx, rawLbl)
			if cfg.tooltipFmt != nil {
				title = cfg.tooltipFmt(hoverIdx, rawLbl, tipItems)
			}
			chart.DrawTooltipAlpha(p, r, ui.Point{X: hx, Y: anchorY}, title, chartItems, t, ui.Untrack(cfg.resolveSkin), hoverAlpha)
		}
	}
}

type plotPoint struct {
	idx int
	x   float32
	y   float32
	val float64
}

func splitSegments(data []float64, connectNulls bool, xAt func(int) float32, yAt func(float64) float32) [][]plotPoint {
	var segs [][]plotPoint
	var cur []plotPoint
	for i, v := range data {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			if !connectNulls && len(cur) > 0 {
				segs = append(segs, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, plotPoint{idx: i, x: xAt(i), y: yAt(v), val: v})
	}
	if len(cur) > 0 {
		segs = append(segs, cur)
	}
	return segs
}

// buildCurvePath constructs a linear, stepped, or monotone cubic Hermite spline
// path through pts.
func buildCurvePath(pts []plotPoint, smooth, stepped bool) *ui.Path {
	p := &ui.Path{}
	if len(pts) == 0 {
		return p
	}
	p.MoveTo(pts[0].x, pts[0].y)
	if len(pts) == 1 {
		return p
	}
	if stepped {
		for i := 1; i < len(pts); i++ {
			p.LineTo(pts[i].x, pts[i-1].y)
			p.LineTo(pts[i].x, pts[i].y)
		}
		return p
	}
	if !smooth || len(pts) == 2 {
		for i := 1; i < len(pts); i++ {
			p.LineTo(pts[i].x, pts[i].y)
		}
		return p
	}

	// Fritsch-Carlson monotone cubic spline to prevent overshoot between points.
	n := len(pts)
	dx := make([]float64, n-1)
	m := make([]float64, n-1)
	for i := 0; i < n-1; i++ {
		dx[i] = float64(pts[i+1].x - pts[i].x)
		if dx[i] == 0 {
			m[i] = 0
		} else {
			m[i] = float64(pts[i+1].y-pts[i].y) / dx[i]
		}
	}
	t := make([]float64, n)
	t[0] = m[0]
	t[n-1] = m[n-2]
	for i := 1; i < n-1; i++ {
		if m[i-1]*m[i] <= 0 {
			t[i] = 0
		} else {
			t[i] = (m[i-1] + m[i]) / 2
		}
	}
	for i := 0; i < n-1; i++ {
		if m[i] == 0 {
			t[i] = 0
			t[i+1] = 0
			continue
		}
		a := t[i] / m[i]
		b := t[i+1] / m[i]
		h := math.Hypot(a, b)
		if h > 3 {
			s := 3 / h
			t[i] = s * a * m[i]
			t[i+1] = s * b * m[i]
		}
	}

	for i := 0; i < n-1; i++ {
		step := dx[i] / 3
		c1x := float32(float64(pts[i].x) + step)
		c1y := float32(float64(pts[i].y) + t[i]*step)
		c2x := float32(float64(pts[i+1].x) - step)
		c2y := float32(float64(pts[i+1].y) - t[i+1]*step)
		p.CubeTo(c1x, c1y, c2x, c2y, pts[i+1].x, pts[i+1].y)
	}
	return p
}

func buildAreaPath(pts []plotPoint, baseY float32, smooth, stepped bool) *ui.Path {
	p := buildCurvePath(pts, smooth, stepped)
	if len(pts) == 0 {
		return p
	}
	last := pts[len(pts)-1]
	first := pts[0]
	p.LineTo(last.x, baseY).LineTo(first.x, baseY).Close()
	return p
}

func drawMarker(p *ui.Painter, x, y, r float32, c sty.Color, hollow bool, t theme.Theme) {
	var circle ui.Path
	circle.Circle(x, y, r)
	if hollow {
		var core sty.Color
		if t.Dark {
			core = t.Card.Alpha(1)
		} else {
			core = sty.RGB(255, 255, 255)
		}
		p.FillPath(&circle, core)
		p.StrokePath(&circle, max(1.6, r*0.52), c)
		return
	}
	p.FillPath(&circle, c)
}
