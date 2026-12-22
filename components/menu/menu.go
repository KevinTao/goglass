// Package menu draws Solid Glass's action menu — a glass trigger button that
// opens a popover pane of actions, checkable items, groups, dividers and
// shortcut hints — for mygo's native UI.
//
//	menu.New("Actions", []menu.Item{
//		{Label: "Duplicate", Shortcut: "⌘D", OnSelect: app.duplicate},
//		{Label: "Show grid", Checked: app.grid},
//		{Label: "Delete", Divider: true, Destructive: true, OnSelect: app.delete},
//	})
//
// Behaviour — pointer, arrow keys, Enter/Space, Escape, outside click and
// assistive technology's menu roles — comes from ui.MenuBase.
package menu

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects the menu trigger and item dimensions.
type Size int

const (
	SM Size = iota
	MD
	LG
)

// Sizes lists the sizes of a menu.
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

// Item is one entry inside a menu popup.
type Item struct {
	Label       string
	Shortcut    string
	Leading     *ui.SVG
	Group       string
	Divider     bool
	Destructive bool
	Disabled    bool
	// Checked makes this item a checkable menu item bound to *Checked.
	Checked  *ui.Signal[bool]
	OnSelect func()
}

// Option configures a menu before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Leading sets an icon before the trigger's label.
func Leading(icon *ui.SVG) Option {
	return optionFunc(func(cfg *config) { cfg.leading = icon })
}

// Name sets the accessible name of the trigger (defaults to label or "Menu").
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Disabled disables the menu trigger.
// Disabled disables the menu trigger at half opacity. Supports reactive
// ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// Open optionally binds the popup's open state to an external boolean.
func Open(open *ui.Signal[bool]) Option {
	return optionFunc(func(cfg *config) { cfg.open = open })
}

// PopupWidth sets the minimum width of the menu popup in DIPs (196 by default).
func PopupWidth(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.popupWidth = dips })
}

// Solid draws the menu trigger and popup as the stylesheet does (default).
// Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the menu on mygo's glass plugin. Supports reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the menu with goglass's Liquid Glass. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the menu's surface material family (Solid, Liquid, or Lens) and
// updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Face builds custom materials for the trigger and the popup.
type Face func(t theme.Theme) (trigger, popup ui.Material)

// LiquidWith draws the menu with caller-provided materials.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// Pill rounds the menu trigger and popup rows into capsules (radius = height / 2)
// with concentric popup panel corners and extra horizontal padding.
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	size       Size
	leading    *ui.SVG
	name       string
	disabled   func() bool
	open       *ui.Signal[bool]
	popupWidth float32
	pill       bool
	skin       skin
	skinFunc   func() theme.Skin
	face       Face
}

func (cfg config) resolveSkin() skin {
	if cfg.skin == skinCustom {
		return skinCustom
	}
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
		case theme.SkinLiquid:
			return skinLiquid
		case theme.SkinLens:
			return skinLens
		default:
			return skinSolid
		}
	}
	return cfg.skin
}

func (cfg config) isDisabled() bool { return cfg.disabled != nil && cfg.disabled() }

// Menu is a built menu trigger element.
type Menu struct {
	ui.Element
	open *ui.Signal[bool]
}

// Open reports whether the menu popup is currently open.
func (m Menu) Open() bool { return m.open != nil && m.open.Get() }

type metrics struct {
	height, padX, gap, font, icon, itemH, radius float32
}

func metricsFor(s Size, t theme.Theme) metrics {
	switch s {
	case SM:
		return metrics{height: 28, padX: 9, gap: 5, font: 12.8, icon: 14, itemH: 28, radius: t.ControlRadius * 0.75}
	case LG:
		return metrics{height: 36, padX: 12, gap: 7, font: 14, icon: 16, itemH: 34, radius: t.ControlRadius}
	default:
		return metrics{height: 32, padX: 10, gap: 6, font: 14, icon: 15, itemH: 30, radius: t.ControlRadius}
	}
}

var (
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	checkIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
)

// New builds a glass action menu with a trigger showing label. label accepts a
// static string or reactive ui.StringValue.
func New[V ui.StringValue](label V, items []Item, opts ...Option) Menu {
	labelFn := values.String(label)
	c := ui.Current()

	cfg := config{size: MD, popupWidth: 196}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := theme.Track(c)
	openPtr := cfg.open
	if openPtr == nil {
		openPtr = ui.NewSignal(false)
	}
	parts := ui.MenuBase(openPtr)
	el := parts.Trigger
	if !el.Valid() {
		return Menu{Element: el, open: openPtr}
	}
	radiusFor := func(t theme.Theme) float32 {
		mt := metricsFor(cfg.size, t)
		if cfg.pill {
			return mt.height / 2
		}
		return mt.radius
	}
	mt := metricsFor(cfg.size, ui.Untrack(readTheme))
	if cfg.pill {
		mt.radius = mt.height / 2
		mt.padX += 4
	}
	trigMat, popMat := materials(ui.Untrack(readTheme), cfg)

	el.Style(sty.Shrink(0), sty.Height(mt.height), sty.Padding(0, mt.padX), sty.Gap(mt.gap), sty.Radius(func() float32 { return radiusFor(readTheme()) }), sty.Align(sty.Center), sty.Justify(sty.Center)).
		FocusRing(false).
		DimDisabled(false).
		Disabled(cfg.isDisabled).Style(sty.Cursor(sty.CursorPointer), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	accName := func() string {
		if cfg.name != "" {
			return cfg.name
		}
		if s := labelFn(); s != "" {
			return s
		}
		return "Menu"
	}
	el.Label(accName)

	el.Style(sty.Opacity(func() float32 {
		if cfg.isDisabled() {
			return .5
		}
		return 1
	}))
	hovered := ui.NewSignal(false)
	el.OnHover(hovered.Set)
	// MenuBase takes the trigger press to open its menu immediately.
	// A surface inside the trigger keeps pointer capture through release,
	// so both the follow and the light see the end of a drag.
	var surface ui.Element
	el.Children(func() {
		surface = ui.Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Right(0), sty.Bottom(0)).
			Label(accName).AccessHidden(true).Disabled(cfg.isDisabled).OnClick(func() {
			el.Focus()
			openPtr.Set(!openPtr.Peek())
		})
	})
	light := glow.Track(surface)
	hasTrigMat := ui.NewSignal(trigMat != nil)
	if cfg.skin == skinCustom || cfg.skinFunc != nil {
		var prevTrig ui.Material
		type skinTheme struct {
			t theme.Theme
			s skin
		}
		ui.Watch(func() skinTheme {
			return skinTheme{t: readTheme(), s: cfg.resolveSkin()}
		}, func(next, _ skinTheme) {
			trig, _ := materials(next.t, cfg)
			trig = liquid.PreserveInteraction(trig, prevTrig)
			prevTrig = trig
			if trig != nil {
				el.Material(trig)
			} else if next.t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: next.t.ControlBlur})
			} else {
				el.Material(nil)
			}
			hasTrigMat.Set(trig != nil)
			el.Repaint()
		})
	} else if trigMat != nil {
		el.Material(trigMat)
		ui.Effect(func() { readTheme(); el.Repaint() })
	} else {
		ui.Effect(func() {
			t := readTheme()
			if t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			} else {
				el.Material(nil)
			}
		})
	}
	if trigMat == nil || cfg.skin == skinCustom || cfg.skinFunc != nil {
		color := ui.AnimateColorTo(func() sty.Color {
			t := readTheme()
			fill := t.Control
			if hovered.Get() && !cfg.isDisabled() {
				fill = theme.Solid(t.Foreground, 12)
			}
			return fill
		}, motion.Color)
		ui.Effect(func() { readTheme(); color.Get(); el.Repaint() })
		el.Style(sty.Dynamic(func() sty.Attr {
			if hasTrigMat.Get() {
				return sty.Of(sty.BorderWidth(0), sty.BorderColor(sty.Transparent), sty.Shadow(sty.BoxShadow{}))
			}
			t := readTheme()
			return sty.Of(sty.BorderWidth(t.Hairline), sty.BorderColor(sty.Transparent), sty.Shadow(sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact}))
		}))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			rad := radiusFor(t)
			gs, gx, gy := light()
			if hasTrigMat.Peek() {
				glow.Draw(p, r, rad, r.X+gx, r.Y+gy, gs, t.Dark)
				return
			}
			fill := color.Peek()
			if t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
				bg := p.Theme().Background
				bg.A = 255
				fill = fill.Over(bg)
			}
			face.Draw(p, r, rad, t.Hairline, fill, t.Border, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, 1)
			if gs > 0.004 {
				glow.Draw(p, r, rad, r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
	} else {
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			rad := radiusFor(t)
			gs, gx, gy := light()
			glow.Draw(p, r, rad, r.X+gx, r.Y+gy, gs, t.Dark)
		})
	}

	el.Children(func() {
		if cfg.leading != nil {
			ui.Icon(cfg.leading).Style(sty.Width(mt.icon), sty.Height(mt.icon))
		}
		ui.Show(func() bool { return labelFn() != "" }, func() {
			ui.Text(labelFn).Style(sty.FontSize(mt.font), sty.FontWeight(500), sty.SingleLine(true))
		})
		angle := ui.AnimateTo(func() float32 { return motion.Bool(openPtr.Get()) * 180 }, motion.Toggle)
		ui.Icon(chevronIcon).Style(sty.Width(mt.icon-2), sty.Height(mt.icon-2), sty.Rotate(angle.Get), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
	})

	parts.Popup(func(panel ui.Element) {
		buildPopup(readTheme, mt, cfg, panel, parts, items, popMat)
	})

	if !ui.Untrack(cfg.isDisabled) {
		follow.Apply(c, el, surface, follow.Options{Max: 1.2, Deform: 0.035, NoGrowFunc: hasTrigMat.Peek})
	}
	return Menu{Element: el, open: openPtr}
}
func buildPopup(readTheme func() theme.Theme, mt metrics, cfg config, panel ui.Element, parts *ui.MenuParts, items []Item, popMat ui.Material) {
	itemRadiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return mt.itemH / 2
		}
		return t.Radius * 0.6
	}
	panelRadiusFor := func(t theme.Theme) float32 {
		if cfg.pill {
			return mt.itemH/2 + 4
		}
		return t.ControlRadius
	}
	panel.Style(sty.MinWidth(cfg.popupWidth), sty.Padding(4), sty.Gap(2), sty.Radius(func() float32 { return panelRadiusFor(readTheme()) })).FocusRing(false).Style(sty.Dynamic(func() sty.Attr {
		t := readTheme()
		return sty.Shadow(sty.BoxShadow{X: 0, Y: 24, Blur: 60, Spread: -18, Color: t.Shade}, sty.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: -6, Color: t.Lift})
	}))
	hasPopMat := ui.NewSignal(popMat != nil)
	if cfg.skin == skinCustom {
		ui.Watch(readTheme, func(t, _ theme.Theme) {
			_, pop := materials(t, cfg)
			if pop != nil {
				panel.Material(pop)
			} else {
				face.ApplyThemedPaneFrom(panel, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Popover })
			}
			hasPopMat.Set(pop != nil)
			panel.Repaint()
		})
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			if hasPopMat.Peek() {
				return
			}
			t := ui.Untrack(readTheme)
			rad := panelRadiusFor(t)
			face.Draw(p, r, rad, 0, sty.Color{}, sty.Color{}, []face.Line{
				{Y: t.Hairline, C: t.Rim},
				{Y: -t.Hairline, C: t.PopoverUnder},
			}, 1)
			face.Ring(p, r, rad, t.Hairline, t.PopoverEdge)
		})
	} else if popMat != nil {
		panel.Material(popMat)
	} else {
		face.ApplyThemedPaneFrom(panel, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Popover })
		ui.Effect(func() { readTheme(); panel.Repaint() })
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			rad := panelRadiusFor(t)
			face.Draw(p, r, rad, 0, sty.Color{}, sty.Color{}, []face.Line{
				{Y: t.Hairline, C: t.Rim},
				{Y: -t.Hairline, C: t.PopoverUnder},
			}, 1)
			face.Ring(p, r, rad, t.Hairline, t.PopoverEdge)
		})
	}

	enter := motion.Enter(panel, motion.Pop)
	panel.Style(sty.Dynamic(func() sty.Attr {
		v := enter.Get()
		return sty.Of(sty.Opacity(motion.Clamp01(v)), sty.Translate(0, -4*(1-v)), sty.Scale(.95+.05*v), sty.Origin(.5, 0))
	}))
	hasIconCol := false
	for _, it := range items {
		if it.Leading != nil || it.Checked != nil {
			hasIconCol = true
			break
		}
	}

	lastGroup := ""
	for i, it := range items {
		item := it
		if item.Divider && i > 0 {
			ui.Box().Style(sty.Width(sty.Fill), sty.Margin(3, 8), sty.Dynamic(func() sty.Attr {
				t := readTheme()
				return sty.Of(sty.Height(t.Hairline), sty.Background(t.Border))
			}))
		}
		if item.Group != "" && item.Group != lastGroup {
			lastGroup = item.Group
			ui.Text(item.Group).Style(sty.FontSize(11), sty.FontWeight(600), sty.TextColor(func() sty.Color { return theme.Solid(readTheme().Foreground, 55) }), sty.Padding(4, 10, 2, 10), sty.SingleLine(true)).Role(ui.RoleHeading).Level(2)
		}

		var row ui.Element
		if item.Checked != nil {
			row = parts.CheckItem(item.Checked)
		} else {
			row = parts.Item()
		}
		row.Style(sty.Height(mt.itemH), sty.Padding(0, 10), sty.Gap(8), sty.Radius(func() float32 { return itemRadiusFor(readTheme()) }), sty.Align(sty.Center), sty.Justify(sty.Start)).
			FocusRing(false).Style(sty.Cursor(sty.CursorPointer))
		if item.Label != "" {
			row.Label(item.Label)
		}
		if item.Disabled {
			row.Disabled(true).DimDisabled(false).Style(sty.Opacity(0.5))
		}

		hi := ui.AnimateTo(func() float32 { return motion.Bool(row.Focused() && !item.Disabled) }, motion.Color)
		ui.Effect(func() { readTheme(); hi.Get(); row.Repaint() })
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			if hi.Peek() <= .01 {
				return
			}
			t := ui.Untrack(readTheme)
			bg := t.Hover
			if item.Destructive {
				bg = theme.Solid(t.Destructive, 12)
			}
			pb, rb := panel.LayoutBounds(), row.LayoutBounds()
			inner := ui.Rect{X: rb.X - pb.X, Y: rb.Y - pb.Y, W: rb.W, H: rb.H}
			rr := corner.ConcentricRadii(inner, pb.W, pb.H, corner.Uniform(panelRadiusFor(t)), corner.Uniform(itemRadiusFor(t)))
			corner.Fill(p, r, rr, bg.Alpha(hi.Peek()))
		})
		row.Style(sty.TextColor(func() sty.Color {
			t := readTheme()
			if item.Destructive {
				return t.Destructive
			}
			return t.Foreground
		}))

		row.Children(func() {
			if hasIconCol {
				slot := ui.Box().Style(sty.Width(mt.icon), sty.Height(mt.icon), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center))
				slot.Children(func() {
					ui.Dynamic(func() {
						if item.Checked != nil && item.Checked.Get() {
							ui.Icon(checkIcon).Style(sty.Width(mt.icon-2), sty.Height(mt.icon-2))
						} else if item.Leading != nil {
							ui.Icon(item.Leading).Style(sty.Width(mt.icon), sty.Height(mt.icon))
						}
					})
				})
			}
			ui.Text(item.Label).Style(sty.FontSize(mt.font-0.5), sty.FontWeight(500), sty.Grow(1), sty.SingleLine(true))
			if item.Shortcut != "" {
				ui.Text(item.Shortcut).Style(sty.FontSize(11.5), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true))
			}
		})

		if item.OnSelect != nil {
			row.OnClick(item.OnSelect)
		}
	}
}
func materials(t theme.Theme, cfg config) (trigger, popup ui.Material) {
	switch cfg.resolveSkin() {
	case skinLiquid:
		return glass.Glass{Interactive: true}, glass.Glass{}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Refraction: 24, Bezel: 14, Specular: true, Interactive: true,
		}, liquid.Material{
			Style: liquid.Regular, Refraction: 32, Bezel: 16, BezelProfile: liquid.BezelSoft, Specular: true,
		}.Enhanced()
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t)
		}
	}
	return nil, nil
}
