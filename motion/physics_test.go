package motion

import (
	"math"
	"testing"
	"time"
)

func TestProjectAndDuration(t *testing.T) {
	// Zero velocity returns pos unchanged.
	if got := Project(100, 0, DecelFast); got != 100 {
		t.Fatalf("Project(zero v) = %v, want 100", got)
	}
	// Invalid deceleration rates return pos unchanged.
	if got := Project(50, 1000, 1.0); got != 50 {
		t.Fatalf("Project(rate=1) = %v, want 50", got)
	}
	// Fast deceleration: 1000 DIP/s * 0.99 / 0.01 / 1000 = +99 DIPs.
	got := Project(10, 1000, DecelFast)
	if math.Abs(float64(got-109)) > 0.5 {
		t.Fatalf("Project(10, 1000, DecelFast) = %v, want ~109", got)
	}
	// Normal deceleration projects much farther than fast deceleration.
	gotNormal := Project(10, 1000, DecelNormal)
	if gotNormal <= got {
		t.Fatalf("DecelNormal (%v) should project farther than DecelFast (%v)", gotNormal, got)
	}

	dFast := ProjectDuration(1000, DecelFast, 1)
	dNorm := ProjectDuration(1000, DecelNormal, 1)
	if dFast <= 0 || dNorm <= dFast {
		t.Fatalf("ProjectDuration: fast=%v normal=%v", dFast, dNorm)
	}
	if d := ProjectDuration(0.5, DecelFast, 1); d != 0 {
		t.Fatalf("ProjectDuration below threshold = %v, want 0", d)
	}
}

func TestNearestDetent(t *testing.T) {
	detents := []float32{0, 300, 600}

	// Stationary near 280 snaps to 300.
	idx, target := NearestDetent(280, 0, detents, DecelFast)
	if idx != 1 || target != 300 {
		t.Fatalf("stationary: got (%d, %v), want (1, 300)", idx, target)
	}

	// High upward fling from 280 projects past 450 and snaps to 600.
	idx, target = NearestDetent(280, 2200, detents, DecelFast)
	if idx != 2 || target != 600 {
		t.Fatalf("fling up: got (%d, %v), want (2, 600)", idx, target)
	}

	// Negative fling from 280 snaps back to 0.
	idx, target = NearestDetent(280, -2200, detents, DecelFast)
	if idx != 0 || target != 0 {
		t.Fatalf("fling down: got (%d, %v), want (0, 0)", idx, target)
	}

	// Empty detents returns -1.
	idx, target = NearestDetent(42, 100, nil, DecelFast)
	if idx != -1 || target != 42 {
		t.Fatalf("empty detents: got (%d, %v), want (-1, 42)", idx, target)
	}
}

func TestRubberBandAndClampRubber(t *testing.T) {
	if got := RubberBand(0, 100, 0); got != 0 {
		t.Fatalf("RubberBand(0) = %v, want 0", got)
	}
	// Monotonic and strictly bounded by ±limit.
	prev := float32(0)
	for _, x := range []float32{10, 50, 200, 1000, 10000} {
		got := RubberBand(x, 100, 0)
		if got <= prev || got >= 100 {
			t.Fatalf("RubberBand(%v) = %v (prev=%v), expected strictly in (prev, 100)", x, got, prev)
		}
		// Symmetry for negative offsets.
		neg := RubberBand(-x, 100, 0)
		if math.Abs(float64(neg+got)) > 1e-5 {
			t.Fatalf("RubberBand(-%v) = %v, want -%v", x, neg, got)
		}
		prev = got
	}

	// Soft matches RubberBand with DefaultRubberCoeff.
	if got, want := Soft(80, 100), RubberBand(80, 100, DefaultRubberCoeff); math.Abs(float64(got-want)) > 1e-5 {
		t.Fatalf("Soft = %v, want %v", got, want)
	}

	// ClampRubber leaves in-range values unchanged and cushions out-of-range values.
	if got := ClampRubber(50, 0, 100, 40, 0); got != 50 {
		t.Fatalf("ClampRubber in-range = %v, want 50", got)
	}
	hi := ClampRubber(160, 0, 100, 40, 0)
	if hi <= 100 || hi >= 140 {
		t.Fatalf("ClampRubber above max = %v, want in (100, 140)", hi)
	}
	lo := ClampRubber(-60, 0, 100, 40, 0)
	if lo >= 0 || lo <= -40 {
		t.Fatalf("ClampRubber below min = %v, want in (-40, 0)", lo)
	}
}

func TestSpringBuilders(t *testing.T) {
	a := Spring(320*time.Millisecond, 0.2)
	if a.Spring.Duration != 320*time.Millisecond || a.Spring.Bounce != 0.2 {
		t.Fatalf("Spring = %+v", a.Spring)
	}
	b := SpringWithVelocity(280*time.Millisecond, 0.15, 420)
	if b.Spring.Velocity != 420 {
		t.Fatalf("SpringWithVelocity velocity = %v, want 420", b.Spring.Velocity)
	}
}

func TestFlexSpringDampingAndFrameIndependence(t *testing.T) {
	var critical, overdamped FlexSpring
	critical.Step(1, 10, 1, .1)
	overdamped.Step(1, 10, 2, .1)
	if !(overdamped.X > 0 && overdamped.X < critical.X) {
		t.Fatalf("overdamped spring should approach more slowly: critical=%v overdamped=%v", critical, overdamped)
	}
	for _, z := range []float32{0, .65, .9999, 1, 1.0001, 2, 1000} {
		one := FlexSpring{X: .2, V: 2}
		many := one
		one.Step(1, 10, z, .1)
		for range 10 {
			many.Step(1, 10, z, .01)
		}
		if !(math.Abs(float64(one.X-many.X)) < 1e-5 && math.Abs(float64(one.V-many.V)) < 1e-4) {
			t.Errorf("zeta=%v full step=%v ten substeps=%v", z, one, many)
		}
	}
	var zero FlexSpring
	zero.Step(1, 0, 0, .1)
	if zero != (FlexSpring{}) {
		t.Fatalf("zero frequency corrupted state: %v", zero)
	}
}
