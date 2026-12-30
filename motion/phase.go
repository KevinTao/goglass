package motion

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

const defaultPhaseDuration = 220 * time.Millisecond

// PhaseOption configures a PhaseAnimator created by Phases.
type PhaseOption[P comparable] interface{ applyPhase(*phaseConfig[P]) }

type phaseOptionFunc[P comparable] func(*phaseConfig[P])

func (f phaseOptionFunc[P]) applyPhase(c *phaseConfig[P]) { f(c) }

type phaseConfig[P comparable] struct {
	loop      bool
	duration  func(P) time.Duration
	onPhase   func(P)
	active    func() bool
	bindWatch func(*PhaseAnimator[P])
}

// PhaseLoop makes the animator cycle continuously through all phases while
// mounted (and while PhaseActive is true). Under ReduceMotion, looping rests at
// the initial phase.
func PhaseLoop[P comparable](loop bool) PhaseOption[P] {
	return phaseOptionFunc[P](func(c *phaseConfig[P]) { c.loop = loop })
}

// PhaseDuration configures how long each phase is held before advancing to the
// next phase. Zero or negative durations fall back to 220ms.
func PhaseDuration[P comparable](fn func(P) time.Duration) PhaseOption[P] {
	return phaseOptionFunc[P](func(c *phaseConfig[P]) { c.duration = fn })
}

// PhaseStep sets a uniform hold duration for every phase.
func PhaseStep[P comparable](d time.Duration) PhaseOption[P] {
	return phaseOptionFunc[P](func(c *phaseConfig[P]) {
		c.duration = func(P) time.Duration { return d }
	})
}

// OnPhase invokes fn each time the animator enters a new phase.
func OnPhase[P comparable](fn func(P)) PhaseOption[P] {
	return phaseOptionFunc[P](func(c *phaseConfig[P]) { c.onPhase = fn })
}

// PhaseActive gates a looping or triggered PhaseAnimator. When read becomes
// false, the sequence cancels and returns to phases[0]. When it becomes true
// on a looping animator, cycling resumes.
func PhaseActive[P comparable](read func() bool) PhaseOption[P] {
	return phaseOptionFunc[P](func(c *phaseConfig[P]) { c.active = read })
}

// PhaseTrigger plays the phase sequence whenever read returns a different value
// than its previous value. The initial mount stays at rest on phases[0].
func PhaseTrigger[P comparable, V comparable](read func() V) PhaseOption[P] {
	return phaseOptionFunc[P](func(c *phaseConfig[P]) {
		if read == nil {
			return
		}
		prevBind := c.bindWatch
		c.bindWatch = func(pa *PhaseAnimator[P]) {
			if prevBind != nil {
				prevBind(pa)
			}
			first := true
			ui.Watch(read, func(_, _ V) {
				if first {
					first = false
					return
				}
				pa.Play()
			})
		}
	})
}

// PhaseAnimator drives a declarative multi-stage sequence of discrete phases,
// inspired by SwiftUI's phaseAnimator. Combine Phase() with ui.AnimateTo or
// ui.Spring so each phase transition interpolates with its own spring physics.
//
//	anim := motion.Phases([]shakePhase{idle, left, right, idle},
//		motion.PhaseTrigger[shakePhase](errorCount.Get),
//		motion.PhaseStep[shakePhase](75*time.Millisecond),
//	)
//	x := ui.AnimateTo(func() float32 { ... switch anim.Phase() ... }, motion.Snappy)
type PhaseAnimator[P comparable] struct {
	ctx      *ui.Context
	phases   []P
	cfg      phaseConfig[P]
	index    *ui.Signal[int]
	running  *ui.Signal[bool]
	epoch    uint64
	cancel   func()
	disposed bool
}

// Phases creates a PhaseAnimator starting at phases[0]. Passing an empty slice
// produces an inert animator returning the zero value of P. Pending timers are
// automatically cancelled when the owning reactive scope disposes.
func Phases[P comparable](phases []P, opts ...PhaseOption[P]) *PhaseAnimator[P] {
	var cfg phaseConfig[P]
	for _, o := range opts {
		if o != nil {
			o.applyPhase(&cfg)
		}
	}
	pa := &PhaseAnimator[P]{
		ctx:     ui.Current(),
		phases:  slices.Clone(phases),
		cfg:     cfg,
		index:   ui.NewSignal(0),
		running: ui.NewSignal(false),
	}
	ui.OnCleanup(func() {
		pa.disposed = true
		pa.stopTimer()
	})
	if len(pa.phases) < 2 {
		return pa
	}
	if cfg.bindWatch != nil {
		cfg.bindWatch(pa)
	}
	ui.Watch(func() bool {
		return !pa.ctx.Preferences().ReduceMotion && (cfg.active == nil || cfg.active())
	}, func(enabled, _ bool) {
		if !enabled {
			pa.Reset()
		} else if cfg.loop && !pa.running.Peek() {
			pa.Play()
		}
	})
	return pa
}

// Phase reads the current phase reactively.
func (pa *PhaseAnimator[P]) Phase() P {
	if len(pa.phases) == 0 {
		var zero P
		return zero
	}
	i := pa.index.Get()
	if i < 0 || i >= len(pa.phases) {
		return pa.phases[0]
	}
	return pa.phases[i]
}

// Index reads the current phase index reactively.
func (pa *PhaseAnimator[P]) Index() int {
	return pa.index.Get()
}

// Running reports reactively whether the phase sequence is currently advancing.
func (pa *PhaseAnimator[P]) Running() bool {
	return pa.running.Get()
}

// Play starts (or restarts) the phase sequence from phases[1] if multiple
// phases are configured. Under ReduceMotion, Play settles immediately at
// phases[0] without stepping through intermediate states.
func (pa *PhaseAnimator[P]) Play() {
	if pa.disposed || len(pa.phases) < 2 {
		return
	}
	if pa.cfg.active != nil && !ui.Untrack(pa.cfg.active) {
		return
	}
	if pa.ctx != nil && pa.ctx.Preferences().ReduceMotion {
		pa.Reset()
		return
	}
	pa.stopTimer()
	pa.epoch++
	pa.running.Set(true)
	pa.enter(1, pa.epoch)
}

// Reset cancels any in-flight sequence and returns immediately to phases[0].
func (pa *PhaseAnimator[P]) Reset() {
	pa.stopTimer()
	pa.epoch++
	if pa.index.Peek() != 0 {
		pa.index.Set(0)
	}
	if pa.running.Peek() {
		pa.running.Set(false)
	}
}

func (pa *PhaseAnimator[P]) stopTimer() {
	if pa.cancel != nil {
		pa.cancel()
		pa.cancel = nil
	}
}

func (pa *PhaseAnimator[P]) holdDuration(p P) time.Duration {
	if pa.cfg.duration != nil {
		if d := pa.cfg.duration(p); d > 0 {
			return d
		}
	}
	return defaultPhaseDuration
}

func (pa *PhaseAnimator[P]) enter(idx int, id uint64) {
	if pa.disposed || id != pa.epoch {
		return
	}
	if pa.ctx != nil && pa.ctx.Preferences().ReduceMotion {
		pa.Reset()
		return
	}
	pa.index.Set(idx)
	p := pa.phases[idx]
	if pa.cfg.onPhase != nil {
		pa.cfg.onPhase(p)
	}

	// A callback may have reset or restarted the sequence.
	if pa.disposed || id != pa.epoch {
		return
	}
	last := idx == len(pa.phases)-1
	if !pa.cfg.loop && (idx == 0 || last && p == pa.phases[0]) {
		pa.running.Set(false)
		return
	}

	// Hold a non-idle final pose before returning to rest.
	next := (idx + 1) % len(pa.phases)
	d := pa.holdDuration(p)
	if pa.disposed || id != pa.epoch {
		return
	}
	pa.cancel = pa.ctx.After(d, func() {
		if pa.disposed || id != pa.epoch {
			return
		}
		pa.cancel = nil
		pa.enter(next, id)
	})
}
