// Package dropdown draws Solid Glass's select — a field of clear glass that
// opens a pane of the thickest glass, with the options lying on it — for
// mygo's native UI.
//
// Go keeps select for itself, so the package is named for the control it
// draws:
//
//	size := 1
//	dropdown.New(c, &size, []dropdown.Item{
//		{Label: "Small"},
//		{Label: "Medium", Leading: grid},
//		{Label: "Large"},
//		{Label: "Extra large", Disabled: true},
//	}, dropdown.Name("Size"), dropdown.Placeholder("Choose a size"))
//	switch size {
//	case 0:
//		app.small(c)
//	…
//	}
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
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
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
//	dropdown.New(c, &size, dropdown.Labels("Small", "Medium", "Large"))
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

// Placeholder is what the trigger shows while no option is chosen.
func Placeholder(text string) Option {
	return optionFunc(func(cfg *config) { cfg.placeholder = text })
}

// Name is the name screen readers give the trigger, "Select" by default.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Disabled disables the select: it takes neither clicks nor the focus, and
// mygo draws it at half opacity, as the design system does.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// Invalid draws the trigger in the color of failure, with the quiet ring the
// design system gives an invalid field.
func Invalid(invalid bool) Option {
	return optionFunc(func(cfg *config) { cfg.invalid = invalid })
}

// Clearable shows a clear button on the trigger whenever an option is selected,
// allowing the user to reset the selection to -1.
func Clearable(clearable bool) Option {
	return optionFunc(func(cfg *config) { cfg.clearable = clearable })
}

// MaxHeight sets the maximum height of the options popup in DIPs (320 by
// default).
func MaxHeight(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.maxHeight = dips })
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
// needed to take a select back from another face.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the trigger and the popup with mygo's glass plugin instead of
// the stylesheet's panes: what is behind them shows through, frosted and bent
// near their edges, with the plugin's rim. Behaviour, sizes, type and
// accessibility are unchanged.
//
//	dropdown.New(c, &size, items, dropdown.Liquid(true))
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the trigger and the popup with goglass's own Liquid Glass, the
// reference implementation's optics: a clear trigger, and a frosted popup with
// a clearer option lying on it.
//
//	dropdown.New(c, &size, items, dropdown.Lens(true))
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Face builds the three materials a glass select is drawn with: the trigger's,
// the popup's, and the highlighted option's.
type Face func(t theme.Theme) (trigger, popup, option ui.Material)

// LiquidWith draws the trigger, the popup and the highlighted option with
// materials of the caller's, for another glass: goglass's liquid package, a
// tuned glass plugin, or a material that follows the window's own appearance.
//
//	dropdown.New(c, &size, items, dropdown.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
//		return glass.Glass{Style: glass.Clear}, glass.Glass{}, glass.Glass{Style: glass.Clear}
//	}))
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = face
	})
}

// OnChange runs fn with the index of the option chosen, as the pointer or the
// keys choose another. The app can read the same change with Changed on the
// returned select.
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

type config struct {
	size              Size
	placeholder       string
	name              string
	disabled          bool
	invalid           bool
	clearable         bool
	maxHeight         float32
	searchable        bool
	searchPlaceholder string
	pill              bool
	skin              skin
	face              Face
	onChange          func(int)
}

// Dropdown is a built select. It is a ui.Element — the trigger — so Changed,
// Focused and the rest of mygo's API still apply to it. Its options are read by
// assistive technology as a list box, each with the role of an option.
type Dropdown struct {
	ui.Element
	cfg      config
	selected *int
	parts    ui.SelectParts[int]
}

// Selected returns the index of the option chosen, or a negative number while
// none is.
func (d Dropdown) Selected() int {
	if d.selected == nil {
		return -1
	}
	return *d.selected
}

// Open reports whether the popup shows.
func (d Dropdown) Open() bool { return d.parts.Open() }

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

// state is what a select remembers from one frame to the next: whether the
// popup was open, so that it grows in only as it opens rather than on every
// frame, and the current search query while open. It lives in the trigger's
// local state.
type state struct {
	shown bool
	query string
}

// New builds a select of items, of which *selected is the index of the option
// chosen. An index below zero chooses nothing, and the trigger shows
// Placeholder. Use c.Key(id) before construction when the select needs a stable
// key.
func New(c *ui.Context, selected *int, items []Item, opts ...Option) Dropdown {
	cfg := config{size: MD, name: "Select"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selected == nil {
		return Dropdown{}
	}

	parts := ui.SelectBase(c, selected)
	el := parts.Trigger
	if !el.Valid() {
		return Dropdown{selected: selected, parts: parts}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size, t)
	if cfg.pill {
		m.radius = m.height / 2
		m.padX += 4
		m.padXIcon += 3
		m.itemRadius = m.itemHeight / 2
		m.itemPadX += 3
		m.panelRadius = m.itemRadius + m.panelPadding
	}
	// Every option reserves the same icon column when any of them has an icon,
	// so that the labels share one left edge however long they are.
	icons := false
	for _, item := range items {
		if item.Leading != nil {
			icons = true
			break
		}
	}
	padL := m.padX
	if icons {
		padL = m.padXIcon
	}

	triggerMat, popupMat, optionMat := materials(t, cfg)
	el.Shrink(0).
		Height(m.height).
		Padding(0, m.padX, 0, padL).
		Radius(m.radius).
		Gap(m.gap).
		Justify(ui.Start).
		AlignItems(ui.Center).
		FocusRing(false).
		DimDisabled(false).
		Cursor(ui.CursorPointer)
	if cfg.name != "" {
		el.Label(cfg.name)
	}
	if cfg.disabled {
		el.Disabled(true)
	}
	if cfg.invalid {
		el.Invalid(true)
	}

	focused := el.Focused() && !cfg.disabled
	border := t.FieldEdge
	switch {
	case cfg.invalid:
		border = t.Destructive
	case focused:
		border = t.FocusLine
	case triggerMat != nil:
		border = ui.Transparent
	}
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	border = el.AnimateColor("gg:border", border, a)
	on := el.AnimateTo("gg:on", boolFloat(!cfg.disabled), a)
	if on < 1 {
		el.Opacity(opacity + (1-opacity)*on)
	}

	button, held := el.PressedButton()
	gs, gx, gy := glow.Apply(el, held && button == 0 && !cfg.disabled)
	// The room inside the hairline, where the glow is lit.
	inside := func(r ui.Rect) ui.Rect {
		return ui.Rect{X: r.X + t.Hairline, Y: r.Y + t.Hairline,
			W: max(r.W-2*t.Hairline, 0), H: max(r.H-2*t.Hairline, 0)}
	}
	if triggerMat != nil {
		el.Material(triggerMat).Border(t.Hairline, border)
		if gs > 0.004 {
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				glow.Draw(p, inside(r), max(m.radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			})
		}
	} else {
		if t.ControlBlur > 0 {
			el.Material(glass.Blur{Radius: t.ControlBlur})
		}
		// Reserve the hairline in layout. The face paints it around the fill.
		el.Border(t.Hairline, ui.Transparent)
		fill := t.Field
		if cfg.disabled {
			fill = t.Input.Alpha(opacity)
		}
		if t.ControlBlur <= 0 {
			fill = face.FlatFill(c, fill)
		}
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, m.radius, t.Hairline, fill, border, []face.Line{{Y: t.Hairline, C: t.FieldRim}}, 1)
			if gs > 0.004 {
				glow.Draw(p, inside(r), max(m.radius-t.Hairline, 0), r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
	}
	invalidRing := el.AnimateTo("gg:invalid", boolFloat(cfg.invalid),
		ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
	if invalidRing > 0.01 {
		color := theme.Solid(t.Destructive, 20).Alpha(invalidRing)
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			d := float32(ringWidth)
			p.Stroke(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, color, m.radius+d, d)
		})
	}

	st := ui.Local(el, "gg:dropdown", func() state { return state{} })
	cleared := triggerContent(c, t, m, el, selected, items, cfg, icons, parts.Open(), a)
	if st != nil && !parts.Open() {
		st.shown = false
		st.query = ""
	}
	parts.Popup(func(panel ui.Element) {
		popup(c, t, m, cfg, panel, &parts, items, *selected, icons, st, el, popupMat, optionMat)
	})
	// The trigger follows a press on itself a little, as a field does; the
	// options of the popup are the popup's, not the trigger's.
	if !cfg.disabled {
		follow.Apply(c, el, el, follow.Options{
			Max:    1.2,
			Deform: 0.035,
			NoGrow: isInteractiveMaterial(triggerMat),
		})
	}

	if cleared {
		el.SetChanged()
	}
	d := Dropdown{Element: el, cfg: cfg, selected: selected, parts: parts}
	if el.Changed() && cfg.onChange != nil {
		cfg.onChange(*selected)
	}
	return d
}

// triggerContent builds the row inside the trigger: the icon of the option
// chosen, its label or the placeholder, an optional clear button, and the
// chevron that turns as the popup opens.
func triggerContent(c *ui.Context, t theme.Theme, m metrics, el ui.Element, selected *int, items []Item, cfg config, icons, open bool, a ui.Animation) bool {
	var item Item
	chosen := *selected >= 0 && *selected < len(items)
	if chosen {
		item = items[*selected]
	}
	label, value, color := cfg.placeholder, cfg.placeholder, t.MutedText
	if chosen {
		// An option shown as an icon alone keeps its icon and is named by
		// Name, as a tab or a sidebar item is.
		label, value, color = item.Label, item.Name, t.Foreground
		if label != "" {
			value = label
		}
	}
	// Screen readers read the choice, not the index it is held as.
	el.Value(value)
	el.TextColor(el.AnimateColor("gg:text", color, a))
	cleared := false
	el.Children(func() {
		if icons {
			slot := ui.Box(c).Size(m.icon, m.icon).Shrink(0).Justify(ui.Center).AlignItems(ui.Center)
			if item.Leading != nil {
				slot.Children(func() { ui.Icon(c, item.Leading).Size(m.icon, m.icon) })
			}
		}
		if label != "" {
			ui.Text(c, label).FontSize(m.font).FontWeight(500).Grow(1).SingleLine()
		} else {
			ui.Spacer(c).Grow(1)
		}
		if cfg.clearable && !cfg.disabled && chosen {
			btn := ui.ButtonBase(c).Size(m.chevron, m.chevron).Shrink(0).Radius(999).
				Justify(ui.Center).AlignItems(ui.Center).
				Cursor(ui.CursorPointer).FocusRing(false).Label("Clear").
				TextColor(t.MutedText)
			if btn.Hovered() {
				btn.TextColor(t.Foreground)
			}
			btn.Children(func() {
				ui.Icon(c, clearIcon).Size(m.chevron-4, m.chevron-4)
			})
			if btn.Clicked() {
				*selected = -1
				cleared = true
			}
		}
		turn := float32(0)
		if open {
			turn = 180
		}
		angle := el.AnimateTo("gg:chevron", turn, chevronSpring)
		box := ui.Box(c).Size(m.chevron, m.chevron).Shrink(0).Justify(ui.Center).AlignItems(ui.Center)
		box.Children(func() {
			ui.Icon(c, chevron).Size(m.chevron-2, m.chevron-2).Rotate(angle).TextColor(t.MutedText)
		})
	})
	return cleared
}

// popup builds the panel of options: the thickest pane, with the options lying
// on it in a scroll container, and the highlighted one wearing the one state.
func popup(c *ui.Context, t theme.Theme, m metrics, cfg config, panel ui.Element, parts *ui.SelectParts[int], items []Item, selected int, icons bool, st *state, trigger ui.Element, popupMat, optionMat ui.Material) {
	panel.Padding(m.panelPadding).Gap(m.panelGap).Radius(m.panelRadius).FocusRing(false)
	// The thickest pane stands further off the page than a card: its shade is
	// wide and soft, and its lift short and close.
	panel.Shadow(0, 24, 60, -18, t.Shade).Shadow(0, 6, 16, -6, t.Lift)
	if popupMat != nil {
		// A glass popup paints its own rim and tone; the panel is the material.
		panel.Material(popupMat)
	} else {
		face.ApplyPane(c, panel, t.Blur, t.Popover)
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			face.Draw(p, r, m.panelRadius, 0, ui.Color{}, ui.Color{}, []face.Line{
				{Y: t.Hairline, C: t.Rim},
				{Y: -t.Hairline, C: t.PopoverUnder},
			}, 1)
			face.Ring(p, r, m.panelRadius, t.Hairline, t.PopoverEdge)
		})
	}

	// The pane unfolds from the trigger as it opens, rather than appearing
	// whole: it starts a little smaller and higher, and eases out to its box.
	pop := float32(1)
	if st != nil {
		if !st.shown {
			st.shown = true
			trigger.Jump("gg:pop", 0)
		}
		pop = trigger.AnimateTo("gg:pop", 1, popSpring)
	}
	panel.Opacity(pop).
		Translate(0, -4*(1-pop)).
		Scale(1-popScale+popScale*pop, 1-popScale+popScale*pop).
		TransformOrigin(0.5, 0)

	if cfg.searchable && st != nil {
		placeholder := cfg.searchPlaceholder
		if placeholder == "" {
			placeholder = "Search…"
		}
		ui.Row(c).Height(m.itemHeight).Padding(0, m.itemPadX).Gap(m.itemGap).
			AlignItems(ui.Center).Radius(m.itemRadius).
			Background(t.Muted).Border(t.Hairline, t.Border).
			Children(func() {
				ui.Icon(c, searchIcon).Size(m.icon-2, m.icon-2).TextColor(t.MutedText)
				ui.TextInputBase(c, &st.query).Grow(1).FillHeight().
					Padding(2, 0).Background(ui.Transparent).Border(0, ui.Transparent).
					TextColor(t.Foreground).Placeholder(placeholder).PlaceholderColor(t.MutedText).
					CaretColor(t.Foreground).FontSize(m.font).FocusRing(false).Label("Search options")
			})
	}

	_, window := c.Size()
	maxHeight := float32(maxPopup)
	if cfg.maxHeight > 0 {
		maxHeight = cfg.maxHeight
	}
	if window > 0 {
		maxHeight = min(maxHeight, window*0.6)
	}
	scroll := ui.Scroll(c).
		MaxHeight(maxHeight).
		ScrollbarAxes(false, true).
		Gap(m.panelGap)
	var rows []ui.Element
	highlight := -1
	query := ""
	if cfg.searchable && st != nil {
		query = strings.ToLower(strings.TrimSpace(st.query))
	}
	scroll.Children(func() {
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
				ui.Box(c).Height(t.Hairline).FillWidth().Background(t.Border).Margin(2, m.itemPadX)
			}
			if item.Group != "" && item.Group != lastGroup {
				lastGroup = item.Group
				head := ui.Text(c, item.Group).
					FontSize(m.font-2).FontWeight(600).
					TextColor(theme.Solid(t.Foreground, 55)).
					Padding(4, m.itemPadX, 2, m.itemPadX).
					SingleLine().Role(ui.RoleHeading).Level(2)
				if len(rows) > 0 {
					head.Margin(4, 0, 0, 0)
				}
			}
			row := option(c, t, m, parts, i, item, selected, icons)
			rows = append(rows, row)
			if row.Highlighted() && !item.Disabled {
				highlight = len(rows) - 1
			}
		}
		if len(rows) == 0 && query != "" {
			ui.Row(c).Height(m.itemHeight).Padding(0, m.itemPadX).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "No matches").FontSize(m.font).TextColor(t.MutedText).SingleLine()
			})
		}
	})
	// The highlight is one pane that slides from option to option, as the tab
	// bar's and the sidebar's panes do, rather than a fill appearing on each.
	ps := ui.Local(scroll, "gg:dropdown-pane", func() paneState { return paneState{} })
	paintPane(t, m, panel, scroll, rows, highlight, ps, optionMat)
}

// paneState is where the highlight pane is, in the scroll's coordinates, from
// one frame to the next.
type paneState struct {
	started    bool // the pane has taken its first target
	x, y, w, h float32
}

// paintPane follows the option highlighted with the one state, sliding there
// on a spring, and paints it in the scroll's draw pass, beneath the options.
func paintPane(t theme.Theme, m metrics, panel, scroll ui.Element, rows []ui.Element, highlight int, ps *paneState, optionMat ui.Material) {
	if ps == nil {
		return
	}
	targetShow := float32(0)
	var target ui.Rect
	ready := false
	if highlight >= 0 && highlight < len(rows) {
		targetShow = 1
		if b, ok := localBounds(rows[highlight], scroll); ok {
			target, ready = b, true
		}
	}
	if !ps.started {
		if !ready {
			return
		}
		// The first target is where the pane starts: it does not fly in
		// from the corner as the popup opens. Seed the animation channels so
		// the very first hover transition slides smoothly from here.
		ps.x = scroll.Jump("gg:pane-x", target.X)
		ps.y = scroll.Jump("gg:pane-y", target.Y)
		ps.w = scroll.Jump("gg:pane-w", target.W)
		ps.h = scroll.Jump("gg:pane-h", target.H)
		ps.started = true
		scroll.Jump("gg:pane-show", 0)
	} else if ready {
		// A farther option takes a little longer to reach, as a farther tab
		// takes a longer slide.
		spring := slideSpring(abs(target.Y - ps.y))
		ps.x = scroll.AnimateTo("gg:pane-x", target.X, spring)
		ps.y = scroll.AnimateTo("gg:pane-y", target.Y, spring)
		ps.w = scroll.AnimateTo("gg:pane-w", target.W, spring)
		ps.h = scroll.AnimateTo("gg:pane-h", target.H, spring)
	}
	show := scroll.AnimateTo("gg:pane-show", targetShow, showAnimation)
	pb := panel.LayoutBounds()
	sb := scroll.LayoutBounds()
	scrollOffX, scrollOffY := m.panelPadding, m.panelPadding
	panelW, panelH := pb.W, pb.H
	if pb.W > 0 && pb.H > 0 && sb.W > 0 && sb.H > 0 {
		scrollOffX = sb.X - pb.X
		scrollOffY = sb.Y - pb.Y
	}
	scroll.Draw(func(p *ui.Painter, r ui.Rect) {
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
		radii := corner.ConcentricRadii(inner, cw, ch, corner.Uniform(m.panelRadius), corner.Uniform(m.itemRadius))
		// Clipped to the popup's viewport, so an option scrolled out of
		// sight does not paint its state over the pane's edge.
		p.Clip(r, 0, func() {
			if optionMat != nil {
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
					optionMat.PaintMaterial(p, sbox, sr)
				}
				return
			}
			face.DrawRadii(p, box, radii, 0, fade(t.State, show), ui.Transparent,
				[]face.Line{{Y: t.Hairline, C: fade(t.StateRim, show)}}, 1)
			face.RingRadii(p, box, radii, t.Hairline, fade(t.StateEdge, show))
		})
	})
}

// option builds one option of the popup: its icon, its label, and the check the
// option chosen keeps. The pane behind it is the popup's, so that it slides
// from one option to the next.
func option(c *ui.Context, t theme.Theme, m metrics, parts *ui.SelectParts[int], i int, item Item, selected int, icons bool) ui.Element {
	row := parts.Item(i).
		Height(m.itemHeight).
		Padding(0, m.itemPadX).
		Gap(m.itemGap).
		Justify(ui.Start).
		AlignItems(ui.Center).
		Radius(m.itemRadius).
		FocusRing(false).
		Cursor(ui.CursorPointer)
	if item.Disabled {
		row.Disabled(true).DimDisabled(false).Opacity(opacity)
	}
	if item.Label == "" && item.Name != "" {
		// An option shown as an icon alone is named by Name.
		row.Label(item.Name)
	}
	highlighted := row.Highlighted() && !item.Disabled
	chosen := i == selected
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	color := theme.Solid(t.Foreground, 60)
	if highlighted || chosen {
		color = t.Foreground
	}
	row.TextColor(row.AnimateColor("gg:text", color, a))
	checkOn := row.AnimateTo("gg:check", boolFloat(chosen), a)
	row.Children(func() {
		if icons {
			slot := ui.Box(c).Size(m.icon, m.icon).Shrink(0).Justify(ui.Center).AlignItems(ui.Center)
			if item.Leading != nil {
				slot.Children(func() { ui.Icon(c, item.Leading).Size(m.icon, m.icon) })
			}
		}
		if item.Label != "" {
			ui.Text(c, item.Label).FontSize(m.font).FontWeight(500).Grow(1).SingleLine()
		} else {
			ui.Spacer(c).Grow(1)
		}
		box := ui.Box(c).Size(m.check, m.check).Shrink(0).Justify(ui.Center).AlignItems(ui.Center)
		if checkOn > 0.01 {
			box.Children(func() {
				ui.Icon(c, check).Size(m.check-2, m.check-2).Opacity(checkOn)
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
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Interactive: true}, glass.Glass{}, glass.Glass{Style: glass.Clear}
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
	switch v := m.(type) {
	case glass.Glass:
		return v.Interactive
	case *glass.Glass:
		return v != nil && v.Interactive
	case liquid.Material:
		return v.Interactive
	case *liquid.Material:
		return v != nil && v.Interactive
	}
	return false
}

// fade returns c at k of its alpha, for a state easing in or out.
func fade(c ui.Color, k float32) ui.Color {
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
