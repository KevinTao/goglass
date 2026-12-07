// Package contextmenu draws a floating glass context menu with an integrated
// pointer triangle (beak) that emerges elastically from a right-clicked target
// or an explicit window coordinate, inspired by macOS Dock/Liquid Popover menus.
//
// Right-click trigger on any element:
//
//	card := card.New(c, func() { ui.Text(c, "Right-click me") })
//	contextmenu.New(c, card.Element, &app.menuOpen, []contextmenu.Item{
//		{Label: "Show all windows", Checked: &app.showAll},
//		{Label: "Options", Divider: true, Children: []contextmenu.Item{
//			{Label: "Keep in Dock", Checked: &app.keepInDock},
//			{Label: "Open at Login", Checked: &app.openAtLogin},
//		}},
//		{Label: "Hide", Divider: true, OnSelect: app.hide},
//		{Label: "Quit", Destructive: true, OnSelect: app.quit},
//	})
//
// Or open from an explicit window position (x, y):
//
//	contextmenu.NewAt(c, &app.dockMenuOpen, anchorX, anchorY, items,
//		contextmenu.Top,
//		contextmenu.AlignStart,
//	)
package contextmenu

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/callout"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects the menu item height, typography and padding.
type Size int

const (
	SM Size = iota
	MD
	LG
)

// Sizes lists the available sizes of a context menu.
var Sizes = []Size{SM, MD, LG}

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case MD:
		return "md"
	case LG:
		return "lg"
	}
	return "size(" + strconv.Itoa(int(s)) + ")"
}

func (s Size) apply(cfg *config) { cfg.size = s }

// Side controls which side of the origin point the menu appears on.
// Top places the menu above the origin with the triangle on its bottom edge
// pointing down (like a macOS Dock menu).
type Side int

const (
	Auto Side = iota
	Top
	Bottom
	Left
	Right
)

func (s Side) String() string {
	switch s {
	case Auto:
		return "auto"
	case Top:
		return "top"
	case Bottom:
		return "bottom"
	case Left:
		return "left"
	case Right:
		return "right"
	}
	return "side(" + strconv.Itoa(int(s)) + ")"
}

func (s Side) apply(cfg *config) { cfg.side = s }

func (s Side) toCallout() callout.Side {
	switch s {
	case Top:
		return callout.SideTop
	case Bottom:
		return callout.SideBottom
	case Left:
		return callout.SideLeft
	case Right:
		return callout.SideRight
	default:
		return callout.SideAuto
	}
}

// Align controls cross-axis alignment of the menu relative to the origin point.
type Align int

const (
	AlignStart Align = iota
	AlignCenter
	AlignEnd
)

func (a Align) apply(cfg *config) { cfg.align = a }

func (a Align) toCallout() callout.Align {
	switch a {
	case AlignCenter:
		return callout.AlignCenter
	case AlignEnd:
		return callout.AlignEnd
	default:
		return callout.AlignStart
	}
}

// Item is one entry in a context menu or submenu.
type Item struct {
	Label       string
	Shortcut    string
	Leading     *ui.SVG
	Group       string
	Divider     bool
	Destructive bool
	Disabled    bool
	// Checked binds this item as a checkable toggle item showing a checkmark in
	// the leading gutter when true.
	Checked *bool
	// Children turns this item into a submenu parent with a trailing chevron.
	Children []Item
	OnSelect func()
}

// Option configures a context menu before New/NewAt builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// At overrides the origin coordinate (in window DIPs) where the pointer
// triangle aims and from which the menu emerges.
func At(x, y float32) Option {
	return optionFunc(func(cfg *config) {
		cfg.atX, cfg.atY = x, y
		cfg.hasAt = true
	})
}

// Width sets the minimum width of the menu panel in DIPs (220 by default).
func Width(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips > 0 {
			cfg.width = dips
		}
	})
}

// Gap sets the resting distance between the pointer tip and the origin point
// in DIPs (4 by default).
func Gap(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.gap = dips
		}
	})
}

// ArrowSize sets the base width and height of the pointer triangle in DIPs
// (20 x 9 by default). Pass (0, 0) to hide the triangle.
func ArrowSize(width, height float32) Option {
	return optionFunc(func(cfg *config) {
		cfg.arrowW = max(0, width)
		cfg.arrowH = max(0, height)
		cfg.hasArrow = true
	})
}

// Radius overrides the resting corner radius of the menu in DIPs.
func Radius(dips float32) Option {
	return optionFunc(func(cfg *config) {
		if dips >= 0 {
			cfg.radius = dips
			cfg.hasRadius = true
		}
	})
}

// Tint colors the menu's glass surface.
func Tint(c ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = c })
}

// Name sets the accessible name of the menu ("Context menu" by default).
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// OpenDuration sets the elastic opening spring duration (460ms by default).
func OpenDuration(d time.Duration) Option {
	return optionFunc(func(cfg *config) {
		if d > 0 {
			cfg.openDuration = d
		}
	})
}

// CloseDuration sets the closing retraction spring duration (260ms by default).
func CloseDuration(d time.Duration) Option {
	return optionFunc(func(cfg *config) {
		if d > 0 {
			cfg.closeDuration = d
		}
	})
}

// Bounce sets the opening spring bounce in [0, 0.6] (0.24 by default).
func Bounce(b float64) Option {
	return optionFunc(func(cfg *config) {
		if b < 0 {
			b = 0
		} else if b > 0.6 {
			b = 0.6
		}
		cfg.bounce = b
	})
}

// OnDismiss runs fn when the menu closes via Escape or clicking outside.
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Solid draws the menu with Solid Glass's smoky popover finish.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = callout.SkinSolid
		}
	})
}

// Liquid draws the menu with clear refracting frosted glass.
func Liquid(liq bool) Option {
	return optionFunc(func(cfg *config) {
		if liq {
			cfg.skin = callout.SkinLiquid
		} else {
			cfg.skin = callout.SkinSolid
		}
	})
}

// Lens draws the menu with goglass's full Liquid Glass optics (default).
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = callout.SkinLens
		} else {
			cfg.skin = callout.SkinSolid
		}
	})
}

// LiquidWith draws the menu with a caller-provided liquid.Material.
func LiquidWith(m liquid.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = callout.SkinCustom
		cfg.customMat = m
		cfg.hasCustomMat = true
	})
}

// SoftwareLens enables the full optical SDF shader on software renderers
// (useful for offline snapshots and visual tests).
func SoftwareLens(enable bool) Option {
	return optionFunc(func(cfg *config) { cfg.softwareLens = enable })
}

type config struct {
	size          Size
	side          Side
	align         Align
	atX, atY      float32
	hasAt         bool
	width         float32
	gap           float32
	arrowW        float32
	arrowH        float32
	hasArrow      bool
	radius        float32
	hasRadius     bool
	tint          ui.Color
	name          string
	openDuration  time.Duration
	closeDuration time.Duration
	bounce        float64
	onDismiss     func()
	skin          callout.Skin
	customMat     liquid.Material
	hasCustomMat  bool
	softwareLens  bool
}

// ContextMenu is a built floating context menu. It embeds the menu panel
// ui.Element (invalid while fully closed).
type ContextMenu struct {
	ui.Element
	dismissed bool
	progress  float32
}

// Dismissed reports whether the menu was dismissed during this frame.
func (m ContextMenu) Dismissed() bool { return m.dismissed }

// Progress returns the current spring travel progress (0 = closed, 1 = open).
func (m ContextMenu) Progress() float32 { return m.progress }

type metrics struct {
	itemH, padX, padY, gap, font, icon, gutter, radius float32
}

func metricsFor(s Size, t theme.Theme) metrics {
	switch s {
	case SM:
		return metrics{itemH: 26, padX: 9, padY: 5, gap: 6, font: 12.8, icon: 13, gutter: 16, radius: t.Radius * 1.1}
	case LG:
		return metrics{itemH: 34, padX: 12, padY: 7, gap: 8, font: 14, icon: 15, gutter: 18, radius: t.Radius * 1.35}
	default: // MD
		return metrics{itemH: 30, padX: 10, padY: 6, gap: 7, font: 13.5, icon: 14, gutter: 17, radius: t.Radius * 1.25}
	}
}

var (
	checkIcon        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	chevronRightIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

type highlightState struct {
	started bool
	x, y    float32
	w, h    float32
}

type menuState struct {
	originX    float32
	originY    float32
	hasOrigin  bool
	lastTarget ui.Rect
	activeIdx  int
	keyNav     bool
	subIdx     int
	subActive  int
	subKeyNav  bool
	subBounds  ui.Rect
	openedNow  bool
	lastOpen   bool
	mainHi     highlightState
	subHi      highlightState
}

// New attaches a context menu to target. Right-clicking target captures the
// pointer coordinate, sets *open = true, and emerges the menu from that point.
func New(c *ui.Context, target ui.Element, open *bool, items []Item, opts ...Option) ContextMenu {
	if open == nil || !target.Valid() {
		return ContextMenu{}
	}
	cfg := defaultConfig()
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	st := ui.Local(target, "gg:ctxmenu-state", func() menuState {
		return menuState{activeIdx: -1, subIdx: -1, subActive: -1}
	})
	if st == nil {
		return ContextMenu{}
	}

	if target.RightClicked() {
		px, py, _ := target.PointerPosition()
		tb := target.LayoutBounds()
		st.originX = tb.X + px
		st.originY = tb.Y + py
		st.hasOrigin = true
		st.activeIdx = -1
		st.keyNav = false
		st.subIdx = -1
		st.subActive = -1
		st.subKeyNav = false
		st.mainHi.started = false
		st.subHi.started = false
		st.openedNow = true
		*open = true
	}

	anchorX, anchorY := st.originX, st.originY
	if cfg.hasAt {
		anchorX, anchorY = cfg.atX, cfg.atY
		st.hasOrigin = true
	} else if !st.hasOrigin {
		tb := target.LayoutBounds()
		anchorX = tb.X + tb.W/2
		anchorY = tb.Y + tb.H/2
	}

	return buildMenu(c, target, st, open, anchorX, anchorY, items, cfg)
}

// NewAt shows a context menu emerging from an explicit window coordinate (x, y)
// while *open is true.
func NewAt(c *ui.Context, open *bool, x, y float32, items []Item, opts ...Option) ContextMenu {
	if open == nil {
		return ContextMenu{}
	}
	cfg := defaultConfig()
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if cfg.hasAt {
		x, y = cfg.atX, cfg.atY
	}
	host := ui.Box(c).Size(0, 0).Shrink(0).IgnoreInput(true).AccessHidden(true)
	if !host.Valid() {
		return ContextMenu{}
	}
	st := ui.Local(host, "gg:ctxmenu-state", func() menuState {
		return menuState{activeIdx: -1, subIdx: -1, subActive: -1}
	})
	if st == nil {
		return ContextMenu{}
	}
	if *open && !st.lastOpen {
		st.openedNow = true
		st.activeIdx = -1
		st.keyNav = false
		st.subIdx = -1
		st.subActive = -1
		st.subKeyNav = false
		st.mainHi.started = false
		st.subHi.started = false
	}
	st.originX, st.originY, st.hasOrigin = x, y, true
	return buildMenu(c, host, st, open, x, y, items, cfg)
}

func defaultConfig() config {
	return config{
		size:          MD,
		side:          Auto,
		align:         AlignStart,
		width:         220,
		gap:           callout.DefaultGap,
		arrowW:        callout.DefaultArrowW,
		arrowH:        callout.DefaultArrowH,
		openDuration:  callout.DefaultOpenDuration,
		closeDuration: callout.DefaultCloseDuration,
		bounce:        callout.DefaultBounce,
		skin:          callout.SkinLens,
		name:          "Context menu",
	}
}

func buildMenu(c *ui.Context, host ui.Element, st *menuState, open *bool, anchorX, anchorY float32, items []Item, cfg config) ContextMenu {
	if *open && !st.lastOpen {
		st.openedNow = true
		st.activeIdx = -1
		st.keyNav = false
		st.subIdx = -1
		st.subActive = -1
		st.subKeyNav = false
		st.mainHi.started = false
		st.subHi.started = false
	}
	st.lastOpen = *open

	m, _ := callout.Animate(host, "gg:ctxmenu", *open, cfg.openDuration, cfg.closeDuration, cfg.bounce)
	if !*open && m.Travel <= 0.008 && m.Size <= 0.008 {
		st.subIdx = -1
		st.subActive = -1
		st.openedNow = false
		return ContextMenu{progress: 0}
	}

	t := theme.Resolve(c)
	mt := metricsFor(cfg.size, t)
	targetRadius := mt.radius
	if cfg.hasRadius {
		targetRadius = cfg.radius
	}
	arrowW, arrowH := cfg.arrowW, cfg.arrowH
	if !cfg.hasArrow {
		arrowW, arrowH = callout.DefaultArrowW, callout.DefaultArrowH
	}

	hasGutter := itemsHaveGutter(items)
	winW, winH := c.Size()

	// Estimate panel dimensions on first frame before layout measures exact bounds.
	estW := cfg.width
	estH := estimateMenuHeight(items, mt)
	if st.lastTarget.W > 0 && st.lastTarget.H > 0 {
		estW, estH = st.lastTarget.W, st.lastTarget.H
	}

	pl := callout.ResolvePlacement(
		ui.Rect{X: anchorX, Y: anchorY},
		estW, estH,
		winW, winH,
		cfg.side.toCallout(), callout.SideTop,
		cfg.align.toCallout(),
		cfg.gap, arrowW, arrowH, targetRadius, callout.DefaultWindowMargin,
	)

	var panel ui.Element
	var subPanel ui.Element
	dismissed := false
	openBefore := *open

	ui.Overlay(c, func() {
		canvas := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).IgnoreInput(true)

		panel = ui.Column(c).
			Absolute().
			Left(pl.Body.X).
			Top(pl.Body.Y).
			MinWidth(cfg.width).
			Padding(mt.padY).
			Gap(2).
			Radius(targetRadius).
			TextColor(t.Foreground).
			FocusRing(false).
			Role(ui.RoleMenu).
			Label(cfg.name)

		measured := panel.LayoutBounds()
		if measured.W > 0 && measured.H > 0 {
			st.lastTarget = measured
			pl = callout.ResolvePlacement(
				ui.Rect{X: anchorX, Y: anchorY},
				measured.W, measured.H,
				winW, winH,
				cfg.side.toCallout(), callout.SideTop,
				cfg.align.toCallout(),
				cfg.gap, arrowW, arrowH, targetRadius, callout.DefaultWindowMargin,
			)
			panel.Left(pl.Body.X).Top(pl.Body.Y)
		}

		fr := callout.MorphFrame(pl, targetRadius, m)
		dx := (fr.Body.X + fr.Body.W/2) - (pl.Body.X + pl.Body.W/2)
		dy := (fr.Body.Y + fr.Body.H/2) - (pl.Body.Y + pl.Body.H/2)
		panel.Translate(dx, dy)
		if fr.Body != pl.Body {
			insetX := max(0, (pl.Body.W-fr.Body.W)/2)
			insetY := max(0, (pl.Body.H-fr.Body.H)/2)
			panel.ClipInset(insetY, insetX, insetY, insetX, fr.Radius)
		}

		inert := !*open || m.ContentAlpha < 0.45
		panel.Opacity(m.ContentAlpha).IgnoreInput(inert).AccessHidden(inert)

		// Paint the unified liquid-glass menu body + pointer triangle behind the items.
		canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
			callout.Paint(p, t, pl.Side, fr, callout.SurfaceOptions{
				Skin:         cfg.skin,
				CustomMat:    cfg.customMat,
				HasCustomMat: cfg.hasCustomMat,
				Tint:         cfg.tint,
				SoftwareLens: cfg.softwareLens,
				ShadowAlpha:  m.ShadowAlpha,
				Opacity:      1,
			})
		})

		panelRadii := corner.Uniform(targetRadius)
		ownRadii := corner.Uniform(max(6, t.ControlRadius*0.85))
		var activeSubRow ui.Rect
		mainRows := make([]ui.Element, len(items))
		hoveredIdx := -1

		panel.Children(func() {
			lastGroup := ""
			for i, item := range items {
				idx := i
				if item.Divider && idx > 0 {
					ui.Box(c).FillWidth().Height(t.Hairline).
						Background(theme.Solid(t.Foreground, 14)).
						Margin(4, mt.padX, 4, mt.padX).
						AccessHidden(true)
				}
				if item.Group != "" && item.Group != lastGroup {
					lastGroup = item.Group
					ui.Text(c, item.Group).
						FontSize(max(mt.font-2.5, 10)).
						FontWeight(600).
						LetterSpacing(0.4).
						TextColor(theme.Solid(t.Foreground, 46)).
						Padding(4, mt.padX, 2, mt.padX).
						SingleLine().
						Role(ui.RoleHeading).
						Level(2)
				}

				row, hovered := renderMenuItem(c, t, mt, item, hasGutter)
				mainRows[idx] = row
				if hovered {
					hoveredIdx = idx
					st.keyNav = false
					st.activeIdx = idx
					if len(item.Children) > 0 {
						if st.subIdx != idx {
							st.subIdx = idx
							st.subActive = -1
							st.subKeyNav = false
							st.subHi.started = false
						}
					} else if st.subIdx >= 0 {
						st.subIdx = -1
						st.subActive = -1
						st.subKeyNav = false
						st.subHi.started = false
					}
				}
				if idx == st.subIdx {
					activeSubRow = row.LayoutBounds()
					if activeSubRow.W > 0 {
						st.subBounds = activeSubRow
					}
				}
				if !item.Disabled && row.Clicked() {
					if len(item.Children) > 0 {
						if st.subIdx == idx {
							st.subIdx = -1
						} else {
							st.subIdx = idx
							st.subActive = firstEnabled(item.Children)
							st.subHi.started = false
						}
					} else {
						activateItem(item, open)
					}
				}
			}
		})

		mainHiIdx := hoveredIdx
		if mainHiIdx < 0 {
			switch {
			case st.keyNav && st.activeIdx >= 0 && st.activeIdx < len(items) && !items[st.activeIdx].Disabled:
				mainHiIdx = st.activeIdx
			case st.subIdx >= 0 && st.subIdx < len(items) && !items[st.subIdx].Disabled:
				mainHiIdx = st.subIdx
			}
		}
		paintSlidingHighlight(panel, "gg:ctx-hi", &st.mainHi, mainRows, items, mainHiIdx, t, panelRadii, ownRadii)

		// Optional submenu flyout when an item with Children is expanded.
		if *open && st.subIdx >= 0 && st.subIdx < len(items) && len(items[st.subIdx].Children) > 0 && m.ContentAlpha > 0.7 {
			subItems := items[st.subIdx].Children
			subGutter := itemsHaveGutter(subItems)
			rowB := activeSubRow
			if rowB.W <= 0 {
				rowB = st.subBounds
			}
			if rowB.W <= 0 {
				rowB = ui.Rect{X: pl.Body.X, Y: pl.Body.Y + mt.padY, W: pl.Body.W, H: mt.itemH}
			}
			subW := max(180, cfg.width-20)
			subH := estimateMenuHeight(subItems, mt)
			subX := pl.Body.X + pl.Body.W + 4
			if winW > 0 && subX+subW > winW-callout.DefaultWindowMargin {
				subX = pl.Body.X - subW - 4
			}
			subY := rowB.Y - mt.padY
			if winH > 0 && subY+subH > winH-callout.DefaultWindowMargin {
				subY = max(callout.DefaultWindowMargin, winH-callout.DefaultWindowMargin-subH)
			}

			subCanvas := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).IgnoreInput(true)
			subPanel = ui.Column(c).
				Absolute().
				Left(subX).
				Top(subY).
				MinWidth(subW).
				Padding(mt.padY).
				Gap(2).
				Radius(targetRadius).
				TextColor(t.Foreground).
				FocusRing(false).
				Role(ui.RoleMenu).
				Label(items[st.subIdx].Label)

			subMeasured := subPanel.LayoutBounds()
			subRect := ui.Rect{X: subX, Y: subY, W: subW, H: subH}
			if subMeasured.W > 0 && subMeasured.H > 0 {
				subRect = subMeasured
			}
			subCanvas.Draw(func(p *ui.Painter, _ ui.Rect) {
				callout.Paint(p, t, callout.SideAuto, callout.Frame{
					Body:       subRect,
					Radius:     targetRadius,
					OuterAlpha: m.ContentAlpha,
				}, callout.SurfaceOptions{
					Skin:         cfg.skin,
					CustomMat:    cfg.customMat,
					HasCustomMat: cfg.hasCustomMat,
					Tint:         cfg.tint,
					SoftwareLens: cfg.softwareLens,
					ShadowAlpha:  m.ShadowAlpha * 0.85,
					Opacity:      1,
				})
			})

			subRows := make([]ui.Element, len(subItems))
			subHoveredIdx := -1
			subPanel.Children(func() {
				for si, sItem := range subItems {
					sIdx := si
					if sItem.Divider && sIdx > 0 {
						ui.Box(c).FillWidth().Height(t.Hairline).
							Background(theme.Solid(t.Foreground, 14)).
							Margin(4, mt.padX, 4, mt.padX).
							AccessHidden(true)
					}
					sRow, sHovered := renderMenuItem(c, t, mt, sItem, subGutter)
					subRows[sIdx] = sRow
					if sHovered {
						subHoveredIdx = sIdx
						st.subKeyNav = false
						st.subActive = sIdx
					}
					if !sItem.Disabled && sRow.Clicked() {
						activateItem(sItem, open)
					}
				}
			})
			subHiIdx := subHoveredIdx
			if subHiIdx < 0 && st.subKeyNav && st.subActive >= 0 && st.subActive < len(subItems) && !subItems[st.subActive].Disabled {
				subHiIdx = st.subActive
			}
			paintSlidingHighlight(subPanel, "gg:ctx-subhi", &st.subHi, subRows, subItems, subHiIdx, t, panelRadii, ownRadii)
		}

		// Keyboard navigation & dismissal.
		if *open && !inert {
			switch {
			case panel.OverlayShortcut(0, ui.KeyEscape):
				if st.subIdx >= 0 {
					st.subIdx = -1
					st.subActive = -1
				} else {
					*open = false
					dismissed = true
				}
			case panel.OverlayShortcut(0, ui.KeyDown):
				if st.subIdx >= 0 && st.subIdx < len(items) && len(items[st.subIdx].Children) > 0 {
					st.subActive = stepEnabled(items[st.subIdx].Children, st.subActive, 1)
					st.subKeyNav = true
				} else {
					st.activeIdx = stepEnabled(items, st.activeIdx, 1)
					st.keyNav = true
				}
			case panel.OverlayShortcut(0, ui.KeyUp):
				if st.subIdx >= 0 && st.subIdx < len(items) && len(items[st.subIdx].Children) > 0 {
					st.subActive = stepEnabled(items[st.subIdx].Children, st.subActive, -1)
					st.subKeyNav = true
				} else {
					st.activeIdx = stepEnabled(items, st.activeIdx, -1)
					st.keyNav = true
				}
			case panel.OverlayShortcut(0, ui.KeyHome):
				if st.subIdx >= 0 && st.subIdx < len(items) {
					st.subActive = firstEnabled(items[st.subIdx].Children)
					st.subKeyNav = true
				} else {
					st.activeIdx = firstEnabled(items)
					st.keyNav = true
				}
			case panel.OverlayShortcut(0, ui.KeyEnd):
				if st.subIdx >= 0 && st.subIdx < len(items) {
					st.subActive = lastEnabled(items[st.subIdx].Children)
					st.subKeyNav = true
				} else {
					st.activeIdx = lastEnabled(items)
					st.keyNav = true
				}
			case panel.OverlayShortcut(0, ui.KeyRight):
				if st.activeIdx >= 0 && st.activeIdx < len(items) && len(items[st.activeIdx].Children) > 0 {
					st.subIdx = st.activeIdx
					st.subActive = firstEnabled(items[st.activeIdx].Children)
					st.subKeyNav = true
				}
			case panel.OverlayShortcut(0, ui.KeyLeft):
				if st.subIdx >= 0 {
					st.subIdx = -1
					st.subActive = -1
					st.subKeyNav = false
				}
			case panel.OverlayShortcut(0, ui.KeyEnter), panel.OverlayShortcut(0, ui.KeySpace):
				if st.subIdx >= 0 && st.subIdx < len(items) {
					sub := items[st.subIdx].Children
					if st.subActive >= 0 && st.subActive < len(sub) {
						activateItem(sub[st.subActive], open)
					}
				} else if st.activeIdx >= 0 && st.activeIdx < len(items) {
					it := items[st.activeIdx]
					if len(it.Children) > 0 {
						st.subIdx = st.activeIdx
						st.subActive = firstEnabled(it.Children)
					} else {
						activateItem(it, open)
					}
				}
			}

			// Outside click closes unless the pointer pressed inside the submenu or
			// on the same frame the menu was opened.
			if !st.openedNow && panel.PressedOutside() {
				insideSub := subPanel.Valid() && !subPanel.PressedOutside()
				if !insideSub {
					*open = false
					dismissed = true
				}
			}
		}
	})

	st.openedNow = false
	if openBefore && !*open && dismissed && cfg.onDismiss != nil {
		cfg.onDismiss()
	}

	return ContextMenu{
		Element:   panel,
		dismissed: dismissed,
		progress:  m.Travel,
	}
}

func paintSlidingHighlight(
	panel ui.Element,
	prefix string,
	hs *highlightState,
	rows []ui.Element,
	items []Item,
	hiIdx int,
	t theme.Theme,
	panelRadii, ownRadii [4]float32,
) {
	targetShow := float32(0)
	var target ui.Rect
	ready := false
	destructive := false
	if hiIdx >= 0 && hiIdx < len(rows) && hiIdx < len(items) && !items[hiIdx].Disabled {
		targetShow = 1
		destructive = items[hiIdx].Destructive
		pb := panel.LayoutBounds()
		rb := rows[hiIdx].LayoutBounds()
		if pb.W > 0 && pb.H > 0 && rb.W > 0 && rb.H > 0 {
			target = ui.Rect{X: rb.X - pb.X, Y: rb.Y - pb.Y, W: rb.W, H: rb.H}
			ready = true
		}
	}

	var targetColor ui.Color
	switch {
	case destructive:
		targetColor = t.Destructive.Alpha(0.18)
	case t.Dark:
		targetColor = ui.RGB(255, 255, 255).Alpha(0.14)
	default:
		targetColor = ui.RGB(0, 0, 0).Alpha(0.08)
	}

	if !hs.started {
		if !ready {
			return
		}
		hs.x = panel.Jump(prefix+":x", target.X)
		hs.y = panel.Jump(prefix+":y", target.Y)
		hs.w = panel.Jump(prefix+":w", target.W)
		hs.h = panel.Jump(prefix+":h", target.H)
		panel.Jump(prefix+":show", 0)
		hs.started = true
	} else if ready {
		dist := callout.Abs(target.Y - hs.y)
		ms := 150 + 0.35*min(dist, 180)
		spring := ui.Animation{Spring: ui.SpringOptions{
			Duration: time.Duration(ms) * time.Millisecond,
			Bounce:   0.14,
		}}
		hs.x = panel.AnimateTo(prefix+":x", target.X, spring)
		hs.y = panel.AnimateTo(prefix+":y", target.Y, spring)
		hs.w = panel.AnimateTo(prefix+":w", target.W, spring)
		hs.h = panel.AnimateTo(prefix+":h", target.H, spring)
	}

	showAnim := ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	show := panel.AnimateTo(prefix+":show", targetShow, showAnim)
	col := panel.AnimateColor(prefix+":col", targetColor, motion.Color)

	x, y, w, h := hs.x, hs.y, hs.w, hs.h
	panel.Draw(func(p *ui.Painter, r ui.Rect) {
		if show <= 0.004 || w <= 0 || h <= 0 {
			return
		}
		// Subtle scale bloom when fading in/out so the pill breathes smoothly.
		k := 0.96 + 0.04*motion.Clamp01(show)
		sw, sh := w*k, h*k
		inner := ui.Rect{
			X: x + (w-sw)/2,
			Y: y + (h-sh)/2,
			W: sw,
			H: sh,
		}
		box := ui.Rect{
			X: r.X + inner.X,
			Y: r.Y + inner.Y,
			W: inner.W,
			H: inner.H,
		}
		radii := corner.ConcentricRadii(inner, r.W, r.H, panelRadii, ownRadii)
		corner.Fill(p, box, radii, col.Alpha(motion.Clamp01(show)))
	})
}

func renderMenuItem(
	c *ui.Context,
	t theme.Theme,
	mt metrics,
	item Item,
	hasGutter bool,
) (ui.Element, bool) {
	row := ui.ButtonBase(c).
		FillWidth().
		Height(mt.itemH).
		Padding(0, mt.padX).
		Gap(mt.gap).
		AlignItems(ui.Center).
		FocusRing(false).
		Cursor(ui.CursorPointer).
		Label(item.Label)

	if item.Checked != nil {
		row.Role(ui.RoleMenuItemCheckBox).Checked(*item.Checked)
	} else {
		row.Role(ui.RoleMenuItem)
	}
	if item.Disabled {
		row.Disabled(true)
	}

	hovered := !item.Disabled && row.Hovered()

	textColor := t.Foreground
	if item.Destructive {
		textColor = t.Destructive
	} else if item.Disabled {
		textColor = t.MutedText
	}
	row.TextColor(textColor)

	row.Children(func() {
		if hasGutter {
			ui.Box(c).Size(mt.gutter, mt.gutter).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				switch {
				case item.Checked != nil && *item.Checked:
					ui.Icon(c, checkIcon).Size(mt.icon-1, mt.icon-1)
				case item.Leading != nil:
					ui.Icon(c, item.Leading).Size(mt.icon, mt.icon)
				}
			})
		}
		ui.Text(c, item.Label).FontSize(mt.font).FontWeight(500).Grow(1).SingleLine()
		if item.Shortcut != "" {
			ui.Text(c, item.Shortcut).FontSize(mt.font - 2).TextColor(t.MutedText).SingleLine()
		}
		if len(item.Children) > 0 {
			ui.Icon(c, chevronRightIcon).Size(mt.icon-1, mt.icon-1).TextColor(theme.Solid(t.Foreground, 65))
		}
	})
	return row, hovered
}

func activateItem(item Item, open *bool) {
	if item.Disabled {
		return
	}
	if item.Checked != nil {
		*item.Checked = !*item.Checked
	}
	if item.OnSelect != nil {
		item.OnSelect()
	}
	*open = false
}

func itemsHaveGutter(items []Item) bool {
	for _, it := range items {
		if it.Checked != nil || it.Leading != nil {
			return true
		}
	}
	return false
}

func estimateMenuHeight(items []Item, mt metrics) float32 {
	h := 2 * mt.padY
	lastGroup := ""
	for i, it := range items {
		if it.Divider && i > 0 {
			h += 9
		}
		if it.Group != "" && it.Group != lastGroup {
			lastGroup = it.Group
			h += 22
		}
		h += mt.itemH
		if i > 0 {
			h += 2
		}
	}
	return max(h, mt.itemH+2*mt.padY)
}

func firstEnabled(items []Item) int {
	for i, it := range items {
		if !it.Disabled {
			return i
		}
	}
	return -1
}

func lastEnabled(items []Item) int {
	for i := len(items) - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return i
		}
	}
	return -1
}

func stepEnabled(items []Item, cur, delta int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	if cur < 0 || cur >= n {
		if delta > 0 {
			return firstEnabled(items)
		}
		return lastEnabled(items)
	}
	for step := 1; step <= n; step++ {
		next := (cur + delta*step + n*step) % n
		if !items[next].Disabled {
			return next
		}
	}
	return cur
}
