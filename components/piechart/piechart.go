// Package piechart draws Solid Glass's pie, donut, and rose chart component
// for mygo's native UI, supporting Solid, Liquid, and Lens skins with fluid
// spring-driven interactive animations.
//
//	piechart.New([]piechart.Slice{
//		{Label: "Compute", Value: 44},
//		{Label: "Storage", Value: 28},
//		{Label: "Network", Value: 18},
//		{Label: "Other", Value: 10},
//	},
//		piechart.Title("Cloud Spend"),
//		piechart.Donut(true),
//	)
package piechart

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

// LegendPos places the chart legend relative to the pie canvas.
type LegendPos = chart.LegendPos

const (
	LegendTop    = chart.LegendTop
	LegendBottom = chart.LegendBottom
	LegendRight  = chart.LegendRight
)

// Slice defines one sector of a pie or donut chart.
type Slice struct {
	Label  string
	Value  float64   // values <= 0 or NaN are ignored
	Color  sty.Color // zero picks automatically from the palette
	Hidden bool      // initial visibility (user can toggle via legend)
}

// Option configures a pie chart before New builds it.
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

// Height sets the plot canvas height in DIPs (default 220, or 160 when Small).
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

// Donut toggles donut ring mode with a default 0.58 inner radius ratio.
func Donut(donut bool) Option {
	return optionFunc(func(cfg *config) {
		if donut {
			if cfg.innerRatio <= 0 {
				cfg.innerRatio = 0.58
			}
		} else {
			cfg.innerRatio = 0
		}
	})
}

// InnerRadius sets the inner hole radius as a fraction of the outer radius
// in [0, 0.85]. 0 draws a full pie; > 0 draws a donut ring.
func InnerRadius(ratio float32) Option {
	return optionFunc(func(cfg *config) { cfg.innerRatio = max(0, min(0.85, ratio)) })
}

// Rose enables Nightingale rose mode where each slice's outer radius scales
// with its relative value.
func Rose(rose bool) Option {
	return optionFunc(func(cfg *config) { cfg.rose = rose })
}

// StartAngle sets the starting angle in degrees (default -90, 12 o'clock).
func StartAngle(degrees float32) Option {
	return optionFunc(func(cfg *config) { cfg.startAngle = degrees })
}

// PadAngle sets the angular gap between adjacent slices in degrees (default 1.5).
func PadAngle(degrees float32) Option {
	return optionFunc(func(cfg *config) { cfg.padAngle = max(0, min(12, degrees)) })
}

// ExplodeOffset sets how many DIPs a hovered or selected slice pops outward
// along its radial bisector (default 8 DIPs).
func ExplodeOffset(dip float32) Option {
	return optionFunc(func(cfg *config) { cfg.explodeOffset = max(0, dip) })
}

// CenterTitle sets the small caption shown inside a donut's center hole when
// no slice is hovered (default "Total").
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func CenterTitle[V ui.StringValue](title V) Option {
	fn := values.String(title)
	return optionFunc(func(cfg *config) {
		cfg.hasCenterTitle = true
		cfg.centerTitle = fn
	})
}

// CenterValue overrides the primary value shown inside a donut's center hole
// when no slice is hovered (default is the formatted sum of visible slices).
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func CenterValue[V ui.StringValue](value V) Option {
	fn := values.String(value)
	return optionFunc(func(cfg *config) { cfg.centerValue = fn })
}

// ShowLabels renders slice labels/percentages directly on slices large enough
// to fit them.
func ShowLabels(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showLabels = show })
}

// ShowPercent includes percentages in legend items, tooltips and slice labels
// (default true).
func ShowPercent(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showPercent = show })
}

// ValueFormatter customizes formatted numeric values.
func ValueFormatter(fn func(value float64) string) Option {
	return optionFunc(func(cfg *config) { cfg.valFormatter = fn })
}

// LabelFormatter customizes in-slice label text.
func LabelFormatter(fn func(s Slice, pct float64) string) Option {
	return optionFunc(func(cfg *config) { cfg.labelFormatter = fn })
}

// Palette overrides the default OKLCH slice color palette.
func Palette(colors []sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.palette = colors })
}

// EmptyText sets the fallback message shown when there is no positive slice data.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func EmptyText[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.emptyText = fn })
}

// ShowLegend toggles the interactive legend (default true).
func ShowLegend(show bool) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasShowLegend = true
		cfg.showLegend = show
	})
}

// LegendPosition places the legend at LegendRight (default), LegendBottom, or
// LegendTop.
func LegendPosition(pos LegendPos) Option {
	return optionFunc(func(cfg *config) { cfg.legendPos = pos })
}

// Interactive enables hover explode, tooltip, legend highlight and slice clicks
// (default true).
func Interactive(interactive bool) Option {
	return optionFunc(func(cfg *config) { cfg.interactive = interactive })
}

// ShowTooltip displays a floating glass tooltip while hovering a slice
// (default true).
func ShowTooltip(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.showTooltip = show })
}

// TooltipFormatter overrides the tooltip title line for a hovered slice.
func TooltipFormatter(fn func(index int, s Slice, pct float64) string) Option {
	return optionFunc(func(cfg *config) { cfg.tooltipFmt = fn })
}

// Selected binds a signal to the selected slice index (-1 for none).
// Clicking a slice automatically writes back to index (toggling or updating
// selection) before invoking OnSliceClick.
func Selected(index *ui.Signal[int]) Option {
	return optionFunc(func(cfg *config) { cfg.selected = index })
}

// SliceIDs keeps each slice's legend visibility and animation state with it
// across reorders. IDs are supplied in slice order. Missing, empty, or repeated
// IDs after the first occurrence use the slice's index.
func SliceIDs(ids []string) Option {
	return optionFunc(func(cfg *config) { cfg.sliceIDs = ids })
}

// OnSliceClick runs fn when a slice is clicked.
func OnSliceClick(fn func(index int, s Slice)) Option {
	return optionFunc(func(cfg *config) { cfg.onSliceClick = fn })
}

// OnHover runs fn whenever the hovered slice index changes (-1 when leaving).
func OnHover(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onHover = fn })
}

// Animated enables smooth radial sweep entry, angular morphing on legend
// toggles, spring explode on hover/select, and tooltip fade (default true).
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

	innerRatio     float32
	rose           bool
	startAngle     float32
	padAngle       float32
	explodeOffset  float32
	hasCenterTitle bool
	centerTitle    func() string
	centerValue    func() string
	showLabels     bool
	showPercent    bool
	valFormatter   func(float64) string
	labelFormatter func(Slice, float64) string
	palette        []sty.Color
	emptyText      func() string

	hasShowLegend bool
	showLegend    bool
	legendPos     LegendPos

	interactive  bool
	showTooltip  bool
	tooltipFmt   func(int, Slice, float64) string
	selected     *ui.Signal[int]
	sliceIDs     []string
	onSliceClick func(int, Slice)
	onHover      func(int)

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

// Chart is a built pie/donut chart element.
type Chart struct {
	ui.Element
	data         *ui.Signal[*chart.Dataset[Slice]]
	hoveredIndex *ui.Signal[int]
}

// HoveredIndex returns the current index or -1 outside the plot.
func (ch Chart) HoveredIndex() int { return ch.hoveredIndex.Get() }

// SetSlices replaces the chart data. Supply stable IDs to keep legend
// visibility across reorders. Omit IDs to track by position.
func (ch Chart) SetSlices(items []Slice, ids ...string) {
	ch.hoveredIndex.Set(-1)
	ch.data.Set(chart.Data(items, ids, func(s Slice) bool { return s.Hidden }, ch.data.Peek()))
}

type sliceAnim struct {
	startRad  float32
	endRad    float32
	explode   float32 // 0..1+ radial pop-out
	focus     float32 // 0 = dimmed, 0.5 = normal, 1 = emphasized
	visAlpha  float32
	roseScale float32 // 0.55..1.0 when Rose is enabled
	pct       float64
}

// New builds a glass pie/donut chart displaying slices with opts applied in order.
func New(slices []Slice, opts ...Option) Chart {
	c := ui.Current()

	cfg := config{
		startAngle:    -90,
		padAngle:      1.5,
		explodeOffset: 8,
		centerTitle:   func() string { return "Total" },
		showPercent:   true,
		emptyText:     func() string { return "No data" },
		legendPos:     LegendRight,
		interactive:   true,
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
			return 160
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

	ch := Chart{Element: el, data: ui.NewSignal(chart.Data(slices, cfg.sliceIDs, func(s Slice) bool { return s.Hidden }, nil)), hoveredIndex: ui.NewSignal(-1)}
	animate := cfg.animated
	// Only structural changes replace the chart content. Pointer motion and
	// visibility changes update the retained plot in place.
	el.Children(func() {
		ui.DynamicOn(ch.data.Get, func(data *chart.Dataset[Slice]) {
			slices, states := data.Items, data.Flags
			isHidden := func(i int) bool { return states[i].Value.Peek() }
			colorsFor := func(t theme.Theme) []sty.Color {
				out := make([]sty.Color, len(slices))
				for i, s := range slices {
					out[i] = chart.SeriesColor(s.Color, cfg.palette, i, t.Dark)
				}
				return out
			}

			// Precompute target angles for hit-testing and animation.
			angle := math.Mod(float64(cfg.startAngle), 360)
			if math.IsNaN(angle) {
				angle = -90
			}
			startRadBase := float32(angle * math.Pi / 180)
			targetStarts := make([]float32, len(slices))
			targetEnds := make([]float32, len(slices))
			pcts := make([]float64, len(slices))
			var total, maxVal float64
			var activeCount int
			var anyPositive bool
			refresh := func() {
				clear(pcts)
				// Compute visible total and max value (for Rose scaling).
				total = 0.0
				maxVal = 0.0
				anyPositive = false
				activeCount = 0
				for i, s := range slices {
					if math.IsNaN(s.Value) || math.IsInf(s.Value, 0) || s.Value <= 0 {
						continue
					}
					anyPositive = true
					if !isHidden(i) {
						total += s.Value
						if s.Value > maxVal {
							maxVal = s.Value
						}
					}
				}
				{
					acc := startRadBase
					for i, s := range slices {
						targetStarts[i] = acc
						if !isHidden(i) && total > 0 && s.Value > 0 && !math.IsNaN(s.Value) && !math.IsInf(s.Value, 0) {
							activeCount++
							share := s.Value / total
							pcts[i] = share * 100
							acc += float32(share * 2 * math.Pi)
						}
						targetEnds[i] = acc
					}
				}
			}
			refresh()
			radialScale := func(s Slice) float32 {
				if cfg.rose && maxVal > 0 && s.Value > 0 {
					return 0.56 + 0.44*float32(math.Sqrt(s.Value/maxVal))
				}
				return 1
			}
			legendHover := ui.NewSignal(-1)
			showLegend := cfg.showLegend
			if !cfg.hasShowLegend {
				showLegend = len(slices) > 0
			}

			fmtVal := cfg.valFormatter
			if fmtVal == nil {
				fmtVal = chart.FormatNumber
			}

			revision := ui.NewSignal(0)
			renderLegend := func(vertical bool) {
				if !showLegend || len(slices) == 0 {
					return
				}
				var container ui.Element
				if vertical {
					container = ui.Column().Style(sty.Gap(6), sty.Shrink(0), sty.Align(sty.Start), sty.Justify(sty.Center))
				} else {
					container = ui.Row().Style(sty.Wrap(true), sty.Gap(10), sty.Align(sty.Center))
				}
				container.Children(func() {
					for i, s := range slices {
						label := s.Label
						if label == "" {
							label = fmt.Sprintf("Slice %d", i+1)
						}
						btn := ui.ButtonBase().Style(sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.Gap(7), sty.Align(sty.Center), sty.Padding(3, 7), sty.Radius(7)).FocusRing(false).Style(sty.Cursor(sty.CursorPointer)).Label("Toggle " + label).Checked(func() bool { return !states[i].Value.Get() })
						face.FocusInsetFrom(btn, readTheme, func(theme.Theme) float32 { return 7 })

						hidden := states[i].Value
						hover := ui.NewAnimated(0, motion.Color)
						btn.OnHover(func(in bool) {
							hover.Set(motion.Bool(in))
							if in && !hidden.Peek() {
								legendHover.Set(i)
							} else if legendHover.Peek() == i {
								legendHover.Set(-1)
							}
						}).Style(sty.Background(func() sty.Color { return readTheme().Hover.Alpha(hover.Get()) }), sty.When(hidden, sty.Opacity(0.42)))
						btn.OnClick(func() {
							hidden.Set(!hidden.Peek())
							if hidden.Peek() && legendHover.Peek() == i {
								legendHover.Set(-1)
							}
							refresh()
							revision.Set(revision.Peek() + 1)
						})
						sliceColor := s.Color
						btn.Children(func() {
							ui.Box().Style(sty.Width(8.5), sty.Height(8.5), sty.Radius(4.25), sty.Background(func() sty.Color { return chart.SeriesColor(sliceColor, cfg.palette, i, readTheme().Dark) }), sty.Shrink(0))
							sz := float32(12)
							if cfg.small {
								sz = 11
							}
							ui.Text(label).Style(sty.FontSize(sz), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
							if cfg.showPercent {
								ui.Show(func() bool {
									revision.Get()
									return !hidden.Get() && total > 0
								}, func() {
									ui.Text(func() string {
										revision.Get()
										return fmt.Sprintf("%.0f%%", pcts[i])
									}).Style(sty.FontSize(sz-0.5), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
								})
							}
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

			if len(slices) == 0 || !anyPositive {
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
						Duration: 620 * time.Millisecond,
						Ease:     ui.EaseOut,
					})
				}
				alpha := ui.NewAnimated(0, motion.Color)
				display := -1
				pointer := ui.NewSignal(-1)
				clicked := -1
				clickPulse := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.24}})
				mid := ui.NewAnimated(startRadBase, ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.08}})
				if cfg.interactive {
					chart.Interact(plotEl, func(px, py float32, ok bool) {
						pointerHover := -1
						bounds := plotEl.LayoutBounds()
						if ok && bounds.W > 16 && bounds.H > 16 {
							cx, cy := bounds.W/2, bounds.H/2
							outerR := max(12, min(bounds.W, bounds.H)/2-cfg.explodeOffset-8)
							innerR := outerR * cfg.innerRatio
							dx, dy := px-cx, py-cy
							dist := float32(math.Hypot(float64(dx), float64(dy)))
							if dist <= outerR+cfg.explodeOffset+4 {
								offset := math.Mod(math.Atan2(float64(dy), float64(dx))-float64(startRadBase), 2*math.Pi)
								if offset < 0 {
									offset += 2 * math.Pi
								}
								ang := startRadBase + float32(offset)
								for i := range slices {
									span := targetEnds[i] - targetStarts[i]
									if isHidden(i) || span <= 0.003 {
										continue
									}
									pad := slicePadding(cfg.padAngle, activeCount, span)
									if ang < targetStarts[i]+pad || ang > targetEnds[i]-pad {
										continue
									}
									outer := outerR * radialScale(slices[i])
									inner := min(innerR, max(0, outer-4))
									// Keep the popped rim interactive without extending
									// the hit area of every resting slice.
									if pointer.Peek() == i || (cfg.selected != nil && cfg.selected.Peek() == i) {
										outer += cfg.explodeOffset + 2.5
									}
									if dist >= inner && dist <= outer {
										pointerHover = i
									}
									break
								}
							}
						}

						pointer.Set(pointerHover)
					}, func(fromPointer bool) {
						hoveredIdx := pointer.Peek()
						clickIdx := hoveredIdx
						if clickIdx < 0 && !fromPointer {
							// Keyboard activation falls back to first visible slice.
							for i := range slices {
								if !isHidden(i) && targetEnds[i] > targetStarts[i] {
									clickIdx = i
									break
								}
							}
						}
						if clickIdx >= 0 && clickIdx < len(slices) {

							if cfg.selected != nil {
								if cfg.selected.Peek() == clickIdx {
									cfg.selected.Set(-1)
								} else {
									cfg.selected.Set(clickIdx)
								}
							}
							clicked = clickIdx
							if animate {
								clickPulse.Jump(1)
								clickPulse.Set(0)
							}
							if cfg.onSliceClick != nil {
								cfg.onSliceClick(clickIdx, slices[clickIdx])
							}
						}

					})
				}
				morphAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.08}}
				explodeAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.16}}

				type sliceMotion struct{ start, end, visibility, focus, explode *ui.Animated }
				motions := make([]sliceMotion, len(slices))
				for i := range slices {
					motions[i] = sliceMotion{ui.NewAnimated(targetStarts[i], morphAnim), ui.NewAnimated(targetEnds[i], morphAnim), ui.NewAnimated(motion.Bool(!isHidden(i)), motion.Color), ui.NewAnimated(0.5, motion.Color), ui.NewAnimated(0, explodeAnim)}
				}
				type state struct{ revision, hover, selected int }
				ui.Watch(func() state {
					h := pointer.Get()
					if h < 0 {
						h = legendHover.Get()
					}
					sel := -1
					if cfg.selected != nil {
						sel = cfg.selected.Get()
					}
					return state{revision.Get(), h, sel}
				}, func(v, _ state) {
					hoveredIdx, selectedIdx := v.hover, v.selected
					if hoveredIdx >= 0 && isHidden(hoveredIdx) {
						hoveredIdx = -1
					}
					if hoveredIdx != ch.hoveredIndex.Peek() {
						ch.hoveredIndex.Set(hoveredIdx)
						if cfg.interactive && cfg.onHover != nil {
							cfg.onHover(hoveredIdx)
						}
					}
					if hoveredIdx >= 0 {
						display = hoveredIdx
						target := (targetStarts[display] + targetEnds[display]) / 2
						if !animate || alpha.Peek() <= 0.01 {
							mid.Jump(target)
						} else {
							mid.Set(target)
						}
					}
					if animate {
						alpha.Set(motion.Bool(hoveredIdx >= 0))
					} else {
						alpha.Jump(motion.Bool(hoveredIdx >= 0))
					}
					for i, m := range motions {
						vis := !isHidden(i) && targetEnds[i] > targetStarts[i]
						sRad, eRad := targetStarts[i], targetEnds[i]
						visAlpha := motion.Bool(vis)

						targetFocus := float32(0.5)
						targetExplode := float32(0)
						if hoveredIdx >= 0 {
							if i == hoveredIdx {
								targetFocus = 1.0
								targetExplode = 1.0
							} else {
								targetFocus = 0.0
							}
						}
						if i == selectedIdx {
							targetExplode = max(targetExplode, 0.78)
							if hoveredIdx < 0 {
								targetFocus = 0.92
							}
						}

						if animate {
							m.start.Set(sRad)
							m.end.Set(eRad)
							m.visibility.Set(visAlpha)
							m.focus.Set(targetFocus)
							m.explode.Set(targetExplode)
						} else {
							m.start.Jump(sRad)
							m.end.Jump(eRad)
							m.visibility.Jump(visAlpha)
							m.focus.Jump(targetFocus)
							m.explode.Jump(targetExplode)
						}
					}
					plotEl.Repaint()
				})
				ui.Effect(func() {
					readTheme()
					cfg.resolveSkin()
					if cfg.centerTitle != nil {
						cfg.centerTitle()
					}
					if cfg.centerValue != nil {
						cfg.centerValue()
					}
					alpha.Get()
					mid.Get()
					clickPulse.Get()
					for _, m := range motions {
						m.start.Get()
						m.end.Get()
						m.visibility.Get()
						m.focus.Get()
						m.explode.Get()
					}
					plotEl.Repaint()
				})
				anims := make([]sliceAnim, len(slices))
				plotEl.Draw(func(p *ui.Painter, r ui.Rect) {
					t := ui.Untrack(readTheme)
					colors := colorsFor(t)
					sweep := entry.Peek()
					for i, s := range slices {
						m := motions[i]
						sRad, eRad, focus, explode, visAlpha := m.start.Peek(), m.end.Peek(), m.focus.Peek(), m.explode.Peek(), m.visibility.Peek()
						if clicked == i {
							explode += clickPulse.Peek() * 0.45
						}
						// Apply radial iris sweep relative to startRadBase
						sSwept := startRadBase + (sRad-startRadBase)*sweep
						eSwept := startRadBase + (eRad-startRadBase)*sweep

						anims[i] = sliceAnim{
							startRad:  sSwept,
							endRad:    eSwept,
							explode:   explode,
							focus:     focus,
							visAlpha:  visAlpha,
							roseScale: radialScale(s),
							pct:       pcts[i],
						}
					}

					selected := -1
					if cfg.selected != nil {
						selected = cfg.selected.Peek()
					}
					drawPie(p, r, t, cfg, slices, colors, anims, total, fmtVal, display, alpha.Peek(), mid.Peek(), selected)
				})
			}
			if showLegend && cfg.legendPos == LegendRight {
				ui.Row().Style(sty.Width(sty.Fill), sty.Gap(16), sty.Align(sty.Center)).Children(func() {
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

func slicePadding(degrees float32, count int, span float32) float32 {
	gap := float32(float64(degrees) * math.Pi / 180)
	if count <= 1 || span <= gap*1.8 {
		return 0
	}
	return gap / 2
}

func drawPie(
	p *ui.Painter,
	r ui.Rect,
	t theme.Theme,
	cfg config,
	slices []Slice,
	colors []sty.Color,
	anims []sliceAnim,
	total float64,
	fmtVal func(float64) string,
	hoverIdx int,
	hoverAlpha float32,
	glideMid float32,
	selectedIdx int,
) {
	if r.W <= 16 || r.H <= 16 {
		return
	}
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	outerR := max(12, min(r.W, r.H)/2-cfg.explodeOffset-8)
	innerR := outerR * cfg.innerRatio

	// Count how many slices are visibly drawn to decide whether to apply padAngle.
	activeCount := 0
	for _, a := range anims {
		if a.visAlpha > 0.02 && a.endRad-a.startRad > 0.005 {
			activeCount++
		}
	}

	// Draw non-hovered slices first, then hovered/selected slice on top so its
	// exploded rim and halo never get overlapped by neighbors.
	order := make([]int, 0, len(slices))
	for i := range slices {
		if i != hoverIdx && i != selectedIdx {
			order = append(order, i)
		}
	}
	if selectedIdx >= 0 && selectedIdx < len(slices) && selectedIdx != hoverIdx {
		order = append(order, selectedIdx)
	}
	if hoverIdx >= 0 && hoverIdx < len(slices) {
		order = append(order, hoverIdx)
	}

	sk := ui.Untrack(cfg.resolveSkin)
	for _, i := range order {
		a := anims[i]
		span := a.endRad - a.startRad
		if a.visAlpha <= 0.01 || span <= 0.003 {
			continue
		}
		pad := slicePadding(cfg.padAngle, activeCount, span)
		a0 := a.startRad + pad
		a1 := a.endRad - pad
		if a1 <= a0 {
			continue
		}

		mid := (a0 + a1) / 2
		dx := float32(math.Cos(float64(mid))) * cfg.explodeOffset * a.explode
		dy := float32(math.Sin(float64(mid))) * cfg.explodeOffset * a.explode
		scx, scy := cx+dx, cy+dy
		sliceOuterR := outerR*a.roseScale + 2.5*max(0, a.explode)
		sliceInnerR := innerR
		if sliceInnerR > sliceOuterR-4 {
			sliceInnerR = max(0, sliceOuterR-4)
		}

		// Smooth focus opacity mapping: 0 -> 0.48, 0.5 -> 0.90, 1.0 -> 1.0
		var fillAlpha float32
		if a.focus <= 0.5 {
			fillAlpha = 0.48 + (0.90-0.48)*(a.focus/0.5)
		} else {
			fillAlpha = 0.90 + (1.0-0.90)*((a.focus-0.5)/0.5)
		}
		fillAlpha *= a.visAlpha

		col := colors[i]
		sector := buildSectorPath(scx, scy, sliceInnerR, sliceOuterR, a0, a1)

		// Soft outer bloom glow when exploded/hovered
		if a.explode > 0.05 {
			glowSector := buildSectorPath(scx, scy, sliceInnerR, sliceOuterR+3.5*a.explode, a0, a1)
			p.FillPath(glowSector, col.Alpha(0.18*a.explode*a.visAlpha))
		}

		// Skin-matched sector fill & specular rim
		switch sk {
		case chart.SkinLens:
			p.FillPathGradient(sector, ui.LinearGradient{
				Angle: 145,
				Stops: []ui.GradientStop{
					{Color: col.Alpha(fillAlpha * 0.96), At: 0},
					{Color: col.Alpha(fillAlpha * 0.72), At: 1},
				},
			})
			p.StrokePath(sector, max(1, t.Hairline*1.5), t.Rim.Alpha(0.75*a.visAlpha))
		case chart.SkinLiquid:
			p.FillPathGradient(sector, ui.LinearGradient{
				Angle: 160,
				Stops: []ui.GradientStop{
					{Color: col.Alpha(fillAlpha * 0.88), At: 0},
					{Color: col.Alpha(fillAlpha * 0.68), At: 1},
				},
			})
			p.StrokePath(sector, t.Hairline, t.Rim.Alpha(0.55*a.visAlpha))
		default: // Solid or a custom card surface
			p.FillPathGradient(sector, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: col.Alpha(fillAlpha), At: 0},
					{Color: col.Alpha(fillAlpha * 0.80), At: 1},
				},
			})
			rim, strength := t.PrimaryRim, float32(0.55)
			if i == selectedIdx || a.explode > 0.5 {
				rim, strength = t.Rim, 0.85
			}
			if sk == chart.SkinSolid {
				face.PathEdge(p, sector, t, theme.Mix(col, t.PrimaryEdge, 55), strength*a.visAlpha)
			} else {
				p.StrokePath(sector, t.Hairline, rim.Alpha(strength*a.visAlpha))
			}
		}

		// Optional in-slice percentage/value label
		if cfg.showLabels && span >= 0.36 && a.visAlpha > 0.5 {
			lblR := (sliceInnerR + sliceOuterR) * 0.56
			if sliceInnerR > 0 {
				lblR = (sliceInnerR + sliceOuterR) / 2
			}
			lx := scx + float32(math.Cos(float64(mid)))*lblR
			ly := scy + float32(math.Sin(float64(mid)))*lblR
			var txt string
			switch {
			case cfg.labelFormatter != nil:
				txt = cfg.labelFormatter(slices[i], a.pct)
			case cfg.showPercent:
				txt = fmt.Sprintf("%.0f%%", a.pct)
			default:
				txt = fmtVal(slices[i].Value)
			}
			sz := float32(11)
			if cfg.small {
				sz = 10
			}
			tw, th := chart.Measure(p, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(sz), sty.FontWeight(600), sty.TextColor(sty.RGB(255, 255, 255)))})
			p.RichText(lx-tw/2, ly-th/2, 0, ui.Span{Text: txt, Style: sty.Of(sty.FontSize(sz), sty.FontWeight(600), sty.TextColor(sty.RGB(255, 255, 255).Alpha(0.95*a.visAlpha)))})
		}
	}

	// Donut center live readout (smoothly cross-fades between summary and hovered slice)
	if innerR >= 26 {
		drawCenter := func(title, value string, alpha float32) {
			if alpha <= 0.02 || (title == "" && value == "") {
				return
			}
			valSz := float32(17)
			capSz := float32(11)
			if cfg.small || innerR < 40 {
				valSz = 13.5
				capSz = 9.5
			}
			vw, vh := chart.Measure(p, 0, ui.Span{Text: value, Style: sty.Of(sty.FontSize(valSz), sty.FontWeight(700), sty.TextColor(t.Foreground))})
			tw, th := chart.Measure(p, 0, ui.Span{Text: title, Style: sty.Of(sty.FontSize(capSz), sty.FontWeight(500), sty.TextColor(t.MutedText))})
			totalH := vh
			if title != "" {
				totalH += th + 2
			}
			y0 := cy - totalH/2
			if value != "" {
				p.RichText(cx-vw/2, y0, 0, ui.Span{Text: value, Style: sty.Of(sty.FontSize(valSz), sty.FontWeight(700), sty.TextColor(t.Foreground.Alpha(alpha)))})
				y0 += vh + 2
			}
			if title != "" {
				p.RichText(cx-tw/2, y0, 0, ui.Span{Text: title, Style: sty.Of(sty.FontSize(capSz), sty.FontWeight(500), sty.TextColor(t.MutedText.Alpha(alpha)))})
			}
		}

		baseTitle := ""
		if cfg.centerTitle != nil {
			baseTitle = ui.Untrack(cfg.centerTitle)
		}
		if !cfg.hasCenterTitle {
			baseTitle = "Total"
		}
		baseVal := ""
		if cfg.centerValue != nil {
			baseVal = ui.Untrack(cfg.centerValue)
		}
		if baseVal == "" {
			baseVal = fmtVal(total)
		}

		if hoverAlpha > 0.01 && hoverIdx >= 0 && hoverIdx < len(slices) {
			drawCenter(baseTitle, baseVal, 1-hoverAlpha)
			s := slices[hoverIdx]
			hTitle := s.Label
			if hTitle == "" {
				hTitle = fmt.Sprintf("Slice %d", hoverIdx+1)
			}
			hVal := fmtVal(s.Value)
			if cfg.showPercent {
				hVal = fmt.Sprintf("%.1f%%", anims[hoverIdx].pct)
			}
			drawCenter(hTitle, hVal, hoverAlpha)
		} else {
			drawCenter(baseTitle, baseVal, 1)
		}
	}

	// Floating glass tooltip gliding smoothly around the hovered slice
	if cfg.interactive && cfg.showTooltip && hoverAlpha > 0.01 && hoverIdx >= 0 && hoverIdx < len(slices) {
		s := slices[hoverIdx]
		a := anims[hoverIdx]
		if a.visAlpha > 0.1 {
			name := s.Label
			if name == "" {
				name = fmt.Sprintf("Slice %d", hoverIdx+1)
			}
			valStr := fmtVal(s.Value)
			if cfg.showPercent {
				valStr = fmt.Sprintf("%s (%.1f%%)", valStr, a.pct)
			}
			title := name
			if cfg.tooltipFmt != nil {
				title = cfg.tooltipFmt(hoverIdx, s, a.pct)
			}
			anchorR := outerR * 0.72
			anchor := ui.Point{
				X: cx + float32(math.Cos(float64(glideMid)))*anchorR,
				Y: cy + float32(math.Sin(float64(glideMid)))*anchorR,
			}
			items := []chart.TooltipItem{{
				Name:  "Value",
				Value: valStr,
				Color: colors[hoverIdx],
			}}
			chart.DrawTooltipAlpha(p, r, anchor, title, items, t, sk, hoverAlpha)
		}
	}
}

// buildSectorPath builds a razor-sharp circular sector or annular ring segment
// using cubic Bézier arc segments (<= 45° per segment).
func buildSectorPath(cx, cy, innerR, outerR, a0, a1 float32) *ui.Path {
	p := &ui.Path{}
	span := a1 - a0
	if span <= 0 || outerR <= 0 {
		return p
	}
	// Cap full circle slightly below 2π so start/end points remain distinct.
	if span >= float32(2*math.Pi)-1e-4 {
		span = float32(2*math.Pi) - 1e-4
		a1 = a0 + span
	}

	sx := cx + outerR*float32(math.Cos(float64(a0)))
	sy := cy + outerR*float32(math.Sin(float64(a0)))
	p.MoveTo(sx, sy)
	appendArc(p, cx, cy, outerR, a0, a1)

	if innerR > 0.5 {
		ix := cx + innerR*float32(math.Cos(float64(a1)))
		iy := cy + innerR*float32(math.Sin(float64(a1)))
		p.LineTo(ix, iy)
		appendArc(p, cx, cy, innerR, a1, a0)
	} else {
		p.LineTo(cx, cy)
	}
	p.Close()
	return p
}

func appendArc(p *ui.Path, cx, cy, r, a0, a1 float32) {
	delta := float64(a1 - a0)
	if math.Abs(delta) < 1e-6 {
		return
	}
	steps := max(1, int(math.Ceil(math.Abs(delta)/(math.Pi/4))))
	step := delta / float64(steps)
	cur := float64(a0)
	for i := 0; i < steps; i++ {
		next := cur + step
		alpha := (4.0 / 3.0) * math.Tan(step/4.0)
		cos0, sin0 := math.Cos(cur), math.Sin(cur)
		cos1, sin1 := math.Cos(next), math.Sin(next)
		fr := float64(r)
		c1x := float64(cx) + fr*(cos0-alpha*sin0)
		c1y := float64(cy) + fr*(sin0+alpha*cos0)
		c2x := float64(cx) + fr*(cos1+alpha*sin1)
		c2y := float64(cy) + fr*(sin1-alpha*cos1)
		x1 := float64(cx) + fr*cos1
		y1 := float64(cy) + fr*sin1
		p.CubeTo(float32(c1x), float32(c1y), float32(c2x), float32(c2y), float32(x1), float32(y1))
		cur = next
	}
}
