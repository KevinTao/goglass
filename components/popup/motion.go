package popup

import (
	"math"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/morph"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

// Kind identifies which built-in or custom animation drives popup opening and
// closing across goglass overlay components.
type Kind uint8

const (
	// KindUnset leaves the component on its own default opening animation.
	KindUnset Kind = iota
	// KindLiquid selects LiquidMorph: spring-driven liquid bridge separation.
	KindLiquid
	// KindDrop selects DropMorph: a rounded drop pulled free of the trigger.
	KindDrop
	// KindIOS selects IOSMorph: the trigger itself expands into the panel.
	KindIOS
	// KindCustom selects a caller-provided CustomMotion.
	KindCustom
)

func (k Kind) String() string {
	switch k {
	case KindLiquid:
		return "liquid"
	case KindDrop:
		return "drop"
	case KindIOS:
		return "ios"
	case KindCustom:
		return "custom"
	default:
		return "default"
	}
}

// LiquidMotion exposes all tunable parameters of the LiquidMorph animation.
// Zero values retain the built-in defaults; negative float fields also retain
// defaults when 0 is a valid explicit setting (use ExcludeAnchor pointer for
// bool override).
type LiquidMotion struct {
	OpenDuration  time.Duration // default 550ms
	CloseDuration time.Duration // default 350ms
	Bounce        *float64      // [0, 0.6], default 0.24
	Gap           *float32      // resting separation in DIPs, default 20
	Merge         *float32      // liquid bridge smooth-minimum radius in DIPs, default 56
	Groups        bool          // broad Liquidum "Groups" union
	PinchStart    *float32      // [0, 1], default 0.60
	PinchEnd      *float32      // [0, 1], default 0.95
	LeadPower     float32       // >0.05, default 0.88
	SizeStart     *float32      // [0, 0.8], default 0.10
	Refraction    *float32      // lens refraction in DIPs
	Bezel         float32       // lens bezel depth in DIPs
	Dispersion    *float32      // [0, 0.5], chromatic split
	ExcludeAnchor *bool         // clip overlay away from anchor (default true)
}

func (m LiquidMotion) apply(cfg *config) { LiquidMorphMotion(m).apply(cfg) }

// DropMotion exposes all tunable parameters of the DropMorph animation.
type DropMotion struct {
	OpenDuration  time.Duration // default 560ms
	CloseDuration time.Duration // default 560ms
	Gap           *float32      // resting separation in DIPs, default 20
	Refraction    *float32      // lens refraction in DIPs
	Bezel         float32       // lens bezel depth in DIPs
	Dispersion    *float32      // [0, 0.5], chromatic split
}

func (m DropMotion) apply(cfg *config) { DropMorphMotion(m).apply(cfg) }

// IOSMotion exposes all tunable parameters of the IOSMorph animation.
type IOSMotion struct {
	OpenDuration  time.Duration // default 420ms
	CloseDuration time.Duration // default 560ms
	Bounce        *float64      // [0, 0.6], default 0.12
	Gap           *float32      // shared edge offset in DIPs, default 0
	Contraction   *float32      // [0, 0.8], default 0.366
	Tail          *float32      // [0, 1], default 1
	Blur          *float32      // final backdrop blur in DIPs, default 13
	Curve         ui.Easing     // optional timeline easing curve
	Refraction    *float32      // lens refraction in DIPs
	Bezel         float32       // lens bezel depth in DIPs
	Dispersion    *float32      // [0, 0.5], chromatic split
}

func (m IOSMotion) apply(cfg *config) { IOSMorphMotion(m).apply(cfg) }

// FrameContext passes live frame state to CustomMotion.Frame when running
// inside popup.New or popup.NewAnchor.
type FrameContext struct {
	Context      *ui.Context
	Theme        theme.Theme
	Anchor       Anchor
	Canvas       ui.Element
	Panel        ui.Element
	Progress     float32 // 0 (closed) -> 1 (open)
	Open         bool
	Returning    bool
	ReduceMotion bool
}

// CustomMotion lets callers define their own popup open/close animation.
//   - Frame drives full popup.Popup morphs (panel + canvas + anchor).
//   - Apply transforms any standalone overlay panel (dialog, drawer, popover,
//     dropdown, menu, contextmenu, bubble, command, etc.) for progress in [0, 1].
//   - Transition, if non-nil, is used directly by ui.Animate-based overlays.
type CustomMotion struct {
	OpenDuration  time.Duration // default 280ms
	CloseDuration time.Duration // default 200ms
	Bounce        *float64      // optional spring bounce in [0, 0.6]
	Curve         ui.Easing     // optional easing curve (default ui.EaseOut)
	Gap           *float32      // resting offset in DIPs for popup.Popup
	Frame         func(fc FrameContext) float32
	Apply         func(panel ui.Element, progress float32, open bool)
	Transition    *ui.Transition
}

func (m CustomMotion) apply(cfg *config) { CustomMorphMotion(m).apply(cfg) }

// Motion is a reusable, transferable popup animation specification that works
// both as a popup.Option and as the PopupMotion argument for every overlay
// component in goglass.
type Motion struct {
	Kind   Kind
	Liquid LiquidMotion
	Drop   DropMotion
	IOS    IOSMotion
	Custom CustomMotion
}

// Built-in presets for the three system Liquid Popup animations.
var (
	LiquidPreset = LiquidMorphMotion()
	DropPreset   = DropMorphMotion()
	IOSPreset    = IOSMorphMotion()
)

// LiquidMorphMotion builds a LiquidMorph Motion with optional parameter overrides.
func LiquidMorphMotion(opts ...LiquidMotion) Motion {
	m := Motion{Kind: KindLiquid}
	if len(opts) > 0 {
		m.Liquid = opts[0]
	}
	return m
}

// DropMorphMotion builds a DropMorph Motion with optional parameter overrides.
func DropMorphMotion(opts ...DropMotion) Motion {
	m := Motion{Kind: KindDrop}
	if len(opts) > 0 {
		m.Drop = opts[0]
	}
	return m
}

// IOSMorphMotion builds an IOSMorph Motion with optional parameter overrides.
func IOSMorphMotion(opts ...IOSMotion) Motion {
	m := Motion{Kind: KindIOS}
	if len(opts) > 0 {
		m.IOS = opts[0]
	}
	return m
}

// CustomMorphMotion builds a custom popup Motion.
func CustomMorphMotion(c CustomMotion) Motion {
	return Motion{Kind: KindCustom, Custom: c}
}

// WithMotion applies a Motion specification to popup.New / popup.NewAnchor.
func WithMotion(m Motion) Option { return m }

// Valid reports whether m explicitly selects an animation (Kind != KindUnset).
func (m Motion) Valid() bool { return m.Kind != KindUnset }

// PopupOption returns m as a popup.Option (no-op when unset).
func (m Motion) PopupOption() Option {
	if !m.Valid() {
		return nil
	}
	return m
}

func (m Motion) apply(cfg *config) {
	switch m.Kind {
	case KindLiquid:
		cfg.mode = liquidMode
		l := m.Liquid
		if l.OpenDuration > 0 {
			cfg.openDuration = l.OpenDuration
		}
		if l.CloseDuration > 0 {
			cfg.closeDuration = l.CloseDuration
		}
		if l.Bounce != nil {
			Bounce(*l.Bounce).apply(cfg)
		}
		if l.Gap != nil {
			Gap(*l.Gap).apply(cfg)
		}
		if l.Merge != nil {
			Merge(*l.Merge).apply(cfg)
		}
		if l.Groups {
			cfg.groupBlend = true
		}
		if l.PinchStart != nil {
			PinchStart(*l.PinchStart).apply(cfg)
		}
		if l.PinchEnd != nil {
			PinchEnd(*l.PinchEnd).apply(cfg)
		}
		if l.LeadPower > 0.05 {
			cfg.leadPower = l.LeadPower
		}
		if l.SizeStart != nil {
			SizeStart(*l.SizeStart).apply(cfg)
		}
		if l.Refraction != nil {
			Refraction(*l.Refraction).apply(cfg)
		}
		if l.Bezel > 0 {
			Bezel(l.Bezel).apply(cfg)
		}
		if l.Dispersion != nil {
			Dispersion(*l.Dispersion).apply(cfg)
		}
		if l.ExcludeAnchor != nil {
			cfg.excludeAnchor = *l.ExcludeAnchor
		}

	case KindDrop:
		cfg.mode = dropMode
		d := m.Drop
		if d.OpenDuration > 0 {
			cfg.openDuration = d.OpenDuration
		}
		if d.CloseDuration > 0 {
			cfg.closeDuration = d.CloseDuration
		}
		if d.Gap != nil {
			Gap(*d.Gap).apply(cfg)
		}
		if d.Refraction != nil {
			Refraction(*d.Refraction).apply(cfg)
		}
		if d.Bezel > 0 {
			Bezel(d.Bezel).apply(cfg)
		}
		if d.Dispersion != nil {
			Dispersion(*d.Dispersion).apply(cfg)
		}

	case KindIOS:
		cfg.mode = iosMode
		i := m.IOS
		if i.OpenDuration > 0 {
			cfg.openDuration = i.OpenDuration
		}
		if i.CloseDuration > 0 {
			cfg.closeDuration = i.CloseDuration
		}
		if i.Bounce != nil {
			Bounce(*i.Bounce).apply(cfg)
		}
		if i.Gap != nil {
			Gap(*i.Gap).apply(cfg)
		}
		if i.Contraction != nil {
			MorphContraction(*i.Contraction).apply(cfg)
		}
		if i.Tail != nil {
			MorphTail(*i.Tail).apply(cfg)
		}
		if i.Blur != nil {
			MorphBlur(*i.Blur).apply(cfg)
		}
		if i.Curve != nil {
			MorphCurve(i.Curve).apply(cfg)
		}
		if i.Refraction != nil {
			Refraction(*i.Refraction).apply(cfg)
		}
		if i.Bezel > 0 {
			Bezel(i.Bezel).apply(cfg)
		}
		if i.Dispersion != nil {
			Dispersion(*i.Dispersion).apply(cfg)
		}

	case KindCustom:
		cfg.mode = customMode
		c := m.Custom
		cfg.customMotion = c
		if c.OpenDuration > 0 {
			cfg.openDuration = c.OpenDuration
		}
		if c.CloseDuration > 0 {
			cfg.closeDuration = c.CloseDuration
		}
		if c.Bounce != nil {
			Bounce(*c.Bounce).apply(cfg)
		}
		if c.Gap != nil {
			Gap(*c.Gap).apply(cfg)
		}
	}
}

// OpenDurationOr returns the motion's open duration, or fallback when unset.
func (m Motion) OpenDurationOr(fallback time.Duration) time.Duration {
	switch m.Kind {
	case KindLiquid:
		if m.Liquid.OpenDuration > 0 {
			return m.Liquid.OpenDuration
		}
		return 550 * time.Millisecond
	case KindDrop:
		if m.Drop.OpenDuration > 0 {
			return m.Drop.OpenDuration
		}
		return morph.DropDuration
	case KindIOS:
		if m.IOS.OpenDuration > 0 {
			return m.IOS.OpenDuration
		}
		return morph.OpenDuration
	case KindCustom:
		if m.Custom.OpenDuration > 0 {
			return m.Custom.OpenDuration
		}
		return 280 * time.Millisecond
	default:
		return fallback
	}
}

// CloseDurationOr returns the motion's close duration, or fallback when unset.
func (m Motion) CloseDurationOr(fallback time.Duration) time.Duration {
	switch m.Kind {
	case KindLiquid:
		if m.Liquid.CloseDuration > 0 {
			return m.Liquid.CloseDuration
		}
		return 350 * time.Millisecond
	case KindDrop:
		if m.Drop.CloseDuration > 0 {
			return m.Drop.CloseDuration
		}
		return morph.DropDuration
	case KindIOS:
		if m.IOS.CloseDuration > 0 {
			return m.IOS.CloseDuration
		}
		return morph.CloseDuration
	case KindCustom:
		if m.Custom.CloseDuration > 0 {
			return m.Custom.CloseDuration
		}
		return 200 * time.Millisecond
	default:
		return fallback
	}
}

// Animation returns a mygo ui.Animation matching the motion's spring or easing
// curve, suitable for ui.NewAnimated-based overlays (dropdown, menu, etc.).
func (m Motion) Animation(opening bool) ui.Animation {
	dur := m.OpenDurationOr(300 * time.Millisecond)
	if !opening {
		dur = m.CloseDurationOr(200 * time.Millisecond)
	}
	switch m.Kind {
	case KindLiquid:
		b := 0.24
		if m.Liquid.Bounce != nil {
			b = *m.Liquid.Bounce
		}
		if !opening {
			return ui.Animation{Duration: dur, Ease: ui.EaseOut}
		}
		return ui.Animation{Spring: ui.SpringOptions{Duration: dur, Bounce: b}}
	case KindDrop:
		if !opening {
			return ui.Animation{Duration: dur, Ease: ui.EaseOut}
		}
		return ui.Animation{Spring: ui.SpringOptions{Duration: dur, Bounce: 0.30}}
	case KindIOS:
		if m.IOS.Curve != nil {
			return ui.Animation{Duration: dur, Ease: m.IOS.Curve}
		}
		b := 0.12
		if m.IOS.Bounce != nil {
			b = *m.IOS.Bounce
		}
		if !opening {
			return ui.Animation{Duration: dur, Ease: ui.EaseOut}
		}
		return ui.Animation{Spring: ui.SpringOptions{Duration: dur, Bounce: b}}
	case KindCustom:
		if m.Custom.Curve != nil {
			return ui.Animation{Duration: dur, Ease: m.Custom.Curve}
		}
		if m.Custom.Bounce != nil && opening {
			return ui.Animation{Spring: ui.SpringOptions{Duration: dur, Bounce: *m.Custom.Bounce}}
		}
		return ui.Animation{Duration: dur, Ease: ui.EaseOut}
	default:
		return motion.Pop
	}
}

// ApplyPanel applies the motion's visual transform to a standalone overlay panel
// for normalized progress p in [0, 1]. Used by components that animate a
// single panel (dropdown, menu, contextmenu, popover, dialog, drawer, etc.).
func (m Motion) ApplyPanel(panel ui.Element, p float32, open bool) {
	p = motion.Clamp01(p)
	if m.Kind == KindCustom && m.Custom.Apply != nil {
		m.Custom.Apply(panel, p, open)
		return
	}
	switch m.Kind {
	case KindLiquid:
		// Liquid bridge feel: elastic vertical emergence with subtle stretch.
		sx := float32(0.88) + 0.12*p
		sy := float32(0.82) + 0.18*p
		ty := (1 - p) * -10
		panel.Style(sty.Opacity(min(1, p*1.25)), sty.ScaleX(sx), sty.ScaleY(sy), sty.Translate(0, ty))
	case KindDrop:
		// Drop pull feel: emerges from a compact rounded droplet and settles smoothly.
		s := float32(0.76) + 0.24*p
		ty := (1 - p) * -14
		panel.Style(sty.Opacity(min(1, p*1.35)), sty.ScaleX(s), sty.ScaleY(s), sty.Translate(0, ty))
	case KindIOS:
		// iOS morph feel: crisp expansion with subtle cross-axis contraction & blur dissolve.
		c := float32(0.18)
		if m.IOS.Contraction != nil {
			c = *m.IOS.Contraction * 0.5
		}
		pinch := float32(math.Sin(float64(p)*math.Pi)) * c
		sx := (float32(0.86) + 0.14*p) * (1 - pinch)
		sy := float32(0.86) + 0.14*p
		panel.Style(sty.Opacity(p), sty.ScaleX(sx), sty.ScaleY(sy), sty.Translate(0, (1-p)*-4))
	default:
		s := float32(0.92) + 0.08*p
		panel.Style(sty.Opacity(p), sty.ScaleX(s), sty.ScaleY(s), sty.Translate(0, (1-p)*-6))
	}
}

// Transition builds a *ui.Transition for ui.Animate-based overlay components
// (popover, dialog, drawer, command, bubble). If m.Custom.Transition is set,
// it is returned directly; otherwise Animation / ExitDuration / ExitEase are
// synthesized from m's kind, durations, springs, and curves.
func (m Motion) Transition() *ui.Transition {
	if !m.Valid() {
		return nil
	}
	if m.Kind == KindCustom && m.Custom.Transition != nil {
		return m.Custom.Transition
	}
	openAnim := m.Animation(true)
	closeAnim := m.Animation(false)
	exitEase := closeAnim.Ease
	if exitEase == nil {
		exitEase = ui.EaseOut
	}
	return &ui.Transition{
		Animation:    openAnim,
		Pose:         true,
		Opacity:      true,
		Flip:         true,
		ExitDuration: m.CloseDurationOr(180 * time.Millisecond),
		ExitEase:     exitEase,
	}
}

// ApplyOverlay configures panel's enter/exit opening animation according to m.
// defaultOffset is the directional entry offset (such as sty.Y(-5)) used when
// m does not define its own offset. It is a no-op when !m.Valid().
func (m Motion) ApplyOverlay(panel ui.Element, defaultOffset sty.Attr) {
	if !m.Valid() {
		return
	}
	if m.Kind == KindCustom && m.Custom.Apply != nil {
		enter := ui.NewAnimated(0, m.Animation(true))
		enter.Set(1)
		ui.Effect(func() {
			m.Custom.Apply(panel, enter.Get(), true)
		})
		return
	}
	tr := m.Transition()
	switch m.Kind {
	case KindLiquid:
		panel.Style(
			sty.Enter(defaultOffset, sty.Scale(0.86), sty.Opacity(0)),
			sty.Exit(defaultOffset, sty.Scale(0.90), sty.Opacity(0)),
			ui.Animate(tr),
		)
	case KindDrop:
		panel.Style(
			sty.Enter(defaultOffset, sty.Scale(0.76), sty.Opacity(0)),
			sty.Exit(defaultOffset, sty.Scale(0.82), sty.Opacity(0)),
			ui.Animate(tr),
		)
	case KindIOS:
		panel.Style(
			sty.Enter(sty.Scale(0.88), sty.Opacity(0)),
			sty.Exit(sty.Scale(0.92), sty.Opacity(0)),
			ui.Animate(tr),
		)
	default:
		panel.Style(
			sty.Enter(defaultOffset, sty.Scale(0.92), sty.Opacity(0)),
			sty.Exit(defaultOffset, sty.Scale(0.95), sty.Opacity(0)),
			ui.Animate(tr),
		)
	}
}

func applyCustom(c *ui.Context, t theme.Theme, anchor Anchor, canvas, panel ui.Element, cfg config, clock *morph.Transition, open bool) float32 {
	p := clock.Progress()
	if cfg.customMotion.Curve != nil {
		p = cfg.customMotion.Curve(p)
	}
	reduceMotion := c.Preferences().ReduceMotion
	if cfg.customMotion.Frame != nil {
		return cfg.customMotion.Frame(FrameContext{
			Context:      c,
			Theme:        t,
			Anchor:       anchor,
			Canvas:       canvas,
			Panel:        panel,
			Progress:     p,
			Open:         open,
			Returning:    clock.Returning,
			ReduceMotion: reduceMotion,
		})
	}
	canvas.Draw(nil)
	lens := liquid.Material{Style: liquid.Regular, Refraction: 44, Bezel: 20, Specular: true, Tint: cfg.tint}
	if cfg.skin == skinCustom {
		lens = cfg.customMat
	}
	surface := morph.NewDropSurface(c, t, cfg.skin, applyOptics(lens, cfg))
	surface.Control(c, panel, panel, cfg.radius)
	panel.Style(sty.Shadow(sty.BoxShadow{X: 0, Y: 6, Blur: 18, Spread: -4, Color: t.Lift}))
	ready := open && p >= 0.95
	panel.IgnoreInput(!ready).AccessHidden(!ready)
	if reduceMotion {
		panel.Style(sty.Opacity(p), sty.ScaleX(1), sty.ScaleY(1), sty.Translate(0, 0))
		return 0
	}
	if cfg.customMotion.Apply != nil {
		cfg.customMotion.Apply(panel, p, open)
	} else {
		s := float32(0.92) + 0.08*p
		panel.Style(sty.Opacity(p), sty.ScaleX(s), sty.ScaleY(s), sty.Translate(0, (1-p)*-6))
	}
	return 0
}
