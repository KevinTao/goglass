// Package toast draws Solid Glass's toast notifications — floating glass
// banners for transient status, success, warning or error feedback — for
// mygo's native UI.
//
// Use a Stack with Show to render a live, auto-dismissing overlay stack:
//
//	var toasts toast.Stack
//	toasts.Success("Deployed", "v1.4.2 is now live.")
//	toast.Show(&toasts, toast.BottomRight)
//
// Or build an inline toast banner directly with New:
//
//	toast.New("Saved", toast.Description("Changes synced."), toast.Success)
package toast

import (
	"slices"
	"strconv"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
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
	Duration time.Duration
}

// Stack holds active toast notifications for Show.
type Stack struct {
	// Stable pointers keep callback-bearing rows and their timers alive across pushes.
	items    []*Item
	nextID   int
	revision *ui.Signal[int]
}

// Push adds item to the stack and returns its assigned ID.
func (s *Stack) Push(item Item) int {
	s.nextID++
	item.ID = s.nextID
	if item.Duration == 0 {
		item.Duration = 4 * time.Second
	}
	s.items = append(s.items, &item)
	s.changed()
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
				s.items = nil
			}
			s.changed()
			return
		}
	}
}

// Clear removes all toasts from the stack.
func (s *Stack) Clear() { s.items = nil; s.changed() }
func (s *Stack) changed() {
	if s.revision != nil {
		s.revision.Update(func(x int) int { return x + 1 })
	}
}

// Len returns the number of active toasts.
func (s *Stack) Len() int { return len(s.items) }

// Option configures a toast or toast stack before building.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Description sets the muted line below the toast's title (for New).
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Description[V ui.StringValue](text V) Option {
	fn := values.String(text)
	return optionFunc(func(cfg *config) { cfg.description = fn })
}

// Action adds an inline action button to the toast (for New).
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Action[V ui.StringValue](label V, fn func()) Option {
	lbl := values.String(label)
	return optionFunc(func(cfg *config) { cfg.actionLabel, cfg.onAction = lbl, fn })
}

// OnDismiss shows a close button and runs fn when clicked (for New).
func OnDismiss(fn func()) Option {
	return optionFunc(func(cfg *config) { cfg.onDismiss = fn })
}

// Width sets the toast width in DIPs (320 by default).
// Accepts a static float32, *ui.Signal[float32], *ui.Memo[float32], or func() float32.
func Width[V values.Float32Value](dips V) Option {
	fn := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.width = fn })
}

// Skin selects the toast surface skin (Solid, Liquid, or Lens) and updates in
// place without rebuilding the toast when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws toasts as the stylesheet's popover pane (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws toasts on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws toasts with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws toasts with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFn = nil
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

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

type config struct {
	policy      face.SurfacePolicy
	variant     Variant
	position    Position
	description func() string
	actionLabel func() string
	onAction    func()
	onDismiss   func()
	width       func() float32
	pill        bool
	skin        skin
	skinFn      func() theme.Skin
	face        ui.Material
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
	if cfg.face != nil {
		return skinCustom
	}
	if cfg.skinFn != nil {
		switch cfg.skinFn() {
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
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string for title.
func New[V ui.StringValue](title V, opts ...Option) Toast {
	c := ui.Current()
	titleFn := values.String(title)

	cfg := config{variant: Default, width: func() float32 { return 320 }}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	return Toast{Element: buildBanner(readTheme, titleFn, cfg)}
}

// Show renders all active notifications in stack inside a window overlay,
// pruning expired toasts automatically.
func Show(stack *Stack, opts ...Option) {
	c := ui.Current()

	if stack == nil {
		return
	}
	cfg := config{position: BottomRight, width: func() float32 { return 320 }}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	if stack.revision == nil {
		stack.revision = ui.NewSignal(0)
	}
	readTheme := cfg.policy.Track(c, face.FloatingSurface, cfg.skin == skinCustom)
	ui.Overlay(func() {
		col := ui.Column().Style(sty.Position(sty.Absolute), sty.Gap(10), sty.Padding(20))
		switch cfg.position {
		case TopRight:
			col.Style(sty.Top(0), sty.Right(0), sty.Align(sty.End))
		case BottomCenter:
			col.Style(sty.Bottom(0), sty.Left(0), sty.Right(0), sty.Align(sty.Center))
		case TopCenter:
			col.Style(sty.Top(0), sty.Left(0), sty.Right(0), sty.Align(sty.Center))
		default: // BottomRight
			col.Style(sty.Bottom(0), sty.Right(0), sty.Align(sty.End))
		}
		col.Children(func() {
			ui.For(func() []*Item {
				stack.revision.Get()
				return slices.Clone(stack.items)
			}, func(it *Item) int { return it.ID }, func(it *Item) {
				if it.Duration > 0 {
					ui.OnCleanup(c.After(it.Duration, func() { stack.Dismiss(it.ID) }))
				}
				itemCfg := cfg
				itemCfg.variant = it.Variant
				if it.Description != "" {
					desc := it.Description
					itemCfg.description = func() string { return desc }
				} else {
					itemCfg.description = nil
				}
				if it.ActionLabel != "" {
					act := it.ActionLabel
					itemCfg.actionLabel = func() string { return act }
				} else {
					itemCfg.actionLabel = nil
				}
				itemCfg.onAction = it.OnAction
				itemCfg.onDismiss = func() { stack.Dismiss(it.ID) }
				itTitle := it.Title
				el := buildBanner(readTheme, func() string { return itTitle }, itemCfg)
				if el.Valid() {
					sign := float32(1)
					if cfg.position == TopRight || cfg.position == TopCenter {
						sign = -1
					}
					el.Style(
						sty.Enter(sty.Y(18*sign), sty.Scale(0.96), sty.Opacity(0)),
						sty.Exit(sty.Y(8*sign), sty.Scale(0.98), sty.Opacity(0)),
						ui.Animate(&ui.Transition{
							Animation:    motion.Slide,
							Pose:         true,
							Opacity:      true,
							Position:     true,
							ExitDuration: 150 * time.Millisecond,
							ExitEase:     ui.CubicBezier(0.23, 1, 0.32, 1),
						}),
					)
				}
			})
		})
	})
}

func buildBanner(readTheme func() theme.Theme, title func() string, cfg config) ui.Element {
	radius := func() float32 {
		if cfg.pill {
			return 999
		}
		return readTheme().Radius
	}
	padV, padH := float32(12), float32(14)
	align := sty.Start
	if cfg.pill {
		padV, padH = 10, 18
		align = sty.Center
	}
	role := ui.RoleStatus
	if cfg.variant == Destructive || cfg.variant == Warning {
		role = ui.RoleAlert
	}

	el := ui.Row().Style(sty.Width(cfg.width), sty.Padding(padV, padH), sty.Gap(10), sty.Radius(radius), sty.Align(align)).Role(role).Style(
		sty.TextColor(func() sty.Color { return readTheme().Foreground }),
		sty.Dynamic(func() sty.Attr {
			t := readTheme()
			return sty.Shadow(sty.BoxShadow{X: 0, Y: 14, Blur: 36, Spread: -12, Color: t.Shade}, sty.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: -4, Color: t.Lift})
		}),
	)
	if !el.Valid() {
		return el
	}
	el.Label(title)

	_, icon := variantStyle(theme.Theme{}, cfg.variant)
	ui.Effect(func() {
		t := readTheme()
		sk := cfg.resolveSkin()
		if sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil) {
			if sk == skinCustom {
				el.Material(cfg.face)
			} else {
				accent, _ := variantStyle(t, cfg.variant)
				el.Material(materialFor(cfg, sk, accent))
			}
		} else {
			el.Material(face.Pane(t.Blur, t.Popover))
		}
		el.Repaint()
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		sk := ui.Untrack(cfg.resolveSkin)
		if sk == skinLiquid || sk == skinLens || (sk == skinCustom && cfg.face != nil) {
			return
		}
		t := ui.Untrack(readTheme)
		accent, _ := variantStyle(t, cfg.variant)
		edge := t.PopoverEdge
		if accent.A > 0 {
			edge = theme.Mix(accent, t.PopoverEdge, 35)
		}
		drawRadius := t.Radius
		if cfg.pill {
			drawRadius = min(r.W, r.H) / 2
		}
		face.PopoverEdge(p, r, drawRadius, t, edge)
	})

	el.Children(func() {
		if icon != nil {
			ui.Box().Style(sty.Margin(1, 0, 0, 0), sty.Shrink(0)).Children(func() {
				ui.Icon(icon).Style(sty.Width(16), sty.Height(16), sty.TextColor(func() sty.Color {
					accent, _ := variantStyle(readTheme(), cfg.variant)
					return accent
				}))
			})
		}
		ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(2)).Children(func() {
			ui.Show(func() bool { return title() != "" }, func() {
				ui.Text(title).Style(sty.FontSize(13.5), sty.FontWeight(600), sty.LineHeight(1.3), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
			})
			if cfg.description != nil {
				ui.Show(func() bool { return cfg.description() != "" }, func() {
					ui.Text(cfg.description).Style(sty.FontSize(12.5), sty.LineHeight(1.35), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
				})
			}
		})
		if cfg.actionLabel != nil {
			ui.Show(func() bool { return cfg.actionLabel() != "" }, func() {
				btnRadius := float32(6)
				if cfg.pill {
					btnRadius = 12
				}
				btn := ui.ButtonBase().Style(sty.Height(24), sty.Padding(0, 8), sty.Radius(btnRadius), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer), sty.TextColor(func() sty.Color { return readTheme().Foreground })).FocusRing(false).Label(cfg.actionLabel)
				hovered := ui.NewSignal(false)
				btn.OnHover(hovered.Set)
				btn.Style(sty.Background(func() sty.Color {
					t := readTheme()
					if hovered.Get() {
						return t.Hover
					}
					return t.Secondary
				}), sty.Scale(motion.PressScale(btn, .95).Get))
				btn.Children(func() {
					ui.Text(cfg.actionLabel).Style(sty.FontSize(12), sty.FontWeight(500), sty.SingleLine(true))
				})
				if cfg.onAction != nil {
					btn.OnClick(cfg.onAction)
				}
			})
		}
		if cfg.onDismiss != nil {
			btn := ui.ButtonBase().Style(sty.Width(20), sty.Height(20), sty.Shrink(0), sty.Radius(999), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer)).
				FocusRing(false).Label("Dismiss")
			hovered := ui.NewSignal(false)
			btn.OnHover(hovered.Set)
			btn.Style(
				sty.TextColor(func() sty.Color {
					t := readTheme()
					if hovered.Get() {
						return t.Foreground
					}
					return t.MutedText
				}),
				sty.Background(func() sty.Color {
					if hovered.Get() {
						return readTheme().Hover
					}
					return sty.Transparent
				}),
				sty.Scale(motion.PressScale(btn, .88).Get),
			)
			btn.Children(func() {
				ui.Icon(closeIcon).Style(sty.Width(12), sty.Height(12))
			})
			btn.OnClick(cfg.onDismiss)
		}
	})
	return el
}

func variantStyle(t theme.Theme, v Variant) (sty.Color, *ui.SVG) {
	switch v {
	case Info:
		return t.Progress, infoIcon
	case Success:
		if t.Dark {
			return sty.Oklch(0.72, 0.16, 150), successIcon
		}
		return sty.Oklch(0.55, 0.16, 150), successIcon
	case Warning:
		if t.Dark {
			return sty.Oklch(0.78, 0.15, 78), warnIcon
		}
		return sty.Oklch(0.62, 0.16, 75), warnIcon
	case Destructive:
		return t.Destructive, errorIcon
	default:
		return sty.Color{}, nil
	}
}

func materialFor(cfg config, sk skin, accent sty.Color) ui.Material {
	var tint sty.Color
	if accent.A > 0 {
		tint = accent.Alpha(0.10)
	}
	switch sk {
	case skinLiquid:
		return face.Liquid{Tint: tint}
	case skinLens:
		return liquid.Material{Style: liquid.Regular, Tint: tint, Refraction: 32, Bezel: 16, Specular: true}.Enhanced()
	case skinCustom:
		return cfg.face
	}
	return nil
}
