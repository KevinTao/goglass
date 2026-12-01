// Package navigator draws a module navigator — panes of glass standing side by
// side, each the spine of a module while another is open, and the one open
// showing its content — for mygo's native UI.
//
//	navigator.New(c, &app.module, []navigator.Item{
//		{Label: "Overview", Icon: grid, Body: func() { app.overview(c) }},
//		{Label: "Reports", Icon: chart, Body: func() { app.reports(c) }},
//		{Label: "Settings", Icon: gear, Body: func() { app.settings(c) }},
//	})
//
// A module's spine carries its icon and its name set vertically, one glyph to a
// line. A click, or the arrows while one has the focus, opens another module
// and folds the one open back to its spine; a module is open at a time, so the
// panes trade their widths on a spring, the one arriving and the one leaving
// moving at once. The component wraps nothing: it draws no pane of its own and
// fills the width of the row it is in, with the height its view gives it, the
// panes themselves being the card's thickness (card.Pane and card.Edge), each on
// the design system's clear glass or on mygo's glass plugin or on goglass's
// Liquid Glass.
//
// The layout follows the room it is given. When the closed panes would leave
// the open one too little of it, they slide under one another in a deck, each
// showing its icon and the first glyph of its name, and the open pane stands
// above them, so that what it shows is never covered; Stack lays them down that
// way whatever the room. Below 720 DIPs the spines keep their icons and let
// their names go, and below 520 DIPs the navigator stands its panes in a
// column, a spine lying across the top of each. A module without a Body cannot
// be opened and is left out of the pointer's and the keys' way.
package navigator

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Item is one module of a navigator: its name, the icon on its spine, and what
// it shows when open.
type Item struct {
	// Label is the module's name, set vertically on its spine and read as the
	// heading of what it shows.
	Label string
	// Name is what screen readers call the module when Label is empty, as a
	// module shown by its icon alone is named by it.
	Name string
	// Icon is drawn at the top of the spine, above the name.
	Icon *ui.SVG
	// Body builds what the module shows when it is open. A module without a
	// Body cannot be opened.
	Body func()
}

// Option configures a navigator before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Small tightens a navigator: 56 DIP spines in place of 64, closer panes, and a
// 14 DIP heading in place of 16.
func Small(small bool) Option {
	return optionFunc(func(cfg *config) { cfg.small = small })
}

// Solid draws the panes as the stylesheet does, on the card's glass. It is the
// default, so it is only needed to take a navigator back from another face.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the panes with mygo's glass plugin instead of the design
// system's: what is behind them shows through, frosted and bent near their
// edges, with the plugin's rim. Behaviour, sizes, type and accessibility are
// unchanged.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the panes on goglass's own Liquid Glass, with the reference
// implementation's optics.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// LiquidWith puts a material of the caller's on the panes, for a navigator on
// glass of its own.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		if m != nil {
			cfg.skin = skinCustom
			cfg.face = m
		}
	})
}

// Stack lays the spines down in an overlapping deck — each closed pane showing
// no more than its icon — whether or not the room asks for one. Without it a
// navigator stacks only when its panes would leave the open one too narrow.
func Stack(stack bool) Option {
	return optionFunc(func(cfg *config) { cfg.stack = stack })
}

// Lazy defers building closed modules' Body until a module is open (or
// animating closed), reducing per-frame build cost for heavy module views.
func Lazy(lazy bool) Option {
	return optionFunc(func(cfg *config) { cfg.lazy = lazy })
}

// Height sets the navigator's height in DIPs, overriding the default height of
// 420 DIPs (or 360 DIPs with Small).
func Height(dips float32) Option {
	return optionFunc(func(cfg *config) { cfg.height = dips })
}

// Name is what screen readers call the group of modules, "Modules" when empty.
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// OnChange runs fn with the index of the module opened, each time another one
// is.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

type skin uint8

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	small    bool
	stack    bool
	lazy     bool
	height   float32
	skin     skin
	face     ui.Material
	name     string
	onChange func(int)
}

// Navigator is a built navigator. It is a ui.Element, so Width, Height and the
// rest of mygo's API still apply to it; a width the view gives it overrides the
// one it measures itself against.
type Navigator struct {
	ui.Element
	selected *int
}

// Selected returns the index of the module open.
func (n Navigator) Selected() int {
	if n.selected == nil {
		return 0
	}
	return *n.selected
}

// The widths the layout changes at: below the first the spines keep their icons
// and let their names go, below the second the panes stand in a column.
const (
	narrowWidth  = 720
	stackedWidth = 520

	// The least a stacked spine shows, and the most the stack may hand the open
	// pane when Stack is asked for on a navigator with room to spare.
	stackStep   = 40
	forcedStep  = 48
	targetMin   = 280
	targetMax   = 440
	targetShare = 0.40
)

// The springs and curves of the navigator. A choice trades the panes' widths on
// a spring that settles without overshooting, as glass does; what the pane
// shows fades in after the choice moves, so that it does not race the width.
var (
	openSpring  = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond}}
	contentFade = ui.Animation{
		Duration:  180 * time.Millisecond,
		Ease:      ui.EaseOut,
		Delay:     90 * time.Millisecond,
		NonMotion: true,
	}
	hoverFade = ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	focusFade = ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
)

// measure is what a navigator remembers of the window it was last built in,
// to notice a resize a frame before its layout arrives, and which panes were
// still visibly open for Lazy mode.
type measure struct {
	window   float32
	openFrac []float32
}

// metrics are the distances a navigator is laid out by.
type metrics struct {
	height                 float32
	gap, rail, radius, pad float32
	icon, iconGap          float32
	font, title            float32
	minBody                float32
}

func metricsFor(cfg config, t theme.Theme) metrics {
	m := metrics{
		height: 420, gap: 10, rail: 64, radius: t.Radius, pad: 20,
		icon: 20, iconGap: 10, font: 13.5, title: 16, minBody: 120,
	}
	if cfg.small {
		m.height, m.gap, m.rail = 360, 8, 56
		m.pad, m.icon, m.font, m.title = 16, 16, 12.5, 14
	}
	if cfg.height > 0 {
		m.height = cfg.height
	}
	return m
}

// New builds a navigator of items, of which *selected is the index of the one
// open:
//
//	navigator.New(c, &app.module, items, navigator.Lens(true))
//
// The index is clamped to the items, and moved to the first module that can be
// opened when it names one that cannot.
func New(c *ui.Context, selected *int, items []Item, opts ...Option) Navigator {
	cfg := config{name: "Modules"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if c == nil || selected == nil || len(items) == 0 {
		return Navigator{}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg, t)
	n := len(items)

	root := ui.Row(c).WidthPercent(100).AlignItems(ui.Stretch).Height(m.height)
	if !root.Valid() {
		return Navigator{selected: selected}
	}

	// The room the navigator has is the previous frame's, as a view builds
	// before its layout runs; the frame asked for below brings the new size in
	// before anyone sees it.
	w := root.Bounds().W
	stacked := w > 0 && w < stackedWidth
	narrow := !stacked && w > 0 && w < narrowWidth
	if narrow {
		m.rail = 56
	}

	// A view builds before its layout runs, so the width it reads is the
	// frame before's: at the first build of a window and after a resize, ask
	// for the frame that lays the new size out, so that the layout a
	// threshold asks for follows the window.
	st := ui.Local(root, "gg:nav:measure", func() measure { return measure{} })
	if st != nil {
		if winW, _ := c.Size(); winW != st.window {
			st.window = winW
			c.AnimationFrame()
		}
		if len(st.openFrac) != n {
			st.openFrac = make([]float32, n)
		}
	}

	if *selected < 0 {
		*selected = 0
	}
	if *selected >= n {
		*selected = n - 1
	}
	if items[*selected].Body == nil {
		for i := range items {
			if items[i].Body != nil {
				*selected = i
				break
			}
		}
	}

	// How far apart closed panes stand, and so how much of each the next one
	// covers. With the room to spare the panes keep their spines and their
	// gaps; without it, they slide under one another until the open pane has
	// room for its content again. The deck is laid out so that the panes fill
	// the row exactly, the open one included, whatever its place in it.
	step := m.rail + m.gap
	deck := false
	if w > 0 && !stacked && n > 1 {
		target := clamp(targetShare*w, targetMin, targetMax)
		if cfg.stack || w-float32(n-1)*step < m.rail+target {
			deck = true
			step = (w - m.rail - m.gap - target) / float32(n-1)
			if cfg.stack {
				step = min(step, forcedStep)
			}
			step = clamp(step, stackStep, m.rail+m.gap)
		}
	}
	overlap := m.rail + m.gap - step

	// A pane's content is laid out at the width it has when open, however
	// narrow it is on the way: a fixed width keeps its text from wrapping
	// again frame by frame, and the pane clips what is not shown yet.
	bodyW := float32(520) // a guess for the frame before the window measures
	if w > 0 {
		switch {
		case stacked:
			bodyW = w
		case deck:
			bodyW = w - float32(n-1)*step - m.rail
		default:
			bodyW = w - float32(n-1)*m.gap - float32(n)*m.rail
		}
	}
	bodyW = max(bodyW, m.minBody)

	tabs := make([]ui.Element, 0, n)
	panes := make([]ui.Element, 0, n)
	panels := make([]ui.Element, 0, n)

	var list ui.Element
	root.Children(func() {
		if stacked {
			list = ui.Column(c)
			list.FocusGroup(ui.Vertical).Orientation(ui.Vertical)
		} else {
			list = ui.Row(c)
			list.FocusGroup(ui.Horizontal)
		}
		// The list is not clipped: a pane's shadow gathers under it and outside
		// its box, and the panes clip what they show themselves. Its grown
		// share starts from nothing rather than from the width of the panes'
		// content, which a panel keeps at the width it has when open: from
		// that content the row would widen by a panel's worth on every choice.
		list.Width(0).Grow(1).Gap(m.gap).AlignItems(ui.Stretch).
			Role(ui.RoleTabList).Label(cfg.name)
		list.Children(func() {
			for i, item := range items {
				compact := deck && i != *selected
				mountBody := !cfg.lazy || i == *selected || (st != nil && st.openFrac[i] > 0.01)
				pane, tab, panel := stripElement(c, t, m, cfg, item, stacked, narrow, compact, mountBody, bodyW)
				panes = append(panes, pane)
				tabs = append(tabs, tab)
				panels = append(panels, panel)
			}
		})
	})
	if !list.Valid() || len(tabs) != n {
		return Navigator{Element: root, selected: selected}
	}

	// A click opens a module; the arrows, Home and End move the focus among
	// the spines, and the choice follows it, so that the module under the
	// focus is the one open, as a tab list behaves.
	changed := false
	for i := range items {
		if items[i].Body == nil {
			continue
		}
		if tabs[i].Clicked() {
			if *selected != i {
				*selected = i
				changed = true
			}
			tabs[i].Focus()
		}
		if tabs[i].Focused() && *selected != i {
			*selected = i
			changed = true
		}
	}

	// Each pane grows by its share of the free room, its share being how far
	// it is open: the panes' widths trade on one spring, the one arriving and
	// the one leaving moving together, and the room never overflowing on the
	// way.
	open := *selected
	for i := range items {
		pane, tab := panes[i], tabs[i]
		frac := pane.AnimateTo("gg:nav:open", boolFloat(i == open), openSpring)
		if st != nil {
			st.openFrac[i] = frac
		}
		pane.Grow(frac)
		if deck {
			// Every pane but the last slides its next one over its right edge;
			// the open one stands above the deck, so that what it shows is never
			// covered by the pane beside it.
			if i < n-1 && i != open {
				pane.Margin(0, -overlap, 0, 0)
			}
			if i == open {
				pane.ZIndex(1)
			}
		}
		if i == open {
			pane.Shadow(0, 1, 2, 0, t.Contact).Shadow(0, 14, 34, -16, t.Shade)
		} else {
			pane.Shadow(0, 1, 2, 0, t.Contact).Shadow(0, 8, 24, -12, t.Shade)
		}
		tab.AccessSelected(i == open)
		// A closed pane is out of the way: it takes neither the pointer nor
		// the focus, and screen readers read the tab's own name only, as a
		// tab panel that is not shown.
		closed := i != open
		panel := panels[i]
		panel.Opacity(tab.AnimateTo("gg:nav:content", boolFloat(i == open), contentFade)).
			IgnoreInput(closed).AccessHidden(closed)

		button, held := tab.PressedButton()
		gs, gx, gy := glow.Apply(pane, held && button == 0)
		// Hover feedback highlights closed spines across every skin without
		// washing over the already-open module's content pane.
		hover := pane.AnimateTo("gg:nav:hover", boolFloat(tab.Hovered() && closed && items[i].Body != nil), hoverFade)
		// The keyboard's mark is a line inside the pane, clear of its finish:
		// the spine is what takes the focus, but a ring round the spine would
		// run down the open card as a pair of vertical lines.
		focus := pane.AnimateTo("gg:nav:focus", boolFloat(tab.FocusVisible()), focusFade)
		radius := m.radius
		solid := cfg.skin == skinSolid
		pane.Draw(func(p *ui.Painter, r ui.Rect) {
			if hover > 0.004 {
				p.Fill(r, t.Hover.Alpha(0.6*hover), radius)
			}
			if solid {
				card.Edge(t, radius)(p, r)
			}
			if focus > 0.004 {
				const inset, width = 3, 2
				p.Stroke(ui.Rect{
					X: r.X + inset, Y: r.Y + inset,
					W: r.W - 2*inset, H: r.H - 2*inset,
				}, t.FocusLine.Alpha(focus), radius-inset, width)
			}
			if gs > 0.004 {
				glow.Draw(p, r, radius, r.X+gx, r.Y+gy, gs, t.Dark)
			}
		})
		if items[i].Body != nil {
			follow.Apply(c, pane, tab, follow.Options{NoGrow: true})
		}
	}

	if changed {
		list.SetChanged()
		root.SetChanged()
	}
	if root.Changed() && cfg.onChange != nil {
		cfg.onChange(*selected)
	}
	return Navigator{Element: root, selected: selected}
}

// stripElement builds one module: its pane of glass, the spine that is its tab,
// and what it shows beside the spine while it is open. The pane's width comes
// later, from how far it is open; the spine keeps its own.
func stripElement(c *ui.Context, t theme.Theme, m metrics, cfg config, item Item, stacked, narrow, compact, mountBody bool, bodyW float32) (ui.Element, ui.Element, ui.Element) {
	name := item.Label
	if name == "" {
		name = item.Name
	}

	pane := ui.Row(c).
		Basis(m.rail).
		Shrink(0).
		Radius(m.radius).
		Clip().
		AlignItems(ui.Stretch)
	switch cfg.skin {
	case skinSolid:
		if material := card.Pane(t); material != nil {
			pane.Material(material)
		} else {
			pane.Background(t.Card)
		}
	default:
		pane.Material(materialFor(cfg))
	}

	// The tab is the spine, not the pane: a tab's children are presentational
	// to assistive technology, so what the module shows is its sibling, which
	// the tab names with Controls. The content of an open module is therefore
	// read, and the spine alone takes the pointer and the focus.
	var tab, panel ui.Element
	if stacked {
		pane.Children(func() {
			col := ui.Column(c).Grow(1).AlignItems(ui.Stretch)
			col.Children(func() {
				tab = ui.ButtonBase(c).
					Height(m.rail).
					Padding(0, m.pad).
					Gap(m.iconGap).
					AlignItems(ui.Center).
					Justify(ui.Start).
					Role(ui.RoleTab).
					FocusRing(false).
					Cursor(ui.CursorPointer)
				if name != "" {
					tab.Label(name)
				}
				if item.Body == nil {
					tab.Disabled(true)
				}
				tab.Children(func() {
					if item.Icon != nil {
						ui.Icon(c, item.Icon).Size(m.icon, m.icon).TextColor(t.Foreground)
					}
					if !narrow && name != "" {
						ui.Text(c, name).FontSize(m.font + 1).FontWeight(500).
							TextColor(t.Foreground).SingleLine()
					}
				})

				panel = ui.Column(c).Grow(1).Clip().Padding(m.pad).Gap(m.gap).
					Role(ui.RoleTabPanel)
				if name != "" {
					panel.Label(name)
				}
				panel.Children(func() {
					if mountBody {
						moduleBody(c, t, m, item)
					}
				})
			})
		})
	} else {
		pane.Children(func() {
			// A spine under another pane shows what the deck leaves of it: its
			// icon at the left edge, and the first glyph of its name, so that a
			// module can still be told from its neighbours. The open spine has
			// room for all of it.
			align, left := ui.Center, float32(0)
			if compact {
				align, left = ui.Start, 12
			}
			tab = ui.ButtonBase(c).
				Column().
				Width(m.rail).
				Shrink(0).
				Padding(m.pad, 0, m.pad, left).
				Gap(m.iconGap).
				AlignItems(align).
				Justify(ui.Start).
				Role(ui.RoleTab).
				FocusRing(false).
				Cursor(ui.CursorPointer)
			if name != "" {
				tab.Label(name)
			}
			if item.Body == nil {
				tab.Disabled(true)
			}
			tab.Children(func() {
				if item.Icon != nil {
					ui.Icon(c, item.Icon).Size(m.icon, m.icon).TextColor(t.Foreground)
				}
				switch {
				case compact:
					if r := firstGlyph(name); r != 0 {
						ui.Text(c, string(r)).FontSize(m.font).FontWeight(500).
							TextColor(t.Foreground.Alpha(0.7)).SingleLine()
					}
				case !narrow && name != "":
					spine(c, t, m, name)
				}
			})

			panel = ui.Column(c).Width(bodyW).Shrink(0).Clip().
				Padding(m.pad).Gap(m.gap).Role(ui.RoleTabPanel)
			if name != "" {
				panel.Label(name)
			}
			panel.Children(func() {
				if mountBody {
					moduleBody(c, t, m, item)
				}
			})
		})
	}
	tab.Controls(panel)
	return pane, tab, panel
}

// firstGlyph returns the first rune of a name that is not a space, for the
// single glyph a stacked spine keeps.
func firstGlyph(name string) rune {
	for _, r := range name {
		if r != ' ' {
			return r
		}
	}
	return 0
}

// moduleBody builds what an open module shows: its name as the heading, and
// what its Body builds below, scrolling when it is long.
func moduleBody(c *ui.Context, t theme.Theme, m metrics, item Item) {
	if item.Label != "" {
		ui.Text(c, item.Label).FontSize(m.title).FontWeight(500).
			TextColor(t.Foreground).SingleLine()
	}
	if item.Body != nil {
		ui.Scroll(c).Grow(1).Children(item.Body)
	}
}

// spine sets a module's name down its spine, one glyph to a line, as a Chinese
// vertical label runs; a long name keeps four glyphs and an ellipsis.
func spine(c *ui.Context, t theme.Theme, m metrics, name string) {
	runes := []rune(name)
	if len(runes) > 5 {
		runes = append(runes[:4], '…')
	}
	col := ui.Column(c).AlignItems(ui.Center)
	col.Children(func() {
		for _, r := range runes {
			if r == ' ' {
				ui.Spacer(c).Height(6)
				continue
			}
			ui.Text(c, string(r)).FontSize(m.font).FontWeight(500).
				LineHeight(1.1).TextColor(t.Foreground).SingleLine()
		}
	})
}

// materialFor returns the pane's material for a face other than the design
// system's, whose material card.Pane supplies.
func materialFor(cfg config) ui.Material {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Refraction: 30, Bezel: 16,
			Specular: true, Interactive: true,
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// clamp limits v to the range lo through hi.
func clamp(v, lo, hi float32) float32 {
	return max(lo, min(v, hi))
}
