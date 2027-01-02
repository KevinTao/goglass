// Package accordion draws Solid Glass's collapsible accordion — stacked glass
// sections that expand and collapse with spring-rotated chevrons — for mygo's
// native UI.
//
//	accordion.New([]accordion.Item{
//		{Title: "Reasoning", DefaultOpen: true, Body: func() { ui.Text("…") }},
//		{Title: "Tool calls", Badge: "3", Body: func() { ui.Text("…") }},
//	})
package accordion

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/itemstate"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Item is one collapsible section of an accordion.
type Item struct {
	Title        string
	TitleFunc    func() string
	Subtitle     string
	SubtitleFunc func() string
	Leading      *ui.SVG
	LeadingIcon  icon.Spec
	Badge        string
	BadgeFunc    func() string
	Body         func()
	DefaultOpen  bool
	// Open optionally controls this item's expanded state externally.
	// Clicking the header automatically writes back to Open (Open.Set(next)).
	Open         *ui.Signal[bool]
	Disabled     bool
	DisabledFunc func() bool
}

func (it Item) resolveTitle() string {
	if it.TitleFunc != nil {
		return it.TitleFunc()
	}
	return it.Title
}

func (it Item) resolveSubtitle() string {
	if it.SubtitleFunc != nil {
		return it.SubtitleFunc()
	}
	return it.Subtitle
}

func (it Item) resolveBadge() string {
	if it.BadgeFunc != nil {
		return it.BadgeFunc()
	}
	return it.Badge
}

func (it Item) isDisabled() bool {
	if it.DisabledFunc != nil {
		return it.DisabledFunc()
	}
	return it.Disabled
}

// Option configures an accordion before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Multiple allows more than one item to stay open at the same time (false by
// default, so opening one closes the others).
func Multiple(multiple bool) Option {
	return optionFunc(func(cfg *config) { cfg.multiple = multiple })
}

// Small tightens padding and header typography.
func Small(small bool) Option {
	return optionFunc(func(cfg *config) { cfg.small = small })
}

// OnToggle runs fn when the user toggles an item.
func OnToggle(fn func(index int, open bool)) Option {
	return optionFunc(func(cfg *config) { cfg.onToggle = fn })
}

// ItemIDs keeps expanded state and header identity with each item across
// reorders. IDs follow item order. Missing, empty, or repeated IDs after the
// first occurrence use the item's index.
func ItemIDs(ids []string) Option {
	return optionFunc(func(cfg *config) { cfg.itemIDs = ids })
}

// Skin selects the accordion surface skin (Solid, Liquid, or Lens) and updates
// in place without rebuilding the accordion subtree when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the accordion on the card's glass pane (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the accordion on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the accordion with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the accordion with a caller-provided material.
func LiquidWith(m ui.Material) Option {
	return optionFunc(func(cfg *config) {
		cfg.skinFn = nil
		cfg.skin = skinCustom
		cfg.face = m
	})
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
	policy   face.SurfacePolicy
	multiple bool
	small    bool
	onToggle func(int, bool)
	skin     skin
	skinFn   func() theme.Skin
	face     ui.Material
	itemIDs  []string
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

// Accordion is a built accordion element.
type Accordion struct {
	ui.Element
	content *ui.Signal[*content]
}
type content struct {
	items  []Item
	states []itemstate.Flag
}

// SetItems replaces the section list and preserves open state by ID.
// Removing an Open binding retains its last value and detaches the signal.
// A removed item starts from DefaultOpen if it is later inserted again.
func (a Accordion) SetItems(items []Item, ids []string) {
	a.content.Set(newContent(items, ids, a.content.Peek()))
}
func newContent(items []Item, ids []string, prior *content) *content {
	previous := map[any]bool{}
	if prior != nil {
		for _, flag := range prior.states {
			previous[flag.Key] = flag.Value.Peek()
		}
	}
	states := itemstate.Flags(items, ids, func(item Item) bool { return item.DefaultOpen })
	for i, item := range items {
		if item.Open != nil {
			states[i].Value = item.Open
		} else if old, ok := previous[states[i].Key]; ok {
			// Retain the value without keeping a removed external binding alive.
			states[i].Value.Set(old)
		}
	}
	return &content{items: items, states: states}
}

var chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// New builds a glass accordion of items.
func New(items []Item, opts ...Option) Accordion {
	c := ui.Current()
	cfg := config{}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.ContainerSurface, cfg.skin == skinCustom)
	radius := func() float32 { return readTheme().Radius }
	padX, padY, font := float32(16), float32(12), float32(14)
	if cfg.small {
		padX, padY, font = 12, 9, 13
	}

	el := cfg.policy.Column(func() bool { return cfg.resolveSkin() != skinSolid || readTheme().Blur > 0 }).Style(sty.Shrink(0), sty.Radius(radius), sty.Overflow(sty.Clip), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	if !el.Valid() {
		return Accordion{Element: el}
	}

	ui.Effect(func() {
		t := readTheme()
		switch cfg.resolveSkin() {
		case skinLiquid:
			el.Material(face.Liquid{})
		case skinLens:
			el.Material(liquid.Material{Style: liquid.Regular, Refraction: 36, Bezel: 18, BezelProfile: liquid.BezelSoft, Specular: true}.Enhanced())
		case skinCustom:
			if cfg.face != nil {
				el.Material(cfg.face)
			} else {
				el.Material(face.Liquid{})
			}
		default:
			el.Material(face.Pane(t.Blur, t.Card))
		}
		el.Repaint()
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if ui.Untrack(cfg.resolveSkin) != skinSolid {
			return
		}
		t := ui.Untrack(readTheme)
		card.Edge(t, t.Radius)(p, r)
	})
	el.Style(sty.Dynamic(func() sty.Attr {
		t := readTheme()
		return sty.Shadow(sty.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: t.Contact}, sty.BoxShadow{X: 0, Y: 10, Blur: 28, Spread: -14, Color: t.Shade})
	}))

	a := Accordion{Element: el, content: ui.NewSignal(newContent(items, cfg.itemIDs, nil))}
	el.Children(func() {
		ui.Dynamic(func() {
			content := a.content.Get()
			for i, item := range content.items {
				open := content.states[i].Value
				if i > 0 {
					ui.Box().Style(sty.Width(sty.Fill), sty.Dynamic(func() sty.Attr {
						t := readTheme()
						return sty.Of(sty.Height(t.Hairline), sty.Background(t.Border))
					}))
				}
				hdr := ui.ButtonBase().Style(sty.Width(sty.Fill), sty.Padding(padY, padX), sty.Gap(10), sty.Align(sty.Center), sty.Justify(sty.Start)).
					FocusRing(false).
					Disabled(item.isDisabled).
					Key(content.states[i].Key).Expanded(open).Style(sty.Cursor(sty.CursorPointer))
				if item.Title != "" || item.TitleFunc != nil {
					hdr.Label(item.resolveTitle)
				}
				face.FocusInsetFrom(hdr, readTheme, nil)
				hover := ui.NewSignal(false)
				hdr.OnHover(hover.Set)
				hov := ui.AnimateTo(func() float32 { return motion.Bool(hover.Get() && !item.isDisabled()) }, motion.Color)
				hdr.Style(sty.Background(func() sty.Color { return readTheme().HoverFaint.Alpha(hov.Get()) }))
				hdr.Children(func() {
					if spec := icon.Resolve(item.LeadingIcon, item.Leading); spec.IsSet() {
						spec.Mount(icon.MountOptions{
							Size:    16,
							Color:   func() sty.Color { return readTheme().MutedText },
							Hovered: hover.Get,
						})
					}
					ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.Gap(2)).Children(func() {
						if item.Title != "" || item.TitleFunc != nil {
							ui.Show(func() bool { return item.resolveTitle() != "" }, func() {
								ui.Text(item.resolveTitle).Style(sty.FontSize(font), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
							})
						}
						if item.Subtitle != "" || item.SubtitleFunc != nil {
							ui.Show(func() bool { return item.resolveSubtitle() != "" }, func() {
								ui.Text(item.resolveSubtitle).Style(sty.FontSize(font-2), sty.TextColor(func() sty.Color { return readTheme().MutedText }), sty.SingleLine(true))
							})
						}
					})
					if item.Badge != "" || item.BadgeFunc != nil {
						ui.Show(func() bool { return item.resolveBadge() != "" }, func() {
							ui.Box().Style(sty.Padding(1, 6), sty.Radius(999), sty.Background(func() sty.Color { return readTheme().Secondary }), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
								ui.Text(item.resolveBadge).Style(sty.FontSize(11), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
							})
						})
					}
					angle := ui.AnimateTo(func() float32 { return motion.Bool(open.Get()) * 180 }, motion.Toggle)
					ui.Box().Style(sty.Width(16), sty.Height(16), sty.Shrink(0), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
						ui.Icon(chevronIcon).Style(sty.Width(14), sty.Height(14), sty.Rotate(angle.Get), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
					})
				})

				hdr.OnClick(func() {
					next := !open.Peek()
					if next && !cfg.multiple {
						for j, state := range content.states {
							if j != i {
								state.Value.Set(false)
							}
						}
					}
					open.Set(next)
					if cfg.onToggle != nil {
						cfg.onToggle(i, next)
					}
					el.SetChanged()
				})
				if item.Body != nil {
					show := ui.AnimateTo(func() float32 { return motion.Bool(open.Get()) }, motion.Color)
					ui.Show(open, func() {
						ui.Column().Style(sty.Padding(0, padX, padY+2, padX), sty.Gap(8), sty.Opacity(show.Get), sty.Dynamic(func() sty.Attr {
							if c.Preferences().ReduceMotion {
								return sty.Translate(0, 0)
							}
							return sty.Translate(0, -4*(1-show.Get()))
						})).Children(item.Body)
					})
				}
			}
		})
	})
	return a
}
