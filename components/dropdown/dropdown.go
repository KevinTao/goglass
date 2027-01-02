// Package dropdown draws Solid Glass's select — a field of clear glass that
// opens a pane of the thickest glass, with the options lying on it — for
// mygo's native UI.
//
// Go keeps select for itself, so the package is named for the control it
// draws:
//
//	size := ui.NewSignal(1)
//	dropdown.New(size, []dropdown.Item{
//		{Label: "Small"},
//		{Label: "Medium", Leading: grid},
//		{Label: "Large"},
//		{Label: "Extra large", Disabled: true},
//	}, dropdown.Name("Size"), dropdown.Placeholder("Choose a size"))
//	ui.Text(func() string { return []string{"Small", "Medium", "Large", "Extra large"}[size.Get()] })
//
// The trigger is the design system's field: a pane of clear glass with a line
// of light inside its top edge, a hairline round it, and a chevron that turns
// as the popup opens. The popup is the thickest pane, a card's step further
// off the page; the option under the pointer, or under the arrows, wears the
// one state, and the option chosen keeps a check. An index below zero chooses
// nothing, and the trigger shows Placeholder.
//
// Solid is the stylesheet's glass. dropdown.Liquid(true) draws the trigger and
// the popup on mygo's glass plugin, dropdown.Lens(true) on goglass's own
// Liquid Glass, and LiquidWith puts materials of the caller's on the trigger,
// the popup and the highlighted option.
//
// Behaviour — the pointer, the arrows, Home and End, Enter and Space, Escape,
// and assistive technology's list box — comes from ui.SelectBase. Pressed, the
// trigger grows a little, its label and chevron with it; dragged, it follows
// the pointer and lights where it is.
package dropdown

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	gpopup "github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a select's height, type and padding.
type Size int

const (
	// SM is 28 DIPs tall with 12.8 DIP text.
	SM Size = iota
	// MD is 32 DIPs tall with 14 DIP text: the default.
	MD
	// LG is 36 DIPs tall with 14 DIP text.
	LG
)

// Sizes lists the sizes of a select.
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

// apply makes a Size an Option.
func (s Size) apply(cfg *config) { cfg.size = s }

// Item is one option of a select: its label, an icon before it, and whether it
// can be chosen.
type Item struct {
	// Label is what the option shows and what screen readers call it.
	Label string
	// Name is what screen readers call an option shown as an icon alone, with
	// no label. An option with a label is named by it.
	Name string
	// Leading is an icon before the label. Every option keeps one icon column
	// when any of them has an icon, so the labels share a left edge.
	Leading *ui.SVG
	// LeadingIcon is a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
	// before the label. When set it takes precedence over Leading.
	LeadingIcon icon.Spec
	// Group names an optional section heading shown above the first consecutive
	// option with that group name.
	Group string
	// Divider draws a hairline separator above this option.
	Divider bool
	// Disabled leaves the option out of the pointer's and the keys' way, at
	// half opacity.
	Disabled bool
}

// Labels makes options of labels alone, for the common select:
//
//	dropdown.New(size, dropdown.Labels("Small", "Medium", "Large"))
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, label := range labels {
		items[i].Label = label
	}
	return items
}

// Option configures a select before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Placeholder is what the trigger shows while no option is chosen. Supports
// reactive ui.StringValue.
func Placeholder[V ui.StringValue](text V) Option {
	return optionFunc(func(cfg *config) { cfg.placeholder = values.String(text) })
}

// Name is the name screen readers give the trigger, "Select" by default.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Disabled disables the select: it takes neither clicks nor the focus, and
// mygo draws it at half opacity, as the design system does. Supports reactive
// ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// Invalid draws the trigger in the color of failure, with the quiet ring the
// design system gives an invalid field. Supports reactive ui.BoolValue.
func Invalid[V ui.BoolValue](invalid V) Option {
	return optionFunc(func(cfg *config) { cfg.invalid = values.Bool(invalid) })
}

// Clearable shows a clear button on the trigger whenever an option is selected,
// allowing the user to reset the selection to -1.
func Clearable(clearable bool) Option {
	return optionFunc(func(cfg *config) { cfg.clearable = clearable })
}

// MaxHeight sets the maximum height of the options popup in DIPs (320 by
// default). Supports static or reactive values.Float32Value.
func MaxHeight[V values.Float32Value](dips V) Option {
	return optionFunc(func(cfg *config) { cfg.maxHeight = values.Float32(dips) })
}

// Searchable adds a search field at the top of the popup to filter options by
// label or accessible name.
func Searchable(searchable bool) Option {
	return optionFunc(func(cfg *config) { cfg.searchable = searchable })
}

// SearchPlaceholder sets the placeholder text of the popup's search field
// ("Search…" by default).
func SearchPlaceholder(text string) Option {
	return optionFunc(func(cfg *config) { cfg.searchPlaceholder = text })
}

// Solid draws the trigger and the popup as the stylesheet does: a field of
// clear glass, and the thickest pane below it. It is the default, so it is only
// needed to take a select back from another face. Supports reactive
// ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the trigger and the popup with mygo's glass plugin instead of
// the stylesheet's panes: what is behind them shows through, frosted and bent
// near their edges, with the plugin's rim. Behaviour, sizes, type and
// accessibility are unchanged. Supports reactive ui.BoolValue.
//
//	dropdown.New(size, items, dropdown.Liquid(true))
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens uses Liquid Glass for the trigger and popup. Use Highlight(Glass)
// to opt into a separate glass option.
//
//	dropdown.New(size, items, dropdown.Lens(true))
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// HighlightMode is shared with other GoGlass controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat draws the focused option without reading the backdrop.
	Flat = theme.HighlightFlat
	// Glass gives the focused option its own glass material.
	Glass = theme.HighlightGlass
)

// Highlight changes the focused option in place. Liquid and Lens default
// to Flat. Omitting this option preserves Solid and custom styling.
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlightMode = read })
}

// Skin selects the dropdown's surface material family (Solid, Liquid, or Lens)
// and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Face builds the three materials a glass select is drawn with: the trigger's,
// the popup's, and the highlighted option's.
type Face func(t theme.Theme) (trigger, popup, option ui.Material)

// LiquidWith draws the trigger, the popup and the highlighted option with
// materials of the caller's, for another glass: goglass's liquid package, a
// tuned glass plugin, or a material that follows the window's own appearance.
//
//	dropdown.New(size, items, dropdown.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
//		return glass.Glass{Style: glass.Clear}, glass.Glass{}, glass.Glass{Style: glass.Clear}
//	}))
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// OnChange runs fn with the index of the option chosen, as the pointer or the
// keys choose another. Changes made by the caller do not run fn.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Pill rounds the select trigger and popup option rows into capsules (radius =
// height / 2) with concentric popup panel corners and extra horizontal padding.
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

type skin int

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

// PopupMotion selects the opening animation for the dropdown menu panel
// (popup.LiquidPreset, popup.DropPreset, popup.IOSPreset, or custom Motion).
func PopupMotion(m gpopup.Motion) Option {
	return optionFunc(func(cfg *config) { cfg.popupMotion = m })
}

// Feedback configures decorative hover and press feedback intensity for the
// dropdown trigger.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	policy            face.SurfacePolicy
	highlightMode     func() theme.HighlightMode
	feedbackSource    feedback.Source
	size              Size
	placeholder       func() string
	name              string
	disabled          func() bool
	invalid           func() bool
	clearable         bool
	maxHeight         func() float32
	searchable        bool
	searchPlaceholder string
	pill              bool
	popupMotion       gpopup.Motion
	skin              skin
	skinFunc          func() theme.Skin
	face              Face
	onChange          func(int)
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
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
func (cfg config) isInvalid() bool  { return cfg.invalid != nil && cfg.invalid() }
func (cfg config) getPlaceholder() string {
	if cfg.placeholder != nil {
		return cfg.placeholder()
	}
	return ""
}
func (cfg config) getMaxHeight() float32 {
	if cfg.maxHeight != nil {
		if h := cfg.maxHeight(); h > 0 {
			return h
		}
	}
	return float32(maxPopup)
}

// Dropdown is a built select. It is a ui.Element — the trigger — so OnChange,
// Focused and the rest of mygo's API still apply to it. Its options are read by
// assistive technology as a list box, each with the role of an option.
type Dropdown struct {
	ui.Element
	cfg      config
	selected *ui.Signal[int]
	parts    *ui.SelectParts[int]
}

// Selected returns the index of the option chosen, or a negative number while
// none is.
func (d Dropdown) Selected() int {
	if d.selected == nil {
		return -1
	}
	return d.selected.Get()
}

// Open reports whether the popup shows.
func (d Dropdown) Open() bool { return d.parts != nil && d.parts.Open() }

// metrics are the distances a size is laid out by, in DIPs.
type metrics struct {
	height, padX, padXIcon, gap         float32
	font, icon, chevron                 float32
	itemHeight, itemPadX, itemGap       float32
	check, radius, itemRadius           float32
	panelRadius, panelPadding, panelGap float32
}

func metricsFor(s Size, t theme.Theme) metrics {
	m := metrics{
		height: 32, padX: 10, padXIcon: 8, gap: 8,
		font: 14, icon: 16, chevron: 16,
		itemHeight: 32, itemPadX: 10, itemGap: 8, check: 16,
		radius: t.ControlRadius, itemRadius: t.Radius * 0.6,
		panelRadius: t.ControlRadius, panelPadding: 4, panelGap: 2,
	}
	switch s {
	case SM:
		m.height, m.padX, m.padXIcon, m.gap = 28, 8, 6, 6
		m.font, m.icon, m.chevron = 12.8, 14, 14
		m.itemHeight, m.itemPadX, m.itemGap, m.check = 28, 8, 6, 14
		m.radius = t.ControlRadius * 0.75
	case LG:
		m.height, m.padX, m.padXIcon, m.gap = 36, 12, 10, 8
		m.font, m.icon, m.chevron = 14, 16, 16
		m.itemHeight, m.itemPadX, m.itemGap, m.check = 36, 12, 8, 16
	}
	return m
}

// transition is how long a color of the select takes to reach its new value.
const transition = 150 * time.Millisecond

// The springs the popup moves on: the chevron turns as it opens, the pane
// grows in from the trigger, and the highlight follows the pointer from the
// option it was on to the one under it.
var (
	chevronSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.22}}
	popSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.10}}
	showAnimation = ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
)

// The popup's distances and its entrance.
const (
	maxPopup  = 320
	popScale  = 0.06
	ringWidth = 3
	opacity   = 0.5
)

// The chevron, check, clear and search icons are the design system's marks.
var (
	chevron    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	check      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	clearIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
	searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))
)

// New builds a select of items, of which selected is the index of the option
// chosen. An index below zero chooses nothing, and the trigger shows
// Placeholder.
func New(selected *ui.Signal[int], items []Item, opts ...Option) Dropdown {
	c := ui.Current()

	cfg := config{size: MD, name: "Select"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selected == nil {
		return Dropdown{}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	opened := ui.NewSignal(false)
	if cfg.disabled != nil {
		ui.Watch(func() bool { return opened.Get() && cfg.isDisabled() }, func(close, _ bool) {
			if close {
				opened.Set(false)
			}
		})
	}
	var parts *ui.SelectParts[int]
	var el ui.Element
	var openFn func() bool
	if cfg.popupMotion.Valid() {
		el = ui.ButtonBase().Style(sty.Direction(sty.Horizontal)).Role(ui.RoleComboBox).HasPopup(ui.PopupListBox).Expanded(opened)
		el.OnClick(func() {
			if !cfg.isDisabled() {
				opened.Set(!opened.Peek())
			}
		})
		openFn = opened.Get
	} else {
		parts = ui.SelectBaseOpen(selected, opened)
		el = parts.Trigger
		openFn = parts.Open
	}
	if !el.Valid() {
		return Dropdown{selected: selected, parts: parts}
	}

	resolvedMetrics := func(t theme.Theme) metrics {
		m := metricsFor(cfg.size, t)
		if cfg.pill {
			m.radius = m.height / 2
			m.padX += 4
			m.padXIcon += 3
			m.itemRadius = m.itemHeight / 2
			m.itemPadX += 3
			m.panelRadius = m.itemRadius + m.panelPadding
		}
		return m
	}
	m := resolvedMetrics(ui.Untrack(readTheme))
	// Every option reserves the same icon column when any of them has an icon,
	// so that the labels share one left edge however long they are.
	icons := false
	for _, item := range items {
		if item.Leading != nil || item.LeadingIcon.IsSet() {
			icons = true
			break
		}
	}
	padL := m.padX
	if icons {
		padL = m.padXIcon
	}

	triggerMat := ui.Untrack(func() ui.Material { trig, _, _ := materials(readTheme(), cfg); return trig })
	el.Style(sty.Shrink(0), sty.Height(m.height), sty.Padding(0, m.padX, 0, padL), sty.Radius(func() float32 { return resolvedMetrics(readTheme()).radius }), sty.Gap(m.gap), sty.Justify(sty.Start), sty.Align(sty.Center)).
		FocusRing(false).
		DimDisabled(false).Style(sty.Cursor(sty.CursorPointer))
	if cfg.name != "" {
		el.Label(cfg.name)
	}
	el.Disabled(cfg.isDisabled)
	if cfg.invalid != nil {
		el.Invalid(cfg.isInvalid)
	}

	hasTrigMat := ui.NewSignal(triggerMat != nil)
	interactiveTrig := ui.NewSignal(isInteractiveMaterial(triggerMat))
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	border := ui.AnimateColorTo(func() sty.Color {
		t := readTheme()
		switch {
		case cfg.isInvalid():
			return t.Destructive
		case el.Focused() && !cfg.isDisabled():
			return t.FocusLine
		case hasTrigMat.Get():
			return sty.Transparent
		}
		return t.FieldEdge
	}, a)
	ui.Effect(func() { readTheme(); cfg.isInvalid(); cfg.isDisabled(); border.Get(); el.Repaint() })
	el.Style(sty.Opacity(func() float32 {
		if cfg.isDisabled() {
			return opacity
		}
		return 1
	}))
	var hit ui.Element
	el.Children(func() {
		hit = ui.Box().Label(func() string {
			if cfg.name != "Select" {
				return cfg.name
			}
			if i := selected.Get(); i >= 0 && i < len(items) {
				return items[i].Label
			}
			if ph := cfg.getPlaceholder(); ph != "" {
				return ph
			}
			return cfg.name
		}).AccessHidden(true).Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Bottom(0), sty.Right(0)).Disabled(cfg.isDisabled).OnClick(func() { el.Focus(); opened.Set(!opened.Peek()) })
	})
	light := glow.TrackFeedback(hit, cfg.feedbackSource)
	inside := func(r ui.Rect, hairline float32) ui.Rect {
		return ui.Rect{X: r.X + hairline, Y: r.Y + hairline,
			W: max(r.W-2*hairline, 0), H: max(r.H-2*hairline, 0)}
	}
	switch {
	case cfg.policy.Enabled() || cfg.skin == skinCustom || cfg.skinFunc != nil:
		var prevTrig ui.Material
		type skinTheme struct {
			t theme.Theme
			s skin
		}
		ui.Watch(func() skinTheme {
			return skinTheme{t: readTheme(), s: cfg.resolveSkin()}
		}, func(next, _ skinTheme) {
			trig, _, _ := materials(next.t, cfg)
			trig = liquid.PreserveInteraction(trig, prevTrig)
			prevTrig = trig
			switch {
			case trig != nil:
				el.Material(trig)
			case next.t.ControlBlur > 0:
				el.Material(glass.Blur{Radius: next.t.ControlBlur})
			default:
				el.Material(nil)
			}
			hasTrigMat.Set(trig != nil)
			interactiveTrig.Set(isInteractiveMaterial(trig))
			el.Repaint()
		})
		el.Style(sty.Dynamic(func() sty.Attr {
			if hasTrigMat.Get() {
				return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(border.Get()))
			}
			return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(sty.Transparent))
		}))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			rm := resolvedMetrics(t)
			gs, gx, gy := light()
			if hasTrigMat.Peek() {
				glow.Draw(p, inside(r, t.Hairline), max(rm.radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
				return
			}
			fill := t.Field
			if ui.Untrack(cfg.isDisabled) {
				fill = t.Input.Alpha(opacity)
			}
			if t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
				bg := p.Theme().Background
				bg.A = 255
				fill = fill.Over(bg)
			}
			face.Control(p, r, rm.radius, t.Hairline, fill, face.FieldBorder(t, border, ui.Untrack(cfg.isDisabled)), []face.Line{{Y: t.Hairline, C: face.FieldRim(t)}}, t)
			if gs > 0.004 {
				glow.Draw(p, inside(r, t.Hairline), max(rm.radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
	case triggerMat != nil:
		el.Material(triggerMat)
		el.Style(sty.Dynamic(func() sty.Attr { return sty.BorderWidth(readTheme().Hairline) }), sty.BorderColor(border.Get))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			rm := resolvedMetrics(t)
			gs, gx, gy := light()
			glow.Draw(p, inside(r, t.Hairline), max(rm.radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
		})
	default:
		ui.Effect(func() {
			t := readTheme()
			if t.ControlBlur > 0 {
				el.Material(glass.Blur{Radius: t.ControlBlur})
			} else {
				el.Material(nil)
			}
		})
		// Reserve the hairline in layout. The face paints it around the fill.
		el.Style(sty.Dynamic(func() sty.Attr {
			return sty.Of(sty.BorderWidth(readTheme().Hairline), sty.BorderColor(sty.Transparent))
		}))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			rm := resolvedMetrics(t)
			fill := t.Field
			if ui.Untrack(cfg.isDisabled) {
				fill = t.Input.Alpha(opacity)
			}
			if t.ControlBlur <= 0 && p.Preferences().ReduceTransparency {
				bg := p.Theme().Background
				bg.A = 255
				fill = fill.Over(bg)
			}
			gs, gx, gy := light()
			face.Control(p, r, rm.radius, t.Hairline, fill, face.FieldBorder(t, border, ui.Untrack(cfg.isDisabled)), []face.Line{{Y: t.Hairline, C: face.FieldRim(t)}}, t)
			if gs > 0.004 {
				glow.Draw(p, inside(r, t.Hairline), max(rm.radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
	}
	if cfg.invalid != nil {
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !ui.Untrack(cfg.isInvalid) {
				return
			}
			t := ui.Untrack(readTheme)
			rm := resolvedMetrics(t)
			color := theme.Solid(t.Destructive, 20)
			d := float32(ringWidth)
			p.Border(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, color, d, rm.radius+d)
		})
	}

	triggerContent(readTheme, m, el, selected, items, cfg, icons, openFn, a)
	if cfg.popupMotion.Valid() {
		layerTheme := cfg.policy.Track(c, face.FloatingSurface, cfg.skin == skinCustom)
		mountMorphDropdownPopup(c, el, opened, layerTheme, m, cfg, items, selected, icons)
	} else {
		parts.Popup(func(panel ui.Element) {
			layer := cfg
			layerTheme := layer.policy.Track(c, face.FloatingSurface, cfg.skin == skinCustom)
			popup(c, layerTheme, resolvedMetrics, m, layer, panel, parts, items, selected, icons)
		})
	}
	follow.Apply(c, el, hit, follow.Options{
		Max:        1.2,
		Deform:     0.035,
		NoGrowFunc: interactiveTrig.Peek,
		Gain: func() float32 {
			return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, !cfg.isDisabled(), c.Preferences()).Gain
		},
	})

	if cfg.onChange != nil {
		el.OnChange(func() { cfg.onChange(selected.Peek()) })
	}
	return Dropdown{Element: el, cfg: cfg, selected: selected, parts: parts}
}
func triggerContent(readTheme func() theme.Theme, m metrics, el ui.Element, selected *ui.Signal[int], items []Item, cfg config, icons bool, open func() bool, a ui.Animation) {
	color := ui.AnimateColorTo(func() sty.Color {
		t := readTheme()
		idx := selected.Get()
		if idx >= 0 && idx < len(items) {
			return t.Foreground
		}
		return t.MutedText
	}, a)
	el.Style(sty.TextColor(color.Get))
	el.Children(func() {
		ui.Dynamic(func() {
			idx := selected.Get()
			var item Item
			chosen := idx >= 0 && idx < len(items)
			if chosen {
				item = items[idx]
			}
			ph := cfg.getPlaceholder()
			label, value := ph, ph
			if chosen {
				// An option shown as an icon alone keeps its icon and is named by
				// Name, as a tab or a sidebar item is.
				label, value = item.Label, item.Name
				if label != "" {
					value = label
				}
			}
			// Screen readers read the choice, not the index it is held as.
			el.Value(value)
			if icons {
				slot := ui.Box().Style(sty.Width(m.icon), sty.Height(m.icon), sty.Shrink(0), sty.Justify(sty.Center), sty.Align(sty.Center))
				if spec := icon.Resolve(item.LeadingIcon, item.Leading); spec.IsSet() {
					slot.Children(func() { spec.Mount(icon.MountOptions{Size: m.icon}) })
				}
			}
			if label != "" {
				ui.Text(label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.Grow(1), sty.SingleLine(true))
			} else {
				ui.Spacer().Style(sty.Grow(1))
			}
			if cfg.clearable && !cfg.isDisabled() && chosen {
				btn := ui.ButtonBase().Style(sty.Width(m.chevron), sty.Height(m.chevron), sty.Shrink(0), sty.Radius(999), sty.Justify(sty.Center), sty.Align(sty.Center), sty.Cursor(sty.CursorPointer)).FocusRing(false).Label("Clear")
				hovered := ui.NewSignal(false)
				btn.OnHover(hovered.Set)
				btn.Style(sty.TextColor(func() sty.Color {
					t := readTheme()
					if hovered.Get() {
						return t.Foreground
					}
					return t.MutedText
				}))
				btn.Children(func() {
					ui.Icon(clearIcon).Style(sty.Width(m.chevron-4), sty.Height(m.chevron-4))
				})
				btn.OnClick(func() {
					selected.Set(-1)
					el.SetChanged()
				})
			}
		})
		angle := ui.AnimateTo(func() float32 { return boolFloat(open()) * 180 }, chevronSpring)
		box := ui.Box().Style(sty.Width(m.chevron), sty.Height(m.chevron), sty.Shrink(0), sty.Justify(sty.Center), sty.Align(sty.Center))
		box.Children(func() {
			ui.Icon(chevron).Style(sty.Width(m.chevron-2), sty.Height(m.chevron-2), sty.Rotate(angle.Get), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
		})
	})

}

// popup builds the panel of options: the thickest pane, with the options lying
// on it in a scroll container, and the highlighted one wearing the one state.
func popup(c *ui.Context, readTheme func() theme.Theme, resolvedMetrics func(theme.Theme) metrics, m metrics, cfg config, panel ui.Element, parts *ui.SelectParts[int], items []Item, selected *ui.Signal[int], icons bool) {
	panel.Style(sty.Padding(m.panelPadding), sty.Gap(m.panelGap), sty.Radius(func() float32 { return resolvedMetrics(readTheme()).panelRadius })).FocusRing(false)
	// The thickest pane stands further off the page than a card: its shade is
	// wide and soft, and its lift short and close.
	panel.Style(sty.Dynamic(func() sty.Attr {
		t := readTheme()
		return sty.Shadow(sty.BoxShadow{X: 0, Y: 24, Blur: 60, Spread: -18, Color: t.Shade}, sty.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: -6, Color: t.Lift})
	}))
	var hasPopMat bool
	ui.Effect(func() {
		t := readTheme()
		_, pop, _ := materials(t, cfg)
		if pop != nil {
			panel.Material(pop)
		} else {
			face.ApplySurfacePane(panel, readTheme, func(t theme.Theme) (float32, sty.Color) { return t.Blur, t.Popover })
		}
		hasPopMat = pop != nil
		panel.Repaint()
	})
	panel.Draw(func(p *ui.Painter, r ui.Rect) {
		if hasPopMat {
			return
		}
		t := ui.Untrack(readTheme)
		rm := resolvedMetrics(t)
		face.PopoverEdge(p, r, rm.panelRadius, t, t.PopoverEdge)
	})

	// The pane unfolds from the trigger as it opens, rather than appearing
	// whole: it starts a little smaller and higher, and eases out to its box.
	if cfg.popupMotion.Valid() {
		enter := ui.NewAnimated(0, cfg.popupMotion.Animation(true))
		enter.Set(1)
		panel.Style(sty.Origin(.5, 0))
		ui.Effect(func() {
			cfg.popupMotion.ApplyPanel(panel, enter.Get(), true)
		})
	} else {
		enter := ui.NewAnimated(0, popSpring)
		enter.Set(1)
		panel.Style(sty.Dynamic(func() sty.Attr {
			v := enter.Get()
			return sty.Of(sty.Opacity(clamp(v, 0, 1)), sty.Translate(0, -4*(1-v)), sty.Scale(1-popScale+popScale*v), sty.Origin(.5, 0))
		}))
	}
	search := ui.NewSignal("")
	if cfg.searchable {
		placeholder := cfg.searchPlaceholder
		if placeholder == "" {
			placeholder = "Search…"
		}
		field := ui.Row().Style(sty.Height(m.itemHeight), sty.Padding(0, m.itemPadX), sty.Gap(m.itemGap), sty.Align(sty.Center))
		face.ApplyMutedControl(field, readTheme, func() bool { return cfg.resolveSkin() == skinSolid },
			func(t theme.Theme) (float32, sty.Color) { return resolvedMetrics(t).itemRadius, face.FieldRim(t) })
		field.Children(func() {
			ui.Icon(searchIcon).Style(sty.Width(m.icon-2), sty.Height(m.icon-2), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
			ui.TextInputBase(search).Style(sty.Grow(1), sty.Height(sty.Fill), sty.Padding(2, 0), sty.Background(sty.Transparent), sty.BorderWidth(0), sty.BorderColor(sty.Transparent), sty.TextColor(func() sty.Color { return readTheme().Foreground })).Placeholder(placeholder).Style(sty.PlaceholderColor(func() sty.Color { return readTheme().MutedText }), sty.CaretColor(func() sty.Color { return readTheme().Foreground }), sty.FontSize(m.font)).FocusRing(false).Label("Search options")
		})
	}

	scroll := ui.ScrollView().Style(sty.MaxHeight(func() float32 {
		window := c.Size().Get().Height
		maxHeight := cfg.getMaxHeight()
		if window > 0 {
			maxHeight = min(maxHeight, window*0.6)
		}
		return maxHeight
	})).
		ScrollbarAxes(false, true).Style(sty.Gap(m.panelGap))
	offset := ui.NewScrollState()
	scroll.TrackScroll(offset)
	scroll.Children(func() {
		ui.Dynamic(func() {
			var rows []ui.Element
			query := strings.ToLower(strings.TrimSpace(search.Get()))
			lastGroup := ""
			for i, item := range items {
				if query != "" {
					haystack := strings.ToLower(item.Label)
					if haystack == "" {
						haystack = strings.ToLower(item.Name)
					}
					if !strings.Contains(haystack, query) {
						continue
					}
				}
				if item.Divider && len(rows) > 0 {
					ui.Box().Style(sty.Width(sty.Fill), sty.Margin(2, m.itemPadX), sty.Dynamic(func() sty.Attr {
						t := readTheme()
						return sty.Of(sty.Height(t.Hairline), sty.Background(t.Border))
					}))
				}
				if item.Group != "" && item.Group != lastGroup {
					lastGroup = item.Group
					head := ui.Text(item.Group).Style(sty.FontSize(m.font-2), sty.FontWeight(600), sty.TextColor(func() sty.Color { return theme.Solid(readTheme().Foreground, 55) }), sty.Padding(4, m.itemPadX, 2, m.itemPadX), sty.SingleLine(true)).Role(ui.RoleHeading).Level(2)
					if len(rows) > 0 {
						head.Style(sty.Margin(4, 0, 0, 0))
					}
				}
				row := option(readTheme, resolvedMetrics, m, parts, i, item, selected, icons)
				if !item.Disabled {
					row.Disabled(cfg.isDisabled)
				}
				rows = append(rows, row)
			}
			if len(rows) == 0 && query != "" {
				ui.Row().Style(sty.Height(m.itemHeight), sty.Padding(0, m.itemPadX), sty.Align(sty.Center)).Children(func() {
					ui.Text("No matches").Style(sty.FontSize(m.font), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true))
				})
			}
			paintPane(readTheme, resolvedMetrics, m, cfg, panel, scroll, offset, rows)
		})
	})
}
func paintPane(readTheme func() theme.Theme, resolvedMetrics func(theme.Theme) metrics, m metrics, cfg config, panel, scroll ui.Element, offset *ui.ScrollState, rows []ui.Element) {
	x, y, w, h, alpha := ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, ui.Animation{}), ui.NewAnimated(0, showAnimation)
	started := false
	ui.Effect(func() {
		offset.Y()
		scroll.Size().Get()
		for _, row := range rows {
			if !row.Focused() {
				continue
			}
			row.Size().Get()
			box, ok := localBounds(row, scroll)
			if !ok {
				continue
			}
			if !started {
				x.Jump(box.X)
				y.Jump(box.Y)
				w.Jump(box.W)
				h.Jump(box.H)
				started = true
			} else {
				spring := slideSpring(abs(box.Y - y.Peek()))
				x.Animate(box.X, spring)
				y.Animate(box.Y, spring)
				w.Animate(box.W, spring)
				h.Animate(box.H, spring)
			}
			alpha.Set(1)
			return
		}
		alpha.Set(0)
	})
	var optionMat ui.Material
	var mode HighlightMode
	ui.Effect(func() {
		_, _, optionMat = materials(readTheme(), cfg)
		scroll.Repaint()
	})
	ui.Effect(func() {
		sk := cfg.resolveSkin()
		mode = values.RestingHighlight(cfg.highlightMode, sk == skinLiquid || sk == skinLens)
		x.Get()
		y.Get()
		w.Get()
		h.Get()
		alpha.Get()
		scroll.Repaint()
	})
	scroll.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		rm := resolvedMetrics(t)
		show := alpha.Peek()
		ps := struct{ x, y, w, h float32 }{x.Peek(), y.Peek(), w.Peek(), h.Peek()}
		pb := panel.LayoutBounds()
		sb := scroll.LayoutBounds()
		scrollOffX, scrollOffY := m.panelPadding, m.panelPadding
		panelW, panelH := pb.W, pb.H
		if pb.W > 0 && pb.H > 0 && sb.W > 0 && sb.H > 0 {
			scrollOffX = sb.X - pb.X
			scrollOffY = sb.Y - pb.Y
		}

		if show <= 0.004 || ps.w <= 0 || ps.h <= 0 {
			return
		}
		box := ui.Rect{X: r.X + ps.x, Y: r.Y + ps.y, W: ps.w, H: ps.h}
		cw, ch := panelW, panelH
		if cw <= 0 || ch <= 0 {
			cw = r.W + 2*m.panelPadding
			ch = r.H + 2*m.panelPadding
		}
		inner := ui.Rect{X: scrollOffX + ps.x, Y: scrollOffY + ps.y, W: ps.w, H: ps.h}
		radii := corner.ConcentricRadii(inner, cw, ch, corner.Uniform(rm.panelRadius), corner.Uniform(rm.itemRadius))
		// Clipped to the popup's viewport, so an option scrolled out of
		// sight does not paint its state over the pane's edge.
		p.Clip(r, 0, func() {
			if mode != theme.HighlightDefault {
				lifted.PaintHighlight(p, box, radii, mode, optionMat, sty.Transparent, 1-clamp(show, 0, 1))
				return
			}
			optMat := optionMat
			if optMat != nil {
				if show > 0.05 {
					k := 0.92 + 0.08*clamp(show, 0, 1)
					sw, sh := box.W*k, box.H*k
					sbox := ui.Rect{
						X: box.X + (box.W-sw)/2,
						Y: box.Y + (box.H-sh)/2,
						W: sw,
						H: sh,
					}
					var sr [4]float32
					for i := range radii {
						sr[i] = radii[i] * k
					}
					sr = corner.FitRadii(sw, sh, sr)
					optMat.PaintMaterial(p, sbox, sr)
				}
				return
			}
			face.ControlRadii(p, box, radii, 0, fade(t.State, show), sty.Transparent,
				[]face.Line{{Y: t.Hairline, C: fade(t.StateRim, show)}}, t)
			face.ControlRingRadii(p, box, radii, t, fade(t.StateEdge, show))
		})
	})
}

// option builds one option of the popup: its icon, its label, and the check the
// option chosen keeps. The pane behind it is the popup's, so that it slides
// from one option to the next.
func option(readTheme func() theme.Theme, resolvedMetrics func(theme.Theme) metrics, m metrics, parts *ui.SelectParts[int], i int, item Item, selected *ui.Signal[int], icons bool) ui.Element {
	row := parts.Item(i).Style(sty.Height(m.itemHeight), sty.Padding(0, m.itemPadX), sty.Gap(m.itemGap), sty.Justify(sty.Start), sty.Align(sty.Center), sty.Radius(func() float32 { return resolvedMetrics(readTheme()).itemRadius })).
		FocusRing(false).Style(sty.Cursor(sty.CursorPointer))
	if item.Disabled {
		row.KeepFocus().Disabled(true).DimDisabled(false).Style(sty.Opacity(opacity))
	}
	if item.Label == "" && item.Name != "" {
		// An option shown as an icon alone is named by Name.
		row.Label(item.Name)
	}
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	color := ui.AnimateColorTo(func() sty.Color {
		t := readTheme()
		if row.Focused() && !item.Disabled || i == selected.Get() {
			return t.Foreground
		}
		return theme.Solid(t.Foreground, 60)
	}, a)
	row.Style(sty.TextColor(color.Get))
	checkOn := ui.AnimateTo(func() float32 { return boolFloat(i == selected.Get()) }, a)
	row.Children(func() {
		if icons {
			slot := ui.Box().Style(sty.Width(m.icon), sty.Height(m.icon), sty.Shrink(0), sty.Justify(sty.Center), sty.Align(sty.Center))
			if spec := icon.Resolve(item.LeadingIcon, item.Leading); spec.IsSet() {
				slot.Children(func() { spec.Mount(icon.MountOptions{Size: m.icon, Within: row}) })
			}
		}
		if item.Label != "" {
			ui.Text(item.Label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.Grow(1), sty.SingleLine(true))
		} else {
			ui.Spacer().Style(sty.Grow(1))
		}
		box := ui.Box().Style(sty.Width(m.check), sty.Height(m.check), sty.Shrink(0), sty.Justify(sty.Center), sty.Align(sty.Center))
		{
			box.Children(func() {
				ui.Icon(check).Style(sty.Width(m.check-2), sty.Height(m.check-2), sty.Opacity(checkOn.Get))
			})
		}
	})
	return row
}

// slideSpring is the spring the highlight takes for a slide distance: a
// farther option takes a little longer, with a cap for a long list.
func slideSpring(distance float32) ui.Animation {
	ms := 180 + 0.6*clamp(distance, 0, 240)
	return ui.Animation{Spring: ui.SpringOptions{Duration: time.Duration(ms * float32(time.Millisecond))}}
}

// localBounds returns an element's box relative to another's, from the layout
// of the frame before, and whether both have one yet.
func localBounds(e, of ui.Element) (ui.Rect, bool) {
	b, o := e.LayoutBounds(), of.LayoutBounds()
	if b.W <= 0 || b.H <= 0 || o.W <= 0 || o.H <= 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: b.X - o.X, Y: b.Y - o.Y, W: b.W, H: b.H}, true
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// materials returns the trigger's material, the popup's and the highlighted
// option's. A nil material is the stylesheet's pane, which New paints itself.
func materials(t theme.Theme, cfg config) (trigger, popup, option ui.Material) {
	switch cfg.resolveSkin() {
	case skinLiquid:
		return face.Liquid{Interactive: true}, face.Liquid{}, face.Liquid{Style: glass.Clear}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Refraction: 14, Bezel: 10, Specular: true, Interactive: true,
		}, liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16, BezelProfile: liquid.BezelSoft, Specular: true,
		}.Enhanced(), liquid.Material{
			Style: liquid.Clear, Refraction: 24, Bezel: 14, Specular: true, Nested: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t)
		}
	}
	return nil, nil, nil
}

func isInteractiveMaterial(m ui.Material) bool {
	if g, ok := face.GlassValue(m); ok {
		return g.Interactive
	}
	switch v := m.(type) {
	case liquid.Material:
		return v.Interactive
	case *liquid.Material:
		return v != nil && v.Interactive
	}
	return false
}

// fade returns c at k of its alpha, for a state easing in or out.
func fade(c sty.Color, k float32) sty.Color {
	return c.Alpha(clamp(k, 0, 1))
}

// boolFloat is 1 where b is true, 0 where it is false, for an animation.
func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func clamp(v, lo, hi float32) float32 {
	if lo > hi {
		lo, hi = hi, lo
	}
	return min(max(v, lo), hi)
}

func mountMorphDropdownPopup(c *ui.Context, trigger ui.Element, opened *ui.Signal[bool], readTheme func() theme.Theme, m metrics, cfg config, items []Item, selected *ui.Signal[int], icons bool) {
	popOpts := []gpopup.Option{
		gpopup.BottomStart,
		gpopup.MatchWidth(),
		gpopup.Padding(m.panelPadding),
		gpopup.Radius(m.panelRadius),
	}
	if cfg.popupMotion.Kind != gpopup.KindIOS {
		popOpts = append(popOpts, gpopup.Gap(10))
	}
	popOpts = append(popOpts, cfg.popupMotion.PopupOption())
	if cfg.policy.Mode != nil {
		popOpts = append(popOpts, gpopup.Surface(cfg.policy.Mode))
	}
	if cfg.skinFunc != nil {
		popOpts = append(popOpts, gpopup.Skin(cfg.skinFunc))
	} else {
		switch cfg.skin {
		case skinSolid:
			popOpts = append(popOpts, gpopup.Solid(true))
		case skinLiquid:
			popOpts = append(popOpts, gpopup.Liquid(true))
		case skinLens:
			popOpts = append(popOpts, gpopup.Lens(true))
		case skinCustom:
			if cfg.face != nil {
				if _, popMat, _ := cfg.face(ui.Untrack(readTheme)); popMat != nil {
					if lm, ok := popMat.(liquid.Material); ok {
						popOpts = append(popOpts, gpopup.LiquidWith(lm))
					}
				}
			}
		}
	}

	gpopup.NewAnchor(gpopup.Anchor{Element: trigger, CornerRadius: m.radius}, opened, func() {
		search := ui.NewSignal("")
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(m.panelGap)).Role(ui.RoleListBox).Children(func() {
			if cfg.searchable {
				placeholder := cfg.searchPlaceholder
				if placeholder == "" {
					placeholder = "Search…"
				}
				field := ui.Row().Style(sty.Height(m.itemHeight), sty.Padding(0, m.itemPadX), sty.Gap(m.itemGap), sty.Align(sty.Center))
				field.Children(func() {
					ui.Icon(searchIcon).Style(sty.Width(m.icon-2), sty.Height(m.icon-2), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
					ui.TextInputBase(search).Style(sty.Grow(1), sty.Height(sty.Fill), sty.Padding(2, 0), sty.Background(sty.Transparent), sty.BorderWidth(0), sty.TextColor(func() sty.Color { return readTheme().Foreground })).Placeholder(placeholder).FocusRing(false).Label("Search options")
				})
			}
			scroll := ui.ScrollView().Style(sty.Width(sty.Fill), sty.MaxHeight(func() float32 {
				window := c.Size().Get().Height
				maxH := cfg.getMaxHeight()
				if window > 0 {
					maxH = min(maxH, window*0.6)
				}
				return maxH
			})).ScrollbarAxes(false, true).Style(sty.Gap(m.panelGap))
			scroll.Children(func() {
				ui.Dynamic(func() {
					q := strings.ToLower(strings.TrimSpace(search.Get()))
					var lastGroup string
					shown := 0
					for i, it := range items {
						idx, item := i, it
						if q != "" && !strings.Contains(strings.ToLower(item.Label), q) && !strings.Contains(strings.ToLower(item.Group), q) {
							continue
						}
						if item.Divider && shown > 0 {
							ui.Box().Style(sty.Width(sty.Fill), sty.Height(1), sty.Margin(4, 6), sty.Background(func() sty.Color { return readTheme().Border })).AccessHidden(true)
						}
						if item.Group != "" && item.Group != lastGroup {
							lastGroup = item.Group
							ui.Text(item.Group).Style(sty.FontSize(11), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.Padding(4, m.itemPadX, 2, m.itemPadX), sty.SingleLine(true))
						}
						shown++
						hov := ui.NewSignal(false)
						isSel := func() bool { return selected.Get() == idx }
						row := ui.ButtonBase().Role(ui.RoleOption).Label(item.Label).Selected(isSel).Disabled(item.Disabled).OnHover(hov.Set).Style(
							sty.Width(sty.Fill), sty.Height(m.itemHeight), sty.Padding(0, m.itemPadX), sty.Gap(m.itemGap), sty.Radius(m.itemRadius),
							sty.Direction(sty.Horizontal), sty.Align(sty.Center), sty.Cursor(sty.CursorPointer),
							sty.Background(func() sty.Color {
								if isSel() {
									return readTheme().State
								}
								if hov.Get() && !item.Disabled {
									return readTheme().Hover
								}
								return sty.Transparent
							}),
							sty.Opacity(func() float32 {
								if item.Disabled {
									return 0.45
								}
								return 1
							}),
						)
						row.Children(func() {
							if icons {
								ui.Box().Style(sty.Width(m.icon), sty.Height(m.icon), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
									if spec := icon.Resolve(item.LeadingIcon, item.Leading); spec.IsSet() {
										spec.Mount(icon.MountOptions{Size: m.icon, Within: row})
									}
								})
							}
							ui.Text(item.Label).Style(sty.FontSize(m.font), sty.Grow(1), sty.Shrink(1), sty.SingleLine(true), sty.Ellipsis("…"), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
							ui.Show(isSel, func() {
								ui.Icon(check).Style(sty.Width(m.check-2), sty.Height(m.check-2), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
							})
						})
						if !item.Disabled {
							row.OnClick(func() {
								prev := selected.Peek()
								selected.Set(idx)
								opened.Set(false)
								if idx != prev {
									trigger.SetChanged()
								}
							})
						}
					}
					if shown == 0 {
						ui.Text("No matches").Style(sty.Padding(8, m.itemPadX), sty.FontSize(m.font-1), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
					}
				})
			})
		})
	}, popOpts...)
}
