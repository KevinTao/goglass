// Package navigator draws a module navigator — panes of glass standing side by
// side, each the spine of a module while another is open, and the one open
// showing its content — for mygo's native UI.
//
//	navigator.New(app.module, []navigator.Item{
//		{Label: "Overview", Icon: grid, Body: func() { app.overview() }},
//		{Label: "Reports", Icon: chart, Body: func() { app.reports() }},
//		{Label: "Settings", Icon: gear, Body: func() { app.settings() }},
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

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/follow"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/values"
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
	Icon     *ui.SVG
	IconSpec icon.Spec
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

// Skin selects the pane surface skin (Solid, Liquid, or Lens) and updates in
// place without rebuilding the navigator when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the panes as the stylesheet does, on the card's glass. It is the
// default, so it is only needed to take a navigator back from another face.
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the panes with mygo's glass plugin instead of the design
// system's: what is behind them shows through, frosted and bent near their
// edges, with the plugin's rim. Behaviour, sizes, type and accessibility are
// unchanged.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the panes on goglass's own Liquid Glass, with the reference
// implementation's optics.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith puts a material of the caller's on the panes, for a navigator on
// glass of its own.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		if m != nil {
			cfg.skinFn = nil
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
// animating closed), reducing the cost of mounting heavy module views.
func Lazy(lazy bool) Option {
	return optionFunc(func(cfg *config) { cfg.lazy = lazy })
}

// Height sets the navigator's height in DIPs, overriding the default height of
// 420 DIPs (or 360 DIPs with Small).
// Accepts a static float32, *ui.Signal[float32], *ui.Memo[float32], or func() float32.
func Height[V values.Float32Value](dips V) Option {
	fn := values.Float32(dips)
	return optionFunc(func(cfg *config) { cfg.height = fn })
}

// Name is what screen readers call the group of modules, "Modules" when empty.
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string.
func Name[V ui.StringValue](name V) Option {
	fn := values.String(name)
	return optionFunc(func(cfg *config) { cfg.name = fn })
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

// Surface selects automatic inheritance, a flat fill, or the configured
// glass skin. A reactive mode updates the existing component in place.
func Surface[V theme.SurfaceValue](mode V) Option {
	read := values.Surface(mode)
	return optionFunc(func(cfg *config) { cfg.policy.Mode = read })
}

// Feedback configures decorative hover and press feedback intensity for
// module panes.
func Feedback(src feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = src })
}

type config struct {
	policy         face.SurfacePolicy
	feedbackSource feedback.Source
	small          bool
	stack    bool
	lazy     bool
	height   func() float32
	skin     skin
	skinFn   func() theme.Skin
	face     ui.Material
	name     func() string
	onChange func(int)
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

// Navigator is a built navigator. It is a ui.Element, so Width, Height and the
// rest of mygo's API still apply to it; a width the view gives it overrides the
// one it measures itself against.
type Navigator struct {
	ui.Element
	selected *ui.Signal[int]
}

// Selected returns the index of the module open.
func (n Navigator) Selected() int {
	if n.selected == nil {
		return 0
	}
	return n.selected.Get()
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

// metrics are the distances a navigator is laid out by.
type metrics struct {
	height         float32
	gap, rail, pad float32
	icon, iconGap  float32
	font, title    float32
	minBody        float32
}

func metricsFor(cfg config) metrics {
	m := metrics{
		height: 420, gap: 10, rail: 64, pad: 20,
		icon: 20, iconGap: 10, font: 13.5, title: 16, minBody: 120,
	}
	if cfg.small {
		m.height, m.gap, m.rail = 360, 8, 56
		m.pad, m.icon, m.font, m.title = 16, 16, 12.5, 14
	}
	if cfg.height != nil {
		if h := ui.Untrack(cfg.height); h > 0 {
			m.height = h
		}
	}
	return m
}

// New builds a navigator of items, where selected holds the index of the one
// open:
//
//	navigator.New(app.module, items, navigator.Lens(true))
//
// Clicking a spine or using arrow keys automatically updates selected
// (selected.Set(i)) before invoking OnChange. The index is clamped to the
// items, and moved to the first module that can be opened when it names one
// that cannot.
func New(selected *ui.Signal[int], items []Item, opts ...Option) Navigator {
	c := ui.Current()
	cfg := config{name: func() string { return "Modules" }}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if c == nil || selected == nil || len(items) == 0 {
		return Navigator{}
	}

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg)
	n := len(items)

	heightFn := func() float32 {
		if cfg.height != nil {
			if h := cfg.height(); h > 0 {
				return h
			}
		}
		return m.height
	}
	root := ui.Row().Style(sty.Width(sty.Percent(100)), sty.Align(sty.Stretch), sty.Height(heightFn))
	if !root.Valid() {
		return Navigator{selected: selected}
	}

	ui.Watch(selected.Get, func(index, _ int) {
		i := max(0, min(n-1, index))
		if items[i].Body == nil {
			for j := range items {
				if items[j].Body != nil {
					i = j
					break
				}
			}
		}
		if i != index {
			selected.Set(i)
		}
	})
	if cfg.onChange != nil {
		root.OnChange(func() { cfg.onChange(selected.Peek()) })
	}
	// Only layout mode changes remount the spines. Continuous resizing adjusts
	// margins and the panel width without disturbing focus or body state.
	type mode struct{ stacked, narrow, deck bool }
	type geometry struct {
		mode
		bodyW, overlap float32
	}
	size := root.Size()
	dimensions := ui.NewMemo(func() geometry {
		w := size.Get().Width
		stacked := w > 0 && w < stackedWidth
		narrow := !stacked && w > 0 && w < narrowWidth
		m := m
		if narrow {
			m.rail = 56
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

		return geometry{mode{stacked, narrow, deck}, bodyW, overlap}
	})
	root.Children(func() {
		ui.DynamicOn(func() mode { return dimensions.Get().mode }, func(layout mode) {
			m := m
			if layout.narrow {
				m.rail = 56
			}
			var list ui.Element
			if layout.stacked {
				list = ui.Column().FocusGroup(ui.Vertical).Orientation(ui.Vertical)
			} else {
				list = ui.Row().FocusGroup(ui.Horizontal)
			}
			list.Style(sty.Width(0), sty.Grow(1), sty.Gap(m.gap), sty.Align(sty.Stretch)).Role(ui.RoleTabList).Label(cfg.name)
			list.Children(func() {
				for i, item := range items {
					open := func() bool { return i == selected.Get() }
					closed := func() bool { return !open() }
					compact := func() bool { return layout.deck && closed() }
					frac := ui.AnimateTo(func() float32 { return boolFloat(open()) }, openSpring)
					mount := func() bool { return !cfg.lazy || open() || frac.Get() > .01 }
					pane, tab, panel := stripElement(readTheme, m, cfg, item, layout.stacked, layout.narrow, compact, mount, func() float32 { return dimensions.Get().bodyW })
					if item.Body != nil {
						choose := func() {
							if selected.Peek() != i {
								selected.Set(i)
								list.SetChanged()
								root.SetChanged()
							}
						}
						tab.OnClick(func() { choose(); tab.Focus() }).OnFocus(func(focused bool) {
							if focused {
								choose()
							}
						})
						follow.Apply(c, pane, tab, follow.Options{
							NoGrow: true,
							Gain: func() float32 {
								return feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences()).Gain
							},
						})
					}
					pane.Style(sty.Grow(frac.Get))
					if layout.deck {
						pane.Style(sty.MarginRight(func() float32 {
							if closed() && i < n-1 {
								return -dimensions.Get().overlap
							}
							return 0
						}), sty.ZIndex(func() int {
							if open() {
								return 1
							}
							return 0
						}))
					}
					pane.Style(sty.Dynamic(func() sty.Attr {
						t := readTheme()
						if open() {
							return sty.Shadow(sty.BoxShadow{Y: 1, Blur: 2, Color: t.Contact}, sty.BoxShadow{Y: 14, Blur: 34, Spread: -16, Color: t.Shade})
						}
						return sty.Shadow(sty.BoxShadow{Y: 1, Blur: 2, Color: t.Contact}, sty.BoxShadow{Y: 8, Blur: 24, Spread: -12, Color: t.Shade})
					}))
					tab.AccessSelected(open)
					content := ui.AnimateTo(func() float32 { return boolFloat(open()) }, contentFade)
					panel.Style(sty.Opacity(content.Get)).IgnoreInput(closed).AccessHidden(closed)
					track := glow.TrackFeedback(pane, cfg.feedbackSource)
					over := ui.NewSignal(false)
					tab.OnHover(over.Set)
					hoverAnim := ui.AnimateTo(func() float32 {
						res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Strong, true, c.Preferences())
						if res.Hover == feedback.None {
							return 0
						}
						return boolFloat(over.Get() && closed() && item.Body != nil)
					}, hoverFade)
					focusAnim := ui.AnimateTo(func() float32 { return boolFloat(tab.FocusVisible()) }, focusFade)
					ui.Effect(func() { readTheme(); hoverAnim.Get(); focusAnim.Get(); pane.Repaint() })

					pane.Draw(func(p *ui.Painter, r ui.Rect) {
						t := ui.Untrack(readTheme)
						radius := t.Radius
						hover, focus := hoverAnim.Peek(), focusAnim.Peek()
						gs, gx, gy := track()
						if hover > 0.004 {
							p.Fill(r, t.Hover.Alpha(0.6*hover), radius)
						}
						if ui.Untrack(cfg.resolveSkin) == skinSolid {
							card.Edge(t, radius)(p, r)
						}
						if focus > 0.004 {
							const inset, width = 3, 2
							p.Border(ui.Rect{
								X: r.X + inset, Y: r.Y + inset,
								W: r.W - 2*inset, H: r.H - 2*inset,
							}, t.FocusLine.Alpha(focus), width, radius-inset)
						}
						if gs > 0.004 {
							glow.Draw(p, r, radius, r.X+gx, r.Y+gy, gs, t.Dark)
						}
					})

				}
			})
		})
	})
	return Navigator{Element: root, selected: selected}
}

// stripElement builds one module: its pane of glass, the spine that is its tab,
// and what it shows beside the spine while it is open. The pane's width comes
// later, from how far it is open; the spine keeps its own.
func stripElement(readTheme func() theme.Theme, m metrics, cfg config, item Item, stacked, narrow bool, compact, mountBody func() bool, bodyW func() float32) (ui.Element, ui.Element, ui.Element) {
	name := item.Label
	if name == "" {
		name = item.Name
	}

	pane := cfg.policy.Column(func() bool { return cfg.resolveSkin() != skinSolid || readTheme().Blur > 0 }).Style(sty.Direction(sty.Horizontal), sty.Basis(m.rail), sty.Shrink(0), sty.Radius(func() float32 { return readTheme().Radius }), sty.Overflow(sty.Clip), sty.Align(sty.Stretch))
	ui.Effect(func() {
		t := readTheme()
		sk := cfg.resolveSkin()
		if sk == skinSolid {
			pane.Material(face.Pane(t.Blur, t.Card))
		} else {
			pane.Material(materialFor(cfg, sk))
		}
		pane.Repaint()
	})

	// The tab is the spine, not the pane: a tab's children are presentational
	// to assistive technology, so what the module shows is its sibling, which
	// the tab names with Controls. The content of an open module is therefore
	// read, and the spine alone takes the pointer and the focus.
	var tab, panel ui.Element
	if stacked {
		pane.Children(func() {
			col := ui.Column().Style(sty.Grow(1), sty.Align(sty.Stretch))
			col.Children(func() {
				tab = ui.ButtonBase().Style(sty.Height(m.rail), sty.Padding(0, m.pad), sty.Gap(m.iconGap), sty.Align(sty.Center), sty.Justify(sty.Start)).
					Role(ui.RoleTab).
					FocusRing(false).Style(sty.Cursor(sty.CursorPointer))
				if name != "" {
					tab.Label(name)
				}
				if item.Body == nil {
					tab.Disabled(true)
				}
				tab.Children(func() {
					if spec := icon.Resolve(item.IconSpec, item.Icon); spec.IsSet() {
						spec.Mount(icon.MountOptions{Size: m.icon, Color: func() sty.Color { return readTheme().Foreground }, Within: tab})
					}
					if !narrow && name != "" {
						ui.Text(name).Style(sty.FontSize(m.font+1), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
					}
				})

				panel = ui.Column().Style(sty.Grow(1), sty.Overflow(sty.Clip), sty.Padding(m.pad), sty.Gap(m.gap)).
					Role(ui.RoleTabPanel)
				if name != "" {
					panel.Label(name)
				}
				panel.Children(func() {
					ui.Show(mountBody, func() { moduleBody(readTheme, m, item) })
				})
			})
		})
	} else {
		pane.Children(func() {
			// A spine under another pane shows what the deck leaves of it: its
			// icon at the left edge, and the first glyph of its name, so that a
			// module can still be told from its neighbours. The open spine has
			// room for all of it.
			align := func() sty.Alignment {
				if compact() {
					return sty.Start
				}
				return sty.Center
			}
			left := func() float32 {
				if compact() {
					return 12
				}
				return 0
			}
			tab = ui.ButtonBase().Style(sty.Direction(sty.Vertical), sty.Width(m.rail), sty.Shrink(0), sty.Padding(m.pad, 0), sty.PaddingLeft(left), sty.Gap(m.iconGap), sty.Align(align), sty.Justify(sty.Start)).
				Role(ui.RoleTab).
				FocusRing(false).Style(sty.Cursor(sty.CursorPointer))
			if name != "" {
				tab.Label(name)
			}
			if item.Body == nil {
				tab.Disabled(true)
			}
			tab.Children(func() {
				if spec := icon.Resolve(item.IconSpec, item.Icon); spec.IsSet() {
					spec.Mount(icon.MountOptions{Size: m.icon, Color: func() sty.Color { return readTheme().Foreground }, Within: tab})
				}
				ui.Dynamic(func() {
					switch {
					case compact():
						if r := firstGlyph(name); r != 0 {
							ui.Text(string(r)).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground.Alpha(0.7) }), sty.SingleLine(true))
						}
					case !narrow && name != "":
						spine(readTheme, m, name)
					}
				})
			})

			panel = ui.Column().Style(sty.Width(bodyW), sty.Shrink(0), sty.Overflow(sty.Clip), sty.Padding(m.pad), sty.Gap(m.gap)).Role(ui.RoleTabPanel)
			if name != "" {
				panel.Label(name)
			}
			panel.Children(func() {
				ui.Show(mountBody, func() { moduleBody(readTheme, m, item) })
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
func moduleBody(readTheme func() theme.Theme, m metrics, item Item) {
	if item.Label != "" {
		ui.Text(item.Label).Style(sty.FontSize(m.title), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
	}
	if item.Body != nil {
		ui.ScrollView().Style(sty.Grow(1)).Children(item.Body)
	}
}

// spine sets a module's name down its spine, one glyph to a line, as a Chinese
// vertical label runs; a long name keeps four glyphs and an ellipsis.
func spine(readTheme func() theme.Theme, m metrics, name string) {
	runes := []rune(name)
	if len(runes) > 5 {
		runes = append(runes[:4], '…')
	}
	col := ui.Column().Style(sty.Align(sty.Center))
	col.Children(func() {
		for _, r := range runes {
			if r == ' ' {
				ui.Spacer().Style(sty.Height(6))
				continue
			}
			ui.Text(string(r)).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.LineHeight(1.1), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
		}
	})
}

// materialFor returns the pane's material for a face other than the design
// system's, whose material card.Pane supplies.
func materialFor(cfg config, sk skin) ui.Material {
	switch sk {
	case skinLiquid:
		return face.Liquid{}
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
