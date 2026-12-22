// Package tabs draws a tab bar — a tray of glass with a pane that slides to the
// tab that is chosen, as Liquid Glass's tab bars do — for mygo's native UI.
//
//	t := ui.NewSignal(0)
//	tabs.New(t, []tabs.Item{
//		{Label: "Overview"},
//		{Label: "Analytics"},
//		{Label: "Reports"},
//		{Label: "Settings", Disabled: true},
//	}, tabs.LG)
//
// The bar is glass by default: a pane of mygo's glass, frosted, so that what is
// behind it reads through toned and softened, with a pane of clear glass lying
// on it that the tab chosen shows through. tabs.Solid(true) draws the design
// system's muted tray instead, tabs.Liquid(true) clears the bar and
// tabs.Lens(true) draws both on goglass's own Liquid Glass, while LiquidWith
// puts a material of the caller's on the bar and on its pane. tabs.Stacked(true)
// sets each tab's icon above its label, as a phone's tab bar does, with the bar
// taller to hold them.
//
// tabs.Top and tabs.Bottom dock the bar to a window's top or bottom border: its
// corners on that border square themselves to it, so its sides run straight up
// to the frame, and its pane's bloom stops at the border it meets. Place a
// docked bar flush with that edge; tabs.Floating keeps the bar free in the
// page, rounded on all four corners.
//
// Behaviour — the pointer, the arrows, Home and End, and assistive technology's
// tab list — comes from ui.TabsBase, so a tab bar behaves as mygo's own does.
// At rest the pane is the tab's own size, inside the tray; held down for a
// moment, it blooms past the tray's edge, and let go it starts shrinking at
// once, while the keys move it without the bloom. It stretches, squashes and leans after the tab, and
// follows and deforms with the pointer while it is dragged; a far tab takes a
// longer spring than a near one, and a released pane brakes inside the bar
// rather than running past its edge. The bar itself grows a little under a
// press, its tabs with it, catches more light, and settles back smoothly; a
// soft light follows the pointer while it is held.
package tabs

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a tab bar's height, type and padding.
type Size int

const (
	// SM is 28 DIPs tall with 12.8 DIP text.
	SM Size = iota
	// MD is 32 DIPs tall with 14 DIP text: the default.
	MD
	// LG is 36 DIPs tall with 14 DIP text.
	LG
)

// Sizes lists the sizes of a tab bar.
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

// Side is the edge of the window or pane a tab bar is docked to, where it
// fuses with the border. A Side is an Option itself, as a Size is.
type Side int

const (
	// Floating leaves the bar free in the page, rounded on all four corners:
	// the default.
	Floating Side = iota
	// Top docks the bar to the top border of what holds it: its upper corners
	// square themselves to that border, so its sides run straight down to it,
	// while its lower corners stay rounded.
	Top
	// Bottom docks the bar to the bottom border, with the same square corners
	// and straight sides upside down.
	Bottom
)

func (s Side) String() string {
	switch s {
	case Floating:
		return "floating"
	case Top:
		return "top"
	case Bottom:
		return "bottom"
	}
	return "side(" + strconv.Itoa(int(s)) + ")"
}

// apply makes a Side an Option.
func (s Side) apply(cfg *config) { cfg.side = s }

// Item is one tab of a bar: its label, an icon before it, and whether it can be
// chosen.
type Item struct {
	// Label is what the tab shows and what screen readers call it.
	Label string
	// LabelFunc optionally supplies a reactive label that updates in place
	// without rebuilding the tab bar or interrupting its slide spring. When
	// non-nil, it takes precedence over Label.
	LabelFunc func() string
	// Name is what screen readers call a tab shown as an icon alone, with no
	// label. A tab with a label is named by it.
	Name string
	// Leading is an icon before the label, or above it on a bar built with
	// Stacked(true). A tab keeps its padding on all sides.
	Leading *ui.SVG
	// Badge is an optional short status or count pill shown beside the label.
	Badge string
	// BadgeFunc optionally supplies a reactive badge string that updates in
	// place without rebuilding the tab bar or interrupting its slide spring.
	// When non-nil, it takes precedence over Badge.
	BadgeFunc func() string
	// Disabled leaves the tab out of the pointer's and the keys' way, at half
	// opacity.
	Disabled bool
	// DisabledFunc optionally supplies a reactive disabled state that updates
	// in place. When non-nil, it takes precedence over Disabled.
	DisabledFunc func() bool
}

// Labels makes items of labels alone, for the common bar:
//
//	tabs.New(t, tabs.Labels("Overview", "Analytics", "Reports"))
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, label := range labels {
		items[i].Label = label
	}
	return items
}

// Option configures a tab bar before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Solid draws the bar and its pane as the stylesheet does: a muted tray with a
// pane of clear glass lying in it. The bar is glass by default, so Solid(true)
// is only needed for the stylesheet's tray; Solid(false) takes a bar back to
// the default.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the bar and its pane with mygo's glass plugin, its bar left
// clear rather than frosted: what is behind them shows through, bent near their
// edges, with the plugin's rim. Behaviour, sizes, type and accessibility are
// unchanged. Supports reactive ui.BoolValue.
//
//	tabs.New(t, items, tabs.Liquid(true))
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the bar and its pane with goglass's own Liquid Glass, the
// reference implementation's optics: a frosted bar, and a clearer pane that
// slides on it. Supports reactive ui.BoolValue.
//
//	tabs.New(t, items, tabs.Lens(true))
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the tab bar's surface material family (Default/Frosted, Solid,
// Liquid, or Lens) and updates it in place without rebuilding the bar or
// interrupting slide animations when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Face builds the two materials a glass tab bar is drawn with: the bar's, and
// the pane under the chosen tab.
type Face func(t theme.Theme) (bar, pane ui.Material)

// LiquidWith draws the bar and its pane with materials of the caller's, for
// another glass: goglass's liquid package, a tuned glass plugin, or a material
// that follows the window's own appearance.
//
//	tabs.New(t, items, tabs.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material) {
//		return glass.Glass{Style: glass.Clear}, glass.Glass{Style: glass.Regular}
//	}))
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// Stacked puts each tab's icon above its label instead of before it, as a
// phone's tab bar does, and makes the bar taller to hold the two: 40, 46 and 52
// DIPs for SM, MD and LG, with the tabs 34, 40 and 46. The type steps down to a
// caption's, and a tab without an icon shows its label alone, still centered in
// the taller tab.
//
//	tabs.New(t, items, tabs.Stacked(true))
func Stacked(stacked bool) Option {
	return optionFunc(func(cfg *config) { cfg.stacked = stacked })
}

// Equal distributes tabs evenly across the bar's width, like a segmented
// control filling a panel or form header.
func Equal(equal bool) Option {
	return optionFunc(func(cfg *config) { cfg.equal = equal })
}

// Name is the name screen readers give the tab list. "Sections" by default, as
// the reference's tab bar has it.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// OnChange runs fn with the index of the tab chosen, as the pointer or the keys
// choose another. The app can read the same change with OnChange on the returned
// bar.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Pill controls whether the tab bar and its sliding pane are rounded into
// capsules (true) or rounded rectangles (false). When omitted, glass skins use
// capsules and Solid uses rounded rectangles.
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) {
		cfg.pill = pill
		cfg.pillSet = true
	})
}

type skin int

const (
	// skinFrost is the default: a frosted bar of mygo's glass, and a pane of
	// clear glass on it.
	skinFrost skin = iota
	// skinSolid is the stylesheet's tray, drawn without a backdrop filter.
	skinSolid
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	size     Size
	name     string
	side     Side
	skin     skin
	skinFunc func() theme.Skin
	face     Face
	stacked  bool
	equal    bool
	pill     bool
	pillSet  bool
	onChange func(int)
}

func (cfg config) resolveSkin() skin {
	if cfg.skin == skinCustom {
		return skinCustom
	}
	if cfg.skinFunc != nil {
		switch cfg.skinFunc() {
		case theme.SkinSolid:
			return skinSolid
		case theme.SkinLiquid:
			return skinLiquid
		case theme.SkinLens:
			return skinLens
		default:
			return skinFrost
		}
	}
	return cfg.skin
}

func (cfg config) isCapsule() bool {
	if cfg.pillSet {
		return cfg.pill
	}
	return cfg.resolveSkin() != skinSolid
}

func itemLabel(it Item) func() string {
	if it.LabelFunc != nil {
		return it.LabelFunc
	}
	s := it.Label
	return func() string { return s }
}

func itemBadge(it Item) func() string {
	if it.BadgeFunc != nil {
		return it.BadgeFunc
	}
	s := it.Badge
	return func() string { return s }
}

func itemDisabled(it Item) func() bool {
	if it.DisabledFunc != nil {
		return it.DisabledFunc
	}
	d := it.Disabled
	return func() bool { return d }
}

// Tabs is a built tab bar. It is a ui.Element — the tab list — so OnChange,
// Focused and the rest of mygo's API still apply to it. Its tabs are read by
// assistive technology as a tab list, each with the role of a tab.
type Tabs struct {
	pane *state
	ui.Element
	cfg      config
	selected *ui.Signal[int]
}

// Selected returns the index of the tab chosen.
func (t Tabs) Selected() int {
	if t.selected == nil {
		return 0
	}
	return t.selected.Get()
}

// metrics are the distances a size is laid out by, in DIPs.
type metrics struct {
	bar, tab, pad, radius, tabRadius, padX, gap, font, icon float32
}

func metricsFor(s Size, t theme.Theme, capsule, stacked bool) metrics {
	m := metrics{bar: 32, tab: 26, pad: 3, padX: 6, gap: 6, font: 14, icon: 16}
	switch s {
	case SM:
		m.bar, m.tab, m.padX, m.gap, m.font, m.icon = 28, 22, 6, 4, 12.8, 14
	case LG:
		m.bar, m.tab, m.padX, m.gap, m.font, m.icon = 36, 30, 12, 6, 14, 16
	}
	if stacked {
		// An icon above a caption needs the height of both and a little air:
		// the tray grows with the tabs, and the type keeps its margins.
		switch s {
		case SM:
			m.bar, m.tab, m.padX, m.gap, m.font, m.icon = 40, 34, 10, 2, 11, 14
		case MD:
			m.bar, m.tab, m.padX, m.gap, m.font, m.icon = 46, 40, 12, 3, 12, 16
		case LG:
			m.bar, m.tab, m.padX, m.gap, m.font, m.icon = 52, 46, 14, 3, 13, 18
		}
	}
	if capsule {
		m.radius, m.tabRadius = m.bar/2, m.tab/2
	} else {
		m.radius, m.tabRadius = t.Radius, t.ControlRadius
	}
	return m
}

// transition is how long a tab's type and the focus take to follow their state.
const transition = 150 * time.Millisecond

// barRadii returns the bar's four corner radii (top-left, top-right,
// bottom-right, bottom-left): all four rounded on a floating bar, and the
// docked side squared where the bar meets the border it fuses with.
func barRadii(side Side, radius float32) [4]float32 {
	r := corner.Uniform(radius)
	switch side {
	case Top:
		r[0], r[1] = 0, 0
	case Bottom:
		r[2], r[3] = 0, 0
	}
	return r
}

// scaleOrigin is where the bar grows from under a press, from 0 at its top to 1
// at its bottom: the border a docked bar fuses with, so it never lifts off it.
func scaleOrigin(side Side) float32 {
	switch side {
	case Top:
		return 0
	case Bottom:
		return 1
	}
	return 0.5
}

// flushDocked squares the pane's corners on the side where it has reached the
// border its bar is docked to, so a bloomed pane runs out at the edge instead
// of rounding inside it. pane and bar are in the same coordinates.
func flushDocked(radii *[4]float32, pane, bar ui.Rect, side Side) {
	const eps = 0.5
	switch side {
	case Top:
		if pane.Y <= bar.Y+eps {
			radii[0], radii[1] = 0, 0
		}
	case Bottom:
		if pane.Y+pane.H >= bar.Y+bar.H-eps {
			radii[2], radii[3] = 0, 0
		}
	}
}

// The bar's press: how much it grows and how far its pane blooms past its tab.
const (
	pressScale   = 1.03
	paneOverhang = 9
)

// New builds a tab bar of items, where selected holds the index of the tab
// chosen. Clicking or pressing arrow keys automatically writes the chosen
// index back to selected and invokes OnChange (unlike segmented.New, which is
// strictly controlled).
func New(selected *ui.Signal[int], items []Item, opts ...Option) Tabs {
	c := ui.Current()
	cfg := config{size: MD, name: "Sections"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selected == nil {
		return Tabs{}
	}

	readTheme := theme.Track(c)
	parts := ui.TabsBase(selected)
	if !parts.List.Valid() {
		return Tabs{Element: parts.List, selected: selected}
	}
	m := metricsFor(cfg.size, ui.Untrack(readTheme), cfg.isCapsule(), cfg.stacked)
	// Clip keeps the tabs inside the tray. The pane is not a child: it is
	// painted in the list's draw callback, before that clip, and may stand
	// past the tray's edge.
	list := parts.List.Style(sty.Shrink(0), sty.Height(m.bar), sty.Padding(m.pad), sty.Dynamic(func() sty.Attr {
		r := barRadii(cfg.side, metricsFor(cfg.size, readTheme(), cfg.isCapsule(), cfg.stacked).radius)
		return sty.Radius(r[0], r[1], r[2], r[3])
	}), sty.Align(sty.Center)).
		FocusRing(false).Style(sty.Origin(0.5, scaleOrigin(cfg.side)), sty.Overflow(sty.Clip))
	list.Label(cfg.name)

	curSkin := ui.Untrack(cfg.resolveSkin)
	t0 := ui.Untrack(readTheme)
	bar, pane := materialsFor(t0, curSkin, cfg.face)
	bar = liquid.PreserveInteraction(bar, nil)
	solidPane := func(t theme.Theme, sk skin) ui.Material {
		if sk == skinSolid {
			fill := t.Panel
			if t.Dark {
				fill = t.Card
			}
			return face.Pane(t.Blur, fill)
		}
		return nil
	}
	if bar != nil {
		list.Material(bar)
	} else if sp := solidPane(t0, curSkin); sp != nil {
		list.Material(sp)
	}
	hasBar := ui.NewSignal(bar != nil)
	list.Style(sty.Dynamic(func() sty.Attr {
		if hasBar.Get() {
			return sty.Of(sty.Background(sty.Color{}), sty.Shadow(sty.BoxShadow{}))
		}
		t := readTheme()
		if cfg.side == Floating {
			return sty.Of(
				sty.Background(sty.Color{}),
				sty.Shadow(
					sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact},
					sty.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -14, Color: t.Shade},
				),
			)
		}
		return sty.Of(sty.Background(sty.Color{}), sty.Shadow(sty.BoxShadow{}))
	}))
	type skinTheme struct {
		t theme.Theme
		s skin
	}
	ui.Watch(func() skinTheme {
		return skinTheme{t: readTheme(), s: cfg.resolveSkin()}
	}, func(next, prev skinTheme) {
		curSkin = next.s
		b, p := materialsFor(next.t, next.s, cfg.face)
		pane = p
		if next.s != prev.s || next.s == skinCustom || (next.s == skinSolid && (next.t.Dark != prev.t.Dark || next.t.Blur != prev.t.Blur || next.t.Card != prev.t.Card)) {
			b = liquid.PreserveInteraction(b, bar)
			bar = b
			if b != nil {
				list.Material(b)
			} else {
				list.Material(solidPane(next.t, next.s))
			}
			hasBar.Set(b != nil)
		}
		list.Repaint()
	})

	s := &state{motion: lifted.NewPane(), press: -1, scale: 1, focusIdx: -1}
	s.side = cfg.side
	s.disabled = make([]bool, len(items))
	disabledFns := make([]func() bool, len(items))
	for i, item := range items {
		disabledFns[i] = itemDisabled(item)
		s.disabled[i] = ui.Untrack(disabledFns[i])
	}

	var elems []ui.Element
	list.Children(func() {
		for i, item := range items {
			labelFn := itemLabel(item)
			badgeFn := itemBadge(item)
			disFn := disabledFns[i]
			tab := parts.Tab().Style(sty.Height(m.tab), sty.Padding(0, m.padX), sty.Radius(func() float32 { return metricsFor(cfg.size, readTheme(), cfg.isCapsule(), cfg.stacked).tabRadius }), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Gap(m.gap)).
				FocusRing(false).Style(sty.Cursor(sty.CursorPointer))
			if cfg.equal {
				tab.Style(sty.Grow(1))
			}
			if cfg.stacked {
				// A column centers the icon and the label as one group in the
				// taller tab; a tab without a label, or without an icon, is
				// still centered.
				tab.Style(sty.Direction(sty.Vertical))
			}
			if item.DisabledFunc != nil {
				tab.Disabled(disFn)
			} else if item.Disabled {
				tab.Disabled(true)
			}
			if item.LabelFunc != nil {
				name := item.Name
				tab.Label(func() string {
					if s := labelFn(); s != "" {
						return s
					}
					return name
				})
			} else {
				switch {
				case item.Label != "":
					tab.Label(item.Label)
				case item.Name != "":
					tab.Label(item.Name)
				}
			}
			tab.Children(func() {
				if item.Leading != nil {
					ui.Icon(item.Leading).Style(sty.Width(m.icon), sty.Height(m.icon))
				}
				if item.LabelFunc != nil {
					ui.Show(func() bool { return labelFn() != "" }, func() {
						ui.Text(labelFn).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.SingleLine(true))
					})
				} else if item.Label != "" {
					ui.Text(item.Label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.SingleLine(true))
				}
				if item.BadgeFunc != nil {
					ui.Show(func() bool { return badgeFn() != "" }, func() {
						ui.Box().Style(sty.Padding(1, 5), sty.Radius(999), sty.Background(func() sty.Color { return readTheme().Secondary }), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
							ui.Text(badgeFn).Style(sty.FontSize(max(m.font-3, 10)), sty.FontWeight(600), sty.SingleLine(true))
						})
					})
				} else if item.Badge != "" {
					ui.Box().Style(sty.Padding(1, 5), sty.Radius(999), sty.Background(func() sty.Color { return readTheme().Secondary }), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						ui.Text(item.Badge).Style(sty.FontSize(max(m.font-3, 10)), sty.FontWeight(600), sty.SingleLine(true))
					})
				}
			})
			elems = append(elems, tab)
		}
	})

	// A tab's type follows the choice, the pointer and the keys.
	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	for i, tab := range elems {
		hover := ui.NewSignal(false)
		tab.OnHover(hover.Set)
		disFn := disabledFns[i]
		color := ui.AnimateColorTo(func() sty.Color {
			t := readTheme()
			if selected.Get() == i || hover.Get() && !disFn() {
				return t.Foreground
			}
			return theme.Solid(t.Foreground, 60)
		}, a)
		tab.Style(sty.TextColor(color.Get))
	}
	b := &Tabs{Element: list, cfg: cfg, selected: selected, pane: s}
	if cfg.onChange != nil {
		list.OnChange(func() { cfg.onChange(selected.Peek()) })
	}
	feedback := lifted.NewFeedback()

	list.Style(sty.Scale(feedback.Lift.Get))
	active := func(p *ui.Painter) bool {
		return !p.Preferences().ReduceTransparency && curSkin != skinSolid && pane != nil && s.ready && s.w > 0 && s.h > 0 && s.bloom > 0.004
	}
	list.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		mt := metricsFor(cfg.size, t, cfg.isCapsule(), cfg.stacked)
		b.draw(p, r, t, mt, s, pane, active(p))
	})
	s.motion.Mount(list, elems, func() { selected.Get() }, func(now time.Time) bool {
		rects := s.rects
		if len(rects) != len(elems) {
			rects = make([]ui.Rect, len(elems))
		}
		ready := len(elems) > 0
		for i, el := range elems {
			r, ok := localBounds(el, list)
			ready = ready && ok
			rects[i] = r
		}
		if ready {
			s.rects = rects
			s.ready = true
			b.track(c, s, elems, rects, now)
		}
		lift := (s.press >= 0 || s.dragging || now.Before(s.pressUntil)) && !c.Preferences().ReduceMotion
		bloom := s.press >= 0 && !now.Before(s.bloomAt) && !c.Preferences().ReduceMotion
		feedback.Update(s.motion, list, elems, lift, bloom, pressScale)
		s.scale = feedback.Lift.Peek()
		s.bloom = feedback.Bloom.Peek()
		s.glow, s.glowX, s.glowY = feedback.Glow.Peek(), feedback.X, feedback.Y
		s.focusIdx = -1
		for i, el := range elems {
			if el.FocusVisible() {
				s.focusIdx = i
			}
		}
		s.motion.Focus.Animate(boolFloat(s.focusIdx >= 0), ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
		s.focus = s.motion.Focus.Peek()
		return feedback.Moving() || s.press >= 0 || now.Before(s.pressUntil)
	}, func(p *ui.Painter) {
		if active(p) {
			t := ui.Untrack(readTheme)
			mt := metricsFor(cfg.size, t, cfg.isCapsule(), cfg.stacked)
			b.paintLiftedLens(p, list, t, mt, s, pane)
		}
	})
	return *b
}

// paintLiftedLens draws a clear refractive lens in an overlay above the tabs
// and sibling elements while the pane is blooming under a press, so backdrop
// refraction samples the already-painted tab labels, icons and surrounding page.
func (b *Tabs) paintLiftedLens(p *ui.Painter, list ui.Element, t theme.Theme, m metrics, s *state, pane ui.Material) bool {
	lb := list.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return false
	}
	lifted.Paint(p, lifted.OverlaySpec{
		Resolve: func() (lifted.Geometry, bool) {
			lb := list.LayoutBounds()
			if lb.W <= 0 || lb.H <= 0 {
				return lifted.Geometry{}, false
			}
			bar := ui.Rect{W: lb.W, H: lb.H}
			box := paneBox(bar, s)
			return lifted.Geometry{
				Host:  list,
				Box:   box,
				Radii: paneRadii(box, bar, m, s, b.cfg.side, b.cfg.isCapsule(), 1),
			}, true
		},
		Bloom:  s.bloom,
		Lean:   clamp(-s.lead*1.5, -18, 18),
		Pane:   pane,
		Shadow: b.cfg.side == Floating,
		Shade:  t.Shade,
	})
	return true
}

func materials(t theme.Theme, cfg config) (ui.Material, ui.Material) {
	return materialsFor(t, cfg.resolveSkin(), cfg.face)
}

// materialsFor returns the bar's material and the pane's for a resolved skin.
// A nil bar is the stylesheet's tray, which New paints itself.
func materialsFor(t theme.Theme, s skin, custom Face) (ui.Material, ui.Material) {
	switch s {
	case skinFrost:
		// The default: a frosted bar and a brighter frosted resting pane so the
		// active tab contrasts clearly; on press it lifts into a crystal-clear lens.
		paneTint := sty.RGB(255, 255, 255).Alpha(0.36)
		if t.Dark {
			paneTint = sty.RGB(255, 255, 255).Alpha(0.18)
		}
		return glass.Glass{Style: glass.Regular, Interactive: true}, glass.Glass{Style: glass.Regular, Tint: paneTint}
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Interactive: true}, glass.Glass{Style: glass.Regular}
	case skinLens:
		// A regular bar, and a frosted nested pane at rest so the chosen tab
		// stands out clearly; on press it lifts into a crystal-clear LiftedLens.
		return liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, Interactive: true,
		}, liquid.Material{
			Style: liquid.Regular, Refraction: 22, Bezel: 14, Specular: true, Nested: true,
		}
	case skinCustom:
		if custom != nil {
			return custom(t)
		}
	}
	return nil, nil
}

// state is what a bar remembers from one frame to the next: where the pane is,
// how far it is stretched, and the drag of a press on a tab. It lives in the
// list element's local state.
type state struct {
	motion *lifted.Pane

	ready    bool // the tabs have been laid out once
	started  bool // the pane has taken its first target
	x, y     float32
	w, h     float32
	rects    []ui.Rect // the tabs' boxes, in the list's coordinates
	disabled []bool    // which tabs take neither the pointer nor the keys

	side Side // the border the bar is docked to, Floating for none

	focus    float32 // the focus mark's eased strength
	focusIdx int     // the tab with the keyboard focus, -1 for none

	dragging bool
	press    int // the tab partway through a press, -1 for none
	startX   float32
	pointerX float32
	grab     float32

	stretch float32
	lead    float32

	// The tab a choice is heading for, and the spring made for that distance:
	// a far tab takes longer to reach, and the spring is chosen once so that
	// it does not change while the pane is on its way.
	slideX, slideW float32
	slide          ui.Animation
	slideSet       bool

	scale        float32   // the whole bar's eased scale
	bloom        float32   // the pane's eased size under a press
	bloomAt      time.Time // when a press has been held long enough to bloom
	glow         float32   // the highlight's eased strength
	glowX, glowY float32   // where the highlight follows the pointer

	pressUntil  time.Time // how long a tap keeps the bar up
	lastChosen  int       // the tab chosen in the frame before
	chosenKnown bool
}

func (b *Tabs) track(c *ui.Context, s *state, elems []ui.Element, rects []ui.Rect, now time.Time) {
	pulse := func() {
		if until := now.Add(motion.PressHold); s.pressUntil.Before(until) {
			s.pressUntil = until
		}
	}
	pressed := s.motion.Held

	if s.press < 0 {
		if pressed >= 0 {
			// A press begins on a tab: remember where, and what of the pane
			// it holds, so that dragging it from the chosen tab keeps the
			// offset.
			s.press = pressed
			pulse()
			// A quick tap passes without the pane's growth: the bloom
			// waits for the press to be held a moment.
			s.bloomAt = now.Add(motion.BloomDelay)
			px := s.motion.Point.X
			s.startX = rects[pressed].X + px
			s.pointerX = s.startX
			s.grab = 0
			if pressed == b.selected.Get() {
				// The pane's middle, from where it is; on a bar whose pane
				// starts in this very frame, from the tab it starts on.
				x, w := s.x, s.w
				if !s.started {
					x, w = rects[pressed].X, rects[pressed].W
				}
				s.grab = s.startX - (x + w/2)
			}
			s.dragging = false
		}
	} else if s.press >= len(elems) {
		// The items shrank while a tab was held: drop the stale press safely.
		s.press = -1
		s.dragging = false
	} else if s.motion.Canceled {
		// The system took the press: choose nothing.
		s.press = -1
		s.dragging = false
	} else if s.motion.Held < 0 {
		// The press ended: a drag chooses the tab under the pointer, where
		// the pane was heading, and a click is TabsBase's to choose.
		if s.dragging {
			if i, ok := nearest(rects, s.disabled, s.pointerX-s.grab); ok {
				if i != b.selected.Get() {
					b.selected.Set(i)
					b.SetChanged()
				}
				elems[i].Focus()
			}
		}
		s.press = -1
		s.dragging = false
	} else {
		// The pointer, in the tab's axes, wherever on the list it goes.
		px := s.motion.Point.X
		s.pointerX = rects[s.press].X + px
		if !s.dragging && abs(s.pointerX-s.startX) > 4 {
			s.dragging = true
		}
	}

	// Preview the pressed tab immediately. TabsBase commits a click on release.
	var spring ui.Animation
	i := b.selected.Get()
	if i < 0 || i >= len(rects) {
		i = 0
	}
	if s.press >= 0 && !s.dragging {
		// A first press can arrive on the first frame with layout bounds.
		// Start the spring at the selection just as on an already painted bar.
		if !s.started {
			s.motion.Jump(rects[i])
			s.x, s.y, s.w, s.h = s.motion.Bounds()
			s.started = true
		}
		i = s.press
	}
	target := rects[i]
	if !s.started {
		s.motion.Jump(target)
		s.x, s.y, s.w, s.h = s.motion.Bounds()
		s.stretch, s.lead = 0, 0
		s.started = true
		if !s.chosenKnown {
			s.lastChosen, s.chosenKnown = b.selected.Get(), true
		}
		return
	}
	if s.dragging {
		if n, ok := nearest(rects, s.disabled, s.pointerX-s.grab); ok {
			target = rects[n]
		}
		if len(rects) > 0 {
			center := clamp(s.pointerX-s.grab,
				rects[0].X+target.W/2,
				rects[len(rects)-1].X+rects[len(rects)-1].W-target.W/2)
			target.X = center - target.W/2
		}
		// A drag follows the pointer closely, whatever the distance.
		s.slideSet = false
		spring = motion.Track
	} else {
		// A choice keeps one spring for its whole slide: a far tab gets a
		// longer one, and it is not remade as the pane closes in.
		if !s.slideSet || target.X != s.slideX || target.W != s.slideW {
			distance := max(abs((target.X+target.W/2)-(s.x+s.w/2)), abs(target.W-s.w))
			s.slide = motion.SlideSpring(distance)
			s.slideX, s.slideW = target.X, target.W
			s.slideSet = true
		}
		spring = s.slide
	}

	s.motion.Move(target, spring)
	s.x, s.y, s.w, s.h = s.motion.Bounds()

	s.started = true
	// The center moves with both the left edge and the width. Its spring
	// velocity stays continuous on retarget and is zero under Reduce Motion.
	velocity := s.motion.X.Velocity() + s.motion.W.Velocity()/2
	s.stretch, s.lead = motion.VelocityDeform(velocity, motion.PaneDeform)
	if !s.chosenKnown {
		s.lastChosen, s.chosenKnown = b.selected.Get(), true
	} else if b.selected.Get() != s.lastChosen {
		// The keys, a click or a drag chose another tab: the bar grows as
		// the pane lands.
		s.lastChosen = b.selected.Get()
		pulse()
	}
}

// paneBox returns the pane's box for a bar at r, from the animated tab. Its
// middle never leaves the first and last tabs, and once the press is over the
// box stays inside the bar's width, so that a long slide brakes instead of
// running past the background.
func paneBox(r ui.Rect, s *state) ui.Rect {
	grow := 2 * paneOverhang * s.bloom
	w, h := motion.StretchSize(s.w+grow, s.h+grow, s.stretch)
	center := s.x + s.w/2
	if n := len(s.rects); n > 0 {
		first, last := s.rects[0], s.rects[n-1]
		center = clamp(center, first.X+first.W/2, last.X+last.W/2)
	}
	box := ui.Rect{
		X: r.X + center - w/2,
		Y: r.Y + s.y + s.h/2 - h/2,
		W: w,
		H: h,
	}
	// Pressed, the pane may stand past the tray; let go or chosen by the
	// keys, it is kept within the bar's sides.
	if s.press < 0 && r.W > 0 {
		if w > r.W {
			w = r.W
			box.W = w
		}
		box.X = clamp(box.X, r.X, r.X+r.W-w)
	}
	// A docked bar's pane never grows past the border it fuses with: its
	// bloom runs out at that edge, so the glass stays on the bar's side of it.
	switch s.side {
	case Top:
		if over := r.Y - box.Y; over > 0 {
			box.Y = r.Y
			box.H = max(box.H-over, 0)
		}
	case Bottom:
		if over := box.Y + box.H - (r.Y + r.H); over > 0 {
			box.H = max(box.H-over, 0)
		}
	}
	return box
}

// drawTrayLines paints the line the stylesheet's tray keeps on the inner edge of
// a docked bar, around the bar's square corners: the lit lower rim on a bar
// docked at the top, and the shade under the upper lip on one docked at the
// bottom. The border the bar fuses with takes the other line, so none is drawn
// along it.
func (b *Tabs) drawTrayLines(p *ui.Painter, r ui.Rect, t theme.Theme, barR [4]float32) {
	if ui.Untrack(b.cfg.resolveSkin) != skinSolid || b.cfg.side == Floating {
		return
	}
	corner.Clip(p, r, barR, func() {
		switch b.cfg.side {
		case Top:
			h := t.Hairline
			if s := p.Scale(); s > 0 {
				h = max(h, 1/s)
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, t.WellRim, 0)
		case Bottom:
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 3}, ui.LinearGradient{
				Angle: 180, // down from the lip
				Stops: []ui.GradientStop{
					{Color: t.WellShade, At: 0},
					{Color: t.WellShade.Alpha(float32(t.WellShade.A) / 255 * 0.35), At: 0.5},
					{Color: sty.Transparent, At: 1},
				},
			}, 0)
		}
	})
}

func paneRadii(box, bar ui.Rect, m metrics, s *state, side Side, capsule bool, scale float32) [4]float32 {
	inner := ui.Rect{X: box.X - bar.X, Y: box.Y - bar.Y, W: box.W, H: box.H}
	var own [4]float32
	if capsule || m.tabRadius >= m.tab/2-0.5 {
		own = corner.Capsule(box.W, box.H)
	} else {
		grow := max(float32(0), (box.H-s.h*scale)/2)
		own = corner.Uniform(min(m.tabRadius*scale+grow, min(box.W, box.H)/2))
	}
	barR := barRadii(side, m.radius)
	for i := range barR {
		barR[i] *= scale
	}
	radii := corner.ConcentricRadii(inner, bar.W, bar.H, barR, own)
	flushDocked(&radii, box, bar, side)
	return radii
}

// draw paints the tray's docked lines, the pane and the focus mark. The
// pane is drawn here, in the list's draw pass, so that the labels paint over it
// and a glass pane reads the tray under it. At rest it is the tab's own size;
// held down, it blooms a few DIPs past the tab on every side, so that it stands
// past the tray's edge — though never past the border a docked bar meets.
func (b *Tabs) draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, s *state, pane ui.Material, lifted bool) {
	barR := barRadii(b.cfg.side, m.radius)
	if ui.Untrack(b.cfg.resolveSkin) == skinSolid && b.cfg.side == Floating {
		face.DrawRadii(p, r, barR, 0, sty.Color{}, sty.Color{}, []face.Line{
			{Y: t.Hairline, C: t.Rim},
			{Spread: t.Hairline, C: t.Inner},
		}, 1)
		face.RingRadii(p, r, barR, t.Hairline, t.Edge)
	}
	if !s.ready || s.w <= 0 || s.h <= 0 {
		return
	}

	box := paneBox(r, s)
	radii := paneRadii(box, r, m, s, b.cfg.side, b.cfg.isCapsule(), 1)
	shadowRadius := max(radii[0], radii[1], radii[2], radii[3])

	_, isLiquid := pane.(liquid.Material)
	activeSkin := ui.Untrack(b.cfg.resolveSkin)
	opaqueSelection := p.Preferences().ReduceTransparency && pane != nil && activeSkin != skinCustom
	if !(lifted && (isLiquid || p.Accelerated())) {
		paint := func() {
			switch activeSkin {
			case skinSolid:
				// Solid skin keeps its tactile frosted-glass character (no
				// backdrop refraction shader): a semi-translucent lifted body,
				// top dome highlight + bottom bounce light, and a crisp rim.
				bloom := clamp(s.bloom, 0, 1)
				drawShadow := func() {
					p.Shadow(box, shadowRadius, 0, 1, 2, 0, t.Contact)
					if bloom > 0.01 {
						p.Shadow(box, shadowRadius, 0, 2+4*bloom, 6+10*bloom, -1, t.Shade.Alpha(0.28*bloom))
					}
				}
				if b.cfg.side == Floating {
					drawShadow()
				} else {
					corner.Clip(p, r, barR, drawShadow)
				}
				fillAlpha := 1 - 0.52*bloom
				pillFill, pillRim := t.Control, t.ControlRim
				if t.Dark {
					pillFill = sty.Oklch(1, 0, 0).Alpha(0.14)
					pillRim = t.Rim
				}
				face.DrawRadii(p, box, radii, t.Hairline, pillFill.Alpha(fillAlpha), t.Edge, []face.Line{{Y: t.Hairline, C: pillRim}}, 1)
				if bloom > 0.01 {
					topSheen, botBounce, rimAlpha := float32(0.32), float32(0.14), float32(0.72)
					if t.Dark {
						topSheen, botBounce, rimAlpha = 0.22, 0.10, 0.48
					}
					corner.Clip(p, box, radii, func() {
						p.FillGradient(box, ui.LinearGradient{
							Angle: 180,
							Stops: []ui.GradientStop{
								{Color: sty.RGB(255, 255, 255).Alpha(topSheen * bloom), At: 0},
								{Color: sty.RGB(255, 255, 255).Alpha(topSheen * 0.24 * bloom), At: 0.36},
								{Color: sty.Transparent, At: 0.62},
								{Color: sty.RGB(255, 255, 255).Alpha(botBounce * bloom), At: 1},
							},
						}, 0)
					})
					corner.Stroke(p, box, radii, max(t.Hairline, 1/p.Scale()), t.Rim.Alpha(rimAlpha*bloom))
				}
			default:
				if opaqueSelection {
					face.OpaqueSelection(p, box, radii)
				} else if pane != nil {
					pane.PaintMaterial(p, box, radii)
				}
			}
		}
		// A pane being pulled leans along its way: a shear of the whole pane, so
		// that its outline bends rather than only widening.
		lean := clamp(-s.lead*1.5, -18, 18)
		if lean != 0 {
			p.Transform(ui.Skewing(lean, 0).Around(box.X+box.W/2, box.Y+box.H/2), paint)
		} else {
			paint()
		}
	}

	// A grown bar catches a little more light: a little over the whole bar,
	// and a soft sheen from its top edge, as if it were lifted toward the
	// window.
	if lit := (s.scale - 1) / (pressScale - 1); lit > 0.01 {
		lit = min(lit, 1)
		a := float32(0.07)
		if t.Dark {
			a = 0.06
		}
		corner.Clip(p, r, barR, func() {
			p.Fill(r, sty.RGB(255, 255, 255).Alpha(0.03*lit), 0)
			p.FillGradient(r, ui.LinearGradient{
				Angle: 180, // down the bar
				Stops: []ui.GradientStop{
					{Color: sty.RGB(255, 255, 255).Alpha(a * lit), At: 0},
					{Color: sty.RGB(255, 255, 255).Alpha(a * 0.35 * lit), At: 0.45},
					{Color: sty.Transparent, At: 0.75},
				},
			}, 0)
		})
	}

	if s.glow > 0.004 {
		glow.DrawRadii(p, r, barR, r.X+s.glowX, r.Y+s.glowY, s.glow, t.Dark)
	}

	if s.focus <= 0.01 || s.focusIdx < 0 || s.focusIdx >= len(s.rects) {
		return
	}
	fr := s.rects[s.focusIdx]
	box = ui.Rect{X: r.X + fr.X, Y: r.Y + fr.Y, W: fr.W, H: fr.H}
	if ui.Untrack(b.cfg.resolveSkin) == skinSolid {
		// A crisp line a DIP off the tab, as the design system draws focus.
		off, width := float32(1), float32(2)
		p.Border(ui.Rect{X: box.X - off - width, Y: box.Y - off - width,
			W: box.W + 2*(off+width), H: box.H + 2*(off+width)}, t.FocusLine.Alpha(s.focus), width, m.tabRadius+off+width)
		p.Border(ui.Rect{X: box.X - off, Y: box.Y - off, W: box.W + 2*off, H: box.H + 2*off}, t.Background.Alpha(s.focus), off, m.tabRadius+off)
		return
	}
	// On glass, the keyboard's mark is the quiet tint of the tab under it, as
	// the reference's tabs light.
	p.Fill(box, t.Foreground.Alpha(0.08*s.focus), m.tabRadius)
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

// nearest returns the tab whose middle is nearest x, which is where a pane
// dragged to x belongs. A disabled tab is not in the way, as the reference's
// drags pass it by.
func nearest(rects []ui.Rect, disabled []bool, x float32) (int, bool) {
	best, found := -1, false
	distance := float32(0)
	for i, r := range rects {
		if r.W <= 0 || i < len(disabled) && disabled[i] {
			continue
		}
		d := abs(r.X + r.W/2 - x)
		if !found || d < distance {
			best, distance, found = i, d, true
		}
	}
	return best, found
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp(v, lo, hi float32) float32 {
	if lo > hi {
		lo, hi = hi, lo
	}
	return min(max(v, lo), hi)
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
