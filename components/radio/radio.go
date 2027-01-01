// Package radio draws Solid Glass's radio group — circular glass rings with a
// spring-animated selection dot — for mygo's native UI.
//
//	plan := ui.NewSignal(0)
//	radio.New(plan, radio.Labels("Starter", "Pro", "Enterprise"), radio.Name("Plan"))
//
// Behaviour — clicking, arrow keys inside one stop of Tab, Space, and assistive
// technology's radio group role — builds on ui.RadioBase.
package radio

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a radio button's circle and label dimensions.
type Size int

const (
	// SM is a 14 DIP ring with 12.8 DIP text.
	SM Size = iota
	// MD is a 16 DIP ring with 14 DIP text: the default.
	MD
	// LG is a 20 DIP ring with 14 DIP text.
	LG
)

// Sizes lists the sizes of a radio group.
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

func (s Size) apply(cfg *config) { cfg.size = s }

// Item is one option of a radio group.
type Item struct {
	Label        string
	LabelFunc    func() string
	Description  string
	Name         string
	Disabled     bool
	DisabledFunc func() bool
}

// Labels creates items from label strings alone.
func Labels(labels ...string) []Item {
	items := make([]Item, len(labels))
	for i, l := range labels {
		items[i].Label = l
	}
	return items
}

// Option configures a radio group before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Horizontal lays out the radio items in a row instead of a column.
func Horizontal(horizontal bool) Option {
	return optionFunc(func(cfg *config) { cfg.horizontal = horizontal })
}

// Name sets the accessible name of the radio group ("Options" by default).
func Name(name string) Option {
	return optionFunc(func(cfg *config) { cfg.name = name })
}

// Tint sets the active ring/dot color (theme.Progress by default).
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Disabled disables the entire radio group. Supports reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// Solid draws the radio rings as the stylesheet does (default). Supports
// reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the radio rings on mygo's glass plugin. Supports reactive
// ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the radio rings with goglass's Liquid Glass. Supports reactive
// ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the radio rings' surface material family (Solid, Liquid, or
// Lens) and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Face builds a custom material for a radio ring.
type Face func(t theme.Theme, chosen bool) ui.Material

// LiquidWith draws the radio rings with a caller-provided material.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// OnChange runs fn with the selected index whenever the user changes selection.
func OnChange(fn func(index int)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Feedback configures the radio group's hover and decorative accent intensity.
func Feedback(read feedback.Source) Option {
	return optionFunc(func(cfg *config) { cfg.feedbackSource = read })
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
	policy         face.SurfacePolicy
	size           Size
	horizontal     bool
	name           string
	tint           sty.Color
	disabled       func() bool
	skin           skin
	skinFunc       func() theme.Skin
	face           Face
	feedbackSource feedback.Source
	onChange       func(int)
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

// Group is a built radio group.
type Group struct {
	ui.Element
	selected *ui.Signal[int]
}

// Selected returns the currently chosen index.
func (g Group) Selected() int {
	if g.selected == nil {
		return -1
	}
	return g.selected.Get()
}

type metrics struct {
	ring, dot, font, gap, itemGap float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{ring: 14, dot: 6, font: 12.8, gap: 7, itemGap: 8}
	case LG:
		return metrics{ring: 20, dot: 9, font: 14, gap: 10, itemGap: 12}
	default:
		return metrics{ring: 16, dot: 7, font: 14, gap: 8, itemGap: 10}
	}
}

// New builds a radio group selecting an index in items into selected. Clicking
// or pressing arrow keys automatically writes the chosen index back to selected
// and invokes OnChange.
func New(selected *ui.Signal[int], items []Item, opts ...Option) Group {
	c := ui.Current()

	cfg := config{size: MD, name: "Options"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if selected == nil {
		return Group{}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	tintFor := func(t theme.Theme) sty.Color {
		if cfg.tint.A != 0 {
			return cfg.tint
		}
		return t.Progress
	}

	var group ui.Element
	if cfg.horizontal {
		group = ui.Row().Style(sty.Wrap(true), sty.Gap(m.itemGap*1.5), sty.Align(sty.Start)).FocusGroup(ui.Horizontal)
	} else {
		group = ui.Column().Style(sty.Gap(m.itemGap), sty.Align(sty.Start)).FocusGroup(ui.Vertical)
	}
	if !group.Valid() {
		return Group{Element: group, selected: selected}
	}
	group.Role(ui.RoleRadioGroup).Label(cfg.name)

	group.Children(func() {
		for i, item := range items {
			itemDis := item.DisabledFunc
			if itemDis == nil {
				d := item.Disabled
				itemDis = func() bool { return d }
			}
			disabled := func() bool { return cfg.isDisabled() || itemDis() }
			labelFn := item.LabelFunc
			if labelFn == nil {
				s := item.Label
				labelFn = func() string { return s }
			}
			row := ui.RadioBase(selected, i)
			if !row.Valid() {
				continue
			}
			align := sty.Center
			if item.Description != "" {
				align = sty.Start
			}
			row.Style(sty.Shrink(0), sty.Gap(m.gap), sty.Align(align)).
				FocusRing(false).
				DimDisabled(false).
				Disabled(disabled).Style(sty.Cursor(sty.CursorPointer))
			if item.LabelFunc != nil {
				name := item.Name
				row.Label(func() string {
					if s := labelFn(); s != "" {
						return s
					}
					return name
				})
			} else {
				accName := item.Label
				if accName == "" {
					accName = item.Name
				}
				if accName != "" {
					row.Label(accName)
				}
			}

			row.Style(sty.Opacity(func() float32 {
				if disabled() {
					return .5
				}
				return 1
			}))
			active := func() bool { return selected.Get() == i }
			target := func() float32 { return boolFloat(active()) }
			mixAnim := ui.AnimateTo(target, motion.Color)
			mark := ui.AnimateTo(target, motion.Toggle)
			ring := ui.AnimateTo(func() float32 { return boolFloat(row.FocusVisible() && !disabled()) }, motion.Color)
			hover := ui.NewSignal(false)
			row.OnHover(hover.Set)
			hoverMix := ui.NewAnimated(0, motion.Color)
			ui.Effect(func() {
				over := hover.Get()
				res := feedback.Resolve(feedback.Read(cfg.feedbackSource), feedback.Medium, feedback.Medium, !disabled(), c.Preferences())
				target := float32(0)
				if over && res.Hover != feedback.None {
					target = 1
				}
				if res.Static || res.Hover == feedback.None {
					hoverMix.Jump(target)
				} else {
					hoverMix.Animate(target, res.Fade(over, false))
				}
			})
			press := motion.PressFeedback(row, .92, cfg.feedbackSource)

			row.Children(func() {
				circle := ui.Box().Style(sty.Width(m.ring), sty.Height(m.ring), sty.Shrink(0), sty.Radius(m.ring/2), sty.Align(sty.Center), sty.Justify(sty.Center))
				circle.Style(sty.Scale(press))
				if item.Description != "" {
					circle.Style(sty.Margin(2, 0, 0, 0))
				}
				var mat ui.Material
				ui.Effect(func() {
					t := readTheme()
					on := active()
					mat = liquid.PreserveInteraction(ringMaterial(t, cfg, m, tintFor(t), on), mat)
					circle.Material(mat)
					circle.Repaint()
				})
				ui.Effect(func() {
					readTheme()
					hover.Get()
					hoverMix.Get()
					mixAnim.Get()
					mark.Get()
					ring.Get()
					circle.Repaint()
				})
				circle.Draw(func(p *ui.Painter, r ui.Rect) {
					t := ui.Untrack(readTheme)
					tint := tintFor(t)
					hm := clamp(hoverMix.Peek(), 0, 1)
					mix := mixAnim.Peek()
					chosen := ui.Untrack(active)
					dotScale := mark.Peek()
					rad := m.ring / 2
					if mat == nil || p.Preferences().ReduceTransparency {
						offFill := t.Field.MixOklab(t.Hover, hm)
						onFill := tint.Alpha(t.PrimarySolid)
						fill := offFill.MixOklab(onFill, clamp(mix, 0, 1))
						edge := t.FieldEdge.MixOklab(theme.Mix(tint, t.PrimaryEdge, 55), clamp(mix, 0, 1))
						if chosen && hm > 0.004 {
							edge = edge.MixOklab(t.Foreground, 0.20*hm)
						}
						top := face.FieldRim(t).MixOklab(t.PrimaryRim, clamp(mix, 0, 1))
						face.Control(p, r, rad, t.Hairline, fill, edge, []face.Line{{Y: t.Hairline, C: top}}, t)
					}
					if dotScale > 0.05 {
						d := m.dot * dotScale
						p.Fill(ui.Rect{
							X: r.X + (r.W-d)/2,
							Y: r.Y + (r.H-d)/2,
							W: d, H: d,
						}, t.PrimaryText.Alpha(clamp(dotScale, 0, 1)), d/2)
					}
				})
				{
					circle.DrawOver(func(p *ui.Painter, r ui.Rect) {
						focus := ring.Peek()
						if focus <= .01 {
							return
						}
						t := ui.Untrack(readTheme)
						off, w := float32(1), float32(2)
						rad := m.ring / 2
						p.Border(ui.Rect{X: r.X - off - w, Y: r.Y - off - w, W: r.W + 2*(off+w), H: r.H + 2*(off+w)}, t.FocusLine.Alpha(focus), w, rad+off+w)
						p.Border(ui.Rect{X: r.X - off, Y: r.Y - off, W: r.W + 2*off, H: r.H + 2*off}, t.Background.Alpha(focus), off, rad+off)
					})
				}
				if item.Label != "" || item.LabelFunc != nil || item.Description != "" {
					ui.Column().Style(sty.Gap(2)).Children(func() {
						if item.LabelFunc != nil {
							ui.Show(func() bool { return labelFn() != "" }, func() {
								ui.Text(labelFn).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
							})
						} else if item.Label != "" {
							ui.Text(item.Label).Style(sty.FontSize(m.font), sty.FontWeight(500), sty.TextColor(func() sty.Color { return readTheme().Foreground }), sty.SingleLine(true))
						}
						if item.Description != "" {
							ui.Text(item.Description).Style(sty.FontSize(max(m.font-1.5, 11.5)), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
						}
					})
				}
			})
			row.OnChange(func() {
				group.SetChanged()
				if cfg.onChange != nil {
					cfg.onChange(selected.Peek())
				}
			})
		}
	})
	return Group{Element: group, selected: selected}
}

func ringMaterial(t theme.Theme, cfg config, m metrics, tint sty.Color, chosen bool) ui.Material {
	var matTint sty.Color
	if chosen {
		matTint = tint
	}
	switch cfg.resolveSkin() {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: matTint, Interactive: true}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Tint: matTint,
			Refraction: m.ring * 0.6, Bezel: m.ring * 0.35, Specular: true, Interactive: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t, chosen)
		}
	}
	return nil
}

func clamp(v, lo, hi float32) float32 { return min(max(v, lo), hi) }

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
