package motion

import (
	"math"
	"testing"
	"time"
)

func TestFlexFilterAndProfile(t *testing.T) {
	var f FlexFilter
	f.ResetRest()

	// Accelerating produces positive stretch target.
	sp, ac := f.Sample(800, 0.016)
	if sp <= 0 || ac <= 0 {
		t.Fatalf("acceleration: speed=%v accel=%v; want both > 0", sp, ac)
	}
	sAccel := TabsFlex.Stretch(sp, ac, 120)
	if sAccel <= 0 {
		t.Fatalf("accelerating stretch = %v; want > 0", sAccel)
	}

	// Steady cruise retains a small positive stretch (~1.5% at 700 DIP/s).
	sCruise := TabsFlex.Stretch(700, 0, 120)
	if sCruise <= 0.01 || sCruise > 0.02 {
		t.Fatalf("cruise stretch = %v; want in (0.01, 0.02]", sCruise)
	}

	// Decelerating produces negative (compress) target.
	sDecel := TabsFlex.Stretch(700, -4500, 120)
	if sDecel >= 0 {
		t.Fatalf("decelerating stretch = %v; want < 0", sDecel)
	}

	// Absolute DIP limit caps stretch on wide panes (e.g. 240 DIP -> max 12/240 = 0.05).
	sWide := TabsFlex.Stretch(1000, 20000, 240)
	if sWide > 0.0501 {
		t.Fatalf("wide pane stretch = %v; want <= 0.05 (12 DIP cap)", sWide)
	}

	// Zero dt preserves filter state identically.
	sp0, ac0 := f.Sample(9999, 0)
	if sp0 != sp || ac0 != ac {
		t.Fatalf("zero dt mutated filter: (%v, %v) -> (%v, %v)", sp, ac, sp0, ac0)
	}

	// Long frame > 50ms drops stale acceleration.
	_, acLong := f.Sample(800, 0.080)
	if acLong != 0 {
		t.Fatalf("80ms frame accel = %v; want 0", acLong)
	}
}

func TestFlexTrackerContinuityAndSettle(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var tr FlexTracker
	tr.Reset(t0)

	// Step through acceleration, cruise, deceleration, then rest.
	now := t0
	var maxPos, minNeg float32
	for i := 1; i <= 80; i++ {
		now = now.Add(16 * time.Millisecond)
		var v float32
		switch {
		case i <= 6:
			v = float32(i) * 180
		case i <= 14:
			v = max(0, 1080-float32(i-6)*150)
		default:
			v = 0
		}
		s, l := tr.Step(now, v, 100, TabsFlex, false)
		if math.IsNaN(float64(s)) || math.IsNaN(float64(l)) {
			t.Fatalf("frame %d produced NaN: s=%v l=%v", i, s, l)
		}
		if s > maxPos {
			maxPos = s
		}
		if s < minNeg {
			minNeg = s
		}
		// Zero-dt retarget at frame 5 must not alter pose.
		if i == 5 {
			s0, l0 := tr.Step(now, -500, 100, TabsFlex, false)
			if s0 != s || l0 != l {
				t.Fatalf("zero-dt retarget jumped pose: (%v,%v) -> (%v,%v)", s, l, s0, l0)
			}
		}
	}
	if maxPos <= 0.01 {
		t.Fatalf("expected positive stretch during acceleration, maxPos=%v", maxPos)
	}
	if minNeg >= -0.005 {
		t.Fatalf("expected negative compression during deceleration, minNeg=%v", minNeg)
	}
	if !tr.Settled() {
		t.Fatalf("tracker failed to settle within 1s after stop: stretch=(%v,%v) lead=(%v,%v)",
			tr.Stretch.X, tr.Stretch.V, tr.Lead.X, tr.Lead.V)
	}

	// Hidden > 250ms resets cleanly.
	tr.Step(now.Add(16*time.Millisecond), 900, 100, TabsFlex, false)
	s, l := tr.Step(now.Add(400*time.Millisecond), 0, 100, TabsFlex, false)
	if s != 0 || l != 0 {
		t.Fatalf("pause > 250ms did not reset: s=%v l=%v", s, l)
	}
}
