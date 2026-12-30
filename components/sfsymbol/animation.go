package sfsymbol

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Effect selects a Symbol Effect animation inspired by Apple's SF Symbols
// effects. Continuous effects respect Active(...) and ReduceMotion; discrete
// one-shot effects are fired whenever Trigger(...) changes.
type Effect uint8

const (
	EffectNone Effect = iota
	// EffectBounce plays a springy scale bounce (discrete with Trigger, or
	// periodic when used continuously).
	EffectBounce
	// EffectPulse gently fades opacity in and out.
	EffectPulse
	// EffectBreathe softly scales and fades in a calm breathing rhythm.
	EffectBreathe
	// EffectWiggle plays a damped rotational wiggle (ideal for notification bells).
	EffectWiggle
	// EffectRotate smoothly rotates clockwise (continuous spinner or 360°
	// one-shot turn when triggered).
	EffectRotate
	// EffectVariableColor drives Apple's native variableValue (0..1) layer-by-layer
	// sweep on iOS 16+ / macOS 13+ for symbols such as wifi or speaker.wave.3.fill.
	EffectVariableColor
)

type animPose struct {
	scale     float32
	angle     float32 // radians
	alpha     float32
	varBucket int8 // -1 means use static/default variable value
	running   bool
}

type animState struct {
	// Discrete trigger tracking
	hasTrigger    bool
	lastTrigger   int
	triggerStart  time.Time
	triggerActive bool

	// Replace transition tracking
	hasName       bool
	currentName   string
	prevName      string
	replaceStart  time.Time
	replaceActive bool
}

const (
	bounceDur        = 520 * time.Millisecond
	wiggleDur        = 540 * time.Millisecond
	rotateOneShotDur = 480 * time.Millisecond
	replaceDur       = 280 * time.Millisecond

	pulsePeriodMs    = 1400.0
	breathePeriodMs  = 2200.0
	rotatePeriodMs   = 1400.0
	varColorPeriodMs = 1500.0
	bounceLoopMs     = 1400.0
	wiggleLoopMs     = 1600.0
)

func (st *animState) evalEffect(
	effect Effect,
	active bool,
	hasTrigger bool,
	now time.Time,
	reduceMotion bool,
) animPose {
	pose := animPose{scale: 1, alpha: 1, varBucket: -1}
	if effect == EffectNone {
		return pose
	}

	// Discrete triggered one-shot animation.
	if hasTrigger {
		if !st.triggerActive {
			return pose
		}
		if st.triggerStart.IsZero() {
			st.triggerStart = now
		}
		elapsed := now.Sub(st.triggerStart)
		if reduceMotion {
			st.triggerActive = false
			return pose
		}
		switch effect {
		case EffectBounce:
			if elapsed >= bounceDur {
				st.triggerActive = false
				return pose
			}
			t := float64(elapsed) / float64(bounceDur)
			pose.scale = float32(1.0 + 0.34*math.Exp(-5.5*t)*math.Sin(3.0*math.Pi*t))
			pose.running = true
		case EffectWiggle:
			if elapsed >= wiggleDur {
				st.triggerActive = false
				return pose
			}
			t := float64(elapsed) / float64(wiggleDur)
			pose.angle = float32(0.36 * math.Exp(-4.8*t) * math.Sin(5.0*math.Pi*t))
			pose.running = true
		case EffectRotate:
			if elapsed >= rotateOneShotDur {
				st.triggerActive = false
				return pose
			}
			t := float64(elapsed) / float64(rotateOneShotDur)
			ease := 1.0 - math.Pow(1.0-t, 3.0)
			pose.angle = float32(2.0 * math.Pi * ease)
			pose.running = true
		case EffectPulse:
			if elapsed >= 500*time.Millisecond {
				st.triggerActive = false
				return pose
			}
			t := float64(elapsed) / float64(500*time.Millisecond)
			pose.alpha = float32(1.0 - 0.55*math.Sin(math.Pi*t))
			pose.running = true
		case EffectBreathe:
			if elapsed >= 650*time.Millisecond {
				st.triggerActive = false
				return pose
			}
			t := float64(elapsed) / float64(650*time.Millisecond)
			s := math.Sin(math.Pi * t)
			pose.scale = float32(1.0 + 0.14*s)
			pose.alpha = float32(1.0 - 0.22*s)
			pose.running = true
		case EffectVariableColor:
			if elapsed >= time.Duration(varColorPeriodMs)*time.Millisecond {
				st.triggerActive = false
				return pose
			}
			t := float64(elapsed) / (varColorPeriodMs * float64(time.Millisecond))
			pose.varBucket = quantizeVariable(float32(t))
			pose.running = true
		}
		return pose
	}

	// Continuous animation mode.
	if !active {
		return pose
	}
	ms := float64(now.UnixNano()) / 1e6

	if reduceMotion {
		// Under ReduceMotion, only gentle non-spatial opacity pulse remains.
		if effect == EffectPulse {
			phase := math.Mod(ms, pulsePeriodMs) / pulsePeriodMs
			pose.alpha = float32(0.55 + 0.45*(0.5+0.5*math.Cos(2*math.Pi*phase)))
			pose.running = true
		}
		return pose
	}

	switch effect {
	case EffectPulse:
		phase := math.Mod(ms, pulsePeriodMs) / pulsePeriodMs
		pose.alpha = float32(0.38 + 0.62*(0.5+0.5*math.Cos(2*math.Pi*phase)))
		pose.running = true
	case EffectBreathe:
		phase := math.Mod(ms, breathePeriodMs) / breathePeriodMs
		wave := 0.5 - 0.5*math.Cos(2*math.Pi*phase)
		pose.scale = float32(0.92 + 0.14*wave)
		pose.alpha = float32(0.76 + 0.24*wave)
		pose.running = true
	case EffectRotate:
		phase := math.Mod(ms, rotatePeriodMs) / rotatePeriodMs
		pose.angle = float32(2.0 * math.Pi * phase)
		pose.running = true
	case EffectBounce:
		phase := math.Mod(ms, bounceLoopMs) / bounceLoopMs
		if phase < 0.42 {
			t := phase / 0.42
			pose.scale = float32(1.0 + 0.30*math.Exp(-5.5*t)*math.Sin(3.0*math.Pi*t))
		}
		pose.running = true
	case EffectWiggle:
		phase := math.Mod(ms, wiggleLoopMs) / wiggleLoopMs
		if phase < 0.38 {
			t := phase / 0.38
			pose.angle = float32(0.32 * math.Exp(-4.8*t) * math.Sin(5.0*math.Pi*t))
		}
		pose.running = true
	case EffectVariableColor:
		phase := math.Mod(ms, varColorPeriodMs) / varColorPeriodMs
		// Ramp 0 -> 1 over the first 78% of the cycle, then hold full briefly.
		v := phase / 0.78
		if v > 1 {
			v = 1
		}
		pose.varBucket = quantizeVariable(float32(v))
		pose.running = true
	}
	return pose
}

func (st *animState) evalReplace(now time.Time, reduceMotion bool) (prevAlpha, prevScale, currAlpha, currScale float32, running bool) {
	if !st.replaceActive || st.prevName == "" {
		return 0, 1, 1, 1, false
	}
	if st.replaceStart.IsZero() {
		st.replaceStart = now
	}
	elapsed := now.Sub(st.replaceStart)
	if elapsed >= replaceDur {
		st.replaceActive = false
		st.prevName = ""
		return 0, 1, 1, 1, false
	}
	t := float64(elapsed) / float64(replaceDur)
	if reduceMotion {
		// Simple cross-fade with no scale motion.
		return float32(1 - t), 1, float32(t), 1, true
	}
	// Outgoing symbol shrinks and fades out in the first half.
	outT := min(t*2.0, 1.0)
	prevAlpha = float32(1.0 - outT)
	prevScale = float32(1.0 - 0.38*outT)

	// Incoming symbol springs in smoothly.
	inEase := 1.0 - math.Pow(1.0-t, 3.0)
	overshoot := 0.08 * math.Sin(math.Pi*t) * math.Exp(-2.2*t)
	currAlpha = float32(min(t*1.6, 1.0))
	currScale = float32(0.62 + 0.38*inEase + overshoot)
	return prevAlpha, prevScale, currAlpha, currScale, true
}

func quantizeVariable(v float32) int8 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return -1
	}
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	return int8(math.Round(float64(v * 20)))
}

// centerTransform builds an affine Matrix that scales and rotates around (cx, cy).
func centerTransform(cx, cy, scale, angle float32) ui.Matrix {
	cosA := float32(math.Cos(float64(angle))) * scale
	sinA := float32(math.Sin(float64(angle))) * scale
	return ui.Matrix{
		A: cosA,
		B: sinA,
		C: -sinA,
		D: cosA,
		X: cx - cosA*cx + sinA*cy,
		Y: cy - sinA*cx - cosA*cy,
	}
}
