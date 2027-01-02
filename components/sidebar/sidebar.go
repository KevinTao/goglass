// Package sidebar draws Solid Glass's sidebar — titled groups, submenus, and a
// pane that slides to the item chosen — for mygo's native UI.
//
//	s := ui.NewSignal(0)
//	sidebar.NewSections(s, []sidebar.Section{
//		{Title: "Start", Items: []sidebar.Item{
//			{Label: "Overview", Leading: grid},
//		}},
//		{Title: "Components", Items: []sidebar.Item{
//			{Label: "Buttons", Leading: plus},
//			{Label: "Surfaces", Leading: card, DefaultOpen: true, Children: []sidebar.Item{
//				{Label: "Cards", Leading: card},
//				{Label: "Fields", Leading: field},
//			}},
//		}},
//	}).Style(sty.Width(208))
//	ui.DynamicOn(s.Get, app.page)
//
// New is the same rail with one untitled section. A Section's Title is read as
// a heading, or "" joins it to what is above. An item with Children is a
// submenu: a click or Right opens it, a click or Left closes it, and its
// chevron turns as it does; DefaultOpen shows its children first. The index in
// selected counts every item depth first, children included, so opening a
// submenu leaves the choice's index alone.
//
// Solid is the default. Liquid and Lens draw a glass rail with a flat
// selection that lifts on press. Highlight(Glass) keeps a glass pane at
// rest. LiquidWith supplies the rail and pane materials.
//
// Behaviour — the pointer, Up and Down, Home and End, Left and Right, and
// assistive technology's tree — is the sidebar's own, in the shape of mygo's
// ui.Sidebar: one stop of Tab, whose arrows choose among the items. Every item
// keeps one icon column, with its label on a shared left edge, however long the
// label is; a child indents by a size's step. Choosing or hovering an item pops
// its icon and slides its label, and eases its text color.
//
// The pane slides to the item chosen with a spring and only changes place.
// At rest the chosen item lies in clear glass: the glass plugin's clear glass
// in the stylesheet's mode, a brighter version of its own material on the
// others. Pressed, it grows a little and settles into the stylesheet's pane;
// dragged, it follows the pointer out of its item and stretches like jelly as
// it goes. The rail itself stays still under a press, so that the navigation
// never shifts under the pointer; and the pane can be dragged from one item to
// another.
package sidebar

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	fb "github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a sidebar's item height, type and padding.
type Size int

const (
	// SM is 28 DIPs tall with 12.8 DIP text.
	SM Size = iota
	// MD is 32 DIPs tall with 14 DIP text: the default.
	MD
	// LG is 36 DIPs tall with 14 DIP text.
	LG
)

// Sizes lists the sizes of a sidebar.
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

// Item is one item of a sidebar: its label, an icon before it, and whether it
// can be chosen.
type Item struct {
	// Label is what the item shows and what screen readers call it.
	Label string
	// LabelFunc optionally supplies a reactive label that updates in place
	// without rebuilding the sidebar or interrupting its slide spring. When
	// non-nil, it takes precedence over Label.
	LabelFunc func() string
	// Name is what screen readers call an item shown as an icon alone, with
	// no label. An item with a label is named by it.
	Name string
	// Leading is an icon before the label. An item keeps its padding on both
	// sides.
	Leading *ui.SVG
	// LeadingIcon is a unified icon.Spec (SVG, SF Symbol, or animated PulsoIcon)
	// before the label. When set it takes precedence over Leading.
	LeadingIcon icon.Spec
	// Badge is an optional short status or count pill shown on the right of
	// the item row.
	Badge string
	// BadgeFunc optionally supplies a reactive badge string that updates in
	// place without rebuilding the sidebar or interrupting its slide spring.
	// When non-nil, it takes precedence over Badge.
	BadgeFunc func() string
	// Children makes the item a submenu: its children are indented below it,
	// and a click or Right opens it, a click or Left closes it. The item
	// itself is chosen like any other.
	Children []Item
	// Open optionally controls a submenu's expanded state externally. When
	// non-nil, the sidebar reads and writes Open instead of internal state.
	Open *ui.Signal[bool]
	// DefaultOpen shows the children of a submenu the first time the rail is
	// built. The state is the rail's after that (ignored when Open is non-nil).
	DefaultOpen bool
	// Disabled leaves the item out of the pointer's and the keys' way, at
	// half opacity.
	Disabled bool
	// DisabledFunc optionally supplies a reactive disabled state that updates
	// in place. When non-nil, it takes precedence over Disabled.
	DisabledFunc func() bool
}

// Section is a titled group of items, as a rail of destinations often has.
type Section struct {
	// Title names the group; "" joins it to the items above without a
	// heading.
	Title string
	// TitleFunc optionally supplies a reactive section heading that updates in
	// place. When non-nil, it takes precedence over Title.
	TitleFunc func() string
	Items     []Item
}

// Labels makes items of labels alone, for the common rail:
//
//	sidebar.New(s, sidebar.Labels("Overview", "Buttons", "Cards"))
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, label := range labels {
		items[i].Label = label
	}
	return items
}

// Option configures a sidebar before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Solid draws the rail and its pane as the stylesheet does: a muted tray with a
// pane of clear glass lying in it. It is the default, so it is only needed to
// take a rail back from another face. Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		cfg.skinFunc = func() theme.Skin {
			if read() {
				return theme.SkinSolid
			}
			return theme.SkinDefault
		}
	})
}

// Liquid draws the rail with mygo's glass plugin. Supports reactive ui.BoolValue.
//
//	sidebar.New(s, items, sidebar.Liquid(true))
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLiquid
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
	})
}

// Lens uses Liquid Glass for the rail and lifted selection. Supports
// reactive ui.BoolValue.
//
//	sidebar.New(s, items, sidebar.Lens(true))
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinLens
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
	})
}

// HighlightMode is shared with the other selection controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat fills the selected item without a separate glass surface.
	Flat = theme.HighlightFlat
	// Glass paints a glass surface beneath the selected item.
	Glass = theme.HighlightGlass
)

// Highlight sets the resting selected item style. Liquid and Lens default
// to Flat. Omit it to preserve Solid and LiquidWith styling. A signal
// changes the highlight in place without affecting selection or gestures.
//
//	sidebar.Highlight(sidebar.Glass)
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlight = read })
}

// Skin selects the sidebar's surface material family (Solid, Liquid, or Lens)
// and updates it in place without rebuilding the rail or interrupting slide
// animations when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skin = skinSolid
		cfg.skinFunc = read
	})
}

// Face builds the two materials a glass sidebar is drawn with: the rail's, and
// the pane under the item chosen.
type Face func(t theme.Theme) (rail, pane ui.Material)

// LiquidWith draws the rail and its pane with materials of the caller's, for
// another glass: goglass's liquid package, a tuned glass plugin, or a material
// that follows the window's own appearance.
//
//	sidebar.New(s, items, sidebar.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material) {
//		return glass.Glass{Style: glass.Regular}, glass.Glass{Style: glass.Clear}
//	}))
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// Collapsed shrinks the rail to an icon-only column: section titles, labels,
// badges and chevrons are hidden, icons center in each row, and tooltips show
// item names on hover. Supports reactive ui.BoolValue.
func Collapsed[V ui.BoolValue](collapsed V) Option {
	read := values.Bool(collapsed)
	return optionFunc(func(cfg *config) { cfg.collapsed = read })
}

// Pill rounds the sliding selection highlight, hover fill, and focus mark into
// full capsules (radius = item height / 2), widens the rail's own corner radius
// concentrically (itemRadius + pad), and adds slightly more horizontal item
// padding. It is true by default; pass Pill(false) for rounded rectangles.
//
//	sidebar.New(s, items, sidebar.Pill(false))
func Pill(pill bool) Option {
	return optionFunc(func(cfg *config) { cfg.pill = pill })
}

// Name is the name screen readers give the tree. "Navigation" by default.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// ItemIDs keeps submenu state and row identity with each item across reorders.
// IDs use the same depth-first order as Selected and OnChange, including
// children of closed submenus. Missing, empty, or repeated IDs after the first
// occurrence use the item's position in the tree.
func ItemIDs(ids []string) Option {
	return optionFunc(func(cfg *config) { cfg.itemIDs = ids })
}

// OnChange runs fn with the index of the item chosen, as the pointer or the
// keys choose another. The app can read the same change with OnChange on the
// returned rail.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// OnToggle runs fn with the index of a submenu and whether it is now open, as
// the pointer or the keys open or close it.
func OnToggle(fn func(index int, open bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onToggle = fn })
}

// Feedback configures the sidebar's hover and decorative accent intensity.
func Feedback(read fb.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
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

type config struct {
	policy         face.SurfacePolicy
	highlight      func() theme.HighlightMode
	size           Size
	name           string
	collapsed      func() bool
	pill           bool
	skin           skin
	skinFunc       func() theme.Skin
	face           Face
	itemIDs        []string
	feedbackSource fb.Source
	onChange       func(int)
	onToggle       func(int, bool)
}

func (cfg config) resolveSkin() skin {
	if cfg.policy.Flat() {
		return skinSolid
	}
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

func (cfg config) isCollapsed() bool {
	if cfg.collapsed != nil {
		return cfg.collapsed()
	}
	return false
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

// Sidebar is a built sidebar. It is a ui.Element — the tree — so OnChange,
// Focused and the rest of mygo's API still apply to it. Its items are read by
// assistive technology as a tree, each with the role of a tree item.
type Sidebar struct {
	pane *state
	tree *ui.Signal[*tree]

	ui.Element
	cfg      config
	selected *ui.Signal[int]
}

// Selected returns the index of the item chosen.
func (s Sidebar) Selected() int {
	if s.selected == nil {
		return 0
	}
	return s.selected.Get()
}

// metrics are the distances a size is laid out by, in DIPs.
type metrics struct {
	item, pad, padX, gap, iconGap, indent, chevron, font, icon, radius, itemRadius float32
}

func metricsFor(s Size, t theme.Theme) metrics {
	m := metrics{
		item: 32, pad: 6, padX: 10, gap: 3, iconGap: 10, indent: 14, chevron: 14,
		font: 14, icon: 16,
	}
	switch s {
	case SM:
		m.item, m.pad, m.padX, m.gap, m.iconGap, m.indent, m.chevron, m.font, m.icon = 28, 5, 8, 2, 8, 12, 12, 12.8, 14
	case LG:
		m.item, m.pad, m.padX, m.gap, m.iconGap, m.indent, m.chevron, m.font, m.icon = 36, 8, 12, 4, 10, 16, 16, 14, 16
	}
	m.radius, m.itemRadius = t.Radius, t.ControlRadius
	return m
}

// transition is how long an item's type takes to follow its state.
const transition = 150 * time.Millisecond

// The springs of the pane, shared via internal/motion so sidebar, tabs,
// segmented, pagination, slider, and toggle move with one unified rhythm.
var (
	// iconSpring pops an icon and slides its label as the item is chosen or
	// hovered; chevronSpring turns a submenu's chevron.
	iconSpring    = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.32}}
	chevronSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.24}}
)

// chevron is the mark a submenu turns open and closed.
var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))

// The pane's press: how much it grows, how far it may follow the pointer out
// of its item, and how much it stretches as it moves.
const (
	growScale     = 1.08
	paneOverhangX = 7.5 // DIPs the pressed lens overhangs past each vertical rail edge (past min f(t)=4.5 so borders refract)
	paneOverhangY = 6   // DIPs the pressed lens blooms past top/bottom of the item
	followMax     = 10
	jellyMax      = 0.26
	jellyPull     = 0.008
	jellySpeed    = 0.00035
)

// New builds a sidebar of items, where selected holds the index of the item
// chosen. It is NewSections with one untitled section. Clicking or pressing
// navigation keys automatically writes the chosen index back to selected and
// invokes OnChange.
func New(selected *ui.Signal[int], items []Item, opts ...Option) Sidebar {
	return NewSections(selected, []Section{{Items: items}}, opts...)
}

// NewSections builds a sidebar of titled sections, where selected holds the
// index of the item chosen. Clicking or pressing navigation keys automatically
// writes the chosen index back to selected and invokes OnChange. The index
// counts every item in order, depth first, including the children of a submenu
// that is closed: the rail's items keep their indexes as submenus open and
// close.
//
//	page := ui.NewSignal(0)
//	sidebar.NewSections(page, []sidebar.Section{
//		{Title: "Navigate", Items: []sidebar.Item{
//			{Label: "Overview", Leading: grid},
//		}},
//		{Title: "Components", Items: []sidebar.Item{
//			{Label: "Buttons", Leading: buttons},
//			{Label: "Surfaces", Leading: layers, Children: []sidebar.Item{
//				{Label: "Cards", Leading: card},
//				{Label: "Fields", Leading: field},
//			}},
//		}},
//	}).Style(sty.Width(196))
func NewSections(selected *ui.Signal[int], sections []Section, opts ...Option) Sidebar {
	c := ui.Current()
	cfg := config{size: MD, name: "Navigation", pill: true}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selected == nil {
		return Sidebar{}
	}

	tr := buildTree(sections, cfg.itemIDs)
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	resolvedMetrics := func(t theme.Theme) metrics {
		m := metricsFor(cfg.size, t)
		if cfg.pill {
			m.itemRadius = m.item / 2
			m.radius = m.itemRadius + m.pad
			if !cfg.isCollapsed() {
				m.padX += 3
			}
		}
		return m
	}
	m := resolvedMetrics(ui.Untrack(readTheme))
	rail := ui.Column().Style(sty.Shrink(0), sty.Padding(m.pad), sty.Gap(m.gap), sty.Radius(func() float32 { return resolvedMetrics(readTheme()).radius }), sty.Align(sty.Stretch)).
		FocusGroup(ui.Vertical).
		FocusRing(false).Style(sty.Overflow(sty.Clip))
	rail.Role(ui.RoleTree).Label(cfg.name)
	if !rail.Valid() {
		return Sidebar{Element: rail, cfg: cfg, selected: selected}
	}

	curSkin := ui.Untrack(cfg.resolveSkin)
	t0 := ui.Untrack(readTheme)
	railMaterial, pane := materialsFor(t0, curSkin, cfg.face)
	railMaterial = liquid.PreserveInteraction(railMaterial, nil)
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
	if railMaterial != nil {
		rail.Material(railMaterial)
	} else if sp := solidPane(t0, curSkin); sp != nil {
		rail.Material(sp)
	}
	hasRailMat := ui.NewSignal(railMaterial != nil)
	rail.Style(sty.Dynamic(func() sty.Attr {
		if hasRailMat.Get() {
			return sty.Of(sty.Background(sty.Color{}), sty.Shadow(sty.BoxShadow{}))
		}
		t := readTheme()
		return sty.Of(
			sty.Background(sty.Color{}),
			sty.Shadow(
				sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact},
				sty.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -14, Color: t.Shade},
			),
		)
	}))
	s := &state{press: -1, motion: lifted.NewPane()}
	type skinTheme struct {
		highlight theme.HighlightMode
		t         theme.Theme
		s         skin
	}
	ui.Watch(func() skinTheme {
		v := skinTheme{t: readTheme(), s: cfg.resolveSkin()}
		if cfg.highlight != nil {
			v.highlight = cfg.highlight()
		}
		return v
	}, func(next, prev skinTheme) {
		s.highlight = next.highlight
		if next.s == prev.s && next.t == prev.t {
			rail.Repaint()
			return
		}
		curSkin = next.s
		rm, p := materialsFor(next.t, next.s, cfg.face)
		pane = p
		if next.s != prev.s || next.s == skinCustom || (next.s == skinSolid && (next.t.Dark != prev.t.Dark || next.t.Blur != prev.t.Blur || next.t.Card != prev.t.Card)) {
			rm = liquid.PreserveInteraction(rm, railMaterial)
			railMaterial = rm
			if rm != nil {
				rail.Material(rm)
			} else {
				rail.Material(solidPane(next.t, next.s))
			}
			hasRailMat.Set(rm != nil)
		}
		rail.Repaint()
	})

	tr.initialize(nil)
	b := &Sidebar{Element: rail, cfg: cfg, selected: selected, pane: s, tree: ui.NewSignal(&tr)}
	if cfg.onChange != nil {
		rail.OnChange(func() { cfg.onChange(selected.Peek()) })
	}
	type selection struct {
		tree   *tree
		index  int
		closed bool
	}
	ui.Watch(func() selection {
		tr := b.tree.Get()
		if tr.total == 0 {
			return selection{}
		}
		index := selected.Get()
		i := max(0, min(index, tr.total-1))
		closed := false
		for p := tr.nodes[i].parent; p != nil; p = p.parent {
			if !p.open.Get() {
				closed = true
			}
		}
		return selection{tr, index, closed}
	}, func(v, _ selection) {
		if v.tree == nil {
			return
		}
		i := max(0, min(v.index, v.tree.total-1))
		if i != v.index {
			selected.Set(i)
		}
		if v.closed {
			for p := v.tree.nodes[i].parent; p != nil; p = p.parent {
				p.open.Set(true)
			}
		}
	})
	feedback := lifted.NewFeedback()
	follow := ui.NewAnimated(0, motion.Follow)
	jelly := ui.NewAnimated(0, motion.Jelly)
	growing := func() bool { return s.ready && s.w > 0 && s.h > 0 && s.grow > 0.004 }
	weight := func(p *ui.Painter) float32 {
		if !s.ready || s.w <= 0 || s.h <= 0 {
			return 0
		}
		if (curSkin != skinCustom || s.highlight != theme.HighlightDefault) && p.Preferences().HighContrast {
			return 0
		}
		return lifted.Weight(p, lifted.LensSeed(pane), s.glass)
	}
	rail.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		mt := resolvedMetrics(t)
		w := weight(p)
		b.draw(p, r, t, mt, s, pane, w, growing() && w == 0)
	})
	restoreFocus := -1
	rail.Children(func() {
		ui.Dynamic(func() {
			tr := b.tree.Get()
			s.press = -1
			s.dragging = false
			s.motion.Held = -1
			angles := make(map[*node]*ui.Animated)
			for _, n := range tr.nodes {
				if len(n.children) > 0 {
					angles[n] = ui.AnimateTo(func() float32 { return 90 * boolFloat(n.open.Get()) }, chevronSpring)
				}
			}
			ui.Dynamic(func() {
				// Every item reserves the same icon column when any of them has an icon,
				// so that the labels share one left edge however long they are.
				icons := false
				for _, n := range tr.nodes {
					if n.item.Leading != nil || n.item.LeadingIcon.IsSet() {
						icons = true
						break
					}
				}

				collapsed := cfg.isCollapsed()
				m := resolvedMetrics(ui.Untrack(readTheme))
				a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
				var elems []ui.Element
				var rows []*node
				s.all = s.all[:0]
				s.disabled = s.disabled[:0]
				for _, sec := range tr.sections {
					hasTitle := sec.title != "" || sec.titleFunc != nil
					if !collapsed && hasTitle {
						titleFn := sec.titleFunc
						if titleFn == nil {
							t := sec.title
							titleFn = func() string { return t }
						}
						if len(s.all) > 0 {
							ui.Show(func() bool { return titleFn() != "" }, func() {
								ui.Box().Style(sty.Dynamic(func() sty.Attr {
									t := readTheme()
									return sty.Of(sty.Height(t.Hairline), sty.Background(theme.Solid(t.Foreground, 10)))
								}), sty.Margin(6, m.padX, 6, m.padX)).
									AccessHidden(true)
							})
						}
						isFirst := len(s.all) == 0
						ui.Show(func() bool { return titleFn() != "" }, func() {
							head := ui.Text(titleFn).Style(sty.FontSize(max(m.font-3, 10)), sty.FontWeight(600), sty.LetterSpacing(0.4), sty.TextColor(func() sty.Color { return theme.Solid(readTheme().Foreground, 42) }), sty.Padding(0, m.padX), sty.Margin(0, 0, 2, 0), sty.SingleLine(true)).
								Role(ui.RoleHeading).
								Level(2)
							if isFirst {
								head.Style(sty.Margin(2, 0, 2, 0))
							}
						})
					}
					var walk func([]*node)
					walk = func(ns []*node) {
						for _, n := range ns {
							rows = append(rows, n)
							s.all = append(s.all, n.all)
							s.disabled = append(s.disabled, itemDisabled(n.item))
							elems = append(elems, itemElement(readTheme, resolvedMetrics, m, n, selected, icons, collapsed, a, angles[n]))
							if n.open.Get() {
								walk(n.children)
							}
						}
					}
					walk(sec.roots)
				}
				rowOf := make([]int, tr.total)
				for i := range rowOf {
					rowOf[i] = -1
				}
				for i, n := range rows {
					rowOf[n.all] = i
				}
				rowDisabled := func(row int) bool {
					return ui.Untrack(itemDisabled(rows[row].item))
				}
				chooseRow := func(row int, keys bool) {
					if row < 0 || row >= len(rows) || rowDisabled(row) {
						return
					}
					n := rows[row]
					if n.all != selected.Peek() {
						selected.Set(n.all)
						rail.SetChanged()
					}
					if keys {
						elems[row].Focus()
					}
				}
				toggle := func(row int) {
					n := rows[row]
					if len(n.children) == 0 {
						return
					}
					open := !n.open.Peek()
					restoreFocus = n.all
					if !open && within(tr.nodes[selected.Peek()], n) {
						chooseRow(row, false)
					}
					n.open.Set(open)
					if cfg.onToggle != nil {
						cfg.onToggle(n.all, open)
					}
				}
				for i, el := range elems {
					n := rows[i]
					el.OnClick(func() {
						if !s.dragging {
							chooseRow(i, false)
							toggle(i)
						}
					})
					el.OnShortcut(0, ui.KeyDown, func() { chooseRow(nextRow(rows, rowDisabled, i, 1), true) })
					el.OnShortcut(0, ui.KeyUp, func() { chooseRow(nextRow(rows, rowDisabled, i, -1), true) })
					el.OnShortcut(0, ui.KeyHome, func() { chooseRow(edgeRow(rows, rowDisabled, false), true) })
					el.OnShortcut(0, ui.KeyEnd, func() { chooseRow(edgeRow(rows, rowDisabled, true), true) })
					el.OnShortcut(0, ui.KeyRight, func() {
						if !n.open.Peek() {
							toggle(i)
							return
						}
						for _, child := range n.children {
							if !ui.Untrack(itemDisabled(child.item)) && rowOf[child.all] >= 0 {
								chooseRow(rowOf[child.all], true)
								break
							}
						}
					})
					el.OnShortcut(0, ui.KeyLeft, func() {
						if n.open.Peek() && len(n.children) > 0 {
							toggle(i)
						} else if n.parent != nil {
							chooseRow(rowOf[n.parent.all], true)
						}
					})
					if n.all == restoreFocus {
						el.Focus()
						restoreFocus = -1
					}
				}
				s.motion.Mount(rail, elems, func() { selected.Get() }, func(now time.Time) bool {
					// The pane has nowhere to go until the items have been laid out once.
					rects := s.rects
					if len(rects) != len(elems) {
						rects = make([]ui.Rect, len(elems))
					}
					ready := len(elems) > 0
					for i := range elems {
						r, ok := localBounds(elems[i], rail)
						if !ok {
							ready = false
						}
						rects[i] = r
					}

					// The chosen item lies among the visible rows: a submenu that closed
					// takes the choice up to its parent, so it has a row.
					s.chosenRow = -1
					for i, all := range s.all {
						if all == b.selected.Get() {
							s.chosenRow = i
							break
						}
					}
					if s.chosenRow < 0 && len(rects) > 0 {
						s.chosenRow = 0
					}

					if ready {
						s.rects = rects
						b.track(c, s, elems, rects, now)
						s.ready = true
					} else if len(elems) > 0 && !s.requestedLayout {
						s.requestedLayout = true
						return true
					}

					// The rail itself keeps still: only the pane moves, so that a click or a
					// drag never shifts the navigation under the pointer. Held down, the pane
					// grows and turns clear dynamically; released, it starts shrinking at once.
					active := s.press >= 0
					res := fb.Resolve(fb.Read(cfg.feedbackSource), fb.Medium, fb.Medium, true, c.Preferences())
					if c.Preferences().ReduceMotion || res.Gain == 0 {
						// Less motion asks for still glass: the pane keeps its face and place.
						s.grow, s.glass, s.followY, s.jelly = 0, 0, 0, 0
					} else {
						feedback.Update(s.motion, rail, elems, false, active, 1)
						s.grow, s.glass = feedback.Bloom.Peek()*res.Gain, feedback.Glass.Peek()*res.Gain
						pull := float32(0)
						followAnim := motion.FollowBack
						if s.press >= 0 && (s.pressedChosen || s.dragging) {
							pull = s.pointerY - s.grab - (s.y + s.h/2)
							followAnim = motion.Follow
						}
						follow.Animate(motion.Soft(pull, followMax), followAnim)
						s.followY = follow.Peek() * res.Gain
						// Use center velocity directly from CY so vertical jelly stays symmetric.
						velocity := s.motion.CY.Velocity()
						stretch := float32(0)
						if active {
							stretch = abs(pull)*jellyPull + abs(velocity)*jellySpeed
						}
						jelly.Set(min(stretch, jellyMax))
						s.jelly = jelly.Peek() * res.Gain
					}

					s.focusIdx = -1
					for i := range elems {
						if elems[i].FocusVisible() {
							s.focusIdx = i
						}
					}
					s.motion.Focus.Animate(boolFloat(s.focusIdx >= 0),
						ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})

					s.focus = s.motion.Focus.Peek()
					return s.press >= 0 || feedback.Moving() || !follow.Settled() || !jelly.Settled()
				}, func(p *ui.Painter) {
					t := ui.Untrack(readTheme)
					mt := resolvedMetrics(t)
					if w := weight(p); w > 0 {
						b.paintLiftedLens(p, rail, t, mt, s, pane, w)
					} else if growing() {
						b.paintOverhangOverlay(p, rail, t, mt, s, pane)
					}
				})
			})
		})
	})
	return *b
}

// SetSections replaces the menu. Submenus that remain keep their expansion by
// stable ID, falling back to their position for items without an ID.
func (b Sidebar) SetSections(sections []Section, ids []string) {
	tr := buildTree(sections, ids)
	tr.initialize(b.tree.Peek())
	b.tree.Set(&tr)
}

func (tr *tree) initialize(previous *tree) {
	states := map[string]*ui.Signal[bool]{}
	if previous != nil {
		for _, n := range previous.nodes {
			states[n.key] = n.open
		}
	}
	for _, n := range tr.nodes {
		n.open = n.item.Open
		if n.open == nil {
			n.open = states[n.key]
		}
		if n.open == nil {
			n.open = ui.NewSignal(n.item.DefaultOpen)
		}
	}
}

// itemElement builds one row of the rail: its icon, its label, optional badge,
// the chevron of a submenu, and the animations that follow its state.
func itemElement(readTheme func() theme.Theme, resolvedMetrics func(theme.Theme) metrics, m metrics, n *node, selected *ui.Signal[int], icons, collapsed bool, a ui.Animation, angle *ui.Animated) ui.Element {
	chosen := func() bool { return selected.Get() == n.all }
	labelFn := itemLabel(n.item)
	badgeFn := itemBadge(n.item)
	disabledFn := itemDisabled(n.item)
	padL := m.padX + float32(n.depth)*m.indent
	justify := sty.Start
	if collapsed {
		padL = m.padX
		justify = sty.Center
	}

	el := ui.ButtonBase().Style(sty.Height(m.item), sty.Padding(0, m.padX, 0, padL), sty.Gap(m.iconGap), sty.Justify(justify), sty.Align(sty.Center), sty.Radius(func() float32 { return resolvedMetrics(readTheme()).itemRadius })).
		FocusRing(false).Style(sty.Cursor(sty.CursorPointer)).
		Role(ui.RoleTreeItem).
		Level(n.depth + 1)
	if n.item.DisabledFunc != nil {
		el.Disabled(disabledFn)
	} else if n.item.Disabled {
		el.Disabled(true)
	}
	nameFn := func() string {
		if s := labelFn(); s != "" {
			return s
		}
		return n.item.Name
	}
	if n.item.LabelFunc != nil {
		el.Label(nameFn)
		if collapsed {
			el.Tooltip(nameFn)
		}
	} else if name := nameFn(); name != "" {
		el.Label(name)
		if collapsed {
			el.Tooltip(name)
		}
	}
	el.Key(n.key).AccessSelected(chosen)
	if len(n.children) > 0 {
		el.Expanded(n.open)
	}
	hover := ui.NewSignal(false)
	el.OnHover(hover.Set)
	el.Style(sty.Background(func() sty.Color {
		if hover.Get() && !chosen() && !disabledFn() {
			return readTheme().HoverFaint
		}
		return sty.Color{}
	}))
	fg := func(strength float32) *ui.AnimatedColor {
		return ui.AnimateColorTo(func() sty.Color {
			t := readTheme()
			if chosen() || hover.Get() && !disabledFn() {
				return t.Foreground
			}
			return theme.Solid(t.Foreground, strength)
		}, a)
	}
	el.Style(sty.TextColor(fg(80).Get))
	leadSpec := icon.Resolve(n.item.LeadingIcon, n.item.Leading)
	drawIcon := func() {
		icEl := leadSpec.Mount(icon.MountOptions{
			Size:    m.icon,
			Hovered: hover.Get,
		})
		if n.item.DisabledFunc == nil && n.item.Disabled {
			return
		}
		grown := ui.AnimateTo(func() float32 {
			if disabledFn() {
				return 1
			}
			if chosen() {
				return 1.14
			}
			if hover.Get() {
				return 1.06
			}
			return 1
		}, iconSpring)
		icEl.Style(sty.Scale(grown.Get))
	}
	el.Children(func() {
		if collapsed {
			if leadSpec.IsSet() {
				drawIcon()
			} else if n.item.LabelFunc != nil {
				ui.Text(func() string {
					for _, r := range nameFn() {
						return string(r)
					}
					return ""
				}).Style(sty.FontSize(m.font), sty.FontWeight(600), sty.SingleLine(true))
			} else if name := nameFn(); name != "" {
				for _, r := range name {
					ui.Text(string(r)).Style(sty.FontSize(m.font), sty.FontWeight(600), sty.SingleLine(true))
					break
				}
			}
			return
		}
		if icons {
			slot := ui.Box().Style(sty.Width(m.icon), sty.Height(m.icon), sty.Shrink(0), sty.Justify(sty.Center), sty.Align(sty.Center))
			if leadSpec.IsSet() {
				slot.Children(func() {
					drawIcon()
				})
			}
		}
		hasLabel := n.item.Label != "" || n.item.LabelFunc != nil
		hasBadge := n.item.Badge != "" || n.item.BadgeFunc != nil
		if hasLabel {
			weight := func() sty.Weight {
				if chosen() {
					return 600
				}
				return 500
			}
			shift := ui.AnimateTo(func() float32 {
				if chosen() {
					return 2
				}
				if hover.Get() {
					return 1
				}
				return 0
			}, iconSpring)
			if n.item.LabelFunc != nil {
				ui.Text(labelFn).Style(sty.FontSize(m.font), sty.FontWeight(weight), sty.Grow(1), sty.SingleLine(true), sty.Dynamic(func() sty.Attr { return sty.Translate(shift.Get(), 0) }))
			} else {
				ui.Text(n.item.Label).Style(sty.FontSize(m.font), sty.FontWeight(weight), sty.Grow(1), sty.SingleLine(true), sty.Dynamic(func() sty.Attr { return sty.Translate(shift.Get(), 0) }))
			}
		}
		if (hasBadge || len(n.children) > 0) && !hasLabel {
			ui.Spacer()
		}
		if n.item.BadgeFunc != nil {
			ui.Show(func() bool { return badgeFn() != "" }, func() {
				ui.Box().Style(sty.Padding(1, 6), sty.Radius(999), sty.Background(func() sty.Color { return readTheme().Secondary }), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
					ui.Text(badgeFn).Style(sty.FontSize(max(m.font-3, 10)), sty.FontWeight(600), sty.SingleLine(true))
				})
			})
		} else if n.item.Badge != "" {
			ui.Box().Style(sty.Padding(1, 6), sty.Radius(999), sty.Background(func() sty.Color { return readTheme().Secondary }), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
				ui.Text(n.item.Badge).Style(sty.FontSize(max(m.font-3, 10)), sty.FontWeight(600), sty.SingleLine(true))
			})
		}
		if len(n.children) > 0 {
			box := ui.Box().Style(sty.Width(m.chevron), sty.Height(m.chevron), sty.Shrink(0), sty.Justify(sty.Center), sty.Align(sty.Center))
			box.Children(func() {
				// A right chevron turns down as the submenu opens.
				ui.Icon(chevron).Style(sty.Width(m.chevron-2), sty.Height(m.chevron-2), sty.Rotate(angle.Get), sty.TextColor(fg(55).Get))
			})
		}
	})
	return el
}

// node is one item of the rail, with its place among all items and its place in
// the tree.
type node struct {
	item  Item
	depth int
	key   string

	all      int
	parent   *node
	children []*node
	open     *ui.Signal[bool]
}

type treeSection struct {
	title     string
	titleFunc func() string
	roots     []*node
}

type tree struct {
	sections []*treeSection
	nodes    []*node
	total    int
}

// buildTree numbers every item depth first, including the children of closed
// submenus, and keeps each one's parent and identity.
func buildTree(sections []Section, ids []string) tree {
	var tr tree
	seen := make(map[string]bool)
	var add func(items []Item, depth int, prefix string, parent *node) []*node
	add = func(items []Item, depth int, prefix string, parent *node) []*node {
		out := make([]*node, len(items))
		for i := range items {
			path := prefix + strconv.Itoa(i) + "/"
			n := &node{
				item:   items[i],
				depth:  depth,
				key:    path,
				all:    len(tr.nodes),
				parent: parent,
			}
			if n.all < len(ids) {
				id := ids[n.all]
				if id != "" && !seen[id] {
					seen[id] = true
					n.key = "gg:sidebar-item:" + id

				}
			}
			tr.nodes = append(tr.nodes, n)
			n.children = add(items[i].Children, depth+1, path, n)
			out[i] = n
		}
		return out
	}
	for i, sec := range sections {
		ts := &treeSection{title: sec.Title, titleFunc: sec.TitleFunc}
		ts.roots = add(sec.Items, 0, strconv.Itoa(i)+".", nil)
		tr.sections = append(tr.sections, ts)
	}
	tr.total = len(tr.nodes)
	return tr
}

// within reports whether n lies inside ancestor.
func within(n, ancestor *node) bool {
	for p := n.parent; p != nil; p = p.parent {
		if p == ancestor {
			return true
		}
	}
	return false
}

// nextRow returns the nearest row from i going by d that can be chosen,
// wrapping round as the arrows do, or i itself when none can.
func nextRow(rows []*node, disabled func(int) bool, i, d int) int {
	n := len(rows)
	if n == 0 {
		return -1
	}
	for k := 1; k <= n; k++ {
		j := ((i+d*k)%n + n) % n
		if !disabled(j) {
			return j
		}
	}
	return i
}

// edgeRow returns the first row that can be chosen, from the first or the last.
func edgeRow(rows []*node, disabled func(int) bool, last bool) int {
	if last {
		for i := len(rows) - 1; i >= 0; i-- {
			if !disabled(i) {
				return i
			}
		}
		return len(rows) - 1
	}
	for i := range rows {
		if !disabled(i) {
			return i
		}
	}
	return 0
}

// materialsFor returns the rail's material and the pane's for a resolved skin.
// A nil rail is the stylesheet's tray, which New paints itself.
func materialsFor(t theme.Theme, s skin, custom Face) (ui.Material, ui.Material) {
	switch s {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Interactive: true}, face.Liquid{Style: glass.Regular}
	case skinLens:
		// The nested material seeds the lifted lens and optional glass highlight.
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

// state is what a rail remembers from one frame to the next: where the pane is,
// and the drag of a press on an item. It lives in the rail element's local
// state.
type state struct {
	highlight theme.HighlightMode
	motion    *lifted.Pane

	requestedLayout bool

	ready     bool // the items have been laid out once
	started   bool // the pane has taken its first target
	x, y      float32
	w, h      float32
	rects     []ui.Rect     // the items' boxes, in the rail's coordinates
	all       []int         // each visible row's index among all items
	disabled  []func() bool // which rows take neither the pointer nor the keys
	chosenRow int           // the visible row of the item chosen, -1 for none

	focus    float32 // the focus mark's eased strength
	focusIdx int     // the item with the keyboard focus, -1 for none

	dragging      bool
	press         int  // the item partway through a press, -1 for none
	pressedChosen bool // the press began on the pane
	startY        float32
	pointerY      float32
	grab          float32

	glass                float32
	grow, followY, jelly float32 // the pane's press growth, follow and deform
	slideY, slideH       float32 // the target the current slide spring was built for
	slide                ui.Animation
	slideSet             bool
}

// track follows the press and moves the pane to the item chosen, or under the
// pointer while one is dragged.
func (b *Sidebar) track(c *ui.Context, s *state, elems []ui.Element, rects []ui.Rect, now time.Time) {
	pressed := s.motion.Held

	switch {
	case s.press < 0:
		if pressed >= 0 {
			// A press begins on an item: remember where, and what of the
			// pane it holds, so that dragging it from the chosen item
			// keeps the offset.
			s.press = pressed
			s.pressedChosen = pressed < len(s.all) && s.all[pressed] == b.selected.Get()
			py := s.motion.Point.Y
			s.startY = rects[pressed].Y + py
			s.pointerY = s.startY
			s.grab = 0
			if s.pressedChosen {
				// The pane's middle, from where it is; on a rail whose pane
				// starts in this very frame, from the item it starts on.
				y, h := s.y, s.h
				if !s.started {
					y, h = rects[pressed].Y, rects[pressed].H
				}
				s.grab = s.startY - (y + h/2)
			}
			s.dragging = false
		}
	case s.press >= len(elems):
		// The visible rows shrank while an item was held: drop the stale press safely.
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	case s.motion.Canceled:
		// The system took the press: choose nothing.
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	case s.motion.Held < 0:
		// The press ended: a drag chooses the item under the pointer, where
		// the pane was heading, and a click is the item's to choose. A click
		// on the pane itself holds its press on a moment, so a quick one
		// still shows its growth.
		if s.dragging {
			s.pointerY = rects[s.press].Y + s.motion.Point.Y
			if i, ok := nearest(rects, s.disabled, s.pointerY-s.grab); ok {
				if i < len(s.all) && s.all[i] != b.selected.Get() {
					b.selected.Set(s.all[i])
					b.SetChanged()
				}
				s.chosenRow = i
				elems[i].Focus()
			}
		}
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	default:
		// The pointer, in the item's axes, wherever on the rail it goes.
		py := s.motion.Point.Y
		s.pointerY = rects[s.press].Y + py
		if !s.dragging && abs(s.pointerY-s.startY) > 4 {
			s.dragging = true
		}
	}

	// The pane's target: preview a pressed item immediately (matching tabs),
	// follow the pointer while dragging, or settle on the chosen item.
	var spring ui.Animation
	i := s.chosenRow
	if i < 0 || i >= len(rects) {
		i = 0
	}
	if s.press >= 0 && !s.dragging && s.press < len(rects) && (s.press >= len(s.disabled) || !ui.Untrack(s.disabled[s.press])) {
		if !s.started {
			s.motion.JumpRect(rects[i])
			s.x, s.y, s.w, s.h = s.motion.RectBounds()
		}
		i = s.press
	}
	target := rects[i]
	if s.dragging {
		s.slideSet = false
		spring = motion.Track
		if n, ok := nearest(rects, s.disabled, s.pointerY-s.grab); ok {
			target = rects[n]
		}
		if len(rects) > 0 {
			center := clamp(s.pointerY-s.grab,
				rects[0].Y+target.H/2,
				rects[len(rects)-1].Y+rects[len(rects)-1].H-target.H/2)
			target.Y = center - target.H/2
		}
	} else {
		// Keep one distance-scaled spring for the whole slide, matching tabs.
		if !s.slideSet || target.Y != s.slideY || target.H != s.slideH {
			distance := max(abs((target.Y+target.H/2)-(s.y+s.h/2)), abs(target.H-s.h))
			s.slide = motion.SlideSpring(distance)
			s.slideY, s.slideH = target.Y, target.H
			s.slideSet = true
		}
		spring = s.slide
	}

	if !s.started {
		s.motion.JumpRect(target)
		s.x, s.y, s.w, s.h = s.motion.RectBounds()
		s.started = true
		return
	}

	s.motion.MoveRect(target, spring, motion.SlideSize)
	s.x, s.y, s.w, s.h = s.motion.RectBounds()
}

// draw paints the pane and the focus mark. The pane is drawn here, in the
// rail's draw pass, so that the labels paint over it and a glass pane reads the
// tray under it.
func paneBox(r ui.Rect, m metrics, s *state) (ui.Rect, float32) {
	// The pane grows around its middle when it is pressed, follows the
	// pointer a little as it is dragged out, and stretches like jelly along
	// the way. Adding m.pad + paneOverhangX ensures the pressed pane overhangs
	// the rail's left/right vertical borders consistently across SM/MD/LG so
	// the vertical edges visibly refract through the curved capsule ends.
	scale := 1 + (growScale-1)*s.grow
	w := (s.w + 2*(m.pad+paneOverhangX)*s.grow) * (1 - 0.5*s.jelly)
	h := (s.h + 2*paneOverhangY*s.grow) * (1 + s.jelly)
	// The grown, following pane stays inside the rail: what it would leave
	// past the edge reads as a cut-off block, so the follow stops there.
	cx, cy := r.X+s.x+s.w/2, r.Y+s.y+s.h/2+s.followY
	if w <= r.W {
		cx = clamp(cx, r.X+w/2, r.X+r.W-w/2)
	} else {
		cx = r.X + r.W/2
	}
	if h <= r.H {
		cy = clamp(cy, r.Y+h/2, r.Y+r.H-h/2)
	} else {
		cy = r.Y + r.H/2
	}
	return ui.Rect{
		X: cx - w/2,
		Y: cy - h/2,
		W: w,
		H: h,
	}, scale
}

func paneRadii(box, rail ui.Rect, m metrics, s *state, pill bool, scale float32) [4]float32 {
	if pill || m.itemRadius >= m.item/2-0.5 {
		return corner.Capsule(box.W, box.H)
	}
	inner := ui.Rect{X: box.X - rail.X, Y: box.Y - rail.Y, W: box.W, H: box.H}
	grow := max(float32(0), (box.H-s.h*scale)/2)
	own := corner.Uniform(min(m.itemRadius*scale+grow, min(box.W, box.H)/2))
	return corner.ConcentricRadii(inner, rail.W, rail.H, corner.Uniform(m.radius*scale), own)
}

// paintLiftedLens draws a clear refractive lens in an overlay above the
// sidebar's items while the pane is pressed and growing, so backdrop refraction
// samples the already-painted labels and icons underneath it.
func (b *Sidebar) paintLiftedLens(p *ui.Painter, rail ui.Element, t theme.Theme, m metrics, s *state, pane ui.Material, grow float32) bool {
	lb := rail.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return false
	}
	lifted.Paint(p, lifted.OverlaySpec{
		Resolve: func() (lifted.Geometry, bool) {
			lb := rail.LayoutBounds()
			if lb.W <= 0 || lb.H <= 0 {
				return lifted.Geometry{}, false
			}
			bar := ui.Rect{W: lb.W, H: lb.H}
			box, _ := paneBox(bar, m, s)
			return lifted.Geometry{
				Host:  rail,
				Box:   box,
				Radii: paneRadii(box, bar, m, s, b.cfg.pill, 1),
			}, true
		},
		Bloom:  grow,
		Pane:   pane,
		Shadow: true,
		Shade:  t.Shade,
	})
	return true
}

// paintOverhangOverlay paints the left and right overhanging ends of an
// enlarged non-lifted pane (Solid skin or ReduceTransparency) in an unclipped
// overlay so parent clipping containers (such as ui.ScrollView) never clip them,
// while the interior stays in rail.Draw beneath the item labels.
func (b *Sidebar) paintOverhangOverlay(p *ui.Painter, rail ui.Element, t theme.Theme, m metrics, s *state, pane ui.Material) {
	lb := rail.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return
	}
	bar := ui.Rect{W: lb.W, H: lb.H}
	box, _ := paneBox(bar, m, s)
	if box.X >= 0 && box.X+box.W <= bar.W {
		return
	}
	place, ok := lifted.PlacementOf(rail, box)
	if !ok {
		return
	}
	radii := paneRadii(box, bar, m, s, b.cfg.pill, 1)
	const shadowPad = 24
	p.Transform(place.Transform.Around(0, 0), func() {
		if box.X < 0 {
			left := ui.Rect{
				X: box.X - shadowPad,
				Y: box.Y - shadowPad,
				W: -(box.X - shadowPad),
				H: box.H + 2*shadowPad,
			}
			p.Clip(left, 0, func() {
				b.paintPane(p, box, radii, t, s, pane, 0)
			})
		}
		if box.X+box.W > bar.W {
			right := ui.Rect{
				X: bar.W,
				Y: box.Y - shadowPad,
				W: (box.X + box.W + shadowPad) - bar.W,
				H: box.H + 2*shadowPad,
			}
			p.Clip(right, 0, func() {
				b.paintPane(p, box, radii, t, s, pane, 0)
			})
		}
	})
}

func (b *Sidebar) draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, s *state, pane ui.Material, weight float32, overhangOverlay bool) {
	if ui.Untrack(b.cfg.resolveSkin) == skinSolid {
		trayR := corner.Uniform(m.radius)
		face.TrayEdge(p, r, trayR, t)
	}
	if !s.ready || s.w <= 0 || s.h <= 0 {
		return
	}
	box, _ := paneBox(r, m, s)
	radii := paneRadii(box, r, m, s, b.cfg.pill, 1)

	paint := func() {
		b.paintPane(p, box, radii, t, s, pane, weight)
	}
	if overhangOverlay && (box.X < r.X || box.X+box.W > r.X+r.W) {
		const shadowPad = 24
		p.Clip(ui.Rect{X: r.X, Y: box.Y - shadowPad, W: r.W, H: box.H + 2*shadowPad}, 0, paint)
	} else {
		paint()
	}

	if s.focus <= 0.01 || s.focusIdx < 0 || s.focusIdx >= len(s.rects) {
		return
	}
	fr := s.rects[s.focusIdx]
	box = ui.Rect{X: r.X + fr.X, Y: r.Y + fr.Y, W: fr.W, H: fr.H}
	if ui.Untrack(b.cfg.resolveSkin) == skinSolid {
		// A crisp line a DIP off the item, as the design system draws focus.
		off, width := float32(1), float32(2)
		corner.Stroke(p, ui.Rect{X: box.X - off - width, Y: box.Y - off - width,
			W: box.W + 2*(off+width), H: box.H + 2*(off+width)},
			corner.Uniform(m.itemRadius+off+width), width, t.FocusLine.Alpha(s.focus))
		corner.Stroke(p, ui.Rect{X: box.X - off, Y: box.Y - off, W: box.W + 2*off, H: box.H + 2*off},
			corner.Uniform(m.itemRadius+off), off, t.Background.Alpha(s.focus))
		return
	}
	// On glass, the keyboard's mark is the quiet tint of the item under it, as
	// the reference's rails light.
	corner.Fill(p, box, corner.Uniform(m.itemRadius), t.Foreground.Alpha(0.08*s.focus))
}

func (b *Sidebar) paintPane(p *ui.Painter, box ui.Rect, radii [4]float32, t theme.Theme, s *state, pane ui.Material, weight float32) {
	radius := max(radii[0], radii[1], radii[2], radii[3])

	activeSkin := ui.Untrack(b.cfg.resolveSkin)
	custom := activeSkin == skinCustom && s.highlight == theme.HighlightDefault
	if weight < 1 {
		switch {
		case activeSkin == skinSolid && !t.FlatSurface && s.highlight != Glass:
			rest := 1 - weight
			p.Shadow(box, radius, 0, 1, 2, 0, t.Contact.Alpha(rest))
			g := s.glass
			// Solid skin keeps its tactile frosted-glass character at rest and
			// fades smoothly as the lifted Lens overlay takes over.
			fillAlpha := (1 - 0.52*g) * rest
			pillFill, pillRim := face.SelectionColors(t)
			face.LiftedControl(p, box, radii, t, pillFill.Alpha(fillAlpha), t.Edge.Alpha(rest), pillRim.Alpha(rest), g)
		case custom:
			lifted.PaintBase(p, pane, box, radii, weight)
		default:
			lifted.PaintHighlight(p, box, radii, s.highlight, pane, sty.Transparent, weight)
		}
	}

	// Preserve the original wash and rim only for caller-supplied faces.
	if a := 1 - weight; custom && a > 0.01 {
		white := float32(0.16)
		sheen := float32(0.24)
		rim := t.Rim
		if t.Dark {
			white, sheen = 0.10, 0.15
			rim = sty.RGB(255, 255, 255).Alpha(0.35)
		}
		corner.Fill(p, box, radii, sty.RGB(255, 255, 255).Alpha(white*a))
		corner.Clip(p, box, radii, func() {
			p.FillGradient(box, ui.LinearGradient{
				Angle: 180, // down the pane
				Stops: []ui.GradientStop{
					{Color: sty.RGB(255, 255, 255).Alpha(sheen * a), At: 0},
					{Color: sty.RGB(255, 255, 255).Alpha(sheen * 0.35 * a), At: 0.40},
					{Color: sty.Transparent, At: 0.80},
				},
			}, 0)
		})
		corner.Stroke(p, box, radii, max(t.Hairline, 1/p.Scale()), rim.Alpha(a))
	}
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

// nearest returns the item whose middle is nearest y, which is where a pane
// dragged to y belongs. A disabled item is not in the way, as the reference's
// drags pass it by.
func nearest(rects []ui.Rect, disabled []func() bool, y float32) (int, bool) {
	best, found := -1, false
	distance := float32(0)
	for i, r := range rects {
		if r.H <= 0 || i < len(disabled) && ui.Untrack(disabled[i]) {
			continue
		}
		d := abs(r.Y + r.H/2 - y)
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
