// Package piechart draws Solid Glass's pie, donut, and rose chart component
// for mygo's native UI, supporting Solid, Liquid, and Lens skins with fluid
// spring-driven interactive animations.
//
//	piechart.New(c, []piechart.Slice{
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

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/chart"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/itemstate"
	"github.com/kevintao/goglass/internal/motion"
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
	Value  float64  // values <= 0 or NaN are ignored
	Color  ui.Color // zero picks automatically from the palette
	Hidden bool     // initial visibility (user can toggle via legend)
}

// Option configures a pie chart before New builds it.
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

// Height sets the plot canvas height in DIPs (default 220, or 160 when Small).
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
func CenterTitle(title string) Option {
	return optionFunc(func(cfg *config) {
		cfg.hasCenterTitle = true
		cfg.centerTitle = title
	})
}

// CenterValue overrides the primary value shown inside a donut's center hole
// when no slice is hovered (default is the formatted sum of visible slices).
func CenterValue(value string) Option {
	return optionFunc(func(cfg *config) { cfg.centerValue = value })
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
func Palette(colors []ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.palette = colors })
}

// EmptyText sets the fallback message shown when there is no positive slice data.
func EmptyText(text string) Option {
	return optionFunc(func(cfg *config) { cfg.emptyText = text })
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

// Selected binds an external pointer to the selected slice index (-1 for none).
// Clicking a slice toggles or updates selection.
func Selected(index *int) Option {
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

	innerRatio     float32
	rose           bool
	startAngle     float32
	padAngle       float32
	explodeOffset  float32
	hasCenterTitle bool
	centerTitle    string
	centerValue    string
	showLabels     bool
	showPercent    bool
	valFormatter   func(float64) string
	labelFormatter func(Slice, float64) string
	palette        []ui.Color
	emptyText      string

	hasShowLegend bool
	showLegend    bool
	legendPos     LegendPos

	interactive  bool
	showTooltip  bool
	tooltipFmt   func(int, Slice, float64) string
	selected     *int
	sliceIDs     []string
	onSliceClick func(int, Slice)
	onHover      func(int)

	animated   bool
	name       string
	skin       chart.Skin
	customFace ui.Material
}

// Chart is a built pie/donut chart element.
type Chart struct {
	ui.Element
	hoveredIndex int
	clicked      bool
}

// HoveredIndex returns the currently hovered slice index, or -1 if none.
func (ch Chart) HoveredIndex() int { return ch.hoveredIndex }

// Clicked reports whether a slice was clicked in this frame.
func (ch Chart) Clicked() bool { return ch.clicked }

type localState struct {
	lastHover    int
	displayHover any
	hoverEntered bool
	clickKey     any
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
func New(c *ui.Context, slices []Slice, opts ...Option) Chart {
	cfg := config{
		startAngle:    -90,
		padAngle:      1.5,
		explodeOffset: 8,
		centerTitle:   "Total",
		showPercent:   true,
		emptyText:     "No data",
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

	t := theme.Resolve(c)
	spacing := float32(14)
	if cfg.small {
		spacing = 10
	}
	plotH := cfg.height
	if plotH <= 0 {
		if cfg.small {
			plotH = 160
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

	st := ui.Local(el, "gg:piechart-state", func() localState {
		return localState{lastHover: -1}
	})
	states := itemstate.Flags(c, el, slices, cfg.sliceIDs, func(slice Slice) bool { return slice.Hidden })
	isHidden := func(i int) bool { return *states[i].Value }

	colors := make([]ui.Color, len(slices))
	for i, s := range slices {
		colors[i] = chart.SeriesColor(s.Color, cfg.palette, i, t.Dark)
	}

	// Compute visible total and max value (for Rose scaling).
	total := 0.0
	maxVal := 0.0
	anyPositive := false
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

	showLegend := cfg.showLegend
	if !cfg.hasShowLegend {
		showLegend = len(slices) > 0
	}

	fmtVal := cfg.valFormatter
	if fmtVal == nil {
		fmtVal = chart.FormatNumber
	}

	hoveredIdx := -1
	legendHover := -1
	clicked := false
	selectedIdx := -1
	if cfg.selected != nil {
		selectedIdx = *cfg.selected
	}

	toggleLegend := -1
	renderLegend := func(vertical bool) {
		if !showLegend || len(slices) == 0 {
			return
		}
		var container ui.Element
		if vertical {
			container = ui.Column(c).Gap(6).Shrink(0).AlignItems(ui.Start).Justify(ui.Center)
		} else {
			container = ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center)
		}
		container.Children(func() {
			for i, s := range slices {
				label := s.Label
				if label == "" {
					label = fmt.Sprintf("Slice %d", i+1)
				}
				hidden := isHidden(i)
				btn := ui.ButtonBase(c.Key(states[i].Key)).Row().Gap(7).AlignItems(ui.Center).
					Padding(3, 7).Radius(7).FocusRing(false).
					Cursor(ui.CursorPointer).Label("Toggle " + label).Checked(!hidden)
				face.FocusInset(btn, t.FocusLine, 7)
				hov := btn.AnimateTo("gg:pc-leg-hov", motion.Bool(btn.Hovered()), motion.Color)
				if hov > 0.01 {
					btn.Background(t.Hover.Alpha(hov))
				}
				if btn.Hovered() && !hidden {
					legendHover = i
				}
				if hidden {
					btn.Opacity(0.42)
				}
				pct := 0.0
				if !hidden && total > 0 && s.Value > 0 && !math.IsNaN(s.Value) {
					pct = (s.Value / total) * 100
				}
				btn.Children(func() {
					ui.Box(c).Size(8.5, 8.5).Radius(4.25).Background(colors[i]).Shrink(0)
					sz := float32(12)
					if cfg.small {
						sz = 11
					}
					ui.Text(c, label).FontSize(sz).FontWeight(500).TextColor(t.Foreground)
					if cfg.showPercent && !hidden && total > 0 {
						ui.Text(c, fmt.Sprintf("%.0f%%", pct)).FontSize(sz - 0.5).TextColor(t.MutedText)
					}
				})
				if btn.Clicked() {
					toggleLegend = i
				}
			}
		})
	}

	// Precompute target angles for hit-testing and animation.
	startRadBase := float32(float64(cfg.startAngle) * math.Pi / 180)
	targetStarts := make([]float32, len(slices))
	targetEnds := make([]float32, len(slices))
	pcts := make([]float64, len(slices))
	{
		acc := startRadBase
		for i, s := range slices {
			targetStarts[i] = acc
			if !isHidden(i) && total > 0 && s.Value > 0 && !math.IsNaN(s.Value) && !math.IsInf(s.Value, 0) {
				share := s.Value / total
				pcts[i] = share * 100
				acc += float32(share * 2 * math.Pi)
			}
			targetEnds[i] = acc
		}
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

		if len(slices) == 0 || !anyPositive {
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

			// Radial iris sweep entry animation [0, 1]
			sweep := float32(1)
			if cfg.animated && !c.Preferences().ReduceMotion {
				sweep = motion.Enter(plotEl, "gg:pc-enter", ui.Animation{
					Duration: 620 * time.Millisecond,
					Ease:     ui.EaseOut,
				})
			}

			// Pointer radial hit-testing
			pointerHover := -1
			if cfg.interactive {
				bounds := plotEl.LayoutBounds()
				if px, py, ok := plotEl.PointerPosition(); ok && bounds.W > 16 && bounds.H > 16 {
					cx, cy := bounds.W/2, bounds.H/2
					outerR := max(10, min(bounds.W, bounds.H)/2-cfg.explodeOffset-8)
					innerR := outerR * cfg.innerRatio
					dx, dy := px-cx, py-cy
					dist := float32(math.Hypot(float64(dx), float64(dy)))
					if dist >= innerR*0.92 && dist <= outerR+cfg.explodeOffset+4 {
						ang := float32(math.Atan2(float64(dy), float64(dx)))
						// Normalize ang into [startRadBase, startRadBase + 2*pi)
						twoPi := float32(2 * math.Pi)
						for ang < startRadBase {
							ang += twoPi
						}
						for ang >= startRadBase+twoPi {
							ang -= twoPi
						}
						for i := range slices {
							if !isHidden(i) && targetEnds[i] > targetStarts[i] && ang >= targetStarts[i] && ang <= targetEnds[i] {
								pointerHover = i
								break
							}
						}
					}
				}
			}

			hoveredIdx = pointerHover
			if hoveredIdx < 0 && legendHover >= 0 {
				hoveredIdx = legendHover
			}

			if cfg.interactive {
				if st != nil && st.lastHover != hoveredIdx {
					st.lastHover = hoveredIdx
					if cfg.onHover != nil {
						cfg.onHover(hoveredIdx)
					}
				}

				if plotEl.Clicked() {
					clickIdx := hoveredIdx
					if clickIdx < 0 {
						// Keyboard activation falls back to first visible slice.
						for i := range slices {
							if !isHidden(i) && targetEnds[i] > targetStarts[i] {
								clickIdx = i
								break
							}
						}
					}
					if clickIdx >= 0 && clickIdx < len(slices) {
						clicked = true
						if cfg.selected != nil {
							if *cfg.selected == clickIdx {
								*cfg.selected = -1
							} else {
								*cfg.selected = clickIdx
							}
							selectedIdx = *cfg.selected
						}
						if st != nil {
							st.clickKey = states[clickIdx].Key
							if cfg.animated && !c.Preferences().ReduceMotion {
								plotEl.Jump("gg:pc-pulse", 1)
							}
						}
						if cfg.onSliceClick != nil {
							cfg.onSliceClick(clickIdx, slices[clickIdx])
						}
					}
				}
			}

			// Compute smooth spring animations per slice: angular morphing,
			// radial explode on hover/select, focus fade, and click bounce.
			reduceMotion := c.Preferences().ReduceMotion
			morphAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.08}}
			explodeAnim := ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.16}}
			clickPulse := float32(0)
			if cfg.animated && !reduceMotion && st != nil && st.clickKey != nil {
				clickPulse = plotEl.AnimateTo("gg:pc-pulse", 0, ui.Animation{
					Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.24},
				})
			}

			anims := make([]sliceAnim, len(slices))
			plotEl.Children(func() {
				for i, s := range slices {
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

					focus := targetFocus
					explode := targetExplode
					if cfg.animated {
						sliceEl := states[i].Element
						visAlpha = sliceEl.AnimateTo("gg:pc-va", visAlpha, motion.Color)
						focus = sliceEl.AnimateTo("gg:pc-f", targetFocus, motion.Color)
						if !reduceMotion {
							sRad = sliceEl.AnimateTo("gg:pc-sa", targetStarts[i], morphAnim)
							eRad = sliceEl.AnimateTo("gg:pc-ea", targetEnds[i], morphAnim)
							explode = sliceEl.AnimateTo("gg:pc-ex", targetExplode, explodeAnim)
						}
					}
					if st != nil && st.clickKey == states[i].Key && clickPulse > 0.01 {
						explode += clickPulse * 0.45
					}

					// Apply radial iris sweep relative to startRadBase
					sSwept := startRadBase + (sRad-startRadBase)*sweep
					eSwept := startRadBase + (eRad-startRadBase)*sweep

					roseScale := float32(1)
					if cfg.rose && maxVal > 0 && s.Value > 0 {
						roseScale = 0.56 + 0.44*float32(math.Sqrt(s.Value/maxVal))
					}

					anims[i] = sliceAnim{
						startRad:  sSwept,
						endRad:    eSwept,
						explode:   explode,
						focus:     focus,
						visAlpha:  visAlpha,
						roseScale: roseScale,
						pct:       pcts[i],
					}
				}
			})

			// Gliding tooltip & donut center cross-fade state
			displayHover := hoveredIdx
			hoverAlpha := motion.Bool(hoveredIdx >= 0)
			glideBisector := startRadBase
			if st != nil {
				if hoveredIdx >= 0 {
					st.displayHover = states[hoveredIdx].Key
				} else if st.displayHover != nil {
					for i, state := range states {
						if state.Key == st.displayHover {
							displayHover = i
							break
						}
					}
				}
				if cfg.interactive && cfg.animated {
					hoverAlpha = plotEl.AnimateTo("gg:pc-hov-a", motion.Bool(hoveredIdx >= 0), motion.Color)
					if displayHover >= 0 && displayHover < len(anims) {
						mid := (anims[displayHover].startRad + anims[displayHover].endRad) / 2
						if hoveredIdx >= 0 && !st.hoverEntered {
							st.hoverEntered = true
							plotEl.Jump("gg:pc-mid", mid)
						}
						if reduceMotion {
							glideBisector = mid
						} else {
							glideBisector = plotEl.AnimateTo("gg:pc-mid", mid, ui.Animation{
								Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.08},
							})
						}
					}
					if hoverAlpha <= 0.01 && hoveredIdx < 0 {
						st.hoverEntered = false
					}
				} else if displayHover >= 0 && displayHover < len(anims) {
					glideBisector = (anims[displayHover].startRad + anims[displayHover].endRad) / 2
				}
			}

			curDisplay := displayHover
			curHoverAlpha := hoverAlpha
			curMid := glideBisector
			curSel := selectedIdx
			curTotal := total

			plotEl.Draw(func(p *ui.Painter, r ui.Rect) {
				drawPie(p, r, t, cfg, slices, colors, anims, curTotal, fmtVal,
					curDisplay, curHoverAlpha, curMid, curSel)
			})
		}

		if showLegend && cfg.legendPos == LegendRight {
			ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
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
		flag := states[toggleLegend].Value
		*flag = !*flag
		c.AnimationFrame()
	}

	return Chart{
		Element:      el,
		hoveredIndex: hoveredIdx,
		clicked:      clicked,
	}
}

func drawPie(
	p *ui.Painter,
	r ui.Rect,
	t theme.Theme,
	cfg config,
	slices []Slice,
	colors []ui.Color,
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
	padRad := float32(float64(cfg.padAngle) * math.Pi / 180)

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

	for _, i := range order {
		a := anims[i]
		span := a.endRad - a.startRad
		if a.visAlpha <= 0.01 || span <= 0.003 {
			continue
		}
		gap := padRad
		if activeCount <= 1 || span <= gap*1.8 {
			gap = 0
		}
		a0 := a.startRad + gap/2
		a1 := a.endRad - gap/2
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
		switch cfg.skin {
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
		default: // Solid
			p.FillPathGradient(sector, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: col.Alpha(fillAlpha), At: 0},
					{Color: col.Alpha(fillAlpha * 0.80), At: 1},
				},
			})
			rimCol := t.PrimaryRim.Alpha(0.55 * a.visAlpha)
			if i == selectedIdx || a.explode > 0.5 {
				rimCol = t.Rim.Alpha(0.85 * a.visAlpha)
			}
			p.StrokePath(sector, t.Hairline, rimCol)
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
			if cfg.labelFormatter != nil {
				txt = cfg.labelFormatter(slices[i], a.pct)
			} else if cfg.showPercent {
				txt = fmt.Sprintf("%.0f%%", a.pct)
			} else {
				txt = fmtVal(slices[i].Value)
			}
			sz := float32(11)
			if cfg.small {
				sz = 10
			}
			tw, th := p.MeasureText(0, ui.Span{Text: txt, Size: sz, Weight: 600, Color: ui.RGB(255, 255, 255)})
			p.RichText(lx-tw/2, ly-th/2, 0, ui.Span{
				Text: txt, Size: sz, Weight: 600, Color: ui.RGB(255, 255, 255).Alpha(0.95 * a.visAlpha),
			})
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
			vw, vh := p.MeasureText(0, ui.Span{Text: value, Size: valSz, Weight: 700, Color: t.Foreground})
			tw, th := p.MeasureText(0, ui.Span{Text: title, Size: capSz, Weight: 500, Color: t.MutedText})
			totalH := vh
			if title != "" {
				totalH += th + 2
			}
			y0 := cy - totalH/2
			if value != "" {
				p.RichText(cx-vw/2, y0, 0, ui.Span{Text: value, Size: valSz, Weight: 700, Color: t.Foreground.Alpha(alpha)})
				y0 += vh + 2
			}
			if title != "" {
				p.RichText(cx-tw/2, y0, 0, ui.Span{Text: title, Size: capSz, Weight: 500, Color: t.MutedText.Alpha(alpha)})
			}
		}

		baseTitle := cfg.centerTitle
		if !cfg.hasCenterTitle {
			baseTitle = "Total"
		}
		baseVal := cfg.centerValue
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
			chart.DrawTooltipAlpha(p, r, anchor, title, items, t, cfg.skin, hoverAlpha)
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
