// Package sidebar draws Solid Glass's sidebar — titled groups, submenus, and a
// pane that slides to the item chosen — for mygo's native UI.
//
//	s := 0
//	sidebar.NewSections(c, &s, []sidebar.Section{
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
//	}).Width(208)
//	switch s {
//	case 0:
//		app.overview(c)
//	…
//	}
//
// New is the same rail with one untitled section. A Section's Title is read as
// a heading, or "" joins it to what is above. An item with Children is a
// submenu: a click or Right opens it, a click or Left closes it, and its
// chevron turns as it does; DefaultOpen shows its children first. The index in
// *selected counts every item depth first, children included, so opening a
// submenu leaves the choice's index alone.
//
// The rail is the design system's tray by default: a muted groove with a pane
// of clear glass lying in it. sidebar.Liquid(true) draws it on mygo's glass
// plugin, sidebar.Lens(true) on goglass's own Liquid Glass, and LiquidWith puts
// a material of the caller's on the rail and on its pane.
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
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/corner"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/lifted"
	"github.com/kevintao/goglass/internal/motion"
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
	// Name is what screen readers call an item shown as an icon alone, with
	// no label. An item with a label is named by it.
	Name string
	// Leading is an icon before the label. An item keeps its padding on both
	// sides.
	Leading *ui.SVG
	// Badge is an optional short status or count pill shown on the right of
	// the item row.
	Badge string
	// Children makes the item a submenu: its children are indented below it,
	// and a click or Right opens it, a click or Left closes it. The item
	// itself is chosen like any other.
	Children []Item
	// Open optionally controls a submenu's expanded state externally. When
	// non-nil, the sidebar reads and writes *Open instead of internal state.
	Open *bool
	// DefaultOpen shows the children of a submenu the first time the rail is
	// built. The state is the rail's after that (ignored when Open is non-nil).
	DefaultOpen bool
	// Disabled leaves the item out of the pointer's and the keys' way, at
	// half opacity.
	Disabled bool
}

// Section is a titled group of items, as a rail of destinations often has.
type Section struct {
	// Title names the group; "" joins it to the items above without a
	// heading.
	Title string
	Items []Item
}

// Labels makes items of labels alone, for the common rail:
//
//	sidebar.New(c, &s, sidebar.Labels("Overview", "Buttons", "Cards"))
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
// take a rail back from another face.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the rail and its pane with mygo's glass plugin instead of the
// design system's tray: what is behind them shows through, frosted and bent
// near their edges, with the plugin's rim. Behaviour, sizes, type and
// accessibility are unchanged.
//
//	sidebar.New(c, &s, items, sidebar.Liquid(true))
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the rail and its pane with goglass's own Liquid Glass, the
// reference implementation's optics: a frosted rail, and a clearer pane that
// slides on it.
//
//	sidebar.New(c, &s, items, sidebar.Lens(true))
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Face builds the two materials a glass sidebar is drawn with: the rail's, and
// the pane under the item chosen.
type Face func(t theme.Theme) (rail, pane ui.Material)

// LiquidWith draws the rail and its pane with materials of the caller's, for
// another glass: goglass's liquid package, a tuned glass plugin, or a material
// that follows the window's own appearance.
//
//	sidebar.New(c, &s, items, sidebar.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material) {
//		return glass.Glass{Style: glass.Regular}, glass.Glass{Style: glass.Clear}
//	}))
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = face
	})
}

// Collapsed shrinks the rail to an icon-only column: section titles, labels,
// badges and chevrons are hidden, icons center in each row, and tooltips show
// item names on hover.
func Collapsed(collapsed bool) Option {
	return optionFunc(func(cfg *config) { cfg.collapsed = collapsed })
}

// Pill rounds the sliding selection highlight, hover fill, and focus mark into
// full capsules (radius = item height / 2), widens the rail's own corner radius
// concentrically (itemRadius + pad), and adds slightly more horizontal item
// padding. It is true by default; pass Pill(false) for rounded rectangles.
//
//	sidebar.New(c, &s, items, sidebar.Pill(false))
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
// keys choose another. The app can read the same change with Changed on the
// returned rail.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// OnToggle runs fn with the index of a submenu and whether it is now open, as
// the pointer or the keys open or close it.
func OnToggle(fn func(index int, open bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onToggle = fn })
}

type skin int

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	size      Size
	name      string
	collapsed bool
	pill      bool
	skin      skin
	face      Face
	itemIDs   []string
	onChange  func(int)
	onToggle  func(int, bool)
}

// Sidebar is a built sidebar. It is a ui.Element — the tree — so Changed,
// Focused and the rest of mygo's API still apply to it. Its items are read by
// assistive technology as a tree, each with the role of a tree item.
type Sidebar struct {
	ui.Element
	cfg      config
	selected *int
}

// Selected returns the index of the item chosen.
func (s Sidebar) Selected() int {
	if s.selected == nil {
		return 0
	}
	return *s.selected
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
	iconSpring    = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.30}}
	chevronSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.22}}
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

// New builds a sidebar of items, of which *selected is the index of the item
// chosen. It is NewSections with one untitled section. Use c.Key(id) before
// construction when the rail needs a stable key.
func New(c *ui.Context, selected *int, items []Item, opts ...Option) Sidebar {
	return NewSections(c, selected, []Section{{Items: items}}, opts...)
}

// NewSections builds a sidebar of titled sections, of which *selected is the
// index of the item chosen. The index counts every item in order, depth first,
// including the children of a submenu that is closed: the rail's items keep
// their indexes as submenus open and close.
//
//	page := 0
//	sidebar.NewSections(c, &page, []sidebar.Section{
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
//	}).Width(196)
func NewSections(c *ui.Context, selected *int, sections []Section, opts ...Option) Sidebar {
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
	t := theme.Resolve(c)
	m := metricsFor(cfg.size, t)
	if cfg.pill {
		m.itemRadius = m.item / 2
		m.radius = m.itemRadius + m.pad
		if !cfg.collapsed {
			m.padX += 3
		}
	}
	rail := ui.Column(c).
		Shrink(0).
		Padding(m.pad).
		Gap(m.gap).
		Radius(m.radius).
		AlignItems(ui.Stretch).
		FocusGroup(ui.Vertical).
		FocusRing(false).
		Clip()
	rail.Role(ui.RoleTree).Label(cfg.name)
	if !rail.Valid() {
		return Sidebar{Element: rail, cfg: cfg, selected: selected}
	}

	railMaterial, pane := materials(t, cfg)
	if railMaterial != nil {
		rail.Material(railMaterial)
	} else {
		// The stylesheet's tray: the muted fill, shaded under its upper lip
		// and lit along its lower one. The stylesheet gives it no backdrop
		// filter; the pane lying in it is clear glass.
		rail.Background(t.Muted).
			InsetShadow(0, 1, 2, 0, t.WellShade).
			InsetShadow(0, -t.Hairline, 0, 0, t.WellRim)
	}

	s := ui.Local(rail, "gg:sidebar", func() state {
		return state{press: -1}
	})
	if s == nil {
		return Sidebar{Element: rail, cfg: cfg, selected: selected}
	}
	if tr.total > 0 {
		*selected = max(0, min(*selected, tr.total-1))
	}
	for _, n := range tr.nodes {
		if n.item.Open != nil {
			n.open = *n.item.Open
		} else if open, ok := s.open[n.key]; ok {
			n.open = open
		} else {
			n.open = n.item.DefaultOpen
		}
	}
	if tr.total == 0 {
		s.open = nil
	} else {
		// A choice the app restored inside a closed submenu opens it, so that
		// the pane has a row to lie on.
		for p := tr.nodes[*selected].parent; p != nil; p = p.parent {
			p.open = true
			if p.item.Open != nil {
				*p.item.Open = true
			}
		}
		// Remove items that left the tree, including children of closed submenus.
		if s.open == nil || tr.total < len(s.open)/2 {
			s.open = make(map[string]bool, tr.total)
		} else {
			clear(s.open)
		}
		for _, n := range tr.nodes {
			s.open[n.key] = n.open
		}
	}

	// Every item reserves the same icon column when any of them has an icon,
	// so that the labels share one left edge however long they are.
	icons := false
	for _, n := range tr.nodes {
		if n.item.Leading != nil {
			icons = true
			break
		}
	}

	a := ui.Animation{Duration: transition, Ease: ui.EaseOut}
	var elems []ui.Element
	var rows []*node
	s.all = s.all[:0]
	s.disabled = s.disabled[:0]
	rail.Children(func() {
		for _, sec := range tr.sections {
			if !cfg.collapsed && sec.title != "" {
				if len(s.all) > 0 {
					ui.Box(c).
						Height(t.Hairline).
						Background(theme.Solid(t.Foreground, 10)).
						Margin(6, m.padX, 6, m.padX).
						AccessHidden(true)
				}
				head := ui.Text(c, sec.title).
					FontSize(max(m.font-3, 10)).
					FontWeight(600).
					LetterSpacing(0.4).
					TextColor(theme.Solid(t.Foreground, 42)).
					Padding(0, m.padX).
					Margin(0, 0, 2, 0).
					SingleLine().
					Role(ui.RoleHeading).
					Level(2)
				if len(s.all) == 0 {
					head.Margin(2, 0, 2, 0)
				}
			}
			var walk func([]*node)
			walk = func(ns []*node) {
				for _, n := range ns {
					rows = append(rows, n)
					s.all = append(s.all, n.all)
					s.disabled = append(s.disabled, n.item.Disabled)
					elems = append(elems, itemElement(c, t, m, n, n.all == *selected, icons, cfg.collapsed, a))
					if n.open {
						walk(n.children)
					}
				}
			}
			walk(sec.roots)
		}
	})

	rowOf := make([]int, tr.total)
	for i := range rowOf {
		rowOf[i] = -1
	}
	for i, n := range rows {
		rowOf[n.all] = i
	}
	s.chosenRow = -1
	if tr.total > 0 {
		s.chosenRow = rowOf[*selected]
	}
	if s.chosenRow < 0 && len(rows) > 0 {
		s.chosenRow, *selected = 0, rows[0].all
	}

	chooseRow := func(row int, keys bool) {
		if row < 0 || row >= len(rows) || rows[row].item.Disabled {
			return
		}
		n := rows[row]
		if n.all != *selected {
			*selected = n.all
			rail.SetChanged()
		}
		s.chosenRow = row
		if keys {
			s.follow = true
		}
	}
	toggled, toggledOpen := -1, false
	toggle := func(row int) {
		n := rows[row]
		if len(n.children) == 0 {
			return
		}
		open := !s.open[n.key]
		s.open[n.key] = open
		if n.item.Open != nil {
			*n.item.Open = open
		}
		// Closing the submenu around the choice takes the choice up to its
		// parent, so that the pane is never left on a hidden row.
		if !open && tr.total > 0 && *selected != n.all && within(tr.nodes[*selected], n) {
			*selected = n.all
			s.chosenRow = row
			rail.SetChanged()
		}
		toggled, toggledOpen = n.all, open
		c.AnimationFrame()
	}

	for i, el := range elems {
		n := rows[i]
		if el.Clicked() {
			chooseRow(i, false)
			if len(n.children) > 0 {
				toggle(i)
			}
		}
		switch {
		case el.Shortcut(0, ui.KeyDown):
			chooseRow(nextRow(rows, s.disabled, i, 1), true)
		case el.Shortcut(0, ui.KeyUp):
			chooseRow(nextRow(rows, s.disabled, i, -1), true)
		case el.Shortcut(0, ui.KeyHome):
			chooseRow(edgeRow(rows, s.disabled, false), true)
		case el.Shortcut(0, ui.KeyEnd):
			chooseRow(edgeRow(rows, s.disabled, true), true)
		case el.Shortcut(0, ui.KeyRight):
			if len(n.children) > 0 {
				if !s.open[n.key] {
					s.open[n.key] = true
					if n.item.Open != nil {
						*n.item.Open = true
					}
					toggled, toggledOpen = n.all, true
					c.AnimationFrame()
				} else {
					for _, child := range n.children {
						if !child.item.Disabled {
							if row := rowOf[child.all]; row >= 0 {
								chooseRow(row, true)
								break
							}
						}
					}
				}
			}
		case el.Shortcut(0, ui.KeyLeft):
			if len(n.children) > 0 && s.open[n.key] {
				toggle(i)
			} else if n.parent != nil {
				chooseRow(rowOf[n.parent.all], true)
			}
		}
	}
	if s.follow && s.chosenRow >= 0 && s.chosenRow < len(elems) {
		elems[s.chosenRow].Focus()
		s.follow = false
	}

	b := &Sidebar{Element: rail, cfg: cfg, selected: selected}
	b.paint(c, t, m, s, elems, pane)
	if rail.Changed() && cfg.onChange != nil {
		cfg.onChange(*selected)
	}
	if toggled >= 0 && cfg.onToggle != nil {
		cfg.onToggle(toggled, toggledOpen)
	}
	return *b
}

// itemElement builds one row of the rail: its icon, its label, optional badge,
// the chevron of a submenu, and the animations that follow its state.
func itemElement(c *ui.Context, t theme.Theme, m metrics, n *node, chosen bool, icons, collapsed bool, a ui.Animation) ui.Element {
	padL := m.padX + float32(n.depth)*m.indent
	justify := ui.Start
	if collapsed {
		padL = m.padX
		justify = ui.Center
	}
	if n.identified {
		c.Key(n.key)
	}
	el := ui.ButtonBase(c).
		Height(m.item).
		Padding(0, m.padX, 0, padL).
		Gap(m.iconGap).
		Justify(justify).
		AlignItems(ui.Center).
		Radius(m.itemRadius).
		FocusRing(false).
		Cursor(ui.CursorPointer).
		Role(ui.RoleTreeItem).
		Level(n.depth + 1)
	if n.item.Disabled {
		el.Disabled(true)
	}
	name := n.item.Label
	if name == "" {
		name = n.item.Name
	}
	if name != "" {
		el.Label(name)
		if collapsed {
			el.Tooltip(name)
		}
	}
	el.AccessSelected(chosen)
	if len(n.children) > 0 {
		el.Expanded(n.open)
	}
	hovered := el.Hovered()
	if hovered && !chosen && !n.item.Disabled {
		el.Background(t.HoverFaint)
	}
	color := theme.Solid(t.Foreground, 80)
	if chosen || (hovered && !n.item.Disabled) {
		color = t.Foreground
	}
	el.TextColor(el.AnimateColor("gg:text", color, a))
	el.Children(func() {
		if collapsed {
			if n.item.Leading != nil {
				icon := ui.Icon(c, n.item.Leading).Size(m.icon, m.icon)
				scale := float32(1)
				switch {
				case chosen && !n.item.Disabled:
					scale = 1.14
				case hovered && !n.item.Disabled:
					scale = 1.06
				}
				grown := icon.AnimateTo("gg:side-icon", scale, iconSpring)
				icon.Scale(grown, grown)
			} else if name != "" {
				for _, r := range name {
					ui.Text(c, string(r)).FontSize(m.font).FontWeight(600).SingleLine()
					break
				}
			}
			return
		}
		if icons {
			slot := ui.Box(c).
				Size(m.icon, m.icon).
				Shrink(0).
				Justify(ui.Center).
				AlignItems(ui.Center)
			if n.item.Leading != nil {
				slot.Children(func() {
					icon := ui.Icon(c, n.item.Leading).Size(m.icon, m.icon)
					scale := float32(1)
					switch {
					case chosen && !n.item.Disabled:
						scale = 1.14
					case hovered && !n.item.Disabled:
						scale = 1.06
					}
					grown := icon.AnimateTo("gg:side-icon", scale, iconSpring)
					icon.Scale(grown, grown)
				})
			}
		}
		if n.item.Label != "" {
			weight := 500
			if chosen {
				weight = 600
			}
			label := ui.Text(c, n.item.Label).
				FontSize(m.font).
				FontWeight(weight).
				Grow(1).
				SingleLine()
			shift := float32(0)
			switch {
			case chosen:
				shift = 2
			case hovered:
				shift = 1
			}
			label.Translate(label.AnimateTo("gg:side-text", shift, iconSpring), 0)
		}
		if (n.item.Badge != "" || len(n.children) > 0) && n.item.Label == "" {
			ui.Spacer(c)
		}
		if n.item.Badge != "" {
			ui.Box(c).Padding(1, 6).Radius(999).Background(t.Secondary).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, n.item.Badge).FontSize(max(m.font-3, 10)).FontWeight(600).SingleLine()
			})
		}
		if len(n.children) > 0 {
			box := ui.Box(c).
				Size(m.chevron, m.chevron).
				Shrink(0).
				Justify(ui.Center).
				AlignItems(ui.Center)
			box.Children(func() {
				// A right chevron turns down as the submenu opens.
				turn := float32(0)
				if n.open {
					turn = 90
				}
				angle := box.AnimateTo("gg:side-chevron", turn, chevronSpring)
				chev := ui.Icon(c, chevron).Size(m.chevron-2, m.chevron-2).Rotate(angle)
				cc := theme.Solid(t.Foreground, 55)
				if chosen || (hovered && !n.item.Disabled) {
					cc = t.Foreground
				}
				chev.TextColor(chev.AnimateColor("gg:side-chev", cc, a))
			})
		}
	})
	return el
}

// node is one item of the rail, with its place among all items and its place in
// the tree.
type node struct {
	item       Item
	depth      int
	key        string
	identified bool
	all        int
	parent     *node
	children   []*node
	open       bool
}

type treeSection struct {
	title string
	roots []*node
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
					n.identified = true
				}
			}
			tr.nodes = append(tr.nodes, n)
			n.children = add(items[i].Children, depth+1, path, n)
			out[i] = n
		}
		return out
	}
	for i, sec := range sections {
		ts := &treeSection{title: sec.Title}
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
func nextRow(rows []*node, disabled []bool, i, d int) int {
	n := len(rows)
	if n == 0 {
		return -1
	}
	for k := 1; k <= n; k++ {
		j := ((i+d*k)%n + n) % n
		if !disabled[j] {
			return j
		}
	}
	return i
}

// edgeRow returns the first row that can be chosen, from the first or the last.
func edgeRow(rows []*node, disabled []bool, last bool) int {
	if last {
		for i := len(rows) - 1; i >= 0; i-- {
			if !disabled[i] {
				return i
			}
		}
		return len(rows) - 1
	}
	for i := range rows {
		if !disabled[i] {
			return i
		}
	}
	return 0
}

// materials returns the rail's material and the pane's. A nil rail is the
// stylesheet's tray, which New paints itself.
func materials(t theme.Theme, cfg config) (ui.Material, ui.Material) {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Interactive: true}, glass.Glass{Style: glass.Regular}
	case skinLens:
		// A regular rail, and a frosted nested pane at rest so the chosen item
		// contrasts clearly; on press it lifts into a crystal-clear LiftedLens.
		return liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16, Specular: true, Interactive: true,
		}, liquid.Material{
			Style: liquid.Regular, Refraction: 22, Bezel: 14, Specular: true, Nested: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t)
		}
	}
	return nil, nil
}

// state is what a rail remembers from one frame to the next: where the pane is,
// and the drag of a press on an item. It lives in the rail element's local
// state.
type state struct {
	ready     bool // the items have been laid out once
	started   bool // the pane has taken its first target
	x, y      float32
	w, h      float32
	rects     []ui.Rect       // the items' boxes, in the rail's coordinates
	all       []int           // each visible row's index among all items
	disabled  []bool          // which rows take neither the pointer nor the keys
	chosenRow int             // the visible row of the item chosen, -1 for none
	open      map[string]bool // which submenus are open, by ID or tree position
	follow    bool            // the keys chose an item, which takes the focus

	focus    float32 // the focus mark's eased strength
	focusIdx int     // the item with the keyboard focus, -1 for none

	dragging      bool
	press         int  // the item partway through a press, -1 for none
	pressedChosen bool // the press began on the pane
	startY        float32
	pointerY      float32
	grab          float32

	grow, followY, jelly float32 // the pane's press growth, follow and deform
	slideY, slideH       float32 // the target the current slide spring was built for
	slide                ui.Animation
	slideSet             bool
}

// paint sets the rail's draw callback, which lays the pane under the items and
// then the focus mark over it.
func (b *Sidebar) paint(c *ui.Context, t theme.Theme, m metrics, s *state, elems []ui.Element, pane ui.Material) {
	rail := b.Element

	// The pane has nowhere to go until the items have been laid out once.
	rects := make([]ui.Rect, len(elems))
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
		if all == *b.selected {
			s.chosenRow = i
			break
		}
	}
	if s.chosenRow < 0 && len(rects) > 0 {
		s.chosenRow = 0
	}

	now := c.Now()
	if ready {
		s.rects = rects
		b.track(c, s, elems, rects, now)
		s.ready = true
	}

	// The rail itself keeps still: only the pane moves, so that a click or a
	// drag never shifts the navigation under the pointer. Held down, the pane
	// grows and turns clear dynamically; released, it starts shrinking at once
	// (matching tabs).
	active := s.press >= 0
	if c.Preferences().ReduceMotion {
		// Less motion asks for still glass: the pane keeps its face and place.
		s.grow, s.followY, s.jelly = 0, 0, 0
	} else {
		s.grow = motion.PressBloom(rail, "gg:side-grow", active)
		pull := float32(0)
		followAnim := motion.FollowBack
		if s.press >= 0 && (s.pressedChosen || s.dragging) {
			pull = s.pointerY - s.grab - (s.y + s.h/2)
			followAnim = motion.Follow
		}
		s.followY = rail.AnimateTo("gg:side-follow", motion.Soft(pull, followMax), followAnim)
		// Use the spring's analytical velocity (matching tabs) so jelly stretch
		// stays smooth throughout the entire slide and settles cleanly on landing.
		velocity := rail.Velocity("gg:side-y") + rail.Velocity("gg:side-h")/2
		stretch := float32(0)
		if active {
			stretch = abs(pull)*jellyPull + abs(velocity)*jellySpeed
		}
		s.jelly = rail.AnimateTo("gg:side-jelly", min(stretch, jellyMax), motion.Jelly)
	}

	s.focusIdx = -1
	for i := range elems {
		if elems[i].FocusVisible() {
			s.focusIdx = i
		}
	}
	s.focus = rail.AnimateTo("gg:side-focus", boolFloat(s.focusIdx >= 0),
		ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})

	// An opaque lens must stay in the draw pass beneath the labels.
	reduceTransparency := c.Preferences().ReduceTransparency
	lifted := !reduceTransparency && b.cfg.skin != skinSolid && pane != nil &&
		s.ready && s.w > 0 && s.h > 0 && s.grow > 0.004 &&
		b.paintLiftedLens(c, rail, t, m, s, pane)
	// When the enlarged pane stays in the rail's draw pass (Solid skin or
	// ReduceTransparency), paint the capsule ends that overhang past the rail's
	// vertical edges in a pass-through overlay so clipping ancestors such as
	// ui.Scroll never slice them off, while keeping the interior beneath labels.
	overhangOverlay := !lifted && s.ready && s.w > 0 && s.h > 0 && s.grow > 0.004 &&
		b.paintOverhangOverlay(c, rail, t, m, s, pane)
	rail.Draw(func(p *ui.Painter, r ui.Rect) {
		b.draw(p, r, t, m, s, pane, lifted, overhangOverlay)
	})
}

// track follows the press and moves the pane to the item chosen, or under the
// pointer while one is dragged.
func (b *Sidebar) track(c *ui.Context, s *state, elems []ui.Element, rects []ui.Rect, now time.Time) {
	// PressedButton stays true wherever the pointer goes, while Pressed does
	// not: a drag that leaves the item it began on still follows.
	pressed := -1
	for i := range elems {
		if button, held := elems[i].PressedButton(); held && button == 0 {
			pressed = i
		}
	}

	if s.press < 0 {
		if pressed >= 0 {
			// A press begins on an item: remember where, and what of the
			// pane it holds, so that dragging it from the chosen item
			// keeps the offset.
			s.press = pressed
			s.pressedChosen = pressed < len(s.all) && s.all[pressed] == *b.selected
			_, py, _ := elems[pressed].PointerPosition()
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
	} else if s.press >= len(elems) {
		// The visible rows shrank while an item was held: drop the stale press safely.
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	} else if elems[s.press].PressCanceled() {
		// The system took the press: choose nothing.
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	} else if _, held := elems[s.press].PressedButton(); !held {
		// The press ended: a drag chooses the item under the pointer, where
		// the pane was heading, and a click is the item's to choose. A click
		// on the pane itself holds its press on a moment, so a quick one
		// still shows its growth.
		if s.dragging {
			if i, ok := nearest(rects, s.disabled, s.pointerY-s.grab); ok {
				if i < len(s.all) && s.all[i] != *b.selected {
					*b.selected = s.all[i]
					b.Element.SetChanged()
				}
				s.chosenRow = i
				elems[i].Focus()
			}
		}
		s.press = -1
		s.dragging = false
		s.pressedChosen = false
	} else {
		// The pointer, in the item's axes, wherever on the rail it goes.
		_, py, _ := elems[s.press].PointerPosition()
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
	if s.press >= 0 && !s.dragging && s.press < len(rects) && (s.press >= len(s.disabled) || !s.disabled[s.press]) {
		if !s.started {
			s.x = b.Element.Jump("gg:side-x", rects[i].X)
			s.y = b.Element.Jump("gg:side-y", rects[i].Y)
			s.w = b.Element.Jump("gg:side-w", rects[i].W)
			s.h = b.Element.Jump("gg:side-h", rects[i].H)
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
		s.x = b.Element.Jump("gg:side-x", target.X)
		s.y = b.Element.Jump("gg:side-y", target.Y)
		s.w = b.Element.Jump("gg:side-w", target.W)
		s.h = b.Element.Jump("gg:side-h", target.H)
		s.started = true
		return
	}

	s.x = b.Element.AnimateTo("gg:side-x", target.X, spring)
	s.y = b.Element.AnimateTo("gg:side-y", target.Y, spring)
	s.w = b.Element.AnimateTo("gg:side-w", target.W, spring)
	s.h = b.Element.AnimateTo("gg:side-h", target.H, spring)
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
func (b *Sidebar) paintLiftedLens(c *ui.Context, rail ui.Element, t theme.Theme, m metrics, s *state, pane ui.Material) bool {
	lb := rail.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return false
	}
	grow := clamp(s.grow, 0, 1)
	lifted.PaintOverlay(c, lifted.OverlaySpec{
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
		Bloom:       grow,
		Pane:        pane,
		Shadow:      true,
		Shade:       t.Shade,
		ShadowY:     2 + 4*grow,
		ShadowBlur:  6 + 10*grow,
		ShadowAlpha: 0.30 * grow,
	})
	return true
}

// paintOverhangOverlay paints the left and right overhanging ends of an
// enlarged non-lifted pane (Solid skin or ReduceTransparency) in an unclipped
// overlay so parent clipping containers (such as ui.Scroll) never clip them,
// while the interior stays in rail.Draw beneath the item labels.
func (b *Sidebar) paintOverhangOverlay(c *ui.Context, rail ui.Element, t theme.Theme, m metrics, s *state, pane ui.Material) bool {
	lb := rail.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return false
	}
	ui.Overlay(c, func() {
		ui.Box(c).Absolute().Left(0).Top(0).Fill().PassThrough().Draw(func(p *ui.Painter, _ ui.Rect) {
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
			p.Transform(place.Transform, 0, 0, func() {
				if box.X < 0 {
					left := ui.Rect{
						X: box.X - shadowPad,
						Y: box.Y - shadowPad,
						W: -(box.X - shadowPad),
						H: box.H + 2*shadowPad,
					}
					p.Clip(left, 0, func() {
						b.paintPane(p, box, radii, t, s, pane, false)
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
						b.paintPane(p, box, radii, t, s, pane, false)
					})
				}
			})
		})
	})
	return true
}

func (b *Sidebar) draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, s *state, pane ui.Material, lifted, overhangOverlay bool) {
	if !s.ready || s.w <= 0 || s.h <= 0 {
		return
	}
	box, _ := paneBox(r, m, s)
	radii := paneRadii(box, r, m, s, b.cfg.pill, 1)

	paint := func() {
		b.paintPane(p, box, radii, t, s, pane, lifted)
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
	if b.cfg.skin == skinSolid {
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

func (b *Sidebar) paintPane(p *ui.Painter, box ui.Rect, radii [4]float32, t theme.Theme, s *state, pane ui.Material, lifted bool) {
	radius := max(radii[0], radii[1], radii[2], radii[3])

	// At rest the chosen item sits on a frosted contrast pane; pressed and
	// enlarged it becomes highly transparent so underlying text stays clear.
	_, isLiquid := pane.(liquid.Material)
	opaqueSelection := p.Preferences().ReduceTransparency && pane != nil && b.cfg.skin != skinCustom
	if !(lifted && (isLiquid || p.Accelerated())) {
		if s.grow > 0.01 {
			// Lifted off the tray, the pane gathers a deeper shadow under it.
			p.Shadow(box, radius, 0, 2+4*s.grow, 6+10*s.grow, 0, t.Shade.Alpha(0.30*s.grow))
		}
		switch {
		case b.cfg.skin == skinSolid:
			p.Shadow(box, radius, 0, 1, 2, 0, t.Contact)
			g := clamp(s.grow, 0, 1)
			// Solid skin keeps its tactile frosted-glass character (no
			// backdrop refraction shader): a semi-translucent lifted body,
			// top dome highlight + bottom bounce light, and a crisp rim.
			fillAlpha := 1 - 0.52*g
			face.DrawRadii(p, box, radii, t.Hairline, t.Control.Alpha(fillAlpha), t.Edge,
				[]face.Line{{Y: t.Hairline, C: t.ControlRim}}, 1)
			if g > 0.01 {
				topSheen, botBounce, rimAlpha := float32(0.32), float32(0.14), float32(0.72)
				if t.Dark {
					topSheen, botBounce, rimAlpha = 0.22, 0.10, 0.48
				}
				corner.Clip(p, box, radii, func() {
					p.FillGradient(box, ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: ui.RGB(255, 255, 255).Alpha(topSheen * g), At: 0},
							{Color: ui.RGB(255, 255, 255).Alpha(topSheen * 0.24 * g), At: 0.36},
							{Color: ui.Transparent, At: 0.62},
							{Color: ui.RGB(255, 255, 255).Alpha(botBounce * g), At: 1},
						},
					}, 0)
				})
				corner.Stroke(p, box, radii, max(t.Hairline, 1/p.Scale()), t.Rim.Alpha(rimAlpha*g))
			}
		default:
			if opaqueSelection {
				face.OpaqueSelection(p, box, radii)
			} else if pane != nil {
				pane.PaintMaterial(p, box, radii)
			}
		}
	}

	if a := clamp(1-s.grow, 0, 1); !opaqueSelection && a > 0.01 {
		// At rest the pane is clear glass: a brighter wash over its face, a
		// sheen from the top edge, and a rim of light all round it; held, the
		// wash eases out as the stylesheet's pane takes over.
		white := float32(0.16)
		sheen := float32(0.24)
		rim := t.Rim
		if t.Dark {
			white, sheen = 0.10, 0.15
			rim = ui.RGB(255, 255, 255).Alpha(0.35)
		}
		corner.Fill(p, box, radii, ui.RGB(255, 255, 255).Alpha(white*a))
		corner.Clip(p, box, radii, func() {
			p.FillGradient(box, ui.LinearGradient{
				Angle: 180, // down the pane
				Stops: []ui.GradientStop{
					{Color: ui.RGB(255, 255, 255).Alpha(sheen * a), At: 0},
					{Color: ui.RGB(255, 255, 255).Alpha(sheen * 0.35 * a), At: 0.40},
					{Color: ui.Transparent, At: 0.80},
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
func nearest(rects []ui.Rect, disabled []bool, y float32) (int, bool) {
	best, found := -1, false
	distance := float32(0)
	for i, r := range rects {
		if r.H <= 0 || i < len(disabled) && disabled[i] {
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
