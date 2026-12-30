package motion

import (
	"math"
	"time"
)

const (
	// DecelNormal matches UIScrollView.DecelerationRate.normal (per-ms decay)
	// for long scrolling lists and free momentum coasts.
	DecelNormal float32 = 0.998

	// DecelFast matches UIScrollView.DecelerationRate.fast (per-ms decay) for
	// paged carousels, drawers, sheets, and gesture-driven dismissals.
	DecelFast float32 = 0.990

	// DefaultRubberCoeff is Apple's classic rubber-banding resistance constant
	// (c = 0.55) used for overscroll and elastic boundary pulls.
	DefaultRubberCoeff float32 = 0.55
)

// Project computes the resting position of an object moving from pos with
// initial velocity (in DIP/s) under exponential deceleration rate decelRate
// (per millisecond, e.g. DecelNormal or DecelFast).
//
// Formula (WWDC 2018 "Designing Fluid Interfaces"):
//
//	projected = pos + (velocity / 1000) * decelRate / (1 - decelRate)
func Project(pos, velocity, decelRate float32) float32 {
	if velocity == 0 || decelRate <= 0 || decelRate >= 1 {
		return pos
	}
	r := float64(decelRate)
	return float32(float64(pos) + (float64(velocity)/1000.0)*r/(1.0-r))
}

// ProjectDuration estimates how long an object with initial velocity (DIP/s)
// takes to decelerate below threshold (DIP/s, defaults to 1 DIP/s if <= 0)
// under per-millisecond deceleration decelRate.
func ProjectDuration(velocity, decelRate, threshold float32) time.Duration {
	v := math.Abs(float64(velocity))
	if threshold <= 0 {
		threshold = 1
	}
	if v <= float64(threshold) || decelRate <= 0 || decelRate >= 1 {
		return 0
	}
	ms := math.Log(float64(threshold)/v) / math.Log(float64(decelRate))
	if ms <= 0 || math.IsNaN(ms) || math.IsInf(ms, 0) {
		return 0
	}
	return time.Duration(ms * float64(time.Millisecond))
}

// NearestDetent projects pos forward using velocity and decelRate, then returns
// the index and value of the closest stop in detents. Returns (-1, pos) when
// detents is empty.
func NearestDetent(pos, velocity float32, detents []float32, decelRate float32) (index int, target float32) {
	if len(detents) == 0 {
		return -1, pos
	}
	projected := Project(pos, velocity, decelRate)
	bestIdx := 0
	bestDist := math.Abs(float64(projected - detents[0]))
	for i := 1; i < len(detents); i++ {
		d := math.Abs(float64(projected - detents[i]))
		if d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	return bestIdx, detents[bestIdx]
}

// RubberBand applies Apple's asymptotic rubber-banding resistance to offset
// against a maximum displacement limit and resistance coefficient coeff
// (defaults to DefaultRubberCoeff = 0.55 when coeff <= 0).
//
// Small offsets scale by coeff while large pulls asymptotically approach
// ±limit without ever exceeding it.
func RubberBand(offset, limit, coeff float32) float32 {
	if offset == 0 || limit <= 0 {
		return 0
	}
	if coeff <= 0 {
		coeff = DefaultRubberCoeff
	}
	sign := float32(1)
	if offset < 0 {
		sign, offset = -1, -offset
	}
	// Keep the intermediate product finite even for very large drags.
	x := float64(offset) * float64(coeff)
	return sign * float32(float64(limit)*x/(float64(limit)+x))
}

// Soft rubber-bands v toward ±limit using DefaultRubberCoeff (0.55).
func Soft(v, limit float32) float32 {
	return RubberBand(v, limit, DefaultRubberCoeff)
}

// ClampRubber keeps v unchanged inside [minVal, maxVal] and applies RubberBand
// resistance to any excursion beyond either boundary.
func ClampRubber(v, minVal, maxVal, limit, coeff float32) float32 {
	if minVal > maxVal {
		minVal, maxVal = maxVal, minVal
	}
	if v < minVal {
		return minVal + RubberBand(v-minVal, limit, coeff)
	}
	if v > maxVal {
		return maxVal + RubberBand(v-maxVal, limit, coeff)
	}
	return v
}

const (
	// FlexOmega and FlexZeta drive FlexSpring's default jelly deformation
	// (300ms period, Bounce 0.34 → zeta 0.66).
	FlexOmega float32 = 2 * math.Pi / 0.30
	FlexZeta  float32 = 0.66
)

// FlexSpring is a zero-lag analytical damped spring integrator for
// velocity-driven stretch and lean deformation, so sliding indicators lengthen
// elastically on acceleration and gather slightly on arrival while keeping
// zero-dt retargets continuous.
type FlexSpring struct {
	X, V float32
}

// Reset zeroes position and velocity immediately.
func (s *FlexSpring) Reset() { s.X, s.V = 0, 0 }

// Settled reports whether the spring has come to rest at zero.
func (s *FlexSpring) Settled() bool {
	return s.X > -5e-4 && s.X < 5e-4 && s.V > -5e-3 && s.V < 5e-3
}

// Step advances the spring toward target over dt seconds using exact closed-form
// integration (omega = 2*pi/duration, zeta = 1-bounce). Nonpositive
// frequencies leave the state unchanged and negative damping is clamped to zero.
func (s *FlexSpring) Step(target, omega, zeta, dt float32) {
	if dt <= 0 || omega <= 0 {
		return
	}
	d := float64(s.X) - float64(target)
	v := float64(s.V)
	w := float64(omega)
	z := max(0, float64(zeta))
	t := float64(dt)
	switch {
	case z > 1:
		// Two real decay rates. Use the reciprocal for the slow root
		// to avoid subtracting nearly equal terms at high damping.
		q := z + math.Sqrt(z*z-1)
		slow, fast := -w/q, -w*q
		a := (v - fast*d) / (slow - fast)
		x1, x2 := a*math.Exp(slow*t), (d-a)*math.Exp(fast*t)
		s.X = target + float32(x1+x2)
		s.V = float32(slow*x1 + fast*x2)
	case z == 1:
		b := v + w*d
		e := math.Exp(-w * t)
		s.X = target + float32((d+b*t)*e)
		s.V = float32((v - w*b*t) * e)
	default:
		wd := w * math.Sqrt(1-z*z)
		b := (v + z*w*d) / wd
		e := math.Exp(-z * w * t)
		sin, cos := math.Sincos(wd * t)
		x := (d*cos + b*sin) * e
		s.X = target + float32(x)
		s.V = float32(e*wd*(b*cos-d*sin) - z*w*x)
	}
	diff := s.X - target
	if diff > -5e-4 && diff < 5e-4 && s.V > -5e-3 && s.V < 5e-3 {
		s.X, s.V = target, 0
	}
}

// DeformSpec configures velocity-driven soft-body stretch and lean for sliding
// indicators and knobs.
type DeformSpec struct {
	StretchMax    float32 // maximum stretch ratio
	StretchFactor float32 // stretch per DIP/s of velocity
	LeadMax       float32 // maximum directional lean magnitude (0 disables lean)
	LeadFactor    float32 // lean per DIP/s of velocity
}

// Shared soft-body deformation presets for sliding controls.
var (
	// PaneDeform is the standard stretch and lean for horizontal sliding panes
	// (tabs, segmented).
	PaneDeform = DeformSpec{
		StretchMax:    0.38,
		StretchFactor: 0.0007,
		LeadMax:       6,
		LeadFactor:    0.008,
	}

	// KnobDeform is the standard stretch and lean for sliding knobs (slider).
	KnobDeform = DeformSpec{
		StretchMax:    0.35,
		StretchFactor: 0.0006,
		LeadMax:       5,
		LeadFactor:    0.006,
	}

	// SwitchDeform is the standard stretch for toggle switch knobs.
	SwitchDeform = DeformSpec{
		StretchMax:    0.30,
		StretchFactor: 0.0007,
	}

	// PaginationDeform is the subtler stretch and lean for compact pagination pills.
	PaginationDeform = DeformSpec{
		StretchMax:    0.16,
		StretchFactor: 0.00018,
		LeadMax:       10,
		LeadFactor:    0.012,
	}
)

// VelocityDeform computes soft-body stretch (>= 0) and directional lean
// (in [-LeadMax, LeadMax]) from a sliding indicator's velocity in DIP/s.
func VelocityDeform(velocity float32, spec DeformSpec) (stretch, lead float32) {
	speed := velocity
	if speed < 0 {
		speed = -speed
	}
	if spec.StretchMax > 0 && spec.StretchFactor > 0 {
		stretch = capped(speed*spec.StretchFactor, spec.StretchMax)
	}
	if spec.LeadMax > 0 && spec.LeadFactor > 0 {
		lead = capped(speed*spec.LeadFactor, spec.LeadMax)
		if velocity < 0 {
			lead = -lead
		}
	}
	return stretch, lead
}

func capped(v, limit float32) float32 {
	if v <= .5*limit {
		return v
	}
	d := max(0, 1.5*limit-v)
	return limit - d*d/(2*limit)
}

// StretchSize applies soft-body stretch along the horizontal axis to a sliding
// indicator or knob of size (w, h).
func StretchSize(w, h, stretch float32) (sw, sh float32) {
	return w * max(float32(0.5), 1+stretch), h / max(float32(0.5), 1+0.65*stretch)
}

// FlexProfile configures acceleration-driven stretch, deceleration-driven
// compression, steady-cruise stretch, and velocity lean for a sliding control.
type FlexProfile struct {
	StretchMax  float64 // max positive stretch ratio during acceleration (e.g. 0.12)
	CompressMax float64 // max negative compress magnitude during braking (e.g. 0.06)
	CruiseMax   float64 // max stretch ratio retained at steady velocity (e.g. 0.02)
	AbsLimit    float64 // absolute main-axis size change cap in DIPs (e.g. 12)
	Omega       float32 // angular frequency (2*pi / duration_s)
	Zeta        float32 // damping ratio (1 - bounce)
	LeanMaxDeg  float64 // max skew angle in degrees (divided by 1.5 when stored in lead)
}

var (
	// TabsFlex is the acceleration/deceleration deformation profile for Tabs
	// and Segmented controls (+16% / -6%, 12 DIP cap, 320ms / Bounce 0.26, ±9°).
	TabsFlex = FlexProfile{
		StretchMax:  0.16,
		CompressMax: 0.06,
		CruiseMax:   0.025,
		AbsLimit:    12,
		Omega:       2 * math.Pi / 0.32,
		Zeta:        0.74,
		LeanMaxDeg:  9,
	}

	// SidebarFlex is the deformation profile for vertical Sidebar rails
	// (+8% / -4%, 6 DIP cap, 340ms / Bounce 0.22, 0° lean).
	SidebarFlex = FlexProfile{
		StretchMax:  0.08,
		CompressMax: 0.04,
		CruiseMax:   0.015,
		AbsLimit:    6,
		Omega:       2 * math.Pi / 0.34,
		Zeta:        0.78,
		LeanMaxDeg:  0,
	}

	// PaginationFlex is the compact deformation profile for Pagination pills
	// (+6% / -3%, 4 DIP cap, 300ms / Bounce 0.18, ±2° lean).
	PaginationFlex = FlexProfile{
		StretchMax:  0.06,
		CompressMax: 0.03,
		CruiseMax:   0.01,
		AbsLimit:    4,
		Omega:       2 * math.Pi / 0.30,
		Zeta:        0.82,
		LeanMaxDeg:  2,
	}
)

// Stretch computes the signed stretch target for the given filtered speed
// (DIP/s), acceleration (DIP/s^2), and main-axis size (DIP).
func (p FlexProfile) Stretch(speed, accel, size float64) float32 {
	drive := math.Tanh(accel / 4500)
	strain := p.StretchMax*max(0.0, drive) + p.CompressMax*min(0.0, drive)
	strain += p.CruiseMax * math.Tanh(speed/700)
	return p.clampStretch(strain, size)
}

func (p FlexProfile) clampStretch(strain, size float64) float32 {
	limit := p.AbsLimit / max(1.0, size)
	hi := min(p.StretchMax, limit)
	lo := -min(p.CompressMax, limit)
	return float32(min(hi, max(lo, strain)))
}

// Lead computes the lead value (compatible with draw skew = clamp(-lead*1.5, ...))
// corresponding to the profile's LeanMaxDeg at velocity v (DIP/s).
func (p FlexProfile) Lead(v float64) float32 {
	if p.LeanMaxDeg <= 0 {
		return 0
	}
	deg := p.LeanMaxDeg * math.Tanh(v/700)
	return float32(deg / 1.5)
}

// FlexFilter low-pass filters speed (25ms) and acceleration (40ms) so
// frame-rate differences produce consistent stretch/compression targets.
type FlexFilter struct {
	speed, accel float64
	ready        bool
}

// ResetRest initializes the filter at rest (zero speed and acceleration).
func (f *FlexFilter) ResetRest() {
	*f = FlexFilter{ready: true}
}

// Clear clears all filter state.
func (f *FlexFilter) Clear() {
	*f = FlexFilter{}
}

// Active reports whether the filter still holds non-negligible motion.
func (f *FlexFilter) Active() bool {
	return f.ready && (f.speed >= 1 || math.Abs(f.accel) >= 20)
}

// Sample updates filtered speed and acceleration for velocity v (DIP/s) over
// dt seconds. Zero/negative dt preserves history; dt > 50ms drops stale accel.
func (f *FlexFilter) Sample(v, dt float64) (speed, accel float64) {
	if dt <= 0 {
		return f.speed, f.accel
	}
	absV := math.Abs(v)
	if !f.ready || dt > 0.050 {
		*f = FlexFilter{speed: absV, ready: true}
		return f.speed, 0
	}
	prev := f.speed
	f.speed += (absV - prev) * -math.Expm1(-dt/0.025)
	raw := (f.speed - prev) / dt
	f.accel += (raw - f.accel) * -math.Expm1(-dt/0.040)
	if absV < 1 && f.speed < 1 && math.Abs(f.accel) < 20 {
		f.speed, f.accel = 0, 0
	}
	return f.speed, f.accel
}

// FlexTracker combines a FlexFilter with Stretch and Lead FlexSprings.
type FlexTracker struct {
	filter  FlexFilter
	Stretch FlexSpring
	Lead    FlexSpring
	lastAt  time.Time
}

// Reset initializes the tracker at rest for timestamp now.
func (t *FlexTracker) Reset(now time.Time) {
	t.filter.ResetRest()
	t.Stretch.Reset()
	t.Lead.Reset()
	t.lastAt = now
}

// Settled reports whether the filter and both springs have come to rest.
func (t *FlexTracker) Settled() bool {
	return !t.filter.Active() && t.Stretch.Settled() && t.Lead.Settled()
}

// Step advances the tracker for frame timestamp now using center velocity
// (DIP/s) and main-axis size (DIP), returning clamped stretch and lead.
func (t *FlexTracker) Step(now time.Time, velocity, axisSize float32, p FlexProfile, reduceMotion bool) (stretch, lead float32) {
	if reduceMotion {
		t.Reset(now)
		return 0, 0
	}
	var dt float32
	if !t.lastAt.IsZero() && now.After(t.lastAt) {
		dt = float32(now.Sub(t.lastAt).Seconds())
	}
	t.lastAt = now
	if dt > 0.250 {
		t.Reset(now)
		return 0, 0
	}
	speed, accel := t.filter.Sample(float64(velocity), float64(dt))
	targetStretch := p.Stretch(speed, accel, float64(axisSize))
	targetLead := p.Lead(float64(velocity))
	t.Stretch.Step(targetStretch, p.Omega, p.Zeta, dt)
	t.Lead.Step(targetLead, p.Omega, p.Zeta, dt)
	// Clamp post-spring output so overshoot never exceeds the absolute DIP cap.
	clampedStretch := p.clampStretch(float64(t.Stretch.X), float64(axisSize))
	return clampedStretch, t.Lead.X
}

// Dwell manages a 50ms hover dwell gate so quick pointer fly-overs never
// trigger spurious magnification.
type Dwell struct {
	eligible bool
	epoch    uint64
	cancel   func()
}

// Clear cancels any pending dwell timer and invalidates queued callbacks.
func (d *Dwell) Clear() {
	d.eligible = false
	d.epoch++
	if d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
}

// Update arms the 50ms dwell timer when ok becomes true and clears it
// immediately when ok is false. Moving while already eligible does not restart
// the timer.
func (d *Dwell) Update(ok bool, after func(time.Duration, func()) func(), fire func()) {
	if !ok {
		d.Clear()
		return
	}
	if d.eligible {
		return
	}
	d.eligible = true
	id := d.epoch
	d.cancel = after(50*time.Millisecond, func() {
		if d.eligible && id == d.epoch {
			d.cancel = nil
			fire()
		}
	})
}

// Preview deduplicates hover preview targets by comparable key while keeping a
// separate Valid flag so key zero-values (such as index 0) are never confused
// with "no hit".
type Preview[K comparable] struct {
	Key   K
	Valid bool
}

// Move updates the active preview target and reports whether it changed.
func (p *Preview[K]) Move(key K, valid bool) bool {
	if p.Valid == valid && (!valid || p.Key == key) {
		return false
	}
	if !valid {
		var zero K
		key = zero
	}
	p.Key, p.Valid = key, valid
	return true
}
