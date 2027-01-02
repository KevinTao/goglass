package icon

import (
	"math"
	"sync"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/sfsymbol"
)

// Effect selects a unified icon animation effect supported across SVG,
// SF Symbol, and PulsoIcon sources.
type Effect uint8

const (
	EffectNone Effect = iota
	// EffectAuto uses the icon source's native motion: PulsoIcon plays its
	// built-in per-icon micro-animation, while SF Symbol and SVG play Bounce.
	EffectAuto
	// EffectBounce plays a springy scale bounce.
	EffectBounce
	// EffectPulse gently fades opacity in and out.
	EffectPulse
	// EffectBreathe softly scales and fades in a calm breathing rhythm.
	EffectBreathe
	// EffectWiggle plays a damped rotational wiggle (ideal for bells/alerts).
	EffectWiggle
	// EffectRotate smoothly rotates clockwise (continuous spinner or 360° turn).
	EffectRotate
	// EffectVariableColor drives Apple's native multi-layer sweep on SF Symbols
	// (falls back to Pulse on SVG and native motion on PulsoIcon).
	EffectVariableColor
)

func (e Effect) String() string {
	switch e {
	case EffectAuto:
		return "auto"
	case EffectBounce:
		return "bounce"
	case EffectPulse:
		return "pulse"
	case EffectBreathe:
		return "breathe"
	case EffectWiggle:
		return "wiggle"
	case EffectRotate:
		return "rotate"
	case EffectVariableColor:
		return "variable-color"
	default:
		return "none"
	}
}

func (e Effect) toSFEffect() sfsymbol.Effect {
	switch e {
	case EffectAuto, EffectBounce:
		return sfsymbol.EffectBounce
	case EffectPulse:
		return sfsymbol.EffectPulse
	case EffectBreathe:
		return sfsymbol.EffectBreathe
	case EffectWiggle:
		return sfsymbol.EffectWiggle
	case EffectRotate:
		return sfsymbol.EffectRotate
	case EffectVariableColor:
		return sfsymbol.EffectVariableColor
	default:
		return sfsymbol.EffectNone
	}
}

// Controller imperatively controls one or more mounted icons (SVG, SF Symbol,
// or PulsoIcon) with Play (one-shot), Start (continuous), Stop, and Toggle.
// A Controller is safe to share across multiple icons.
type Controller struct {
	mu      sync.Mutex
	active  *ui.Signal[bool]
	trigger *ui.Signal[int]
	handle  *pulsoicon.Handle
}

// NewController creates a Controller ready to pass to WithController.
func NewController() *Controller {
	return &Controller{
		active:  ui.NewSignal(false),
		trigger: ui.NewSignal(0),
		handle:  pulsoicon.NewHandle(),
	}
}

// Play triggers a one-shot animation cycle on all bound icons.
func (c *Controller) Play() {
	if c == nil {
		return
	}
	c.mu.Lock()
	next := c.trigger.Peek() + 1
	c.mu.Unlock()
	c.trigger.Set(next)
	c.handle.StartAnimation()
}

// Start begins continuous animation playback on all bound icons until Stop is called.
func (c *Controller) Start() {
	if c == nil {
		return
	}
	c.active.Set(true)
	c.handle.StartAnimation()
}

// Stop halts continuous playback and eases bound icons back to rest.
func (c *Controller) Stop() {
	if c == nil {
		return
	}
	c.active.Set(false)
	c.handle.StopAnimation()
}

// Toggle switches continuous playback between Start and Stop.
func (c *Controller) Toggle() {
	if c == nil {
		return
	}
	if c.active.Peek() {
		c.Stop()
	} else {
		c.Start()
	}
}

// Playing reports whether continuous playback is currently active (reactive).
func (c *Controller) Playing() bool {
	if c == nil {
		return false
	}
	return c.active.Get()
}

// applyTransformEffect attaches a lightweight GPU transform animation (scale,
// rotate, opacity) to el for SVG icons (and for PulsoIcons when a geometric
// effect such as EffectRotate or EffectBreathe is explicitly requested).
func applyTransformEffect(
	el ui.Element,
	effect Effect,
	active func() bool,
	trigger func() int,
	allowed func() bool,
) {
	if effect == EffectNone {
		return
	}
	if effect == EffectAuto {
		effect = EffectBounce
	}
	if effect == EffectVariableColor {
		effect = EffectPulse
	}

	c := ui.Current()
	scaleSig := ui.NewSignal(float32(1))
	angleSig := ui.NewSignal(float32(0))
	alphaSig := ui.NewSignal(float32(1))

	var loop *ui.FrameLoop
	var contStart time.Time
	var trigStart time.Time
	var trigRunning bool

	reset := func() {
		contStart = time.Time{}
		trigStart = time.Time{}
		trigRunning = false
		if scaleSig.Peek() != 1 {
			scaleSig.Set(1)
		}
		if angleSig.Peek() != 0 {
			angleSig.Set(0)
		}
		if alphaSig.Peek() != 1 {
			alphaSig.Set(1)
		}
	}

	loop = ui.OnFrame(func(f ui.Frame) bool {
		if ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) || !ui.Untrack(allowed) {
			reset()
			return false
		}
		cont := active != nil && ui.Untrack(active)
		if !cont && !trigRunning {
			reset()
			return false
		}

		var scale, angle, alpha float32 = 1, 0, 1
		keepRunning := false

		if trigRunning {
			if trigStart.IsZero() {
				trigStart = f.Now
			}
			t := f.Now.Sub(trigStart).Seconds()
			s, a, op, done := evalTransform(effect, t, true)
			scale, angle, alpha = s, a, op
			if done {
				trigRunning = false
				trigStart = time.Time{}
			} else {
				keepRunning = true
			}
		}
		if !keepRunning && cont {
			if contStart.IsZero() {
				contStart = f.Now
			}
			t := f.Now.Sub(contStart).Seconds()
			scale, angle, alpha, _ = evalTransform(effect, t, false)
			keepRunning = true
		} else if !cont && !keepRunning {
			contStart = time.Time{}
		}

		if scaleSig.Peek() != scale {
			scaleSig.Set(scale)
		}
		if angleSig.Peek() != angle {
			angleSig.Set(angle)
		}
		if alphaSig.Peek() != alpha {
			alphaSig.Set(alpha)
		}
		return keepRunning
	})

	if active != nil {
		ui.Watch(func() bool {
			return !c.Preferences().ReduceMotion && allowed() && active()
		}, func(on, _ bool) {
			if on && loop != nil {
				loop.Start()
			}
		})
		if ui.Untrack(func() bool { return !c.Preferences().ReduceMotion && allowed() && active() }) {
			loop.Start()
		}
	}

	if trigger != nil {
		init := false
		var last int
		ui.Watch(trigger, func(v, _ int) {
			if !init {
				init = true
				last = v
				return
			}
			if v != last {
				last = v
				if ui.Untrack(func() bool { return !c.Preferences().ReduceMotion && allowed() }) {
					trigStart = time.Time{}
					trigRunning = true
					if loop != nil {
						loop.Start()
					}
				}
			}
		})
	}

	el.Style(
		sty.Scale(scaleSig.Get),
		sty.Rotate(angleSig.Get),
		sty.Opacity(alphaSig.Get),
	)
}

func evalTransform(effect Effect, sec float64, discrete bool) (scale, angleDeg, alpha float32, done bool) {
	scale, angleDeg, alpha = 1, 0, 1
	switch effect {
	case EffectBounce:
		const dur = 0.55
		if discrete {
			if sec >= dur {
				return 1, 0, 1, true
			}
			p := sec / dur
			scale = float32(1 + 0.24*math.Sin(p*math.Pi)*math.Exp(-2.2*p)*math.Cos(p*2.5*math.Pi))
			return scale, 0, 1, false
		}
		p := math.Mod(sec, 1.2)
		if p < dur {
			u := p / dur
			scale = float32(1 + 0.20*math.Sin(u*math.Pi)*math.Exp(-2.0*u))
		}
		return scale, 0, 1, false

	case EffectPulse:
		const dur = 0.9
		if discrete && sec >= dur {
			return 1, 0, 1, true
		}
		wave := 0.5 - 0.5*math.Cos(sec*2*math.Pi/dur)
		alpha = float32(1 - 0.52*wave)
		return 1, 0, alpha, false

	case EffectBreathe:
		const dur = 1.8
		if discrete && sec >= dur {
			return 1, 0, 1, true
		}
		wave := 0.5 - 0.5*math.Cos(sec*2*math.Pi/dur)
		scale = float32(0.92 + 0.16*wave)
		alpha = float32(0.72 + 0.28*wave)
		return scale, 0, alpha, false

	case EffectWiggle:
		const dur = 0.65
		if discrete {
			if sec >= dur {
				return 1, 0, 1, true
			}
			p := sec / dur
			angleDeg = float32(18 * math.Sin(p*4*math.Pi) * math.Exp(-3.2*p))
			return 1, angleDeg, 1, false
		}
		p := math.Mod(sec, 1.1)
		if p < dur {
			u := p / dur
			angleDeg = float32(16 * math.Sin(u*4*math.Pi) * math.Exp(-3.0*u))
		}
		return 1, angleDeg, 1, false

	case EffectRotate:
		const dur = 1.0
		if discrete {
			if sec >= dur {
				return 1, 0, 1, true
			}
			// Smooth cubic ease-in-out for a 360° one-shot spin.
			u := sec / dur
			eased := u * u * (3 - 2*u)
			return 1, float32(360 * eased), 1, false
		}
		return 1, float32(math.Mod(sec/dur, 1.0) * 360), 1, false
	}
	return 1, 0, 1, true
}
