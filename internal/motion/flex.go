package motion

import (
	"math"
	"time"
)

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
