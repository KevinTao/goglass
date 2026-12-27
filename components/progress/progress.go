// Package progress draws Solid Glass's progress bar: a track of glass with a
// fill lying in it, for mygo's native UI.
//
//	p := progress.New(app.done/app.total, progress.Label("Uploading"))
//	progress.New(-1, progress.Liquid(true)) // of unknown length
//
// Solid uses the stylesheet's groove. Liquid and Lens use a glass track
// with a flat fill. Highlight(Glass) enables an independent glass fill.
// LiquidWith supplies custom materials for the track and the fill.
//
// A value from 0 to 1 fills that share of the track; 0 draws none of it and 1
// fills it. A negative value is activity of unknown length: a segment slides
// across the track while it shows, painted again at the display's rate without
// building the view. Sizes are SM (4 DIPs), MD (8, the default) and LG (12);
// the bar rounds into a pill and fills from the start, the right in a
// right-to-left layout, or from the other side with Reverse.
//
// The returned Bar is a ui.Element, so Width, Grow and the rest of mygo's API
// apply to it. Assistive technology sees a progress bar of the value, or of
// unknown length, named by Label.
package progress

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a bar's thickness.
type Size int

const (
	// SM is 4 DIPs thick.
	SM Size = iota
	// MD is 8 DIPs thick: the default.
	MD
	// LG is 12 DIPs thick.
	LG
)

// Sizes lists the thicknesses of a progress bar.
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

// apply makes a Size an Option, as a button's size is one.
func (s Size) apply(cfg *config) { cfg.size = s }

// Option configures a progress bar before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Solid draws the track and the fill as the stylesheet does: a muted groove,
// shaded under its upper lip and lit along its lower one, and the ink's solid
// pane lying in it. It is the default, so it is only needed to take a bar back
// from another face. Supports reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the track with mygo's glass plugin. Supports reactive ui.BoolValue.
//
//	progress.New(app.done/app.total, progress.Liquid(true))
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the track with goglass's Liquid Glass. Supports reactive ui.BoolValue.
//
//	progress.New(app.done/app.total, progress.Lens(true))
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// HighlightMode is shared with other GoGlass controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat draws the progress fill without reading the backdrop.
	Flat = theme.HighlightFlat
	// Glass gives the progress fill its own glass material.
	Glass = theme.HighlightGlass
)

// Highlight changes the progress fill in place. Liquid and Lens default
// to Flat. Omitting this option preserves Solid and custom styling.
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlightMode = read })
}

// Skin selects the progress bar's surface material family (Solid, Liquid, or
// Lens) and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Face builds the two materials a glass progress bar is drawn with: the
// track's and the fill's. A nil material leaves that part to the stylesheet.
type Face func(t theme.Theme) (track, fill ui.Material)

// LiquidWith draws the track and the fill with materials of the caller's, for
// another glass: goglass's liquid package with the full optics an offline
// snapshot asks for, a tuned glass plugin, or a material that follows the
// window's own appearance. A material it returns nil for is drawn as the
// stylesheet draws that part.
//
//	progress.New(done, progress.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material) {
//		return liquid.Material{Style: liquid.Regular}, liquid.Material{Style: liquid.Clear, Tint: t.Primary}
//	}))
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// Label is what screen readers call the bar: what it is showing progress of.
// Supports reactive ui.StringValue.
func Label[V ui.StringValue](name V) Option {
	return optionFunc(func(cfg *config) { cfg.label = values.String(name) })
}

// Tint is the color of the fill: the theme's bright progress color by default,
// or a product's own, as a quota bar in green. A Transparent tint keeps the
// default.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Reverse fills the bar from the other side: from the right, where the layout
// runs left to right. It is a bar's alone; setting it has no effect on the
// direction the layout runs. Supports reactive ui.BoolValue.
func Reverse[V ui.BoolValue](reverse V) Option {
	return optionFunc(func(cfg *config) { cfg.reverse = values.Bool(reverse) })
}

// Animated smoothly interpolates the bar's fill when its determinate value
// changes, respecting ReduceMotion.
func Animated(animated bool) Option {
	return optionFunc(func(cfg *config) { cfg.animated = animated })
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
	policy        face.SurfacePolicy
	highlightMode func() theme.HighlightMode
	size          Size
	label         func() string
	tint          sty.Color
	reverse       func() bool
	animated      bool
	skin          skin
	skinFunc      func() theme.Skin
	face          Face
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

// Bar is a built progress bar. It is a ui.Element, so Width, Grow, Label and the
// rest of mygo's API still apply to it.
type Bar struct{ ui.Element }

// metrics are the distances a size is laid out by, in DIPs.
type metrics struct {
	height     float32 // the track's
	radius     float32 // the track's, half its height
	inset      float32 // the groove between the track and the fill
	fillRadius float32
}

func metricsFor(s Size) metrics {
	h := float32(8)
	switch s {
	case SM:
		h = 4
	case LG:
		h = 12
	}
	// A hairline of groove at the smallest size, a DIP and a half at the
	// largest: the fill lies in the track rather than covering it.
	inset := h / 8
	return metrics{
		height:     h,
		radius:     h / 2,
		inset:      inset,
		fillRadius: (h - 2*inset) / 2,
	}
}

// indeterminateMs is how long a segment of unknown length takes to cross the
// track once, and indeterminateShare how much of the track it covers.
const (
	indeterminateMs    = 1400
	indeterminateShare = 0.3
)

// New builds a progress bar filled to value, with opts applied in order. A
// value from 0 to 1 fills that share of the track; a negative value shows a
// segment sliding across it, for work of unknown length.
func New[V ui.FloatValue](value V, opts ...Option) Bar {
	c := ui.Current()

	cfg := config{size: MD}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
	m := metricsFor(cfg.size)
	tintFor := func(t theme.Theme) sty.Color {
		if cfg.tint.A != 0 {
			return cfg.tint
		}
		return t.Progress
	}

	el := ui.Box()
	if !el.Valid() {
		return Bar{Element: el}
	}
	el.Style(sty.Height(m.height), sty.Radius(m.radius)).
		Role(ui.RoleProgress)
	if cfg.label != nil {
		el.Label(cfg.label)
	}

	read := values.Float(value)
	el.Range(0, 1, func() float64 {
		known, _, f := fraction(read())
		if !known {
			return -1
		}
		return f
	})
	var level *ui.Animated
	if cfg.animated && values.Dynamic(value) {
		level = ui.AnimateTo(func() float32 { _, _, f := fraction(read()); return float32(f) }, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	}
	var trackMat, fillMat ui.Material
	ui.Effect(func() {
		t := readTheme()
		trackMat, fillMat = materials(t, cfg, m, tintFor(t))
		el.Material(trackMat)
		el.Repaint()
	})
	var fromRight bool
	var mode HighlightMode
	ui.Effect(func() {
		sk := cfg.resolveSkin()
		mode = values.RestingHighlight(cfg.highlightMode, sk == skinLiquid || sk == skinLens)
		rev := cfg.reverse != nil && cfg.reverse()
		fromRight = rev != (c.Direction() == ui.RightToLeft)
		c.Preferences()
		read()
		if level != nil {
			level.Get()
		}
		el.Repaint()
	})

	// The right-to-left layout takes the start to the right, and Reverse
	// puts it on the other side.
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		known, indeterminate, displayFrac := fraction(read())
		if known && level != nil {
			displayFrac = max(0, min(1, float64(level.Peek())))
		}
		draw(p, r, t, m, tintFor(t), trackMat != nil, mode, fillMat, fromRight, known, indeterminate, displayFrac)
	})
	return Bar{Element: el}
}

// fraction reads a value as a share of the track: a negative value is
// indeterminate (activity of unknown length), and a NaN draws no fill and
// reports no value.
func fraction(value float64) (known, indeterminate bool, frac float64) {
	if math.IsNaN(value) {
		return false, false, 0
	}
	if value < 0 {
		return false, true, 0
	}
	return true, false, min(value, 1)
}

// materials returns the track's material and the fill's. A nil material is
// drawn as the stylesheet draws that part.
func materials(t theme.Theme, cfg config, m metrics, tint sty.Color) (track, fill ui.Material) {
	// A lens band of a thin bar is thin: the glass plugin and goglass's
	// Liquid Glass both clamp their optics to the bar's height.
	refraction := m.height * 0.8
	bezel := m.height * 0.45
	switch cfg.resolveSkin() {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: t.Muted},
			face.Liquid{Tint: tint}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Refraction: refraction, Bezel: bezel, BezelProfile: liquid.BezelConcave, Specular: true,
		}, liquid.Material{
			Style: liquid.Clear, Tint: tint, Refraction: refraction, Bezel: bezel, Specular: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t)
		}
	}
	return nil, nil
}

// draw paints the track, unless its material already did, and the fill.
func draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, tint sty.Color, trackPainted bool,
	mode HighlightMode, fill ui.Material, fromRight, known, indeterminate bool, frac float64,
) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	// The stylesheet's groove: the muted fill, a shadow under the upper lip
	// and a line of light along the lower one, in a hairline. It is painted
	// under a glass track too when the desktop reduces transparency, where
	// clear glass would fall back to the page's own color and the track
	// would disappear.
	if !trackPainted || p.Preferences().ReduceTransparency {
		face.Control(p, r, min(m.radius, min(r.W, r.H)/2), t.Hairline, t.Muted, t.Edge, []face.Line{
			{Y: t.Hairline, C: t.WellShade},
			{Y: -t.Hairline, C: t.WellRim},
		}, t)
	}
	inner := ui.Rect{
		X: r.X + m.inset, Y: r.Y + m.inset,
		W: r.W - 2*m.inset, H: r.H - 2*m.inset,
	}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	radius := min(m.fillRadius, inner.H/2)

	if indeterminate {
		// A segment slides across the track while it shows, painted again
		// without building the view. It is clipped to the groove so that it
		// comes in and leaves through the rounded ends. Under Reduce Motion
		// the segment rests centered without scheduling animation frames.
		w := min(max(inner.W*indeterminateShare, inner.H*3), inner.W)
		phase := float32(0.5)
		if !p.Preferences().ReduceMotion {
			p.AnimationFrame()
			phase = float32(p.Now().UnixMilli()%indeterminateMs) / indeterminateMs
		}
		x := inner.X - w + (inner.W+w)*phase
		if fromRight {
			x = inner.X + inner.W - (inner.W+w)*phase
		}
		box := ui.Rect{X: x, Y: inner.Y, W: w, H: inner.H}
		p.Clip(inner, radius, func() {
			paintFill(p, box, t, tint, mode, fill, radius)
		})
		return
	}
	if !known || frac <= 0 {
		return
	}
	w := inner.W * float32(frac)
	x := inner.X
	if fromRight {
		x = inner.X + inner.W - w
	}
	paintFill(p, ui.Rect{X: x, Y: inner.Y, W: w, H: inner.H}, t, tint, mode, fill, radius)
}

// paintFill keeps the track unchanged when the fill mode switches.
func paintFill(p *ui.Painter, box ui.Rect, t theme.Theme, tint sty.Color, mode HighlightMode, fill ui.Material, radius float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	radius = min(radius, min(box.W, box.H)/2)
	opaque := p.Preferences().ReduceTransparency || p.Preferences().HighContrast
	if mode == Flat || mode == Glass && opaque {
		if opaque {
			tint = p.Theme().Resolve(tint)
			tint.A = 255
		}
		p.Fill(box, tint, radius)
		return
	}
	if mode == Glass && fill == nil {
		fill = face.Liquid{Style: glass.Clear, Tint: tint}
	}
	if fill != nil {
		fill.PaintMaterial(p, box, [4]float32{radius, radius, radius, radius})
		return
	}
	hairline := theme.Mix(tint, t.PrimaryEdge, 55)
	border := t.Hairline
	if box.W <= 2*border {
		border = 0
	}
	face.Control(p, box, radius, border, tint.Alpha(t.PrimarySolid), hairline, []face.Line{
		{Y: t.Hairline, C: t.PrimaryRim},
		{Y: -t.Hairline, C: t.PrimaryUnder},
	}, t)
}
