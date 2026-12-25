package motion

import (
	"math"
	"testing"
	"time"
)

func TestDwellEpochCancellation(t *testing.T) {
	var d Dwell
	fired := 0
	var pending func()
	after := func(_ time.Duration, fn func()) func() {
		pending = fn
		return func() { pending = nil }
	}
	d.Update(true, after, func() { fired++ })
	queued := pending
	d.Clear()
	// Even if an already-queued callback runs after Clear, epoch mismatch ignores it.
	if queued != nil {
		queued()
	}
	if fired != 0 {
		t.Fatalf("stale callback fired %d times; want 0", fired)
	}
	d.Update(true, after, func() { fired++ })
	d.Update(true, after, func() { fired++ }) // re-calling while eligible does not re-arm
	if pending != nil {
		pending()
	}
	if fired != 1 {
		t.Fatalf("fired = %d; want 1", fired)
	}
}

func TestPreviewAndShortTurn(t *testing.T) {
	var p Preview[int]
	if !p.Move(0, true) {
		t.Fatal("first hit on key 0 must report changed")
	}
	if p.Move(0, true) {
		t.Fatal("duplicate hit on key 0 must not report changed")
	}
	if !p.Move(0, false) || p.Valid {
		t.Fatal("clearing hit must report changed and set Valid=false")
	}
	if p.Move(0, false) {
		t.Fatal("duplicate clear must not report changed")
	}

	rad := func(deg float64) float64 { return deg * math.Pi / 180 }
	got := ShortTurn(rad(359), rad(1))
	want := rad(361)
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("ShortTurn(359°, 1°) = %v deg; want 361 deg", got*180/math.Pi)
	}
}
