// Package toggle draws Solid Glass's switch — a pill track of glass with a
// sliding glass knob — for mygo's native UI.
//
// Go keeps switch for itself, so the package is named for the control it
// draws:
//
//	wifi := true
//	toggle.New(c, &wifi, toggle.Label("Wi-Fi"))
//
// The switch has the same three faces as the other components: the
// stylesheet's groove and glass knob by default (toggle.Solid(true));
// toggle.Liquid(true) on mygo's glass plugin; toggle.Lens(true) on goglass's
// own Liquid Glass; and LiquidWith for custom track and knob materials.
//
// Clicking, Space/Enter, or dragging the knob past the midpoint toggles *on.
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
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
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
// so it is only needed to take a switch back from another face.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the track and the knob with mygo's glass plugin.
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the track and the knob with goglass's own Liquid Glass.
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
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
		cfg.face = face
	})
}

// Label is what screen readers call the switch ("Switch" by default).
func Label(name string) Option {
	return optionFunc(func(cfg *config) { cfg.label = name })
}

// Tint is the color of the active track: theme.Progress by default. A
// Transparent tint keeps the default.
func Tint(color ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Disabled leaves the switch out of the pointer's and the keys' way, at half
// opacity.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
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
	label    string
	tint     ui.Color
	disabled bool
	skin     skin
	face     Face
	onChange func(bool)
}

// Switch is a built toggle switch. It embeds ui.Element, so Changed, Focused,
// Margin, Tooltip and the rest of mygo's API apply to it.
type Switch struct {
	ui.Element
	cfg config
	on  *bool
}

// On reports whether the switch is currently on.
func (s Switch) On() bool {
	if s.on == nil {
		return false
	}
	return *s.on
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
	bloomDelay    = 40 * time.Millisecond
	bloomGrow     = 2.5
	stretchMax    = 0.30
	stretchFactor = 0.0007
	dragThreshold = 4
)

var (
	slideSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.14}}
	trackSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 150 * time.Millisecond}}
	bloomSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0.14}}
	bloomBackSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.42}}
)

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

// New builds a toggle switch bound to *on, with opts applied in order.
// Use c.Key(id) before construction when the switch needs a stable key.
func New(c *ui.Context, on *bool, opts ...Option) Switch {
	cfg := config{size: MD, label: "Switch"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if on == nil {
		return Switch{}
	}

	el := ui.SwitchBase(c, on)
	if !el.Valid() {
		return Switch{Element: el, cfg: cfg, on: on}
	}

	t := theme.Resolve(c)
	m := metricsFor(cfg.size)
	tint := cfg.tint
	if tint == ui.Transparent {
		tint = t.Progress
	}

	el.Shrink(0).
		Size(m.width, m.height).
		Radius(m.height / 2).
		FocusRing(false).
		DimDisabled(false).
		Disabled(cfg.disabled).
		Cursor(ui.CursorPointer)
	if cfg.label != "" {
		el.Label(cfg.label)
	}

	s := ui.Local(el, "gg:switch", func() state { return state{} })
	if s == nil {
		return Switch{Element: el, cfg: cfg, on: on}
	}

	fromRight := c.Direction() == ui.RightToLeft
	sw := &Switch{Element: el, cfg: cfg, on: on}
	sw.updateAndPaint(c, t, m, s, fromRight, tint)

	if el.Changed() && cfg.onChange != nil {
		cfg.onChange(*on)
	}
	return *sw
}

func (sw *Switch) updateAndPaint(c *ui.Context, t theme.Theme, m metrics, s *state, fromRight bool, tint ui.Color) {
	el := sw.Element
	now := c.Now()

	enabled := el.AnimateTo("gg:switch-enabled", boolFloat(!sw.cfg.disabled),
		ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})
	if enabled < 1 {
		el.Opacity(0.5 + 0.5*enabled)
	}

	held := false
	if !sw.cfg.disabled {
		if button, pressed := el.PressedButton(); pressed && button == 0 {
			held = true
		}
	}
	travel := max(m.width-2*m.inset-m.knobW, 1)
	if held {
		px, _, ok := el.PointerPosition()
		if !s.held {
			s.held = true
			s.dragging = false
			s.bloomAt = now.Add(bloomDelay)
			if ok {
				s.startX = px
			}
		} else if ok {
			if !s.dragging && abs(px-s.startX) > dragThreshold {
				s.dragging = true
			}
			if s.dragging {
				f := clamp((px-m.inset-m.knobW/2)/travel, 0, 1)
				if fromRight {
					f = 1 - f
				}
				s.dragFrac = f
			}
		}
	} else if s.held {
		if s.dragging && !el.PressCanceled() {
			want := s.dragFrac >= 0.5
			if want != *sw.on {
				*sw.on = want
				el.SetChanged()
			}
		}
		s.held = false
		s.dragging = false
	}

	targetPos := boolFloat(*sw.on)
	spring := slideSpring
	if s.dragging {
		targetPos = s.dragFrac
		spring = trackSpring
	}
	if fromRight {
		targetPos = 1 - targetPos
	}
	s.pos = el.AnimateTo("gg:switch-pos", targetPos, spring)

	activeTarget := boolFloat(*sw.on)
	if s.dragging {
		activeTarget = boolFloat(s.dragFrac >= 0.5)
	}
	fade := ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true}
	s.onMix = el.AnimateTo("gg:switch-on", activeTarget, fade)
	s.opaque = el.AnimateTo("gg:switch-opaque", boolFloat(!held),
		ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})

	if c.Preferences().ReduceMotion {
		s.bloom, s.stretch = 0, 0
	} else {
		bloom := float32(0)
		bloomAnim := bloomBackSpring
		if held && !now.Before(s.bloomAt) {
			bloom = 1
			bloomAnim = bloomSpring
		}
		s.bloom = clamp(el.AnimateTo("gg:switch-bloom", bloom, bloomAnim), -0.25, 1.15)
		speed := el.Velocity("gg:switch-pos") * travel
		s.stretch = min(stretchMax, abs(speed)*stretchFactor)
	}

	s.glow, s.glowX, s.glowY = glow.Apply(el, held)
	s.focus = el.AnimateTo("gg:switch-focus", boolFloat(el.FocusVisible() && !sw.cfg.disabled), fade)

	trackMat, knobMat := materials(t, sw.cfg, m, tint, s.onMix >= 0.5)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		sw.draw(p, r, t, m, s, tint, trackMat, knobMat)
	})
}

func materials(t theme.Theme, cfg config, m metrics, tint ui.Color, on bool) (track, knob ui.Material) {
	trackTint := t.Muted
	if on {
		trackTint = tint
	}
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Tint: trackTint},
			glass.Glass{Style: glass.Clear}
	case skinLens:
		return liquid.Material{
				Style: liquid.Regular, Tint: trackTint,
				Refraction: m.height * 0.65, Bezel: m.height * 0.4, Specular: true,
			}, liquid.Material{
				Style: liquid.Clear,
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
	tint ui.Color, trackMat, knobMat ui.Material,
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
	p.Fill(knobBox, ui.RGB(255, 255, 255).Alpha(baseAlpha), knobRadius)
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
		p.Stroke(ring, t.FocusLine.Alpha(s.focus), radius+off+width, width)
		p.Stroke(ui.Rect{X: r.X - off, Y: r.Y - off, W: r.W + 2*off, H: r.H + 2*off},
			t.Background.Alpha(s.focus), radius+off, off)
		return
	}
	p.Stroke(ring, t.Ring.Alpha(0.55*s.focus), radius+off+width, width)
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
