// Package contextmenu draws a floating glass context menu with an integrated
// pointer triangle (beak) that emerges elastically from a right-clicked target
// or an explicit window coordinate, inspired by macOS Dock/Liquid Popover menus.
//
// Right-click trigger on any element:
//
//	card := card.New(card.Content(func() { ui.Text("Right-click me") }))
//	contextmenu.New(card.Element, app.menuOpen, []contextmenu.Item{
//		{Label: "Show all windows", Checked: app.showAll},
//		{Label: "Options", Divider: true, Children: []contextmenu.Item{
//			{Label: "Keep in Dock", Checked: app.keepInDock},
//			{Label: "Open at Login", Checked: app.openAtLogin},
//		}},
//		{Label: "Hide", Divider: true, OnSelect: app.hide},
//		{Label: "Quit", Destructive: true, OnSelect: app.quit},
//	})
//
// Or open from an explicit window position (x, y):
//
//	contextmenu.NewAt(app.dockMenuOpen, anchorX, anchorY, items,
//		contextmenu.Top,
//		contextmenu.AlignStart,
//	)
package contextmenu

import (
	"strconv"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/callout"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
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
	LeadingIcon icon.Spec
	Group       string
	Divider     bool
	Destructive bool
	Disabled    bool
	// Checked binds this item as a checkable toggle item showing a checkmark in
	// the leading gutter when true.
	Checked *ui.Signal[bool]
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
func Tint(c sty.Color) Option {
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

// Skin changes the menu surface without restarting the opening spring.
// SkinDefault restores the default Lens surface.
func Skin[V theme.SkinValue](skin V) Option {
	read := values.Skin(skin)
	return optionFunc(func(cfg *config) {
		cfg.skin = read
		cfg.hasCustomMat = false
	})
}

// Solid switches between Solid and the default Lens surface.
func Solid[V ui.BoolValue](solid V) Option {
	return Skin(values.BoolSkin(solid, theme.SkinSolid, theme.SkinDefault))
}

// Liquid switches between Liquid and Solid.
func Liquid[V ui.BoolValue](liq V) Option {
	return Skin(values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid))
}

// Lens switches between Lens and Solid.
func Lens[V ui.BoolValue](lens V) Option {
	return Skin(values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid))
}

func (cfg config) surface() callout.SurfaceOptions {
	surface := callout.SurfaceOptions{Skin: callout.SkinLens, Tint: cfg.tint, SoftwareLens: cfg.softwareLens, Opacity: 1}
	if cfg.hasCustomMat {
		surface.Skin = callout.SkinCustom
		surface.HasCustomMat = true
		surface.CustomMat = cfg.customMat
	} else if cfg.skin != nil {
		switch cfg.skin() {
		case theme.SkinSolid:
			surface.Skin = callout.SkinSolid
		case theme.SkinLiquid:
			surface.Skin = callout.SkinLiquid
		}
	}
	return surface
}

// LiquidWith draws the menu with a caller-provided liquid.Material.
func LiquidWith(m liquid.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = nil
		cfg.customMat = m
		cfg.hasCustomMat = true
	})
}

// SoftwareLens enables the full optical SDF shader on software renderers
// (useful for offline snapshots and visual tests).
func SoftwareLens(enable bool) Option {
	return optionFunc(func(cfg *config) { cfg.softwareLens = enable })
}

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// PopupMotion selects the opening/closing animation (popup.LiquidPreset,
// popup.DropPreset, popup.IOSPreset, or a caller-provided popup.CustomMotion).
func PopupMotion(m popup.Motion) Option {
	return optionFunc(func(cfg *config) { cfg.popupMotion = m })
}

type config struct {
	policy        face.SurfacePolicy
	popupMotion   popup.Motion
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
	tint          sty.Color
	name          string
	openDuration  time.Duration
	closeDuration time.Duration
	bounce        float64
	onDismiss     func()
	skin          func() theme.Skin
	customMat     liquid.Material
	hasCustomMat  bool
	softwareLens  bool
}

// ContextMenu is a built floating context menu. It embeds the menu panel
// ui.Element (invalid while fully closed).
type ContextMenu struct {
	ui.Element
	anim *callout.Animation
	pop  *popup.Popup
}

// Progress returns the current spring travel (0 closed, 1 open).
func (b *ContextMenu) Progress() float32 {
	if b.pop != nil {
		return b.pop.Progress()
	}
	return b.anim.Progress()
}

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

// New attaches a context menu to target. Right-clicking target captures the
// pointer coordinate, sets open = true, and emerges the menu from that point.
func New(target ui.Element, open *ui.Signal[bool], items []Item, opts ...Option) *ContextMenu {
	c := ui.Current()

	if open == nil || !target.Valid() {
		return &ContextMenu{}
	}
	cfg := defaultConfig()
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	origin := ui.NewSignal(ui.Rect{})
	target.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease && ev.Button == 1 {
			origin.Set(ui.Rect{X: ev.Window.X, Y: ev.Window.Y})
			open.Set(true)
		}
	})
	if cfg.popupMotion.Valid() && !cfg.hasAt {
		return newMorphContextMenu(c, target, open, items, cfg)
	}
	return buildMenu(c, open, func() ui.Rect {
		if cfg.hasAt {
			return ui.Rect{X: cfg.atX, Y: cfg.atY}
		}
		if pos := origin.Get(); pos != (ui.Rect{}) {
			return pos
		}
		target.Size().Get()
		r := target.LayoutBounds()
		return ui.Rect{X: r.X + r.W/2, Y: r.Y + r.H/2}
	}, items, cfg)
}

// NewAt shows a context menu emerging from an explicit window coordinate (x, y)
// while open is true.
func NewAt(open *ui.Signal[bool], x, y float32, items []Item, opts ...Option) *ContextMenu {
	c := ui.Current()

	if open == nil {
		return &ContextMenu{}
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
	return buildMenu(c, open, func() ui.Rect { return ui.Rect{X: x, Y: y} }, items, cfg)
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
		name:          "Context menu",
	}
}

func buildMenu(c *ui.Context, open *ui.Signal[bool], anchor func() ui.Rect, items []Item, cfg config) *ContextMenu {
	readTheme := cfg.policy.Track(c, face.FloatingSurface, cfg.hasCustomMat)
	mt := metricsFor(cfg.size, ui.Untrack(readTheme))
	targetRadiusFor := func(t theme.Theme) float32 {
		if cfg.hasRadius {
			return cfg.radius
		}
		return metricsFor(cfg.size, t).radius
	}
	arrowW, arrowH := cfg.arrowW, cfg.arrowH
	if !cfg.hasArrow {
		arrowW, arrowH = callout.DefaultArrowW, callout.DefaultArrowH
	}

	hasGutter := itemsHaveGutter(items)
	openDur, closeDur, bounce := cfg.openDuration, cfg.closeDuration, cfg.bounce
	if cfg.popupMotion.Valid() {
		openDur = cfg.popupMotion.OpenDurationOr(openDur)
		closeDur = cfg.popupMotion.CloseDurationOr(closeDur)
		if sp := cfg.popupMotion.Animation(true).Spring; sp.Duration > 0 {
			bounce = sp.Bounce
		}
	}
	anim := callout.Animate(open, openDur, closeDur, bounce)
	out := &ContextMenu{anim: anim}
	dismiss := func() {
		if open.Peek() {
			open.Set(false)
			if cfg.onDismiss != nil {
				cfg.onDismiss()
			}
		}
	}
	ui.Show(anim.Visible, func() {
		ui.Overlay(func() {
			root := ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Right(0), sty.Bottom(0)).PassThrough(true)
			root.Children(func() {
				canvas := ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Right(0), sty.Bottom(0)).IgnoreInput(true)

				panel := ui.Column().Style(sty.Position(sty.Absolute)).
					Style(sty.MinWidth(cfg.width), sty.Padding(mt.padY), sty.Gap(2), sty.Radius(func() float32 { return targetRadiusFor(readTheme()) }), sty.TextColor(func() sty.Color { return readTheme().Foreground })).
					FocusRing(false).
					Role(ui.RoleMenu).
					Label(cfg.name)

				out.Element = panel
				ui.OnCleanup(func() { out.Element = ui.Element{} })
				bindCallout(c, readTheme, anim, open, panel, canvas, anchor, cfg.side.toCallout(), cfg.align.toCallout(), cfg.gap, arrowW, arrowH, targetRadiusFor, cfg.surface)
				if cfg.popupMotion.Kind == popup.KindCustom && cfg.popupMotion.Custom.Apply != nil {
					ui.Effect(func() {
						cfg.popupMotion.ApplyPanel(panel, anim.Progress(), open.Get())
					})
				}
				active, sub, child := ui.NewSignal(-1), ui.NewSignal(-1), ui.NewSignal(-1)
				mainRows := make([]ui.Element, len(items))
				expand := func(idx int, keyboard bool) {
					if idx < 0 || idx >= len(items) || len(items[idx].Children) == 0 {
						idx = -1
					}
					sub.Set(idx)
					child.Set(-1)
					if keyboard && idx >= 0 {
						child.Set(firstEnabled(items[idx].Children))
					}
				}
				panel.Children(func() {
					lastGroup := ""
					for i, item := range items {
						idx := i
						if item.Divider && idx > 0 {
							ui.Box().Style(sty.Width(sty.Fill), sty.Margin(4, mt.padX, 4, mt.padX), sty.Dynamic(func() sty.Attr {
								t := readTheme()
								return sty.Of(sty.Height(t.Hairline), sty.Background(theme.Solid(t.Foreground, 14)))
							})).
								AccessHidden(true)
						}
						if item.Group != "" && item.Group != lastGroup {
							lastGroup = item.Group
							ui.Text(item.Group).Style(sty.FontSize(max(mt.font-2.5, 10)), sty.FontWeight(600), sty.LetterSpacing(0.4), sty.TextColor(func() sty.Color { return theme.Solid(readTheme().Foreground, 46) }), sty.Padding(4, mt.padX, 2, mt.padX), sty.SingleLine(true)).
								Role(ui.RoleHeading).
								Level(2)
						}

						row := renderMenuItem(readTheme, mt, item, hasGutter)
						mainRows[idx] = row
						if !item.Disabled {
							row.OnHover(func(in bool) {
								if in {
									active.Set(idx)
									expand(idx, false)
								} else if sub.Peek() < 0 && active.Peek() == idx {
									active.Set(-1)
								}
							})
							row.OnClick(func() {
								if len(item.Children) > 0 {
									active.Set(idx)
									expand(idx, true)
								} else {
									activateItem(item, open)
								}
							})
						}
					}
				})
				paintSlidingHighlight(panel, mainRows, items, active, readTheme, targetRadiusFor)
				ui.Dynamic(func() {
					idx := sub.Get()
					if !open.Get() || idx < 0 {
						return
					}
					subItems := items[idx].Children
					subGutter := itemsHaveGutter(subItems)
					subW := max(180, cfg.width-20)
					subCanvas := ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Right(0), sty.Bottom(0)).IgnoreInput(true)
					subPanel := ui.Column().Style(sty.Position(sty.Absolute), sty.MinWidth(subW), sty.Padding(mt.padY), sty.Gap(2), sty.Radius(func() float32 { return targetRadiusFor(readTheme()) }), sty.TextColor(func() sty.Color { return readTheme().Foreground })).
						FocusRing(false).
						Role(ui.RoleMenu).
						Label(items[idx].Label)

					subPanel.Style(sty.Dynamic(func() sty.Attr {
						win, sz := c.Size().Get(), subPanel.Size().Get()
						panel.Size().Get()
						parent, row := panel.LayoutBounds(), mainRows[idx].LayoutBounds()
						x, y := parent.X+parent.W+4, row.Y-mt.padY
						if x+sz.Width > win.Width-callout.DefaultWindowMargin {
							x = parent.X - sz.Width - 4
						}
						y = max(callout.DefaultWindowMargin, min(y, win.Height-callout.DefaultWindowMargin-sz.Height))
						return sty.Of(sty.Left(x), sty.Top(y))
					}))
					ui.Effect(func() { subPanel.Size().Get(); anim.Motion(); readTheme(); cfg.surface(); subCanvas.Repaint() })
					subCanvas.Draw(func(p *ui.Painter, _ ui.Rect) {
						t := ui.Untrack(readTheme)
						m := anim.Motion()
						material := ui.Untrack(cfg.surface)
						material.ShadowAlpha = m.ShadowAlpha * .85
						callout.Paint(p, t, callout.SideAuto, callout.Frame{Body: subPanel.LayoutBounds(), Radius: targetRadiusFor(t), OuterAlpha: m.ContentAlpha}, material)
					})
					subRows := make([]ui.Element, len(subItems))
					subPanel.Children(func() {
						for i, item := range subItems {
							row := renderMenuItem(readTheme, mt, item, subGutter)
							subRows[i] = row
							if !item.Disabled {
								row.OnHover(func(in bool) {
									if in {
										child.Set(i)
									} else if child.Peek() == i {
										child.Set(-1)
									}
								}).OnClick(func() { activateItem(item, open) })
							}
						}
					})
					paintSlidingHighlight(subPanel, subRows, subItems, child, readTheme, targetRadiusFor)
				})
				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if sub.Peek() >= 0 {
						expand(-1, false)
					} else {
						dismiss()
					}
				})
				panel.OverlayShortcut(0, ui.KeyLeft, func() { expand(-1, false) })
				panel.OverlayShortcut(0, ui.KeyRight, func() { expand(active.Peek(), true) })
				for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeySpace, ui.KeyEnter} {
					panel.OverlayShortcut(0, key, func() {
						list, pos := items, active
						if idx := sub.Peek(); idx >= 0 {
							list, pos = items[idx].Children, child
						}
						i := pos.Peek()
						switch key {
						case ui.KeyHome:
							pos.Set(firstEnabled(list))
						case ui.KeyEnd:
							pos.Set(lastEnabled(list))
						case ui.KeyUp:
							pos.Set(stepEnabled(list, i, -1))
						case ui.KeyDown:
							pos.Set(stepEnabled(list, i, 1))
						default:
							if i >= 0 && i < len(list) {
								if pos == active && len(list[i].Children) > 0 {
									expand(i, true)
								} else {
									activateItem(list[i], open)
								}
							}
						}
					})
				}
				root.OnPressOutside(dismiss)
			})
		})
	})
	return out
}

func bindCallout(
	c *ui.Context,
	readTheme func() theme.Theme,
	anim *callout.Animation,
	open *ui.Signal[bool],
	panel, canvas ui.Element,
	anchor func() ui.Rect,
	side callout.Side,
	align callout.Align,
	gap, arrowW, arrowH float32,
	targetRadiusFor func(theme.Theme) float32,
	readSurface func() callout.SurfaceOptions,
) {
	type pose struct {
		placement callout.Placement
		frame     callout.Frame
		motion    callout.Motion
	}
	state := ui.NewMemo(func() pose {
		win, box := c.Size().Get(), panel.Size().Get()
		rad := targetRadiusFor(readTheme())
		p := callout.ResolvePlacement(anchor(), box.Width, box.Height, win.Width, win.Height, side, callout.SideTop, align, gap, arrowW, arrowH, rad, callout.DefaultWindowMargin)
		m := anim.Motion()
		return pose{p, callout.MorphFrame(p, rad, m), m}
	})
	panel.Style(sty.Dynamic(func() sty.Attr {
		v := state.Get()
		box, fr := v.placement.Body, v.frame
		dx := (fr.Body.X + fr.Body.W/2) - (box.X + box.W/2)
		dy := (fr.Body.Y + fr.Body.H/2) - (box.Y + box.H/2)
		insetX, insetY := max(0, (box.W-fr.Body.W)/2), max(0, (box.H-fr.Body.H)/2)
		base := sty.Of(sty.Left(box.X), sty.Top(box.Y), sty.Translate(dx, dy), sty.Opacity(v.motion.ContentAlpha))
		if fr.Body == box {
			return base
		}
		return sty.Of(base, sty.ClipInset(sty.Inset{Top: insetY, Right: insetX, Bottom: insetY, Left: insetX, Radius: fr.Radius}))
	}))
	inert := func() bool { return !open.Get() || state.Get().motion.ContentAlpha < .45 }
	panel.IgnoreInput(inert).AccessHidden(inert)
	ui.Effect(func() { state.Get(); readTheme(); readSurface(); canvas.Repaint() })
	canvas.Draw(func(p *ui.Painter, _ ui.Rect) {
		t := ui.Untrack(readTheme)
		v := ui.Untrack(state.Get)
		material := ui.Untrack(readSurface)
		material.ShadowAlpha = v.motion.ShadowAlpha
		callout.Paint(p, t, v.placement.Side, v.frame, material)
	})
}

func paintSlidingHighlight(
	panel ui.Element,
	rows []ui.Element,
	items []Item,
	hi *ui.Signal[int],
	readTheme func() theme.Theme,
	targetRadiusFor func(theme.Theme) float32,
) {
	xA, yA, wA, hA := ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, ui.Animation{})
	alpha := ui.NewAnimated(0, ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})
	color := ui.AnimateColorTo(func() sty.Color {
		t := readTheme()
		if idx := hi.Get(); idx >= 0 && items[idx].Destructive {
			return t.Destructive.Alpha(.18)
		}
		if t.Dark {
			return sty.RGB(255, 255, 255).Alpha(.14)
		}
		return sty.RGB(0, 0, 0).Alpha(.08)
	}, motion.Color)
	started := false
	ui.Effect(func() {
		idx := hi.Get()
		if idx < 0 || idx >= len(rows) || items[idx].Disabled {
			alpha.Set(0)
			return
		}
		panel.Size().Get()
		rows[idx].Size().Get()
		pb, rb := panel.LayoutBounds(), rows[idx].LayoutBounds()
		if pb.W <= 0 || rb.W <= 0 {
			return
		}
		x, y := rb.X-pb.X, rb.Y-pb.Y
		if !started {
			xA.Jump(x)
			yA.Jump(y)
			wA.Jump(rb.W)
			hA.Jump(rb.H)
			started = true
		} else {
			ms := 150 + .35*min(callout.Abs(y-yA.Peek()), 180)
			spring := ui.Animation{Spring: ui.SpringOptions{Duration: time.Duration(ms) * time.Millisecond, Bounce: .14}}
			xA.Animate(x, spring)
			yA.Animate(y, spring)
			wA.Animate(rb.W, spring)
			hA.Animate(rb.H, spring)
		}
		alpha.Set(1)
	})
	ui.Effect(func() {
		xA.Get()
		yA.Get()
		wA.Get()
		hA.Get()
		alpha.Get()
		color.Get()
		readTheme()
		panel.Repaint()
	})
	panel.Draw(func(p *ui.Painter, r ui.Rect) {
		x, y, w, h := xA.Peek(), yA.Peek(), wA.Peek(), hA.Peek()
		show, col := alpha.Peek(), color.Peek()
		if show <= 0.004 || w <= 0 || h <= 0 {
			return
		}
		t := ui.Untrack(readTheme)
		panelRadii := corner.Uniform(targetRadiusFor(t))
		ownRadii := corner.Uniform(max(6, t.ControlRadius*0.85))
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
	readTheme func() theme.Theme,
	mt metrics,
	item Item,
	hasGutter bool,
) ui.Element {
	row := ui.ButtonBase().Style(sty.Width(sty.Fill), sty.Height(mt.itemH), sty.Padding(0, mt.padX), sty.Gap(mt.gap), sty.Align(sty.Center)).
		FocusRing(false).Style(sty.Cursor(sty.CursorPointer)).
		Label(item.Label)

	if item.Checked != nil {
		row.Role(ui.RoleMenuItemCheckBox).Checked(item.Checked)
	} else {
		row.Role(ui.RoleMenuItem)
	}
	if item.Disabled {
		row.Disabled(true)
	}

	row.Style(sty.TextColor(func() sty.Color {
		t := readTheme()
		if item.Destructive {
			return t.Destructive
		}
		if item.Disabled {
			return t.MutedText
		}
		return t.Foreground
	}))

	row.Children(func() {
		if hasGutter {
			ui.Box().Style(sty.Width(mt.gutter), sty.Height(mt.gutter), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				ui.Dynamic(func() {
					switch {
					case item.Checked != nil && item.Checked.Get():
						ui.Icon(checkIcon).Style(sty.Width(mt.icon-1), sty.Height(mt.icon-1))
					case item.LeadingIcon.IsSet() || item.Leading != nil:
						icon.Resolve(item.LeadingIcon, item.Leading).Mount(icon.MountOptions{Size: mt.icon, Within: row})
					}
				})
			})
		}
		ui.Text(item.Label).Style(sty.FontSize(mt.font), sty.FontWeight(500), sty.Grow(1), sty.SingleLine(true))
		if item.Shortcut != "" {
			ui.Text(item.Shortcut).Style(sty.FontSize(mt.font-2), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true))
		}
		if len(item.Children) > 0 {
			ui.Icon(chevronRightIcon).Style(sty.Width(mt.icon-1), sty.Height(mt.icon-1), sty.TextColor(func() sty.Color { return theme.Solid(readTheme().Foreground, 65) }))
		}
	})
	return row
}

func activateItem(item Item, open *ui.Signal[bool]) {
	if item.Disabled {
		return
	}
	if item.Checked != nil {
		item.Checked.Set(!item.Checked.Peek())
	}
	if item.OnSelect != nil {
		item.OnSelect()
	}
	open.Set(false)
}

func itemsHaveGutter(items []Item) bool {
	for _, it := range items {
		if it.Checked != nil || it.Leading != nil || it.LeadingIcon.IsSet() {
			return true
		}
	}
	return false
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

func newMorphContextMenu(c *ui.Context, target ui.Element, open *ui.Signal[bool], items []Item, cfg config) *ContextMenu {
	readTheme := cfg.policy.Track(c, face.FloatingSurface, cfg.hasCustomMat)
	mt := metricsFor(cfg.size, ui.Untrack(readTheme))
	hasGutter := itemsHaveGutter(items)

	popPlace := popup.BottomStart
	if cfg.popupMotion.Kind == popup.KindDrop {
		popPlace = popup.BottomCenter
	}
	popOpts := []popup.Option{
		popPlace,
		popup.Width(cfg.width),
		popup.Padding(mt.padY),
		popup.Radius(mt.radius),
	}
	if cfg.popupMotion.Kind != popup.KindIOS {
		popOpts = append(popOpts, popup.Gap(10))
	}
	popOpts = append(popOpts, cfg.popupMotion.PopupOption())
	if cfg.hasRadius {
		popOpts = append(popOpts, popup.Radius(cfg.radius))
	}
	if cfg.policy.Mode != nil {
		popOpts = append(popOpts, popup.Surface(cfg.policy.Mode))
	}
	if cfg.hasCustomMat {
		popOpts = append(popOpts, popup.LiquidWith(cfg.customMat))
	} else if cfg.skin != nil {
		popOpts = append(popOpts, popup.Skin(cfg.skin))
	} else {
		popOpts = append(popOpts, popup.Lens(true))
	}
	if cfg.tint.IsSet() {
		popOpts = append(popOpts, popup.Tint(cfg.tint))
	}
	if cfg.softwareLens {
		popOpts = append(popOpts, popup.SoftwareLens(true))
	}
	if cfg.onDismiss != nil {
		popOpts = append(popOpts, popup.OnDismiss(cfg.onDismiss))
	}

	pop := popup.NewAnchor(popup.Anchor{Element: target}, open, func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(2)).Role(ui.RoleMenu).Label(cfg.name).Children(func() {
			var lastGroup string
			for idx, item := range items {
				it := item
				if it.Divider && idx > 0 {
					ui.Box().Style(sty.Width(sty.Fill), sty.Margin(4, mt.padX), sty.Dynamic(func() sty.Attr {
						t := readTheme()
						return sty.Of(sty.Height(t.Hairline), sty.Background(theme.Solid(t.Foreground, 14)))
					})).AccessHidden(true)
				}
				if it.Group != "" && it.Group != lastGroup {
					lastGroup = it.Group
					ui.Text(it.Group).Style(sty.FontSize(max(mt.font-2.5, 10)), sty.FontWeight(600), sty.LetterSpacing(0.4), sty.TextColor(func() sty.Color { return theme.Solid(readTheme().Foreground, 46) }), sty.Padding(4, mt.padX, 2, mt.padX), sty.SingleLine(true)).
						Role(ui.RoleHeading).Level(2)
				}
				row := renderMenuItem(readTheme, mt, it, hasGutter)
				if !it.Disabled {
					hov := ui.NewSignal(false)
					row.OnHover(hov.Set).Style(sty.Radius(8), sty.Background(func() sty.Color {
						if hov.Get() {
							return readTheme().Hover
						}
						return sty.Transparent
					})).OnClick(func() {
						activateItem(it, open)
					})
				}
			}
		})
	}, popOpts...)

	return &ContextMenu{Element: pop.Element, pop: pop}
}
