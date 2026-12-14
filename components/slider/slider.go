// Package slider draws a slider — a track of glass with a knob that follows the
// value — for mygo's native UI.
//
//	v := 0.62
//	slider.New(c, &v, 0, 1, slider.Label("Volume")).Width(240)
//
// The slider has the three faces the tab bar has: the stylesheet's groove and
// its glass knob, the default; slider.Liquid(true) draws the track and the
// knob with mygo's glass plugin; slider.Lens(true) draws them with goglass's
// own Liquid Glass. LiquidWith puts materials of the caller's on them.
//
// The pointer sets the value across the track, and the arrows, Home and End
// move it by a step, a hundredth of the range unless Step says otherwise. Step
// makes the values multiples of an increment from lo, snapping drags and clicks
// to the nearest step. While the
// pointer holds the knob, it blooms, stretches along the drag and leans after
// it, as the tab bar's pane does; let go, it settles into place with a spring.
// At rest the knob is a nearly opaque pane, an ellipse a little longer than it
// is tall, and it clears while the pointer holds it, so the track and the fill
// show through. The fill and the knob wear one tint, theme.Progress, the
// progress bar's azure, unless slider.Tint names another, so that a slider and
// a bar read as one ink. Assistive technology sees a slider of the range,
// named by Label.
package slider

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Size selects a slider's height, track and knob.
type Size int

const (
	// SM is 24 DIPs tall, with a 4 DIP track and a 17 by 14 DIP knob.
	SM Size = iota
	// MD is 32 DIPs tall, with a 6 DIP track and a 22 by 18 DIP knob: the
	// default.
	MD
	// LG is 38 DIPs tall, with an 8 DIP track and a 26 by 21 DIP knob.
	LG
)

// Sizes lists the sizes of a slider.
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

// Option configures a slider before New builds it.
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

// Solid draws the track and the knob as the stylesheet does: a muted groove
// with a pane of glass in the fill's tint in it. It is the default, so it is
// only needed to take a slider back from another face.
func Solid(solid bool) Option {
	return optionFunc(func(cfg *config) {
		if solid {
			cfg.skin = skinSolid
		}
	})
}

// Liquid draws the track and the knob with mygo's glass plugin instead of the
// design system's groove: what is behind them shows through, frosted, with the
// fill tinted in the slider's color. Behaviour, sizes and accessibility are
// unchanged.
//
//	slider.New(c, &v, 0, 1, slider.Liquid(true))
func Liquid(liquid bool) Option {
	return optionFunc(func(cfg *config) {
		if liquid {
			cfg.skin = skinLiquid
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Lens draws the track and the knob with goglass's own Liquid Glass, the
// reference implementation's optics: a frosted track, a clearer fill lying in
// it, and a knob of the clearest glass on top, in the fill's tint.
//
//	slider.New(c, &v, 0, 1, slider.Lens(true))
func Lens(lens bool) Option {
	return optionFunc(func(cfg *config) {
		if lens {
			cfg.skin = skinLens
		} else {
			cfg.skin = skinSolid
		}
	})
}

// Face builds the three materials a glass slider is drawn with: the track's,
// the fill's and the knob's. A nil material is drawn as the stylesheet draws
// that part.
type Face func(t theme.Theme) (track, fill, knob ui.Material)

// LiquidWith draws the track, the fill and the knob with materials of the
// caller's, for another glass: goglass's liquid package with the full optics an
// offline snapshot asks for, a tuned glass plugin, or a material that follows
// the window's own appearance.
//
//	slider.New(c, &v, 0, 1, slider.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material, ui.Material) {
//		return liquid.Material{Style: liquid.Regular}, liquid.Material{Style: liquid.Clear, Tint: t.Primary}, liquid.Material{Style: liquid.Clear}
//	}))
func LiquidWith(face Face) Option {
	return optionFunc(func(cfg *config) {
		cfg.skin = skinCustom
		cfg.face = face
	})
}

// Label is what screen readers call the slider. "Slider" by default.
func Label(name string) Option {
	return optionFunc(func(cfg *config) { cfg.label = name })
}

// Tint is the color of the fill and the knob: the progress bar's azure by
// default, or a product's own. A Transparent tint keeps the default.
func Tint(color ui.Color) Option {
	return optionFunc(func(cfg *config) { cfg.tint = color })
}

// Disabled leaves the slider out of the pointer's and the keys' way, at half
// opacity.
func Disabled(disabled bool) Option {
	return optionFunc(func(cfg *config) { cfg.disabled = disabled })
}

// Step makes the values lo and the multiples of step from it, as a step
// slider's: the pointer snaps to them as it drags, a click chooses the nearest,
// and the arrows move by one. A step of zero or less leaves the slider
// continuous.
func Step(step float64) Option {
	return optionFunc(func(cfg *config) { cfg.step = step })
}

// OnChange runs fn with the value chosen, as the pointer or the keys choose
// another. The app can read the same change from the value it passed.
func OnChange(fn func(value float64)) Option {
	return optionFunc(func(cfg *config) { cfg.onChange = fn })
}

// Ticks draws subtle step markers along the track when Step is set.
func Ticks(ticks bool) Option {
	return optionFunc(func(cfg *config) { cfg.ticks = ticks })
}

// ValueTooltip shows a floating glass value bubble above the knob while the
// slider is held or focused via keyboard.
func ValueTooltip(show bool) Option {
	return optionFunc(func(cfg *config) { cfg.valueTooltip = show })
}

// Format customizes the text shown in ValueTooltip. When nil, the value is
// formatted cleanly to up to two decimal places.
func Format(fn func(value float64) string) Option {
	return optionFunc(func(cfg *config) { cfg.format = fn })
}

type skin int

const (
	skinSolid skin = iota
	skinLiquid
	skinLens
	skinCustom
)

type config struct {
	size         Size
	label        string
	tint         ui.Color
	step         float64
	disabled     bool
	ticks        bool
	valueTooltip bool
	format       func(float64) string
	skin         skin
	face         Face
	onChange     func(float64)
}

// Slider is a built slider. It is a ui.Element — the slider — so Width, Grow,
// Changed, Focused and the rest of mygo's API still apply to it.
type Slider struct {
	ui.Element
	cfg   config
	value *float64
	lo    float64
	hi    float64
	step  float64
}

// Value returns the slider's value.
func (s Slider) Value() float64 {
	if s.value == nil {
		return 0
	}
	return *s.value
}

// metrics are the distances a size is laid out by, in DIPs.
type metrics struct {
	height float32 // the element's, tall enough for the knob and its focus
	track  float32 // the groove's
	knobW  float32 // the knob's width at rest: its longer axis
	knobH  float32 // the knob's height: a little shorter than its width
	pad    float32 // half the knob's width, keeping it inside the track
}

func metricsFor(s Size) metrics {
	m := metrics{height: 32, track: 6, knobW: 22, knobH: 18}
	switch s {
	case SM:
		m = metrics{height: 24, track: 4, knobW: 17, knobH: 14}
	case LG:
		m = metrics{height: 38, track: 8, knobW: 26, knobH: 21}
	}
	m.pad = m.knobW / 2
	return m
}

// transition is how long the focus mark takes to follow its state.
const transition = 150 * time.Millisecond

// The springs of the knob: a drag follows the pointer closely, and a value
// chosen by a click or a key settles into place after it.
var (
	trackSpring  = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond}}
	settleSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond}}
	// bloomSpring enlarges the knob under a press; bloomBackSpring lets it
	// settle back with a slight bounce.
	bloomSpring     = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0.12}}
	bloomBackSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.42}}
)

// The press: how long it waits before the knob blooms into an elongated glass
// capsule, how far it expands in width/height, how far it stretches at speed,
// and how far it leans after the pointer.
const (
	bloomDelay    = 40 * time.Millisecond
	bloomGrowW    = 0.95 // width growth ratio when held (elongates into a horizontal capsule)
	bloomGrowH    = 0.25 // height growth ratio when held
	stretchMax    = 0.35
	stretchFactor = 0.0006
	leadFactor    = 0.006
	leadMax       = 5
)

// New builds a slider of value between lo and hi, with opts applied in order.
// Use c.Key(id) before construction when the slider needs a stable key.
func New(c *ui.Context, value *float64, lo, hi float64, opts ...Option) Slider {
	cfg := config{size: MD, label: "Slider"}
	for _, o := range opts {
		if o != nil {
			o.apply(&cfg)
		}
	}
	if value == nil {
		return Slider{}
	}
	if hi < lo {
		lo, hi = hi, lo
	}
	step := cfg.step
	if step > 0 {
		*value = snapToStep(*value, lo, hi, step)
	}

	el := ui.SliderBase(c, value, lo, hi)
	if !el.Valid() {
		return Slider{Element: el, cfg: cfg, value: value, lo: lo, hi: hi}
	}
	t := theme.Resolve(c)
	m := metricsFor(cfg.size)
	el.Height(m.height).
		PaddingX(m.pad).
		FocusRing(false).
		DimDisabled(false).
		Disabled(cfg.disabled).
		Label(cfg.label)
	if step > 0 {
		el.Step(step)
	}

	tint := cfg.tint
	if tint == ui.Transparent {
		tint = t.Progress
	}
	track, fill, knob := materials(t, cfg, m, tint)
	fromRight := c.Direction() == ui.RightToLeft

	s := ui.Local(el, "gg:slider", func() state { return state{} })
	if s == nil {
		return Slider{Element: el, cfg: cfg, value: value, lo: lo, hi: hi}
	}

	sl := &Slider{Element: el, cfg: cfg, value: value, lo: lo, hi: hi, step: step}
	sl.paint(c, t, m, s, fromRight, tint, track, fill, knob)

	if el.Changed() && cfg.onChange != nil {
		cfg.onChange(*value)
	}
	return *sl
}

// materials returns the track's, the fill's and the knob's materials. A nil
// material is drawn as the stylesheet draws that part.
func materials(t theme.Theme, cfg config, m metrics, tint ui.Color) (track, fill, knob ui.Material) {
	switch cfg.skin {
	case skinLiquid:
		return glass.Glass{Style: glass.Clear, Tint: t.Muted},
			glass.Glass{Tint: tint},
			glass.Glass{Style: glass.Clear, Tint: tint}
	case skinLens:
		return liquid.Material{
			Style: liquid.Regular, Refraction: m.track * 0.8,
			Bezel: m.track * 0.45, BezelProfile: liquid.BezelConcave, Specular: true,
		}, liquid.Material{
			Style: liquid.Clear, Tint: tint, Refraction: m.track * 0.8,
			Bezel: m.track * 0.45, Specular: true,
		}, liquid.Material{
			Style: liquid.Clear, Tint: tint, Refraction: m.knobH * 0.5,
			Bezel: m.knobH * 0.35, Specular: true,
		}
	case skinCustom:
		if cfg.face != nil {
			return cfg.face(t)
		}
	}
	return nil, nil, nil
}

// knobInk is the knob's own fill: the tint the fill wears, at the solid pane's
// opacity, thinned while the pointer holds it. The knob and the filled track
// wear one ink.
func knobInk(t theme.Theme, tint ui.Color) ui.Color {
	return tint.Alpha(t.PrimarySolid)
}

// state is what a slider remembers from one frame to the next: where the knob
// is, how far it is blooming, stretched and leaning, and its light and focus.
type state struct {
	frac float32 // the knob's place along the track, from 0 to 1

	held    bool
	bloomAt time.Time
	bloom   float32
	stretch float32
	lead    float32
	glow    float32
	glowX   float32
	glowY   float32
	focus   float32
	opaque  float32  // the knob's solid base, 1 at rest and 0 while held
	fill    ui.Color // the knob's own fill, thinned while held
}

// paint follows the value, the press and the focus, then sets the draw
// callback that paints the track, the fill and the knob.
func (b *Slider) paint(c *ui.Context, t theme.Theme, m metrics, s *state, fromRight bool, tint ui.Color, track, fill, knob ui.Material) {
	el := b.Element
	now := c.Now()

	// The stylesheet fades a disabled control to half its opacity over the
	// transition; mygo dims it at once, so it is dimmed here instead.
	on := el.AnimateTo("gg:slider-on", boolFloat(!b.cfg.disabled),
		ui.Animation{Duration: transition, Ease: ui.EaseOut})
	if on < 1 {
		el.Opacity(0.5 + 0.5*on)
	}

	held := false
	if button, pressed := el.PressedButton(); pressed && button == 0 {
		held = true
	}
	if held && !s.held {
		s.bloomAt = now.Add(bloomDelay)
	}
	s.held = held

	// The knob follows the value. A drag rides close behind the pointer; a
	// value chosen by a click or a key settles with a longer spring.
	spring := settleSpring
	if held {
		spring = trackSpring
	}
	s.frac = el.AnimateTo("gg:slider-frac", fraction(*b.value, b.lo, b.hi, fromRight), spring)

	// The knob is a solid pane at rest and a piece of clear glass while it is
	// held: the base fades and its own fill thins, so the track shows through
	// the lens as the pointer drags it. Its ink is the fill's tint.
	fade := ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	solid, ink := float32(1), knobInk(t, tint)
	if held {
		solid, ink = 0, thinned(ink, 0.28)
	}
	s.opaque = el.AnimateTo("gg:slider-opaque", solid, fade)
	s.fill = el.AnimateColor("gg:slider-knob", ink, fade)

	if c.Preferences().ReduceMotion {
		s.bloom, s.stretch, s.lead = 0, 0, 0
	} else {
		bloom := float32(0)
		bloomAnim := bloomBackSpring
		if held && !now.Before(s.bloomAt) {
			bloom = 1
			bloomAnim = bloomSpring
		}
		s.bloom = clamp(el.AnimateTo("gg:slider-bloom", bloom, bloomAnim), -0.25, 1.15)

		// How fast the knob is moving, across the track, adds to its
		// stretch and its lean: a soft body dragged along, not a dot.
		bounds := el.LayoutBounds()
		width := max(bounds.W-2*m.pad, 0)
		speed := el.Velocity("gg:slider-frac") * width
		s.stretch = min(stretchMax, abs(speed)*stretchFactor)
		s.lead = clamp(speed*leadFactor, -leadMax, leadMax)
	}

	s.glow, s.glowX, s.glowY = glow.Apply(el, held)
	s.focus = el.AnimateTo("gg:slider-focus", boolFloat(el.FocusVisible()),
		ui.Animation{Duration: transition, Ease: ui.EaseOut, NonMotion: true})

	if b.cfg.valueTooltip {
		tip := el.AnimateTo("gg:slider-tip", boolFloat((held || el.FocusVisible()) && !b.cfg.disabled),
			ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})
		bounds := el.LayoutBounds()
		if tip > 0.01 && bounds.W > 0 {
			cx := m.pad + max(bounds.W-2*m.pad, 0)*clamp(s.frac, 0, 1)
			text := formatValue(*b.value, b.cfg.format)
			el.Children(func() {
				ui.Box(c).Absolute().Left(cx).Top(-26).TranslatePercent(-50, 0).
					Padding(2, 7).Radius(6).
					Background(t.Popover).Border(t.Hairline, t.PopoverEdge).
					Shadow(0, 4, 12, -4, t.Shade).
					Opacity(tip).IgnoreInput(true).AccessHidden(true).
					Children(func() {
						ui.Text(c, text).FontSize(11).FontWeight(600).TextColor(t.Foreground).SingleLine()
					})
			})
		}
	}

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		b.draw(p, r, t, m, s, fromRight, tint, track, fill, knob)
	})
}

// fraction reads value as a place along the track, from 0 to 1, mirrored on a
// right-to-left layout.
func fraction(value, lo, hi float64, fromRight bool) float32 {
	f := float32(0)
	if hi > lo {
		f = clamp(float32((value-lo)/(hi-lo)), 0, 1)
	}
	if fromRight {
		f = 1 - f
	}
	return f
}

// draw paints the groove, the fill and the knob. The knob is drawn here, in
// the slider's draw pass, so that a knob of glass reads the track and the
// fill under it.
func (b *Slider) draw(p *ui.Painter, r ui.Rect, t theme.Theme, m metrics, s *state,
	fromRight bool, tint ui.Color, track, fill, knob ui.Material,
) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	trackBox := ui.Rect{
		X: r.X + m.pad,
		Y: r.Y + (r.H-m.track)/2,
		W: max(r.W-2*m.pad, 0),
		H: m.track,
	}
	if trackBox.W <= 0 {
		return
	}
	radius := trackBox.H / 2

	// The groove. Glass is drawn over the stylesheet's groove too when the
	// desktop reduces transparency, where clear glass would fall back to the
	// page's color and the track would disappear.
	if track != nil {
		track.PaintMaterial(p, trackBox, [4]float32{radius, radius, radius, radius})
	}
	if track == nil || p.Preferences().ReduceTransparency {
		face.Draw(p, trackBox, radius, t.Hairline, t.Muted, t.Edge, []face.Line{
			{Y: t.Hairline, C: t.WellShade},
			{Y: -t.Hairline, C: t.WellRim},
		}, 1)
	}

	// The fill reaches the middle of the knob, and moves with it, so that a
	// dragged knob carries the ink rather than leaving it behind.
	center := trackBox.X + trackBox.W*clamp(s.frac, 0, 1)
	fillBox := ui.Rect{Y: trackBox.Y, H: trackBox.H}
	if fromRight {
		fillBox.X, fillBox.W = center, trackBox.X+trackBox.W-center
	} else {
		fillBox.X, fillBox.W = trackBox.X, center-trackBox.X
	}
	if fillBox.W > 0 {
		fillRadius := min(trackBox.H/2, fillBox.W/2)
		p.Clip(trackBox, radius, func() {
			if fill != nil {
				fill.PaintMaterial(p, fillBox, [4]float32{fillRadius, fillRadius, fillRadius, fillRadius})
				return
			}
			edge := theme.Mix(tint, t.PrimaryEdge, 55)
			border := t.Hairline
			if fillBox.W <= 2*border {
				border = 0
			}
			face.Draw(p, fillBox, fillRadius, border, tint.Alpha(t.PrimarySolid), edge, []face.Line{
				{Y: t.Hairline, C: t.PrimaryRim},
				{Y: -t.Hairline, C: t.PrimaryUnder},
			}, 1)
		})
	}

	// The highlight a glass control wears while it is held, at the pointer.
	if s.glow > 0.004 {
		glow.Draw(p, trackBox, radius, r.X+s.glowX, r.Y+s.glowY, s.glow, t.Dark)
	}

	// Optional step ticks along the track.
	if b.cfg.ticks && b.step > 0 && b.hi > b.lo {
		count := int(math.Round((b.hi - b.lo) / b.step))
		if count >= 1 && count <= 50 {
			dot := max(2, m.track*0.45)
			dotY := trackBox.Y + (trackBox.H-dot)/2
			for k := 0; k <= count; k++ {
				val := min(b.lo+float64(k)*b.step, b.hi)
				fx := fraction(val, b.lo, b.hi, fromRight)
				tx := trackBox.X + trackBox.W*fx
				onFill := (!fromRight && tx <= center) || (fromRight && tx >= center)
				dotColor := t.Foreground.Alpha(0.28)
				if onFill {
					dotColor = t.PrimaryText.Alpha(0.55)
				}
				p.Fill(ui.Rect{X: tx - dot/2, Y: dotY, W: dot, H: dot}, dotColor, dot/2)
			}
		}
	}

	// The knob: at rest a compact rounded pill matching the fill's tint; while
	// clicked or dragged it elongates horizontally into a crystal-clear glass
	// capsule that refracts the track and fill beneath it with chromatic
	// dispersion and Fresnel specular rim lighting.
	lift := clamp(max(s.bloom, 1-s.opaque), 0, 1)
	stretch := 1 + s.stretch
	kw := m.knobW * (1 + bloomGrowW*s.bloom) * stretch
	kh := m.knobH * (1 + bloomGrowH*s.bloom) / (1 + 0.55*s.stretch)
	box := ui.Rect{
		X: center - kw/2,
		Y: r.Y + r.H/2 - kh/2,
		W: kw,
		H: kh,
	}
	knobRadius := kh / 2
	radii := [4]float32{knobRadius, knobRadius, knobRadius, knobRadius}
	paint := func() {
		// Contact shadow at rest transitions into a deeper elevated shadow as
		// the capsule lifts off the track.
		if restAlpha := 1 - lift; restAlpha > 0.01 {
			p.Shadow(box, knobRadius, 0, 1, 2, 0, t.Contact.Alpha(restAlpha))
		}
		if lift > 0.01 {
			p.Shadow(box, knobRadius, 0, 1+4*lift, 3+10*lift, -lift, t.Shade.Alpha(0.30*lift))
		}

		// When clicked/dragged (and transparency is allowed), each skin renders
		// its own distinct elongated capsule style:
		//   - Solid: translucent tactile solid-glass capsule (no refraction shader),
		//     showing the track through a thinned body with dome sheen and crisp rim.
		//   - Liquid: crystal-clear soft-bevel refractive capsule with gentle
		//     chromatic dispersion and smooth Fresnel rim light.
		//   - Lens: full convex magnifying optical lens with crisp chromatic
		//     dispersion, strong diagonal Fresnel catch-light, and caustic sheen.
		if lift > 0.01 && !p.Preferences().ReduceTransparency {
			switch effectiveKnobSkin(b.cfg.skin, knob) {
			case skinSolid:
				solidFill := knobInk(t, tint).Alpha(0.16 + 0.84*clamp(s.opaque, 0, 1))
				face.Draw(p, box, knobRadius, t.Hairline, solidFill, t.Edge, []face.Line{
					{Y: t.Hairline, C: t.ControlRim},
				}, 1)
				topSheen, botBounce, rimAlpha := float32(0.32)*lift, float32(0.14)*lift, float32(0.72)*lift
				if t.Dark {
					topSheen, botBounce, rimAlpha = 0.22*lift, 0.10*lift, 0.48*lift
				}
				p.FillGradient(box, ui.LinearGradient{
					Angle: 180,
					Stops: []ui.GradientStop{
						{Color: ui.RGB(255, 255, 255).Alpha(topSheen), At: 0},
						{Color: ui.RGB(255, 255, 255).Alpha(topSheen * 0.24), At: 0.36},
						{Color: ui.Transparent, At: 0.62},
						{Color: ui.RGB(255, 255, 255).Alpha(botBounce), At: 1},
					},
				}, knobRadius)
				p.Stroke(box, t.Rim.Alpha(rimAlpha), knobRadius, max(t.Hairline, 1/p.Scale()))
				return

			case skinLiquid:
				if op := clamp(s.opaque, 0, 1); op > 0.02 {
					p.Fill(box, t.Popover.Alpha(0.92*op), knobRadius)
					p.Fill(box, knobInk(t, tint).Alpha(op), knobRadius)
				}
				lm := liftedKnobMaterial(skinLiquid, knob, lift, box.H)
				lm.PaintMaterial(p, box, radii)
				sheen := float32(0.18) * lift
				if t.Dark {
					sheen = 0.12 * lift
				}
				p.FillGradient(box, ui.LinearGradient{
					Angle: 180,
					Stops: []ui.GradientStop{
						{Color: ui.RGB(255, 255, 255).Alpha(sheen), At: 0},
						{Color: ui.RGB(255, 255, 255).Alpha(sheen * 0.20), At: 0.40},
						{Color: ui.Transparent, At: 0.78},
					},
				}, knobRadius)
				return

			default: // skinLens
				if op := clamp(s.opaque, 0, 1); op > 0.02 {
					p.Fill(box, t.Popover.Alpha(0.92*op), knobRadius)
					p.Fill(box, knobInk(t, tint).Alpha(op), knobRadius)
				}
				lm := liftedKnobMaterial(skinLens, knob, lift, box.H)
				lm.PaintMaterial(p, box, radii)
				topSheen, botBounce := float32(0.28)*lift, float32(0.15)*lift
				if t.Dark {
					topSheen, botBounce = 0.18*lift, 0.11*lift
				}
				p.FillGradient(box, ui.LinearGradient{
					Angle: 180,
					Stops: []ui.GradientStop{
						{Color: ui.RGB(255, 255, 255).Alpha(topSheen), At: 0},
						{Color: ui.RGB(255, 255, 255).Alpha(topSheen * 0.22), At: 0.36},
						{Color: ui.Transparent, At: 0.68},
						{Color: ui.RGB(255, 255, 255).Alpha(botBounce), At: 1},
					},
				}, knobRadius)
				return
			}
		}

		// Resting knob: nearly opaque pane wearing the fill's tint.
		p.Fill(box, t.Popover.Alpha(0.02+0.96*clamp(s.opaque, 0, 1)), knobRadius)
		if knob != nil {
			knob.PaintMaterial(p, box, radii)
			return
		}
		face.Draw(p, box, knobRadius, t.Hairline, s.fill, t.Edge, []face.Line{
			{Y: t.Hairline, C: t.ControlRim},
		}, 1)
	}
	lean := clamp(-s.lead*1.5, -18, 18)
	if lean != 0 {
		p.Transform(ui.Skewing(lean, 0), box.X+box.W/2, box.Y+box.H/2, paint)
	} else {
		paint()
	}

	if s.focus <= 0.01 {
		return
	}
	// The focus mark: the design system's crisp line a DIP off the knob, or
	// the ring a glass control wears.
	off, width := float32(1), float32(2)
	ring := ui.Rect{
		X: box.X - off - width, Y: box.Y - off - width,
		W: box.W + 2*(off+width), H: box.H + 2*(off+width),
	}
	solid := b.cfg.skin == skinSolid ||
		(b.cfg.skin == skinCustom && track == nil && fill == nil && knob == nil)
	if solid {
		p.Stroke(ring, t.FocusLine.Alpha(s.focus), knobRadius+off+width, width)
		p.Stroke(ui.Rect{X: box.X - off, Y: box.Y - off, W: box.W + 2*off, H: box.H + 2*off},
			t.Background.Alpha(s.focus), knobRadius+off, off)
		return
	}
	p.Stroke(ring, t.Ring.Alpha(0.55*s.focus), knobRadius+off+width, width)
}

// effectiveKnobSkin resolves which of the three visual families (Solid, Liquid,
// Lens) governs the dragged capsule knob, including LiquidWith custom materials.
func effectiveKnobSkin(s skin, knob ui.Material) skin {
	if s != skinCustom {
		return s
	}
	switch knob.(type) {
	case nil:
		return skinSolid
	case glass.Glass, *glass.Glass:
		return skinLiquid
	default:
		return skinLens
	}
}

// liftedKnobMaterial returns the crystal-clear optical glass material for the
// elongated capsule knob while a Liquid or Lens slider is clicked or dragged.
func liftedKnobMaterial(s skin, base ui.Material, lift, knobH float32) liquid.Material {
	softLens := false
	if bm, ok := base.(liquid.Material); ok {
		softLens = bm.SoftwareLens
	}
	if s == skinLiquid {
		// Liquid skin: smooth soft-bevel glass with gentle chromatic dispersion
		// and subtle Fresnel catch-light.
		lm := liquid.LiftedLens(liquid.Material{
			Style:        liquid.Clear,
			BezelProfile: liquid.BezelSoft,
			Specular:     true,
			Fresnel:      0.55 * lift,
			Dispersion:   0.50 * lift,
			LightAngle:   -135,
			AdaptiveRim:  true,
			SoftwareLens: softLens,
		}, lift)
		lm.Tint = ui.Transparent
		lm.Bezel = max(2, knobH*0.20)
		lm.Refraction = max(1.5, knobH*0.20*lift)
		return lm
	}
	// Lens skin: crisp convex circular-arc magnifying lens with vivid chromatic
	// dispersion and strong diagonal Fresnel rim lighting.
	lm := liquid.LiftedLens(liquid.Material{
		Style:        liquid.Clear,
		BezelProfile: liquid.BezelCircle,
		Magnify:      1 + 0.08*lift,
		Specular:     true,
		Fresnel:      0.80 * lift,
		Dispersion:   0.85 * lift,
		LightAngle:   -135,
		AdaptiveRim:  true,
		SoftwareLens: softLens,
	}, lift)
	lm.Tint = ui.Transparent
	lm.Bezel = max(2, knobH*0.24)
	lm.Refraction = max(2, knobH*0.26*lift)
	return lm
}

// thinned returns c with its alpha scaled by f, for a pane that turns clearer.
func thinned(c ui.Color, f float32) ui.Color {
	return c.Alpha(f)
}

// snapToStep returns v at the nearest step from lo, kept between lo and hi.
func snapToStep(v, lo, hi, step float64) float64 {
	if step <= 0 {
		return v
	}
	v = max(lo, min(hi, v))
	v = lo + math.Round((v-lo)/step)*step
	if v > hi {
		v -= step
	}
	return max(lo, min(hi, v))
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

func formatValue(v float64, fn func(float64) string) string {
	if fn != nil {
		return fn(v)
	}
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
