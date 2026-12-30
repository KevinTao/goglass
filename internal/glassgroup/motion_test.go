package glassgroup

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestBridgeRayleighPlateauThinning(t *testing.T) {
	const merge float32 = 14
	rest := Bridge(merge, 1, 0, 0)
	if rest != merge {
		t.Fatalf("rest bridge = %v, want %v", rest, merge)
	}
	// Compressing the gap (delta > 0) widens the liquid bridge.
	closer := Bridge(merge, 1, 3, 0)
	if closer <= rest {
		t.Fatalf("compressed bridge = %v, want > %v", closer, rest)
	}
	// Stretching the gap (delta < 0) thins monotonically and snaps to 0 past limit.
	mid := Bridge(merge, 1, -4, 0)
	nearSnap := Bridge(merge, 1, -9, 0)
	snapped := Bridge(merge, 1, -12, 0)
	if !(mid < rest && nearSnap < mid && nearSnap > 0 && snapped == 0) {
		t.Fatalf("unexpected thinning curve: rest=%v mid=%v nearSnap=%v snapped=%v", rest, mid, nearSnap, snapped)
	}
}

func TestApplyRecoilSymmetryAndAreaConservation(t *testing.T) {
	// Leading lobe (-1) and trailing lobe (+1) recoil in opposite directions.
	tx0, ty0, sx0, sy0 := ApplyRecoil(0, 0, 1, 1, 0.8, -1, 1, false)
	tx1, ty1, sx1, sy1 := ApplyRecoil(0, 0, 1, 1, 0.8, +1, 1, false)
	if tx0 >= 0 || tx1 <= 0 || math.Abs(float64(tx0+tx1)) > 1e-5 {
		t.Fatalf("horizontal recoil translations should be symmetric: tx0=%v tx1=%v", tx0, tx1)
	}
	if ty0 != 0 || ty1 != 0 {
		t.Fatalf("horizontal recoil should not shift Y: ty0=%v ty1=%v", ty0, ty1)
	}
	// Longitudinal contraction paired with transverse bulge keeps area close to 1.
	if !(sx0 < 1 && sy0 > 1 && sx0 == sx1 && sy0 == sy1) {
		t.Fatalf("unexpected recoil scales: (%v, %v) vs (%v, %v)", sx0, sy0, sx1, sy1)
	}
	area := float64(sx0 * sy0)
	if math.Abs(area-1.0) > 0.02 {
		t.Fatalf("recoil area = %.4f, want within 2%% of 1.0", area)
	}
	// Zero gain (ReduceMotion) leaves pose unchanged.
	tx, ty, sx, sy := ApplyRecoil(2, 3, 1.02, 0.98, 1.0, 1, 0, true)
	if tx != 2 || ty != 3 || sx != 1.02 || sy != 0.98 {
		t.Fatalf("zero gain should preserve pose, got (%v,%v,%v,%v)", tx, ty, sx, sy)
	}
}

func TestPinchFollowsGapWithoutPositionJump(t *testing.T) {
	var r *Recoil
	tt := ui.NewTester(func() { r = NewRecoil(); ui.Box() }, 100, 40)
	defer tt.Close()
	join := func(gap float32) float32 { return r.Join(14, 1, 5, gap, gap, 0, 1) }
	if join(5) != 14 || r.loop.Running() {
		t.Fatal("unexpected recoil at rest")
	}
	if join(6) <= 12 || r.snapped {
		t.Fatal("still connected at 6 DIPs")
	}
	if join(7) >= 14 || !r.snapped || !r.loop.Running() || r.Peek() != 0 {
		t.Fatal("crossing the SDF threshold should impart velocity only")
	}
	tt.Advance(50 * time.Millisecond)
	pos := r.Peek()
	if pos <= 0 || pos >= 1 {
		t.Fatalf("unexpected excursion %g", pos)
	}
	r.UpdatePinch(14.1, 7, 1)
	if !r.snapped {
		t.Fatal("jitter inside the dead band caused a second impulse")
	}
	join(5)
	if r.snapped || pos != r.Peek() {
		t.Fatal("reconnection jumped")
	}
	tt.Advance(2 * time.Second)
	if r.Peek() != 0 || r.loop.Running() {
		t.Fatal("recoil did not settle")
	}
	r.Join(14, 1, 5, 9, 9, 0, 0)
	if r.loop.Running() {
		t.Fatal("zero gain triggered recoil")
	}
}

func TestRecoilFrameRateIndependence(t *testing.T) {
	sample := func(dt time.Duration) float32 {
		var r Recoil
		r.spring.V = 22
		for elapsed := time.Duration(0); elapsed < 80*time.Millisecond; elapsed += dt {
			r.step(dt)
		}
		return r.spring.X
	}
	if a, b := sample(16*time.Millisecond), sample(8*time.Millisecond); a <= 0 || abs32(a-b) > .0001 {
		t.Fatalf("recoil after 80ms: %g versus %g", a, b)
	}
}
