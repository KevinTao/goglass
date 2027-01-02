// Package picker provides a single-choice row and an opt-in color grid. New,
// Rating and ColorTag write committed changes back to the supplied signal.
// Hover and pointer tracking only preview a value.
//
//	picker.Rating(ui.NewSignal(4), 5, picker.Variant(picker.Flat))
//	picker.ColorTag(ui.NewSignal(4), nil, picker.Variant(picker.Glass))
//	picker.New(ui.NewSignal(1), []string{"S", "M", "L"}, picker.Content(func(item picker.Item) {
//	    ui.Text(item.Label).Style(style.Opacity(func() float32 {
//	        return .55 + .45*item.Highlight()
//	    }))
//	}))
package picker

import (
	"slices"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// VariantMode shares the Flat/Glass preference with other selection controls.
type VariantMode = theme.HighlightMode

const (
	Flat  = theme.HighlightFlat
	Glass = theme.HighlightGlass
)

// Size sets both the interactive slot and the suggested content size.
type Size int

const (
	SM Size = iota
	MD
	LG
)

// Sizes lists the available control sizes.
var Sizes = []Size{SM, MD, LG}

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case LG:
		return "lg"
	default:
		return "md"
	}
}
func (s Size) apply(c *config) { c.size = s }

type metrics struct{ slot, height, icon, font float32 }

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{34, 36, 18, 12}
	case LG:
		return metrics{50, 52, 28, 15}
	default:
		return metrics{42, 44, 24, 14}
	}
}

// Item describes a retained content slot. Read the functions inside reactive
// styles, text or effects. All item indices are zero-based, including Preview.
type Item struct {
	Index     int
	Label     string
	Size      float32     // suggested icon diameter in DIPs
	Selected  func() bool // committed choice
	Active    func() bool // current preview, or selected when idle
	Preview   func() int  // active index, -1 for an empty selection
	Hovered   func() bool
	Pressed   func() bool
	Glass     func() bool
	Highlight func() float32 // visual intensity in [0,1], cumulative for Rating
	Lift      func() float32 // local lens coverage in [0,1]
}

// Option configures a picker at construction.
type Option interface{ apply(*config) }
type option func(*config)

func (f option) apply(c *config) { f(c) }

type config struct {
	gridOptions
	size       Size
	width      float32
	name       string
	variant    func() VariantMode
	content    func(Item)
	contentSet bool
	cumulative bool
	format     func(int) string
	disabled   func() bool
	clearable  bool
	onChange   func(int)
	skin       func() theme.Skin
	material   ui.Material
	policy     face.SurfacePolicy
	feedback   feedback.Source
}

// Variant changes the whole layout in place. Flat (default) has no tray.
// Glass adds a tray and a value label. Both lift the selection into a lens.
func Variant[V theme.HighlightValue](v V) Option {
	return option(func(c *config) { c.variant = values.Highlight(v) })
}

// Content builds each item's non-interactive contents once. The picker owns
// hit testing, focus, keyboard activation, selection and the lens. In a
// ColorTag grid Content replaces the swatch and uses an outer selection ring.
// The grid has no lifted lens. Active follows the committed selection.
func Content(build func(Item)) Option {
	return option(func(c *config) { c.content = build; c.contentSet = true })
}

// Icons renders each picker item with a unified icon.Spec (SVG, SF Symbol, or
// animated PulsoIcon). Hovering an item automatically triggers PulsoIcon or
// OnHover SF/SVG animations, while Highlight dims unselected slots gently.
func Icons(specs ...icon.Spec) Option {
	copied := append([]icon.Spec(nil), specs...)
	return option(func(c *config) {
		c.content = func(it Item) {
			if it.Index < 0 || it.Index >= len(copied) || !copied[it.Index].IsSet() {
				ui.Text(it.Label).Style(sty.Opacity(func() float32 { return .55 + .45*it.Highlight() }))
				return
			}
			copied[it.Index].Mount(icon.MountOptions{
				Size:     it.Size * 0.8,
				Hovered:  it.Hovered,
				Feedback: c.feedback,
			}).Style(
				sty.TextColor(sty.Palette.Text),
				sty.Opacity(func() float32 { return .48 + .52*it.Highlight() }),
			)
		}
		c.contentSet = true
	})
}

// ItemWidth reserves a wider hit target and lens for longer labels or custom
// content. Widths below the selected size's minimum are ignored.
func ItemWidth(width float32) Option { return option(func(c *config) { c.width = width }) }

// ValueText formats the Glass strip or grid readout using the same values as OnChange,
// including the empty value. The widest label determines the reserved width.
func ValueText(fn func(int) string) Option { return option(func(c *config) { c.format = fn }) }

// Name labels the radio group for accessibility.
func Name(name string) Option { return option(func(c *config) { c.name = name }) }

// Disabled prevents pointer and keyboard changes.
func Disabled[V ui.BoolValue](v V) Option {
	return option(func(c *config) { c.disabled = values.Bool(v) })
}

// Clearable allows a second activation to clear the selection.
func Clearable(v bool) Option { return option(func(c *config) { c.clearable = v }) }

// OnChange runs once after a user commits a different value.
func OnChange(fn func(int)) Option { return option(func(c *config) { c.onChange = fn }) }

// Feedback sets the reactive hover and lift intensity policy.
func Feedback(src feedback.Source) Option { return option(func(c *config) { c.feedback = src }) }

// Surface sets the tray's backdrop sampling policy.
func Surface[V theme.SurfaceValue](v V) Option {
	return option(func(c *config) { c.policy.Mode = values.Surface(v) })
}

// Skin selects the Glass tray's material without replacing the item views.
func Skin[V theme.SkinValue](v V) Option {
	return option(func(c *config) { c.skin = values.Skin(v); c.material = nil })
}

// Solid selects the default solid glass material.
func Solid[V ui.BoolValue](v V) Option {
	return Skin(values.BoolSkin(v, theme.SkinSolid, theme.SkinDefault))
}

// Liquid selects the MyGo glass material.
func Liquid[V ui.BoolValue](v V) Option {
	return Skin(values.BoolSkin(v, theme.SkinLiquid, theme.SkinSolid))
}

// Lens selects the refractive glass material.
func Lens[V ui.BoolValue](v V) Option {
	return Skin(values.BoolSkin(v, theme.SkinLens, theme.SkinSolid))
}

// LiquidWith supplies a custom Glass tray material.
func LiquidWith(m ui.Material) Option { return option(func(c *config) { c.material = m }) }

// Picker is a mounted row or grid of choices.
type Picker struct{ ui.Element }

// New binds a picker to a zero-based index (-1 for none). Items default to
// text. Content can render any MyGo view using the label and reactive state.
// The picker writes back on release or keyboard activation, before OnChange.
func New(selected *ui.Signal[int], labels []string, opts ...Option) Picker {
	return build(selected, labels, 0, config{name: "Picker"}, opts)
}

func build(selected *ui.Signal[int], labels []string, base int, cfg config, opts []Option) Picker {
	cfg.size = MD
	cfg.disabled = func() bool { return false }
	cfg.variant = func() VariantMode { return Flat }
	cfg.skin = func() theme.Skin { return theme.SkinDefault }
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selected == nil {
		selected = ui.NewSignal(base - 1)
	}
	if cfg.columns != nil && cfg.colors != nil {
		return colorGrid(selected, cfg)
	}
	if cfg.colors != nil && !cfg.contentSet {
		palette := cfg.colors()
		cfg.content = func(item Item) { swatch(item, palette[item.Index].Color) }
	}
	labels = slices.Clone(labels)
	if cfg.format == nil {
		cfg.format = func(v int) string {
			if v < base || v >= base+len(labels) {
				return "—"
			}
			return labels[v-base]
		}
	}
	c := ui.Current()
	m := metricsFor(cfg.size)
	m.slot = max(m.slot, cfg.width)
	el := ui.Row().Role(ui.RoleRadioGroup).Label(cfg.name).FocusGroup(ui.Horizontal|ui.Vertical).
		Style(sty.Height(m.height), sty.Align(sty.Center), sty.Radius(m.height/2), sty.Shrink(0))
	if !el.Valid() || len(labels) == 0 {
		return Picker{el}
	}
	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.material != nil)
	glass := func() bool { return cfg.variant() == Glass }
	index := func() int {
		v := selected.Get()
		if v < base || v >= base+len(labels) {
			return -1
		}
		return v - base
	}
	if cfg.onChange != nil {
		el.OnChange(func() { cfg.onChange(selected.Peek()) })
	}
	commit := func(i int, toggle bool) {
		if cfg.disabled() {
			return
		}
		if toggle && cfg.clearable && i == index() {
			i = -1
		}
		if v := i + base; v != selected.Peek() {
			selected.Set(v)
			el.SetChanged()
		}
	}
	el.Disabled(cfg.disabled).Style(sty.Padding(func() sty.Edges {
		if glass() {
			return sty.Pad(0, 6)
		}
		return sty.Pad(0)
	}))
	s := newStrip(el, m, index, cfg)
	el.Children(func() {
		for i, label := range labels {
			item := s.item(i, label, glass)
			row := ui.ButtonBase().Role(ui.RoleRadio).Label(label).Checked(item.Selected).Disabled(cfg.disabled).
				Style(sty.Width(m.slot), sty.Height(m.height-2), sty.Shrink(0), sty.Radius(m.height/2),
					sty.Align(sty.Center), sty.Justify(sty.Center), sty.Cursor(sty.CursorPointer))
			s.bind(row, i, commit)
			row.Children(func() {
				ui.Box().IgnoreInput(true).Style(sty.Align(sty.Center), sty.Justify(sty.Center), sty.Scale(func() float32 { return 1 + .1*item.Lift() })).
					Children(func() {
						if cfg.content != nil {
							cfg.content(item)
							return
						}
						ui.Text(label).Style(sty.SingleLine(true), sty.MaxWidth(m.slot-6), sty.FontSize(m.font), sty.FontWeight(600), sty.TextColor(func() sty.Color {
							return readTheme().Foreground.Alpha(.55 + .45*item.Highlight())
						}))
					})
			})
		}
		ui.Show(glass, func() {
			font := sty.Of(sty.FontSize(m.font), sty.FontWeight(600), sty.SingleLine(true))
			w := m.height - 2
			for i := -1; i < len(labels); i++ {
				w = max(w, c.ShapeText(cfg.format(i+base), font, 0).Width)
			}
			ui.Box().Style(sty.Width(1), sty.Height(m.icon*.85), sty.Background(func() sty.Color { return readTheme().Foreground.Alpha(.2) }))
			ui.Row().Style(sty.Width(w+18), sty.Justify(sty.Center)).Children(func() {
				ui.Text(func() string { return cfg.format(s.preview() + base) }).Style(font, sty.TextColor(func() sty.Color { return readTheme().Foreground }))
			})
		})
	})
	s.mount(readTheme, glass)
	return Picker{el}
}
