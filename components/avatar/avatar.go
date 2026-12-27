// Package avatar draws Solid Glass's avatar and overlapping avatar group —
// circular or rounded-square glass frames showing an image or initials with an
// optional presence dot — for mygo's native UI.
//
//	avatar.New("Ada Lovelace", avatar.MD, avatar.Status(avatar.Online))
//	avatar.Group([]avatar.Member{{Name: "Ada"}, {Name: "Grace"}, {Name: "Linus"}}, avatar.SM)
package avatar

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects an avatar's diameter and initials font size.
type Size int

const (
	SM Size = iota // 28 DIPs
	MD             // 36 DIPs (default)
	LG             // 44 DIPs
	XL             // 56 DIPs
)

// Sizes lists all avatar sizes.
var Sizes = []Size{SM, MD, LG, XL}

func (s Size) String() string {
	switch s {
	case SM:
		return "sm"
	case MD:
		return "md"
	case LG:
		return "lg"
	case XL:
		return "xl"
	}
	return "size(" + strconv.Itoa(int(s)) + ")"
}

func (s Size) apply(cfg *config) { cfg.size = s }

// Presence indicates an optional status dot in the bottom-right corner.
type Presence int

const (
	None Presence = iota
	Online
	Away
	Busy
	Offline
)

// Option configures an avatar before New or Group builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Image sets a bitmap photo for the avatar. When nil, initials are shown.
func Image(img *ui.Bitmap) Option {
	return optionFunc(func(cfg *config) { cfg.image = img })
}

// Status draws a presence indicator dot on the bottom-right edge.
func Status(status Presence) Option {
	return optionFunc(func(cfg *config) { cfg.status = status })
}

// Square uses rounded-square corners instead of a circle.
func Square(square bool) Option {
	return optionFunc(func(cfg *config) { cfg.square = square })
}

// Tint tints the fallback initials avatar surface.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Skin selects the avatar frame surface skin (Solid, Liquid, or Lens) and
// updates in place without rebuilding the avatar when given a reactive value.
func Skin[V theme.SkinValue](s V) Option {
	fn := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Solid draws the avatar frame as the stylesheet does (default).
// Accepts a static bool or reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	fn := values.BoolSkin(solid, theme.SkinSolid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the avatar frame on mygo's glass plugin.
// Accepts a static bool or reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liq V) Option {
	fn := values.BoolSkin(liq, theme.SkinLiquid, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the avatar frame with goglass's Liquid Glass.
// Accepts a static bool or reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	fn := values.BoolSkin(lens, theme.SkinLens, theme.SkinSolid)
	return optionFunc(func(cfg *config) {
		cfg.skinFn = fn
		cfg.face = nil
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// LiquidWith draws the avatar frame with a caller-provided material.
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
	policy face.SurfacePolicy
	size   Size
	image  *ui.Bitmap
	status Presence
	square bool
	tint   sty.Color
	skin   skin
	skinFn func() theme.Skin
	face   ui.Material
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

// Avatar is a built avatar element.
type Avatar struct{ ui.Element }

// Member describes one item in an avatar Group.
type Member struct {
	Name   string
	Image  *ui.Bitmap
	Status Presence
	Tint   sty.Color
}

type metrics struct {
	dim, font, dot float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{dim: 28, font: 11, dot: 7}
	case LG:
		return metrics{dim: 44, font: 15, dot: 10}
	case XL:
		return metrics{dim: 56, font: 19, dot: 12}
	default:
		return metrics{dim: 36, font: 13, dot: 9}
	}
}

// New builds a glass avatar for name (rendering Image if provided, otherwise
// up to two initials derived from name).
// Accepts a static string, *ui.Signal[string], *ui.Memo[string], or func() string for name.
func New[V ui.StringValue](name V, opts ...Option) Avatar {
	c := ui.Current()
	nameFn := values.String(name)

	cfg := config{size: MD}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	radius := m.dim / 2
	if cfg.square {
		radius = m.dim * 0.28
	}

	el := ui.Box().Style(sty.Width(m.dim), sty.Height(m.dim), sty.Shrink(0), sty.Radius(radius), sty.Align(sty.Center), sty.Justify(sty.Center)).Role(ui.RoleImage)
	if !el.Valid() {
		return Avatar{Element: el}
	}
	el.Label(nameFn)

	textColor := func() sty.Color {
		if cfg.tint.A > 0 {
			return cfg.tint
		}
		return readTheme().Foreground
	}

	if cfg.image != nil {
		img := cfg.image
		ui.Effect(func() { readTheme(); cfg.resolveSkin(); el.Repaint() })
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(readTheme)
			p.Clip(r, radius, func() {
				p.Image(img, r, ui.Cover)
			})
			if ui.Untrack(cfg.resolveSkin) == skinSolid {
				face.Control(p, r, radius, t.Hairline, sty.Transparent, t.Edge, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, t)
			} else {
				p.Border(r, t.Edge, t.Hairline, radius)
			}
		})
	} else {
		ui.Effect(func() {
			readTheme()
			el.Material(materialFor(cfg, cfg.resolveSkin(), m))
			el.Repaint()
		})
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if materialFor(cfg, ui.Untrack(cfg.resolveSkin), m) != nil {
				return
			}
			t := ui.Untrack(readTheme)
			fill := t.Control
			edge := t.Edge
			rim := t.ControlRim
			if cfg.tint.A > 0 {
				pct := float32(16)
				if t.Dark {
					pct = 24
				}
				fill = theme.Solid(cfg.tint, pct)
				edge = theme.Mix(cfg.tint, t.Border, 45)
				rim = theme.Solid(cfg.tint, 35)
			}
			face.Control(p, r, radius, t.Hairline, fill, edge, []face.Line{{Y: t.Hairline, C: rim}}, t)
		})
	}

	if cfg.image == nil {
		initFn := func() string { return initials(nameFn()) }
		el.Children(func() {
			ui.Show(func() bool { return initFn() != "" }, func() {
				ui.Text(initFn).Style(sty.FontSize(m.font), sty.FontWeight(600), sty.TextColor(textColor), sty.SingleLine(true))
			})
		})
	}

	if cfg.status != None {
		dot := motion.Enter(el, motion.Toggle)
		ui.Effect(func() { readTheme(); dot.Get(); el.Repaint() })
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			dotScale := dot.Peek()
			if dotScale <= 0.01 {
				return
			}
			t := ui.Untrack(readTheme)
			dotColor := presenceColor(t, cfg.status)
			d := m.dot * dotScale
			cx := r.X + r.W - m.dot/2
			cy := r.Y + r.H - m.dot/2
			ring := float32(1.5) * dotScale
			p.Fill(ui.Rect{X: cx - d/2 - ring, Y: cy - d/2 - ring, W: d + 2*ring, H: d + 2*ring}, t.Background, (d+2*ring)/2)
			p.Fill(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, dotColor, d/2)
		})
	}

	return Avatar{Element: el}
}

// Group builds a horizontal overlapping stack of avatars. When maxVisible > 0
// and len(members) > maxVisible, a "+N" overflow avatar is shown at the end.
func Group(members []Member, maxVisible int, opts ...Option) ui.Element {
	cfg := config{size: MD}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	m := metricsFor(cfg.size)
	overlap := m.dim * 0.28

	shown := members
	overflow := 0
	if maxVisible > 0 && len(members) > maxVisible {
		shown = members[:maxVisible]
		overflow = len(members) - maxVisible
	}

	row := ui.Row().Style(sty.Align(sty.Center))
	row.Children(func() {
		for i, mem := range shown {
			itemOpts := append([]Option{}, opts...)
			if mem.Image != nil {
				itemOpts = append(itemOpts, Image(mem.Image))
			}
			if mem.Status != None {
				itemOpts = append(itemOpts, Status(mem.Status))
			}
			if mem.Tint.A > 0 {
				itemOpts = append(itemOpts, Tint(mem.Tint))
			}
			av := New(mem.Name, itemOpts...)
			if i > 0 {
				av.Style(sty.Margin(0, 0, 0, -overlap))
			}
		}
		if overflow > 0 {
			av := New("+"+strconv.Itoa(overflow), opts...)
			if len(shown) > 0 {
				av.Style(sty.Margin(0, 0, 0, -overlap))
			}
		}
	})
	return row
}

func initials(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "+") {
		return trimmed
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 1 {
		runes := []rune(fields[0])
		if len(runes) >= 2 {
			return string([]rune{unicode.ToUpper(runes[0]), unicode.ToUpper(runes[1])})
		}
		return string(unicode.ToUpper(runes[0]))
	}
	r1 := []rune(fields[0])[0]
	r2 := []rune(fields[len(fields)-1])[0]
	return string([]rune{unicode.ToUpper(r1), unicode.ToUpper(r2)})
}

func presenceColor(t theme.Theme, s Presence) sty.Color {
	switch s {
	case Online:
		return sty.Oklch(0.65, 0.17, 150)
	case Away:
		return sty.Oklch(0.74, 0.16, 78)
	case Busy:
		return t.Destructive
	default: // Offline
		return t.MutedText
	}
}

func materialFor(cfg config, sk skin, m metrics) ui.Material {
	var tint sty.Color
	if cfg.tint.A > 0 {
		tint = cfg.tint.Alpha(0.18)
	}
	switch sk {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: tint}
	case skinLens:
		return liquid.Material{
			Style: liquid.Clear, Tint: tint,
			Refraction: m.dim * 0.5, Bezel: m.dim * 0.32, Specular: true,
		}
	case skinCustom:
		return cfg.face
	}
	return nil
}
