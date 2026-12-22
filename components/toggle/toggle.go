// Package toggle draws Solid Glass's switch — a pill track of glass with a
// sliding glass knob — for mygo's native UI.
//
// Go keeps switch for itself, so the package is named for the control it
// draws:
//
//	wifi := ui.NewSignal(true)
//	toggle.New(wifi, toggle.Label("Wi-Fi"))
//
// The switch has the same three faces as the other components: the
// stylesheet's groove and glass knob by default (toggle.Solid(true));
// toggle.Liquid(true) on mygo's glass plugin; toggle.Lens(true) on goglass's
// own Liquid Glass; and LiquidWith for custom track and knob materials.
//
// Clicking, Space/Enter, or dragging the knob past the midpoint toggles on.
// While held, the knob blooms a little past the track, turns clearer so the
// track shows through the lens, and stretches along its motion; let go, it
// settles into place with a spring. Reduce Motion leaves the bloom and stretch
// out. Behaviour and assistive technology's switch role come from
// ui.SwitchBase.
package toggle

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a switch's track and knob dimensions.
type Size int

const (
	// SM is 36 by 20 DIPs.
	SM Size = iota
	// MD is 44 by 24 DIPs: the default.
	MD
	// LG is 52 by 28 DIPs.
	LG
)

// Sizes lists the sizes of a switch.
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

// Option configures a switch before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Solid draws the track and the knob as the stylesheet does. It is the default,
// so it is only needed to take a switch back from another face. Supports
// reactive ui.BoolValue.
func Solid[V ui.BoolValue](solid V) Option {
	read := values.Bool(solid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinSolid, theme.SkinDefault)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Liquid draws the track and the knob with mygo's glass plugin. Supports
// reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the track and the knob with goglass's own Liquid Glass. Supports
// reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Skin selects the toggle switch's surface material family (Solid, Liquid, or
// Lens) and updates it in place when given a reactive theme.SkinValue.
func Skin[V theme.SkinValue](s V) Option {
	read := values.Skin(s)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = read
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Face builds the two materials a glass switch is drawn with: the track's and
// the knob's, given the resolved theme and whether the switch is on. A nil
// material falls back to the stylesheet for that part.
type Face func(t theme.Theme, on bool) (track, knob ui.Material)

// LiquidWith draws the track and the knob with materials of the caller's.
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.skinFunc = nil
		cfg.face = face
	})
}

// Label is what screen readers call the switch ("Switch" by default). Supports
// reactive ui.StringValue.
func Label[V ui.StringValue](name V) Option {
	return optionFunc(func(cfg *config) { cfg.label = values.String(name) })
}

// Tint is the color of the active track: theme.Progress by default. A
// Transparent tint keeps the default.
func Tint(color sty.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Disabled leaves the switch out of the pointer's and the keys' way, at half
// opacity. Supports reactive ui.BoolValue.
func Disabled[V ui.BoolValue](disabled V) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = values.Bool(disabled) })
}

// OnChange runs fn with the new state whenever the user toggles the switch.
func OnChange(fn func(on bool)) Option {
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
	size     Size
	label    func() string
	tint     sty.Color
	disabled func() bool
	skin     skin
	skinFunc func() theme.Skin
	face     Face
	onChange func(bool)
}

func (cfg config) resolveSkin() skin {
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

func (cfg config) isDisabled() bool { return cfg.disabled != nil && cfg.disabled() }

// Switch is a built toggle switch. It embeds ui.Element, so OnChange, Focused,
// Margin, Tooltip and the rest of mygo's API apply to it.
type Switch struct {
	ui.Element
	cfg config
	on  *ui.Signal[bool]
}

// On reports whether the switch is currently on.
func (s Switch) On() bool {
	if s.on == nil {
		return false
	}
	return s.on.Get()
}

type metrics struct {
	width, height float32
	knobW, knobH  float32
	inset         float32
}

func metricsFor(s Size) metrics {
	switch s {
	case SM:
		return metrics{width: 36, height: 20, knobW: 16, knobH: 14, inset: 3}
	case LG:
		return metrics{width: 52, height: 28, knobW: 24, knobH: 22, inset: 3}
	default:
		return metrics{width: 44, height: 24, knobW: 20, knobH: 18, inset: 3}
	}
}

const (
	transition    = 150 * time.Millisecond
	bloomGrow     = 2.5
	dragThreshold = 4
)

var slideSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.14}}

type state struct {
	pos      float32
	onMix    float32
	held     bool
	dragging bool
	startX   float32
	dragFrac float32
	bloomAt  time.Time
	bloom    float32
	stretch  float32
	opaque   float32
	glow     float32
	glowX    float32
	glowY    float32
	focus    float32
}

// New builds a toggle switch bound to on, with opts applied in order. Clicking,
// dragging, or pressing Space/Enter automatically writes the toggled value back
// to on and invokes OnChange.
func New(on *ui.Signal[bool], opts ...Option) Switch {
	c := ui.Current()

	cfg := config{size: MD, label: func() string { return "Switch" }}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if on == nil {
		return Switch{}
	}

	readTheme := theme.Track(c)
	el := ui.ButtonBase().Role(ui.RoleSwitch).Checked(on)
	if !el.Valid() {
		return Switch{Element: el, cfg: cfg, on: on}
	}

	m := metricsFor(cfg.size)

	el.Style(sty.Shrink(0), sty.Width(m.width), sty.Height(m.height), sty.Radius(m.height/2)).
		FocusRing(false).
		DimDisabled(false).
		Disabled(cfg.isDisabled).Style(sty.Cursor(sty.CursorPointer))
	if cfg.label != nil {
		el.Label(cfg.label)
	}

	s := new(state)
	sw := &Switch{Element: el, cfg: cfg, on: on}
	sw.updateAndPaint(c, readTheme, m, s)

	if cfg.onChange != nil {
		el.OnChange(func() { cfg.onChange(on.Peek()) })
	}
	return *sw
}

func (sw *Switch) updateAndPaint(c *ui.Context, readTheme func() theme.Theme, m metrics, s *state) {
	tintFor := func(t theme.Theme) sty.Color {
		if sw.cfg.tint.A != 0 {
			return sw.cfg.tint
		}
		return t.Progress
	}
	el := sw.Element
	held := ui.NewSignal(false)
	expanded := ui.NewSignal(false)
	var cancel func()
	el.OnPress(func(down bool) {
		held.Set(down)
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if down {
			cancel = c.After(motion.BloomDelay, func() { expanded.Set(true) })
		} else {
			expanded.Set(false)
		}
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	bloom := motion.PressBloom(expanded.Get)
	glowAt := glow.Track(el)
	fade := ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	opaque := ui.AnimateTo(func() float32 { return boolFloat(!held.Get()) }, fade)
	focus := ui.AnimateTo(func() float32 { return boolFloat(el.FocusVisible()) }, ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
	el.Style(sty.Opacity(func() float32 {
		if sw.cfg.isDisabled() {
			return .5
		}
		return 1
	}))
	travel := max(m.width-2*m.inset-m.knobW, 1)
	drag := ui.NewSignal(float32(-1))
	rtl := ui.NewMemo(func() bool { return c.Direction() == ui.RightToLeft })
	commit := func(next bool) {
		if sw.on.Peek() != next {
			sw.on.Set(next)
			el.SetChanged()
		}
	}
	// A drag commits its last position on release, even beyond the track.
	// The ensuing click must not toggle the value a second time.
	var dragged bool
	el.OnPointer(func(e ui.PointerEvent) {
		if e.Button != 0 {
			return
		}
		switch e.Kind {
		case ui.PointerPress:
			s.startX = e.X
			dragged = false
		case ui.PointerMove:
			if !dragged && abs(e.X-s.startX) <= dragThreshold {
				return
			}
			dragged = true
			f := clamp((e.X-m.inset-m.knobW/2)/travel, 0, 1)
			if rtl.Get() {
				f = 1 - f
			}
			drag.Set(f)
		case ui.PointerRelease, ui.PointerCancel:
			if dragged && e.Kind == ui.PointerRelease {
				commit(drag.Peek() >= .5)
			}
			drag.Set(-1)
			ui.AfterFrame(func() { dragged = false })
		}
	}).OnClick(func() {
		if !dragged {
			commit(!sw.on.Peek())
		}
	})
	target := func() float32 {
		f := drag.Get()
		if f < 0 {
			f = boolFloat(sw.on.Get())
		}
		if rtl.Get() {
			return 1 - f
		}
		return f
	}
	pos := ui.NewAnimated(ui.Untrack(target), slideSpring)
	ui.Watch(target, func(v, _ float32) {
		spring := slideSpring
		if drag.Peek() >= 0 {
			spring = motion.Track
		}
		pos.Animate(v, spring)
	})
	mix := ui.AnimateTo(func() float32 {
		if f := drag.Get(); f >= 0 {
			return boolFloat(f >= .5)
		}
		return boolFloat(sw.on.Get())
	}, fade)
	var trackMat, knobMat ui.Material
	ui.Effect(func() {
		t := readTheme()
		active := mix.Get() >= .5
		trackMat, knobMat = materials(t, sw.cfg, m, tintFor(t), active)
		el.Repaint()
	})
	ui.Effect(func() {
		readTheme()
		s.pos, s.opaque, s.onMix = pos.Get(), opaque.Get(), mix.Get()
		s.held, s.bloom, s.focus = held.Get(), bloom.Get(), focus.Get()
		s.stretch, _ = motion.VelocityDeform(pos.Velocity()*travel, motion.SwitchDeform)
		if c.Preferences().ReduceMotion {
			s.bloom, s.stretch = 0, 0
		}
		el.Repaint()
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		s.glow, s.glowX, s.glowY = glowAt()
		sw.draw(p, r, t, m, s, tintFor(t), trackMat, knobMat)
	})
}

func materials(t theme.Theme, cfg config, m metrics, tint sty.Color, on bool) (track, knob ui.Material) {
	trackTint := t.Muted
	if on {
		trackTint = tint
	}
	switch cfg.resolveSkin() {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Tint: trackTint},
			glass.Glass{Style: glass.Clear}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Tint: trackTint,
			Refraction: m.height * 0.65, Bezel: m.height * 0.4, Specular: true,
		}, liquid.Material{
			Style:      liquid.Clear,
			Refraction: m.knobH * 0.5, Bezel: m.knobH * 0.35, Specular: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t, on)
		}
	}
	return nil, nil
}

func (sw *Switch) draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, s *state,
	tint sty.Color, trackMat, knobMat ui.Material,
) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	radius := min(r.W, r.H) / 2
	radii := [4]float32{radius, radius, radius, radius}

	if trackMat != nil {
		trackMat.PaintMaterial(p, r, radii)
	}
	if trackMat == nil || p.Preferences().ReduceTransparency {
		// Smoothly blend from the muted groove to the active tinted pane.
		offFill := t.Muted
		onFill := tint.Alpha(t.PrimarySolid)
		fill := offFill.MixOklab(onFill, clamp(s.onMix, 0, 1))
		edge := t.Edge.MixOklab(theme.Mix(tint, t.PrimaryEdge, 55), clamp(s.onMix, 0, 1))
		topLine := t.WellShade.MixOklab(t.PrimaryRim, clamp(s.onMix, 0, 1))
		botLine := t.WellRim.MixOklab(t.PrimaryUnder, clamp(s.onMix, 0, 1))
		face.Draw(p, r, radius, t.Hairline, fill, edge, []face.Line{
			{Y: t.Hairline, C: topLine},
			{Y: -t.Hairline, C: botLine},
		}, 1)
	}

	if s.glow > 0.004 {
		glow.Draw(p, r, radius, r.X+s.glowX, r.Y+s.glowY, s.glow, t.Dark)
	}

	// The knob: slides across the track, blooms under press, stretches with
	// velocity, and clears while held so the track shows through.
	travel := max(r.W-2*m.inset-m.knobW, 0)
	centerX := r.X + m.inset + m.knobW/2 + travel*clamp(s.pos, 0, 1)
	centerY := r.Y + r.H/2
	grow := 2 * bloomGrow * s.bloom
	stretch := 1 + s.stretch
	kw := (m.knobW + grow) * stretch
	kh := (m.knobH + grow) / (1 + 0.55*s.stretch)
	knobBox := ui.Rect{
		X: centerX - kw/2,
		Y: centerY - kh/2,
		W: kw,
		H: kh,
	}
	knobRadius := min(kw, kh) / 2
	knobRadii := [4]float32{knobRadius, knobRadius, knobRadius, knobRadius}

	p.Shadow(knobBox, knobRadius, 0, 1, 2, 0, t.Contact)
	// Nearly opaque at rest, clearer while held.
	baseAlpha := float32(0.06) + 0.92*clamp(s.opaque, 0, 1)
	p.Fill(knobBox, sty.RGB(255, 255, 255).Alpha(baseAlpha), knobRadius)
	if knobMat != nil {
		knobMat.PaintMaterial(p, knobBox, knobRadii)
	} else {
		face.Draw(p, knobBox, knobRadius, t.Hairline, t.Control.Alpha(0.35+0.65*clamp(s.opaque, 0, 1)),
			t.Edge, []face.Line{{Y: t.Hairline, C: t.ControlRim}}, 1)
	}

	if s.focus <= 0.01 {
		return
	}
	off, width := float32(1), float32(2)
	ring := ui.Rect{
		X: r.X - off - width, Y: r.Y - off - width,
		W: r.W + 2*(off+width), H: r.H + 2*(off+width),
	}
	solid := sw.cfg.skin == skinSolid || (sw.cfg.skin == skinCustom && trackMat == nil && knobMat == nil)
	if solid {
		p.Border(ring, t.FocusLine.Alpha(s.focus), width, radius+off+width)
		p.Border(ui.Rect{X: r.X - off, Y: r.Y - off, W: r.W + 2*off, H: r.H + 2*off}, t.Background.Alpha(s.focus), off, radius+off)
		return
	}
	p.Border(ring, t.Ring.Alpha(0.55*s.focus), width, radius+off+width)
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
