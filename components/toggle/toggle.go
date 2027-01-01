// Package toggle draws Solid Glass's switch — a pill track of glass with a
// sliding glass knob — for mygo's native UI.
//
// Go keeps switch for itself, so the package is named for the control it
// draws:
//
//	wifi := ui.NewSignal(true)
//	toggle.New(wifi, toggle.Label("Wi-Fi"))
//
// Solid is the default. Liquid and Lens use a flat white knob at rest
// and reveal the glass knob while pressed or in flight. Highlight(Glass)
// keeps the glass visible at rest. LiquidWith supplies custom materials.
//
// Clicking, Space/Enter, or dragging the knob past the midpoint toggles on.
// While held, the knob blooms a little past the track, turns clearer so the
// track shows through the lens, and stretches along its motion; let go, it
// settles into place with a spring. Reduce Motion leaves the bloom and stretch
// out. Behaviour and assistive technology's switch role come from
// ui.SwitchBase.
package toggle

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/internal/glow"
	"github.com/kevintao/goglass/internal/lifted"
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

// Liquid draws the track and raised knob with mygo's glass plugin. Supports
// reactive ui.BoolValue.
func Liquid[V ui.BoolValue](liquid V) Option {
	read := values.Bool(liquid)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLiquid, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// Lens draws the track and raised knob with Liquid Glass. Supports
// reactive ui.BoolValue.
func Lens[V ui.BoolValue](lens V) Option {
	read := values.Bool(lens)
	return optionFunc(func(cfg *config) {
		cfg.skinFunc = values.BoolSkin(read, theme.SkinLens, theme.SkinSolid)
		cfg.skin = ui.Untrack(cfg.resolveSkin)
	})
}

// HighlightMode is shared with the other selection controls.
type HighlightMode = theme.HighlightMode

const (
	// Flat draws the knob with a fill, positioning outline and contact shadow.
	Flat = theme.HighlightFlat
	// Glass draws the resting knob with a glass material.
	Glass = theme.HighlightGlass
)

// Highlight sets the resting knob independently of the track. Liquid and
// Lens default to Flat. Omit it to keep the Solid or LiquidWith treatment.
// A shared signal can change the mode during a gesture.
//
//	toggle.Highlight(toggle.Glass)
func Highlight[V theme.HighlightValue](mode V) Option {
	read := values.Highlight(mode)
	return optionFunc(func(cfg *config) { cfg.highlight = read })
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

// Feedback configures the switch's hover and decorative accent intensity from
// a feedback.Source. Reducing Accent attenuates decorative bloom and stretch
// without changing flick velocity thresholds, drag commit, or checked state.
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
	label          func() string
	tint           sty.Color
	disabled       func() bool
	skin           skin
	skinFunc       func() theme.Skin
	highlight      func() theme.HighlightMode
	face           Face
	feedbackSource feedback.Source
	onChange       func(bool)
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

var (
	slideSpring    = ui.Animation{Spring: ui.SpringOptions{Duration: 415 * time.Millisecond, Bounce: 0.30}}
	bloomExpand    = ui.Animation{Spring: ui.SpringOptions{Duration: 393 * time.Millisecond, Bounce: 0.40}}
	bloomRelease   = ui.Animation{Spring: ui.SpringOptions{Duration: 393 * time.Millisecond, Bounce: 0.40}}
	hoverPosSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 140 * time.Millisecond}}
	hoverSwellIn   = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.42}}
	hoverSwellOut  = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.26}}
	switchDeform   = motion.DeformSpec{StretchMax: 0.06, StretchFactor: 0.00020}
)

type samplePoint struct{ x, ms float64 }

// flickTrail records recent pointer samples (4ms bucketed) to detect quick
// directional flicks on release while letting slow drags decide by midpoint.
type flickTrail struct {
	pts [24]samplePoint
	n   int
}

func (t *flickTrail) add(x, ms float64) {
	if ms <= 0 || (t.n > 0 && ms < t.pts[t.n-1].ms) {
		t.n = 0
		return
	}
	p := samplePoint{x, ms}
	if t.n > 0 && math.Floor(ms/4) == math.Floor(t.pts[t.n-1].ms/4) {
		t.pts[t.n-1] = p
		return
	}
	if t.n == len(t.pts) {
		copy(t.pts[:], t.pts[1:])
		t.n--
	}
	t.pts[t.n] = p
	t.n++
}

func (t *flickTrail) choose(fraction float64, rtl bool) bool {
	if t.n < 2 {
		return fraction >= 0.5
	}
	end := t.pts[t.n-1]
	for _, start := range t.pts[:t.n-1] {
		dt := end.ms - start.ms
		if dt > 80 || dt < 16 {
			continue
		}
		v := (end.x - start.x) * 1000 / dt
		if rtl {
			v = -v
		}
		if math.Abs(v) >= 110 {
			return v > 0
		}
		break
	}
	return fraction >= 0.5
}

func trackWeight(screenPos float32, rtl bool) float32 {
	f := min(float32(1), max(float32(0), screenPos))
	if rtl {
		return 1 - f
	}
	return f
}

type state struct {
	highlight theme.HighlightMode
	pos       float32
	onMix     float32
	held      bool

	startX float32

	bloom     float32
	stretch   float32
	opaque    float32
	glow      glow.Sample
	hoverWash float32
	hoverPeak float32
	hoverX    float32
	hoverY    float32
	hoverS    float32
	focus     float32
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

	readTheme := cfg.policy.Track(c, face.InlineSurface, cfg.skin == skinCustom)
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
	inFlight := ui.NewSignal(false)
	var cancelBloom func()
	var cancelFlight func()
	clearBloomTimer := func() {
		if cancelBloom != nil {
			cancelBloom()
			cancelBloom = nil
		}
	}
	clearFlightTimer := func() {
		if cancelFlight != nil {
			cancelFlight()
			cancelFlight = nil
		}
	}
	stopFlight := func() {
		clearFlightTimer()
		if inFlight.Peek() {
			inFlight.Set(false)
		}
	}
	el.OnPress(func(down bool) {
		held.Set(down)
		clearBloomTimer()
		if down {
			stopFlight()
			cancelBloom = c.After(motion.BloomDelay, func() {
				if held.Peek() {
					expanded.Set(true)
				}
			})
		} else if !inFlight.Peek() {
			expanded.Set(false)
		}
	})
	ui.OnCleanup(func() {
		clearBloomTimer()
		clearFlightTimer()
	})
	bloom := ui.NewAnimated(0, bloomExpand)
	ui.Watch(func() bool { return expanded.Get() || inFlight.Get() }, func(open, _ bool) {
		if open {
			bloom.Animate(1, bloomExpand)
		} else {
			if bloom.Velocity() > 0 {
				bloom.Stop()
			}
			bloom.Animate(0, bloomRelease)
		}
	})
	glowAt := glow.TrackSample(el)
	hoverOver := ui.NewSignal(false)
	hoverAmt := ui.NewAnimated(0, ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true})
	hoverX := ui.NewAnimated(0, hoverPosSpring)
	hoverY := ui.NewAnimated(0, hoverPosSpring)
	hoverScale := ui.NewAnimated(1, hoverSwellIn)
	located := false
	resolvedFeedback := ui.NewMemo(func() feedback.Result {
		return feedback.Resolve(feedback.Read(sw.cfg.feedbackSource), feedback.Strong, feedback.Strong, !sw.cfg.isDisabled(), c.Preferences())
	})
	lastRes := resolvedFeedback.Peek()
	el.OnHover(hoverOver.Set)
	ready := motion.HoverReady(c, func() bool {
		res := resolvedFeedback.Get()
		return hoverOver.Get() && !held.Get() && !inFlight.Get() && res.Hover == feedback.Strong && !res.Static
	})
	el.OnPointerMove(func(x, y float32) {
		if !located {
			hoverX.Jump(x)
			hoverY.Jump(y)
			located = true
		} else {
			hoverX.Animate(x, hoverPosSpring)
			hoverY.Animate(y, hoverPosSpring)
		}
		el.Repaint()
	})
	fade := ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	opaque := ui.AnimateTo(func() float32 { return boolFloat(!expanded.Get() && !inFlight.Get()) }, fade)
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
	startFlight := func(next bool) {
		if c.Preferences().ReduceMotion || el.FocusVisible() {
			return
		}
		want := boolFloat(next)
		if rtl.Peek() {
			want = 1 - want
		}
		if abs(pos.Peek()-want) > 0.08 {
			clearBloomTimer()
			clearFlightTimer()
			inFlight.Set(true)
			cancelFlight = c.After(240*time.Millisecond, func() {
				inFlight.Set(false)
				if !held.Peek() {
					expanded.Set(false)
				}
			})
		} else if !held.Peek() {
			expanded.Set(false)
		}
	}
	commit := func(next bool) {
		if sw.on.Peek() != next {
			sw.on.Set(next)
			el.SetChanged()
		}
	}
	// A drag commits its last position (or flick direction) on release, even
	// beyond the track. The ensuing click must not toggle the value a second time.
	var dragged bool
	var startFrac float32
	var trail flickTrail

	el.OnPointer(func(e ui.PointerEvent) {
		if e.Button != 0 {
			return
		}
		switch e.Kind {
		case ui.PointerPress:
			s.startX = e.X
			// Catch the displayed thumb, even in the middle of a reversal.
			startFrac = trackWeight(pos.Peek(), rtl.Peek())
			pos.Stop()
			drag.Set(startFrac)
			dragged = false

			trail = flickTrail{}
			trail.add(float64(e.Window.X), e.Time)
		case ui.PointerMove:
			trail.add(float64(e.Window.X), e.Time)
			if !dragged && abs(e.X-s.startX) <= dragThreshold {
				return
			}
			if !dragged {
				dragged = true
				clearBloomTimer()
				expanded.Set(true)
			}
			delta := (e.X - s.startX) / travel
			if rtl.Get() {
				delta = -delta
			}
			drag.Set(clamp(startFrac+delta, 0, 1))
		case ui.PointerRelease:
			if dragged {
				trail.add(float64(e.Window.X), e.Time)
				delta := (e.X - s.startX) / travel
				if rtl.Peek() {
					delta = -delta
				}
				finalFrac := clamp(startFrac+delta, 0, 1)
				next := trail.choose(float64(finalFrac), rtl.Peek())
				commit(next)

				drag.Set(-1)
				startFlight(next)
				ui.AfterFrame(func() { dragged = false })
				return
			}
			drag.Set(-1)
		case ui.PointerCancel:
			trail = flickTrail{}
			stopFlight()
			expanded.Set(false)
			drag.Set(-1)
			ui.AfterFrame(func() { dragged = false })
		}
	}).OnClick(func() {
		if !dragged {
			next := !sw.on.Peek()
			commit(next)
			startFlight(next)
		}

	})
	// The pointer owns placement during a drag. Keep the filtered velocity
	// for stretch, then launch the settling spring from the displayed point.
	type thumbTarget struct {
		x        float32
		dragging bool
	}
	ui.Watch(func() thumbTarget {
		return thumbTarget{target(), drag.Get() >= 0}
	}, func(next, prev thumbTarget) {
		if next.dragging {
			pos.Animate(next.x, motion.Track)
			return
		}
		anim := slideSpring
		if prev.dragging {
			velocity := pos.Velocity()
			pos.Jump(prev.x)
			pos.Stop()
			if velocity*(next.x-prev.x) > 0 {
				anim.Spring.Velocity = velocity
			}
		}
		pos.Animate(next.x, anim)
	})
	display := func() float32 {
		if drag.Get() >= 0 {
			return target()
		}
		return pos.Get()
	}
	var trackMat, knobMat ui.Material
	ui.Effect(func() {
		t := readTheme()
		w := trackWeight(display(), rtl.Get())
		trackMat, knobMat = materials(t, sw.cfg, m, tintFor(t), w)
		el.Repaint()
	})
	// Animate advances the current value even for an unchanged target.
	// Keep its writes in the untracked half of the watch so a live clock
	// cannot wake the hover driver again within the same flush.
	type hoverInput struct {
		res          feedback.Result
		over         bool
		ready        bool
		reduceMotion bool
	}
	ui.Watch(func() hoverInput {
		res := resolvedFeedback.Get()
		over := hoverOver.Get()
		return hoverInput{
			res:          res,
			over:         over,
			ready:        ready(),
			reduceMotion: c.Preferences().ReduceMotion,
		}
	}, func(in, _ hoverInput) {
		if in.over {
			lastRes = in.res
		}
		switch {
		case in.res.Hover == feedback.None || in.reduceMotion:
			hoverAmt.Jump(0)
		case lastRes.Static:
			hoverAmt.Jump(motion.Bool(in.over))
		default:
			hoverAmt.Animate(motion.Bool(in.over), lastRes.Fade(in.over, false))
		}

		switch {
		case in.ready:
			hoverScale.Animate(1.07, hoverSwellIn)
		case in.res.Static:
			hoverScale.Jump(1)
		default:
			hoverScale.Animate(1, hoverSwellOut)
		}
	})
	flexStretch := ui.NewAnimated(0, motion.Jelly)
	// Only the watch apply callback can end a flight and write signals.
	type flightSample struct {
		pos, velocity, gain float32
		rtl                 bool
	}
	ui.Watch(func() flightSample {
		return flightSample{pos.Get(), pos.Velocity(), resolvedFeedback.Get().Gain, rtl.Get()}
	}, func(sample, _ flightSample) {
		p, isRTL := sample.pos, sample.rtl
		if inFlight.Peek() && !held.Peek() {
			want := boolFloat(sw.on.Peek())
			if isRTL {
				want = 1 - want
			}
			if abs(p-want) <= 0.08 {
				stopFlight()
				expanded.Set(false)
			}
		}
		if sample.gain == 0 {
			stopFlight()
			if flexStretch.Peek() != 0 || flexStretch.Target() != 0 {
				flexStretch.Jump(0)
			}
			return
		}
		rawStretch, _ := motion.VelocityDeform(sample.velocity*travel, switchDeform)
		if rawStretch != flexStretch.Target() {
			flexStretch.Animate(rawStretch, motion.Jelly)
		}
	})
	// Sample the animations for paint without changing their targets.
	ui.Effect(func() {
		readTheme()
		p := display()
		s.pos = p
		s.opaque = opaque.Get()
		s.onMix = trackWeight(p, rtl.Get())
		if sw.cfg.highlight != nil {
			s.highlight = sw.cfg.highlight()
		}
		isHeld := held.Get()
		over := hoverOver.Get()
		s.held, s.bloom, s.focus = isHeld, bloom.Get(), focus.Get()
		res := resolvedFeedback.Get()
		h := hoverAmt.Get()
		if h <= 0.004 && !over {
			located = false
		}
		pt := lastRes.Paint(h, located)
		if over {
			pt = res.Paint(h, located)
		}
		s.hoverWash = pt.Fill
		s.hoverPeak = pt.Peak
		s.hoverX, s.hoverY = hoverX.Get(), hoverY.Get()
		s.hoverS = hoverScale.Get()
		if c.Preferences().ReduceMotion || res.Gain == 0 {
			s.opaque = 1
			s.bloom, s.stretch = 0, 0
		} else {
			s.bloom *= res.Gain
			s.stretch = flexStretch.Get() * res.Gain
		}
		el.Repaint()
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		s.glow = glowAt()
		s.glow.Strength *= resolvedFeedback.Peek().Gain
		sw.draw(p, r, t, m, s, tintFor(t), trackMat, knobMat)
	})
}

func materials(t theme.Theme, cfg config, m metrics, tint sty.Color, weight float32) (track, knob ui.Material) {
	w := clamp(weight, 0, 1)
	trackTint := t.Muted.MixOklab(tint, w)
	switch cfg.resolveSkin() {
	case skinLiquid:
		return face.Liquid{Style: glass.Clear, Tint: trackTint},
			face.Liquid{Style: glass.Clear}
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
			return cfg.face(t, w >= 0.5)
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
		if s.hoverWash > 0.004 {
			edge = edge.MixOklab(t.Foreground, 0.25*s.hoverWash)
		}
		topLine := t.WellShade.MixOklab(t.PrimaryRim, clamp(s.onMix, 0, 1))
		botLine := t.WellRim.MixOklab(t.PrimaryUnder, clamp(s.onMix, 0, 1))
		face.Control(p, r, radius, t.Hairline, fill, edge, []face.Line{
			{Y: t.Hairline, C: topLine},
			{Y: -t.Hairline, C: botLine},
		}, t)
	}

	if light := glow.MergeHoverLight(s.hoverX, s.hoverY, s.hoverPeak, s.glow); light.Strength > 0.004 {
		light.X += r.X
		light.Y += r.Y
		glow.DrawSample(p, r, radii, light, t.Dark)
	}

	// The knob: slides across the track, blooms under press, swells slightly on
	// 50ms hover dwell, stretches with velocity, and clears while held.
	travel := max(r.W-2*m.inset-m.knobW, 0)
	centerX := r.X + m.inset + m.knobW/2 + travel*clamp(s.pos, 0, 1)
	centerY := r.Y + r.H/2
	sk := ui.Untrack(sw.cfg.resolveSkin)
	mode, lift := face.KnobHighlight(p, s.highlight, sk == skinLiquid || sk == skinLens, lifted.LensSeed(knobMat), s.opaque)
	// The opaque thumb stays inside the track. As the lens takes over,
	// expand past the track without changing the thumb's centre or travel.
	growY := 2 * (bloomGrow + (.32*m.height-bloomGrow)*lift) * s.bloom
	growX := growY + .28*m.height*lift*s.bloom
	hs := s.hoverS
	if hs <= 0 {
		hs = 1
	}
	hoverFactor := 1 + (hs-1)*(1-clamp(s.bloom, 0, 1))
	stretch := max(float32(0.5), 1+s.stretch)
	kw := (m.knobW*hoverFactor + growX) * stretch
	kh := (m.knobH*hoverFactor + growY) / max(float32(0.5), 1+0.55*s.stretch)
	knobBox := ui.Rect{
		X: centerX - kw/2,
		Y: centerY - kh/2,
		W: kw,
		H: kh,
	}
	knobRadius := min(kw, kh) / 2
	knobRadii := [4]float32{knobRadius, knobRadius, knobRadius, knobRadius}

	if lift < 1 {
		p.Shadow(knobBox, knobRadius, 0, 1, 2, 0, t.Contact.Alpha(1-lift))
	}
	white := sty.RGB(255, 255, 255)
	if mode == Flat {
		// The track carries the state color. Keep the thumb neutral at rest and
		// lift into a clear refractive Lens during mouse press or drag.
		face.FlatKnob(p, knobBox, knobRadius, white, 1-lift)
	} else if rest := 1 - lift; rest > 0.01 {
		p.Fill(knobBox, white.Alpha((.98-.92*lift)*rest), knobRadius)
		switch {
		case knobMat != nil:
			lifted.PaintBase(p, knobMat, knobBox, knobRadii, lift)
		case mode == Glass:
			lifted.PaintBase(p, face.Liquid{Style: glass.Clear}, knobBox, knobRadii, lift)
		default:
			face.Control(p, knobBox, knobRadius, t.Hairline, t.Control.Alpha(rest),
				t.Edge.Alpha(rest), []face.Line{{Y: t.Hairline, C: t.ControlRim.Alpha(rest)}}, t)
		}
	}
	lifted.PaintThinLens(p, knobBox, knobRadii, knobMat, lift, lifted.ShadowFor(p, t.Shade))

	if s.focus <= 0.01 {
		return
	}
	off, width := float32(1), float32(2)
	ring := ui.Rect{
		X: r.X - off - width, Y: r.Y - off - width,
		W: r.W + 2*(off+width), H: r.H + 2*(off+width),
	}
	solid := sk == skinSolid || (sk == skinCustom && trackMat == nil && knobMat == nil)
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
