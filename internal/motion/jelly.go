package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	// BloomDelay is how long a press is held before a sliding indicator or knob
	// blooms past its resting box, so quick taps pass cleanly without bloom.
	BloomDelay = 40 * time.Millisecond

	// PressHold is how long a bar holds its press lift after a tap or selection
	// change so brief clicks still show tactile lift feedback.
	PressHold = 140 * time.Millisecond
)

// Shared springs for sliding indicators, knobs, and pointer-following controls.
var (
	// Track follows a dragged pointer tightly along a track or rail.
	Track = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond}}

	// Bloom enlarges a pressed indicator or knob with EaseIn so quick clicks
	// stay subtle while holds accelerate smoothly into full bloom; BloomBack
	// springs it back to rest with a lively bounce.
	Bloom     = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseIn}
	BloomBack = PressBack

	// BarLift lifts a navigation bar container under a press; BarLiftBack
	// settles it back with a slight bounce.
	BarLift     = ui.Animation{Spring: ui.SpringOptions{Duration: 200 * time.Millisecond}}
	BarLiftBack = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.42}}

	// Follow tracks pointer pull during a drag; FollowBack springs back on release.
	Follow     = ui.Animation{Spring: ui.SpringOptions{Duration: 160 * time.Millisecond}}
	FollowBack = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.38}}

	// Jelly drives soft-body stretch deformation during pointer drags.
	Jelly = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.24}}
)

// SlideSpring returns a distance-scaled critically damped spring for sliding
// selection indicators (tabs, segmented, sidebar, pagination). Longer slides
// take slightly more time, capped for wide or tall rails.
func SlideSpring(distance float32) ui.Animation {
	if distance < 0 {
		distance = -distance
	}
	if distance > 320 {
		distance = 320
	}
	ms := 220 + 0.5*distance
	return ui.Animation{Spring: ui.SpringOptions{Duration: time.Duration(ms * float32(time.Millisecond))}}
}

// Soft rubber-bands v toward ±limit: small movements follow almost 1:1 while
// larger pulls asymptotically approach limit without exceeding it.
func Soft(v, limit float32) float32 {
	if v == 0 || limit <= 0 {
		return 0
	}
	sign := float32(1)
	if v < 0 {
		sign, v = -1, -v
	}
	return sign * limit * (1 - 1/(v*0.55/limit+1))
}

// PressBloom animates a pressed indicator's or knob's bloom factor in
// [-0.25, 1.15] (0 at rest, 1 when bloomed), using Bloom on press and
// BloomBack on release.
func PressBloom(el ui.Element, key string, active bool) float32 {
	if !el.Valid() {
		return 0
	}
	target := float32(0)
	anim := BloomBack
	if active {
		target = 1
		anim = Bloom
	}
	v := el.AnimateTo(key, target, anim)
	return min(max(v, -0.25), 1.15)
}

// BarScale animates a navigation bar's lift scale toward pressedScale while
// active and springs it back to 1 on release using BarLift / BarLiftBack.
func BarScale(el ui.Element, key string, active bool, pressedScale float32) float32 {
	if !el.Valid() {
		return 1
	}
	target := float32(1)
	anim := BarLiftBack
	if active {
		target = pressedScale
		anim = BarLift
	}
	return el.AnimateTo(key, target, anim)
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
		stretch = min(spec.StretchMax, speed*spec.StretchFactor)
	}
	if spec.LeadMax > 0 && spec.LeadFactor > 0 {
		lead = min(max(velocity*spec.LeadFactor, -spec.LeadMax), spec.LeadMax)
	}
	return stretch, lead
}

// StretchSize applies area-preserving soft-body stretch along the horizontal
// axis to a sliding indicator or knob of size (w, h).
func StretchSize(w, h, stretch float32) (sw, sh float32) {
	return w * (1 + stretch), h / (1 + 0.65*stretch)
}
