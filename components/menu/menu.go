// Package menu draws Solid Glass's action menu — a glass trigger button that
// opens a popover pane of actions, checkable items, groups, dividers and
// shortcut hints — for mygo's native UI.
//
//	menu.New(c, "Actions", []menu.Item{
//		{Label: "Duplicate", Shortcut: "⌘D", OnSelect: app.duplicate},
//		{Label: "Show grid", Checked: &app.grid},
//		{Label: "Delete", Divider: true, Destructive: true, OnSelect: app.delete},
//	})
//
// Behaviour — pointer, arrow keys, Enter/Space, Escape, outside click and
// assistive technology's menu roles — comes from ui.MenuBase.
package menu

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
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
	Checked  *bool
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
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// Open optionally binds the popup's open state to an external boolean.
func Open(open *bool) Option {
	return optionFunc(func(cfg *config) { cfg.open = open })
}

// PopupWidth sets the minimum width of the menu popup in DIPs (196 by default).
func PopupWidth(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.popupWidth = dips })
}

// Solid draws the menu trigger and popup as the stylesheet does (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the menu on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the menu with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Face builds custom materials for the trigger and the popup.
type Face func(t theme.Theme) (trigger, popup ui.Material)

// LiquidWith draws the menu with caller-provided materials.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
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
	disabled   bool
	open       *bool
	popupWidth float32
	pill       bool
	skin       skin
	face       Face
}

// Menu is a built menu trigger element.
type Menu struct {
	ui.Element
	parts ui.MenuParts
}

// Open reports whether the menu popup is currently open.
func (m Menu) Open() bool { return m.parts.Open() }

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

type localState struct {
	open  bool
	shown bool
}

// New builds a glass action menu with a trigger showing label.
func New(c *ui.Context, label string, items []Item, opts ...Option) Menu {
	cfg := config{size: MD, popupWidth: 196}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	// Keep an internal open flag when the caller does not pass Open(&flag).
	openPtr := cfg.open
	var holder ui.Element
	if openPtr == nil {
		holder = ui.Box(c).Shrink(0)
		if st := ui.Local(holder, "gg:menu-open", func() localState { return localState{} }); st != nil {
			openPtr = &st.open
		} else {
			fallback := false
			openPtr = &fallback
		}
	}

	var m Menu
	build := func() {
		parts := ui.MenuBase(c, openPtr)
		el := parts.Trigger
		if !el.Valid() {
			m = Menu{Element: el, parts: parts}
			return
		}
		t := theme.Resolve(c)
		mt := metricsFor(cfg.size, t)
		if cfg.pill {
			mt.radius = mt.height / 2
			mt.padX += 4
		}
		trigMat, popMat := materials(t, cfg)

		el.Shrink(0).
			Height(mt.height).
			Padding(0, mt.padX).
			Gap(mt.gap).
			Radius(mt.radius).
			AlignItems(ui.Center).
			Justify(ui.Center).
			FocusRing(false).
			DimDisabled(false).
			Disabled(cfg.disabled).
			Cursor(ui.CursorPointer).
			TextColor(t.Foreground)
		accName := cfg.name
		if accName == "" {
			accName = label
		}
		if accName == "" {
			accName = "Menu"
		}
		el.Label(accName)

		on := el.AnimateTo("gg:menu-on", boolFloat(!cfg.disabled), motion.Color)
		if on < 1 {
			el.Opacity(0.5 + 0.5*on)
		}
		hovered := el.Hovered() && !cfg.disabled
		button, held := el.PressedButton()
		gs, gx, gy := glow.Apply(el, held && button == 0 && !cfg.disabled)

		if trigMat != nil {
			el.Material(trigMat)
			if gs > 0.004 {
				el.Draw(func(p *ui.Painter, r ui.Rect) {
					glow.Draw(p, r, mt.radius, r.X+gx, r.Y+gy, gs, t.Dark)
				})
			}
		} else {
			if t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			}
			fill := t.Control
			if hovered {
				fill = theme.Solid(t.Foreground, 12)
			}
			fill = el.AnimateColor("gg:menu-fill", fill, motion.Color)
			if t.ControlBlur <= 0 {
				fill = face.FlatFill(c, fill)
			}
			el.Border(t.Hairline, ui.Transparent).Shadow(0, 1, 2, 0, t.Contact)
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				face.Draw(p, r, mt.radius, t.Hairline, fill, t.Border, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, 1)
				if gs > 0.004 {
					glow.Draw(p, r, mt.radius, r.X+gx, r.Y+gy, gs, t.Dark)
				}
			})
		}

		el.Children(func() {
			if cfg.leading != nil {
				ui.Icon(c, cfg.leading).Size(mt.icon, mt.icon)
			}
			if label != "" {
				ui.Text(c, label).FontSize(mt.font).FontWeight(500).SingleLine()
			}
			turn := float32(0)
			if parts.Open() {
				turn = 180
			}
			angle := el.AnimateTo("gg:menu-chev", turn, motion.Toggle)
			ui.Icon(c, chevronIcon).Size(mt.icon-2, mt.icon-2).Rotate(angle).TextColor(t.MutedText)
		})

		st := ui.Local(el, "gg:menu-popstate", func() localState { return localState{} })
		if st != nil && !parts.Open() {
			st.shown = false
		}
		parts.Popup(func(panel ui.Element) {
			buildPopup(c, t, mt, cfg, panel, parts, items, openPtr, st, el, popMat)
		})

		if !cfg.disabled {
			follow.Apply(c, el, el, follow.Options{Max: 1.2, Deform: 0.035, NoGrow: trigMat != nil})
		}
		m = Menu{Element: el, parts: parts}
	}

	if holder.Valid() {
		holder.Children(build)
	} else {
		build()
	}
	return m
}

func buildPopup(c *ui.Context, t theme.Theme, mt metrics, cfg config, panel ui.Element, parts ui.MenuParts, items []Item, openPtr *bool, st *localState, trigger ui.Element, popMat ui.Material) {
	itemRadius := t.Radius * 0.6
	radius := t.ControlRadius
	if cfg.pill {
		itemRadius = mt.itemH / 2
		radius = itemRadius + 4
	}
	panel.MinWidth(cfg.popupWidth).Padding(4).Gap(2).Radius(radius).FocusRing(false).
		Shadow(0, 24, 60, -18, t.Shade).Shadow(0, 6, 16, -6, t.Lift)
	if popMat != nil {
		panel.Material(popMat)
	} else {
		face.ApplyPane(c, panel, t.Blur, t.Popover)
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, radius, 0, ui.Color{}, ui.Color{}, []face.Line{
				{Y: t.Hairline, C: t.Rim},
				{Y: -t.Hairline, C: t.PopoverUnder},
			}, 1)
			face.Ring(p, r, radius, t.Hairline, t.PopoverEdge)
		})
	}

	pop := float32(1)
	if st != nil {
		if !st.shown {
			st.shown = true
			trigger.Jump("gg:menu-pop", 0)
		}
		pop = trigger.AnimateTo("gg:menu-pop", 1, motion.Pop)
	}
	panel.Opacity(motion.Clamp01(pop)).
		Translate(0, -4*(1-pop)).
		Scale(0.95+0.05*pop, 0.95+0.05*pop).
		TransformOrigin(0.5, 0)

	hasIconCol := false
	for _, it := range items {
		if it.Leading != nil || it.Checked != nil {
			hasIconCol = true
			break
		}
	}

	pb := panel.LayoutBounds()
	panelRadii := corner.Uniform(radius)
	ownRadii := corner.Uniform(itemRadius)
	lastGroup := ""
	for i, it := range items {
		item := it
		if item.Divider && i > 0 {
			ui.Box(c).Height(t.Hairline).FillWidth().Background(t.Border).Margin(3, 8)
		}
		if item.Group != "" && item.Group != lastGroup {
			lastGroup = item.Group
			ui.Text(c, item.Group).FontSize(11).FontWeight(600).
				TextColor(theme.Solid(t.Foreground, 55)).
				Padding(4, 10, 2, 10).SingleLine().Role(ui.RoleHeading).Level(2)
		}

		var row ui.Element
		if item.Checked != nil {
			row = parts.CheckItem(*item.Checked)
		} else {
			row = parts.Item()
		}
		rowRadii := ownRadii
		if rb := row.LayoutBounds(); pb.W > 0 && pb.H > 0 && rb.W > 0 && rb.H > 0 {
			inner := ui.Rect{X: rb.X - pb.X, Y: rb.Y - pb.Y, W: rb.W, H: rb.H}
			rowRadii = corner.ConcentricRadii(inner, pb.W, pb.H, panelRadii, ownRadii)
		}
		row.Height(mt.itemH).Padding(0, 10).Gap(8).Radius(rowRadii[:]...).
			AlignItems(ui.Center).Justify(ui.Start).
			FocusRing(false).Cursor(ui.CursorPointer)
		if item.Label != "" {
			row.Label(item.Label)
		}
		if item.Disabled {
			row.Disabled(true).DimDisabled(false).Opacity(0.5)
		}

		textColor := t.Foreground
		if item.Destructive {
			textColor = t.Destructive
		}
		hi := row.AnimateTo("gg:menu-hi", motion.Bool(row.Highlighted() && !item.Disabled), motion.Color)
		if hi > 0.01 {
			bg := t.Hover.Alpha(hi)
			if item.Destructive {
				bg = theme.Solid(t.Destructive, 12).Alpha(hi)
			}
			rr := rowRadii
			row.Draw(func(p *ui.Painter, r ui.Rect) {
				corner.Fill(p, r, rr, bg)
			})
		}
		row.TextColor(textColor)

		row.Children(func() {
			if hasIconCol {
				slot := ui.Box(c).Size(mt.icon, mt.icon).Shrink(0).AlignItems(ui.Center).Justify(ui.Center)
				if item.Checked != nil && *item.Checked {
					slot.Children(func() { ui.Icon(c, checkIcon).Size(mt.icon-2, mt.icon-2) })
				} else if item.Leading != nil {
					slot.Children(func() { ui.Icon(c, item.Leading).Size(mt.icon, mt.icon) })
				}
			}
			ui.Text(c, item.Label).FontSize(mt.font - 0.5).FontWeight(500).Grow(1).SingleLine()
			if item.Shortcut != "" {
				ui.Text(c, item.Shortcut).FontSize(11.5).TextColor(t.MutedText).SingleLine()
			}
		})

		if row.Clicked() && !item.Disabled {
			if item.Checked != nil {
				*item.Checked = !*item.Checked
			}
			if item.OnSelect != nil {
				item.OnSelect()
			}
			if openPtr != nil {
				*openPtr = false
			}
		}
	}
}

func materials(t theme.Theme, cfg config) (trigger, popup ui.Material) {
	switch cfg.skin {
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

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
