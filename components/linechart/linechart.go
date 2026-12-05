// Package linechart draws Solid Glass's line and area chart component for
// mygo's native UI, supporting Solid, Liquid and Lens skins alongside rich
// visual, data and interactive configuration.
//
//	linechart.New(c, []linechart.Series{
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
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/chart"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/itemstate"
	"github.com/kevintao/goglass/internal/motion"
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

// Series defines one data line in a line chart.
type Series struct {
	Name        string
	Data        []float64 // math.NaN() represents a missing point
	Color       ui.Color  // zero value picks automatically from the palette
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

// Height sets the plot canvas height in DIPs (default 220, or 150 when Small).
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
func EmptyText(text string) Option {
	return optionFunc(func(cfg *config) { cfg.emptyText = text })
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
func Palette(colors []ui.Color) Option {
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

// HoveredIndex binds an external pointer updated with the hovered X index (-1
// when not hovering).
func HoveredIndex(index *int) Option {
	return optionFunc(func(cfg *config) { cfg.hoveredIndex = index })
}

// OnHover runs fn whenever the hovered X index changes.
func OnHover(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onHover = fn })
}

// OnPointClick runs fn when the user clicks on the plot area, reporting the
// closest visible series index, X index, and value.
func OnPointClick(fn func(seriesIdx, pointIdx int, value float64)) Option {
	return optionFunc(func(cfg *config) { cfg.onPointClick = fn })
}

// Animated enables smooth entry reveal animation, respecting ReduceMotion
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

	labels       []string
	hasYMin      bool
	hasYMax      bool
	yMin, yMax   float64
	includeZero  bool
	connectNulls bool
	refLines     []ReferenceLine
	emptyText    string

	smooth       bool
	stepped      bool
	lineWidth    float32
	areaFill     bool
	areaGradient bool
	areaOpacity  float32
	showPoints   bool
	pointRadius  float32
	hollowPoints bool
	palette      []ui.Color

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
	hoveredIndex  *int
	onHover       func(int)
	onPointClick  func(int, int, float64)

	animated   bool
	name       string
	skin       chart.Skin
	customFace ui.Material
}

// Chart is a built line chart element.
type Chart struct {
	ui.Element
	hoveredIndex int
	clicked      bool
}

// HoveredIndex returns the currently hovered X data index, or -1 if none.
func (ch Chart) HoveredIndex() int { return ch.hoveredIndex }

// Clicked reports whether a point in the chart was clicked this frame.
func (ch Chart) Clicked() bool { return ch.clicked }

type localState struct {
	lastHover    int
	displayHover int
	hoverEntered bool
	clickSeries  any
	clickPoint   int
}

// New builds a glass line chart displaying series with opts applied in order.
func New(c *ui.Context, series []Series, opts ...Option) Chart {
	cfg := config{
		includeZero:   true,
		emptyText:     "No data",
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

	t := theme.Resolve(c)
	spacing := float32(14)
	if cfg.small {
		spacing = 10
	}
	plotH := cfg.height
	if plotH <= 0 {
		if cfg.small {
			plotH = 150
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

	st := ui.Local(el, "gg:linechart-state", func() localState {
		return localState{
			lastHover:    -1,
			displayHover: -1,
			clickPoint:   -1,
		}
	})
	seriesStates := itemstate.Flags(c, el, series, cfg.seriesIDs, func(s Series) bool { return s.Hidden })
	isHidden := func(i int) bool { return *seriesStates[i].Value }

	colors := make([]ui.Color, len(series))
	for i, s := range series {
		colors[i] = chart.SeriesColor(s.Color, cfg.palette, i, t.Dark)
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

	// Compute max point count and Y domain across visible series + reference lines.
	pointCount := 0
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

	yScale := chart.ComputeScale(dataMin, dataMax, cfg.yTicks, cfg.includeZero, cfg.hasYMin, cfg.hasYMax, cfg.yMin, cfg.yMax)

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
				hov := btn.AnimateTo("gg:lc-leg-hov", motion.Bool(btn.Hovered()), motion.Color)
				if hov > 0.01 {
					btn.Background(t.Hover.Alpha(hov))
				}
				col := colors[i]
				if hidden {
					btn.Opacity(0.45)
				}
				btn.Children(func() {
					ui.Box(c).Size(8, 8).Radius(4).Background(col).Shrink(0)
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

	hoveredIdx := -1
	clicked := false

	el.Children(func() {
		// Header section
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

		// Empty fallback
		if len(series) == 0 || pointCount == 0 {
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

			// Entry animation progress [0, 1]
			reveal := float32(1)
			if cfg.animated && !c.Preferences().ReduceMotion {
				reveal = motion.Enter(plotEl, "gg:lc-enter", ui.Animation{
					Duration: 520 * time.Millisecond,
					Ease:     ui.EaseOut,
				})
			}

			// Per-series smooth visibility fade when toggling legend items.
			seriesAlpha := make([]float32, len(series))
			for si := range series {
				target := motion.Bool(!isHidden(si))
				if cfg.animated {
					target = seriesStates[si].Element.AnimateTo("gg:lc-vis", target, motion.Color)
				}
				seriesAlpha[si] = target
			}

			// Pointer hover & click hit-testing using previous frame's layout bounds.
			var hoverPY float32
			pointerOver := false
			if cfg.interactive {
				if px, py, ok := plotEl.PointerPosition(); ok {
					bounds := plotEl.LayoutBounds()
					if bounds.W > padLeft+padRight && bounds.H > padTop+padBottom {
						plotW := bounds.W - padLeft - padRight
						relX := px - padLeft
						if relX >= -12 && relX <= plotW+12 && py >= 0 && py <= bounds.H {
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

				if cfg.hoveredIndex != nil {
					*cfg.hoveredIndex = hoveredIdx
				}
				if st != nil && st.lastHover != hoveredIdx {
					st.lastHover = hoveredIdx
					if cfg.onHover != nil {
						cfg.onHover(hoveredIdx)
					}
				}

				if plotEl.Clicked() {
					clickIdx := hoveredIdx
					if clickIdx < 0 && pointCount > 0 {
						// Keyboard activation or click outside mapped region falls back to 0.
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
							clicked = true
							if st != nil {
								st.clickSeries = seriesStates[bestSeries].Key
								st.clickPoint = clickIdx
								if cfg.animated && !c.Preferences().ReduceMotion {
									plotEl.Jump("gg:lc-rip", 0)
								}
							}
							if cfg.onPointClick != nil {
								cfg.onPointClick(bestSeries, clickIdx, bestVal)
							}
						}
					}
				}
			}

			// Smoothly animated crosshair glide, tooltip fade, and click ripple.
			displayHover := hoveredIdx
			hoverAlpha := motion.Bool(hoveredIdx >= 0)
			glideNormX := float32(0.5)
			glideTipY := hoverPY
			ripple := float32(1)
			clickSeries, clickPoint := -1, -1

			if st != nil {
				if hoveredIdx >= 0 {
					st.displayHover = hoveredIdx
				}
				displayHover = st.displayHover
				if st.clickSeries != nil {
					clickSeries = slices.IndexFunc(seriesStates, func(s itemstate.Flag) bool { return s.Key == st.clickSeries })
					clickPoint = st.clickPoint
					if clickSeries < 0 {
						st.clickSeries = nil
					}
				}

				if cfg.interactive && cfg.animated {
					hoverAlpha = plotEl.AnimateTo("gg:lc-hov-a", motion.Bool(hoveredIdx >= 0), motion.Color)
					if displayHover >= 0 && pointCount > 0 {
						targetNormX := float32(0.5)
						if pointCount > 1 {
							targetNormX = float32(displayHover) / float32(pointCount-1)
						}
						targetTipY := hoverPY
						if targetTipY <= 0 {
							targetTipY = plotH * 0.35
						}
						if hoveredIdx >= 0 && !st.hoverEntered {
							st.hoverEntered = true
							plotEl.Jump("gg:lc-hx", targetNormX)
							plotEl.Jump("gg:lc-ty", targetTipY)
						}
						glideAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.06}}
						if c.Preferences().ReduceMotion {
							glideNormX = targetNormX
							glideTipY = targetTipY
						} else {
							glideNormX = plotEl.AnimateTo("gg:lc-hx", targetNormX, glideAnim)
							glideTipY = plotEl.AnimateTo("gg:lc-ty", targetTipY, glideAnim)
						}
					}
					if hoverAlpha <= 0.01 && hoveredIdx < 0 {
						st.hoverEntered = false
					}
					if clickSeries >= 0 && !c.Preferences().ReduceMotion {
						ripple = plotEl.AnimateTo("gg:lc-rip", 1, ui.Animation{
							Duration: 380 * time.Millisecond,
							Ease:     ui.EaseOut,
						})
					}
				} else if displayHover >= 0 && pointCount > 1 {
					glideNormX = float32(displayHover) / float32(pointCount-1)
				}
			}

			// Capture state snapshot for Draw closure.
			curDisplayHover := displayHover
			curHoverAlpha := hoverAlpha
			curGlideX, curGlideY := glideNormX, glideTipY
			curRipple, curClickS, curClickP := ripple, clickSeries, clickPoint

			plotEl.Draw(func(p *ui.Painter, r ui.Rect) {
				drawPlot(p, r, t, cfg, series, colors, seriesAlpha, yScale, pointCount,
					padTop, padRight, padBottom, padLeft, fmtX, fmtY,
					reveal, curDisplayHover, curHoverAlpha, curGlideX, curGlideY,
					curRipple, curClickS, curClickP)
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
		Element:      el,
		hoveredIndex: hoveredIdx,
		clicked:      clicked,
	}
}

func drawPlot(
	p *ui.Painter,
	r ui.Rect,
	t theme.Theme,
	cfg config,
	series []Series,
	colors []ui.Color,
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
			tw, th := p.MeasureText(0, ui.Span{Text: txt, Size: axisFontSz, Color: labelColor})
			p.RichText(plot.X-8-tw, y-th/2, 0, ui.Span{Text: txt, Size: axisFontSz, Color: labelColor})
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
				tw, _ := p.MeasureText(0, ui.Span{Text: txt, Size: axisFontSz, Color: labelColor})
				lx := x - tw/2
				if lx < plot.X {
					lx = plot.X
				}
				if lx+tw > plot.X+plot.W {
					lx = plot.X + plot.W - tw
				}
				p.RichText(lx, plot.Y+plot.H+7, 0, ui.Span{Text: txt, Size: axisFontSz, Color: labelColor})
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
			tw, th := p.MeasureText(0, ui.Span{Text: rl.Label, Size: axisFontSz, Weight: 600, Color: rc})
			lx := plot.X + plot.W - tw - 4
			ly := y - th - 3
			if ly < plot.Y {
				ly = y + 3
			}
			p.RichText(lx, ly, 0, ui.Span{Text: rl.Label, Size: axisFontSz, Weight: 600, Color: rc})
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
							tw, th := p.MeasureText(0, ui.Span{Text: txt, Size: axisFontSz, Weight: 500, Color: t.Foreground})
							p.RichText(pt.x-tw/2, pt.y-ptRad-th-4, 0, ui.Span{
								Text: txt, Size: axisFontSz, Weight: 500, Color: t.Foreground.Alpha(0.85 * vis),
							})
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
			chart.DrawTooltipAlpha(p, r, ui.Point{X: hx, Y: anchorY}, title, chartItems, t, cfg.skin, hoverAlpha)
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

func drawMarker(p *ui.Painter, x, y, r float32, c ui.Color, hollow bool, t theme.Theme) {
	var circle ui.Path
	circle.Circle(x, y, r)
	if hollow {
		core := t.Background
		if t.Dark {
			core = t.Card.Alpha(1)
		} else {
			core = ui.RGB(255, 255, 255)
		}
		p.FillPath(&circle, core)
		p.StrokePath(&circle, max(1.6, r*0.52), c)
		return
	}
	p.FillPath(&circle, c)
}
