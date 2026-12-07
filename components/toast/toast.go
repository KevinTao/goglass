// Package toast draws Solid Glass's toast notifications — floating glass
// banners for transient status, success, warning or error feedback — for
// mygo's native UI.
//
// Use a Stack with Show to render a live, auto-dismissing overlay stack:
//
//	var toasts toast.Stack
//	toasts.Success("Deployed", "v1.4.2 is now live.")
//	toast.Show(c, &toasts, toast.BottomRight)
//
// Or build an inline toast banner directly with New:
//
//	toast.New(c, "Saved", toast.Description("Changes synced."), toast.Success)
package toast

import (
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Variant selects a toast's semantic accent and icon.
type Variant int

const (
	Default Variant = iota
	Info
	Success
	Warning
	Destructive
)

// Variants lists every toast variant.
var Variants = []Variant{Default, Info, Success, Warning, Destructive}

func (v Variant) String() string {
	switch v {
	case Default:
		return "default"
	case Info:
		return "info"
	case Success:
		return "success"
	case Warning:
		return "warning"
	case Destructive:
		return "destructive"
	}
	return "variant(" + strconv.Itoa(int(v)) + ")"
}

func (v Variant) apply(cfg *config) { cfg.variant = v }

// Position selects where Show anchors the toast stack over the window.
type Position int

const (
	BottomRight Position = iota
	TopRight
	BottomCenter
	TopCenter
)

func (p Position) apply(cfg *config) { cfg.position = p }

// Item is one notification in a Stack.
type Item struct {
	ID          int
	Title       string
	Description string
	Variant     Variant
	ActionLabel string
	OnAction    func()
	// Duration is how long the toast stays visible before auto-dismissing.
	// Zero defaults to 4 seconds; a negative duration stays until dismissed.
	Duration  time.Duration
	createdAt time.Time
}

// Stack holds active toast notifications for Show.
type Stack struct {
	items  []Item
	nextID int
}

// Push adds item to the stack and returns its assigned ID.
func (s *Stack) Push(item Item) int {
	s.nextID++
	item.ID = s.nextID
	if item.Duration == 0 {
		item.Duration = 4 * time.Second
	}
	s.items = append(s.items, item)
	return item.ID
}

// Info pushes an informational toast.
func (s *Stack) Info(title, description string) int {
	return s.Push(Item{Title: title, Description: description, Variant: Info})
}

// Success pushes a success toast.
func (s *Stack) Success(title, description string) int {
	return s.Push(Item{Title: title, Description: description, Variant: Success})
}

// Warning pushes a warning toast.
func (s *Stack) Warning(title, description string) int {
	return s.Push(Item{Title: title, Description: description, Variant: Warning})
}

// Error pushes a destructive/error toast.
func (s *Stack) Error(title, description string) int {
	return s.Push(Item{Title: title, Description: description, Variant: Destructive})
}

// Dismiss removes the toast with the given ID.
func (s *Stack) Dismiss(id int) {
	for i := range s.items {
		if s.items[i].ID == id {
			s.items = slices.Delete(s.items, i, i+1)
			if len(s.items) == 0 {
				s.Clear()
			}
			return
		}
	}
}

// Clear removes all toasts from the stack.
func (s *Stack) Clear() { s.items = nil }

// Len returns the number of active toasts.
func (s *Stack) Len() int { return len(s.items) }

// Option configures a toast or toast stack before building.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Description sets the muted line below the toast's title (for New).
func Description(text string) Option {
	return optionFunc(func(cfg *config) { cfg.description = text })
}

// Action adds an inline action button to the toast (for New).
func Action(label string, fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.actionLabel, cfg.onAction = label, fn })
}

// OnDismiss shows a close button and runs fn when clicked (for New).
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Width sets the toast width in DIPs (320 by default).
func Width(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.width = dips })
}

// Solid draws toasts as the stylesheet's popover pane (default).
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws toasts on mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws toasts with goglass's Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith draws toasts with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = m
	})
}

// Pill rounds the toast banner into a floating capsule (radius = height / 2)
// with centered alignment and wider horizontal padding.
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
	variant     Variant
	position    Position
	description string
	actionLabel string
	onAction    func()
	onDismiss   func()
	width       float32
	pill        bool
	skin        skin
	face        ui.Material
}

// Toast is a built inline toast element.
type Toast struct{ ui.Element }

var (
	infoIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>`))
	successIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>`))
	warnIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg>`))
	errorIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/></svg>`))
	closeIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)

// New builds a single inline glass toast notification.
func New(c *ui.Context, title string, opts ...Option) Toast {
	cfg := config{variant: Default, width: 320}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	return Toast{Element: buildBanner(c, title, cfg)}
}

// Show renders all active notifications in stack inside a window overlay,
// pruning expired toasts automatically.
func Show(c *ui.Context, stack *Stack, opts ...Option) {
	if stack == nil || len(stack.items) == 0 {
		return
	}
	cfg := config{position: BottomRight, width: 320}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	now := c.Now()
	var soonest time.Duration
	kept := stack.items[:0]
	for _, item := range stack.items {
		if item.createdAt.IsZero() {
			item.createdAt = now
		}
		if item.Duration > 0 {
			rem := item.createdAt.Add(item.Duration).Sub(now)
			if rem <= 0 {
				continue
			}
			if soonest == 0 || rem < soonest {
				soonest = rem
			}
		}
		kept = append(kept, item)
	}
	if len(kept) == 0 {
		stack.Clear()
		return
	}
	clear(stack.items[len(kept):])
	stack.items = kept
	if soonest > 0 {
		c.After(soonest)
	}

	ui.Overlay(c, func() {
		col := ui.Column(c).Absolute().Gap(10).Padding(20)
		switch cfg.position {
		case TopRight:
			col.Top(0).Right(0).AlignItems(ui.End)
		case BottomCenter:
			col.Bottom(0).Left(0).Right(0).AlignItems(ui.Center)
		case TopCenter:
			col.Top(0).Left(0).Right(0).AlignItems(ui.Center)
		default: // BottomRight
			col.Bottom(0).Right(0).AlignItems(ui.End)
		}
		col.Children(func() {
			// Copy slice in case dismiss mutates stack during build.
			snapshot := append([]Item(nil), stack.items...)
			for _, item := range snapshot {
				it := item
				itemCfg := cfg
				itemCfg.variant = it.Variant
				itemCfg.description = it.Description
				itemCfg.actionLabel = it.ActionLabel
				itemCfg.onAction = it.OnAction
				itemCfg.onDismiss = func() { stack.Dismiss(it.ID) }
				el := buildBanner(c.Key(it.ID), it.Title, itemCfg)
				if el.Valid() {
					enter := motion.Enter(el, "gg:toast-in", motion.Slide)
					dy := (1 - enter) * 18
					if cfg.position == TopRight || cfg.position == TopCenter {
						dy = -dy
					}
					el.Opacity(motion.Clamp01(enter)).Translate(0, dy).Scale(0.96+0.04*enter, 0.96+0.04*enter)
				}
			}
		})
	})
}

func buildBanner(c *ui.Context, title string, cfg config) ui.Element {
	t := theme.Resolve(c)
	radius := t.Radius
	padV, padH := float32(12), float32(14)
	align := ui.Start
	if cfg.pill {
		radius = 999
		padV, padH = 10, 18
		align = ui.Center
	}
	role := ui.RoleStatus
	if cfg.variant == Destructive || cfg.variant == Warning {
		role = ui.RoleAlert
	}

	el := ui.Row(c).Width(cfg.width).Padding(padV, padH).Gap(10).Radius(radius).
		AlignItems(align).Role(role).TextColor(t.Foreground).
		Shadow(0, 14, 36, -12, t.Shade).Shadow(0, 4, 12, -4, t.Lift)
	if !el.Valid() {
		return el
	}
	if title != "" {
		el.Label(title)
	}

	accent, icon := variantStyle(t, cfg.variant)
	mat := materialFor(cfg, accent)
	if mat != nil {
		el.Material(mat)
	} else {
		face.ApplyPane(c, el, t.Blur, t.Popover)
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			edge := t.PopoverEdge
			if accent.A > 0 {
				edge = theme.Mix(accent, t.PopoverEdge, 35)
			}
			drawRadius := radius
			if cfg.pill {
				drawRadius = min(r.W, r.H) / 2
			}
			face.Draw(p, r, drawRadius, 0, ui.Color{}, ui.Color{}, []face.Line{
				{Y: t.Hairline, C: t.Rim},
				{Y: -t.Hairline, C: t.PopoverUnder},
			}, 1)
			face.Ring(p, r, drawRadius, t.Hairline, edge)
		})
	}

	el.Children(func() {
		if icon != nil {
			ui.Box(c).Margin(1, 0, 0, 0).Shrink(0).Children(func() {
				ui.Icon(c, icon).Size(16, 16).TextColor(accent)
			})
		}
		ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
			if title != "" {
				ui.Text(c, title).FontSize(13.5).FontWeight(600).LineHeight(1.3).TextColor(t.Foreground)
			}
			if cfg.description != "" {
				ui.Text(c, cfg.description).FontSize(12.5).LineHeight(1.35).TextColor(t.MutedText)
			}
		})
		if cfg.actionLabel != "" {
			btnRadius := float32(6)
			if cfg.pill {
				btnRadius = 12
			}
			btn := ui.ButtonBase(c).Height(24).Padding(0, 8).Radius(btnRadius).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
				TextColor(t.Foreground).FocusRing(false).Label(cfg.actionLabel)
			hov := btn.AnimateTo("gg:toast-act-hov", motion.Bool(btn.Hovered()), motion.Color)
			sc := motion.PressScale(btn, "gg:toast-act-press", btn.Pressed(), 0.95)
			btn.Background(t.Secondary.MixOklab(t.Hover, hov))
			if sc != 1 {
				btn.Scale(sc, sc)
			}
			btn.Children(func() {
				ui.Text(c, cfg.actionLabel).FontSize(12).FontWeight(500).SingleLine()
			})
			if btn.Clicked() && cfg.onAction != nil {
				cfg.onAction()
			}
		}
		if cfg.onDismiss != nil {
			btn := ui.ButtonBase(c).Size(20, 20).Shrink(0).Radius(999).
				AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).
				FocusRing(false).Label("Dismiss")
			hov := btn.AnimateTo("gg:toast-cls-hov", motion.Bool(btn.Hovered()), motion.Color)
			sc := motion.PressScale(btn, "gg:toast-cls-press", btn.Pressed(), 0.88)
			btn.TextColor(t.MutedText.MixOklab(t.Foreground, hov))
			if hov > 0.01 {
				btn.Background(t.Hover.Alpha(hov))
			}
			if sc != 1 {
				btn.Scale(sc, sc)
			}
			btn.Children(func() {
				ui.Icon(c, closeIcon).Size(12, 12)
			})
			if btn.Clicked() {
				cfg.onDismiss()
			}
		}
	})
	return el
}

func variantStyle(t theme.Theme, v Variant) (ui.Color, *ui.SVG) {
	switch v {
	case Info:
		return t.Progress, infoIcon
	case Success:
		if t.Dark {
			return ui.Oklch(0.72, 0.16, 150), successIcon
		}
		return ui.Oklch(0.55, 0.16, 150), successIcon
	case Warning:
		if t.Dark {
			return ui.Oklch(0.78, 0.15, 78), warnIcon
		}
		return ui.Oklch(0.62, 0.16, 75), warnIcon
	case Destructive:
		return t.Destructive, errorIcon
	default:
		return ui.Color{}, nil
	}
}

func materialFor(cfg config, accent ui.Color) ui.Material {
	var tint ui.Color
	if accent.A > 0 {
		tint = accent.Alpha(0.10)
	}
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Tint: tint}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Tint: tint, Refraction: 32, Bezel: 16, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
