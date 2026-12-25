package toggle

import "testing"

func TestFlickDirectionAndPause(t *testing.T) {
	var trail flickTrail
	trail.add(0, 1000)
	trail.add(6, 1040)
	if !trail.choose(0.33, false) || trail.choose(0.67, true) {
		t.Fatal("flick direction must respect RTL")
	}
	// Pausing > 80ms after a fast move falls back to midpoint.
	trail.add(6, 1140)
	if trail.choose(0.33, false) {
		t.Fatal("a stopped drag must use the midpoint")
	}

	// Slow drag (6 DIP over 120ms = 50 DIP/s < 110) uses midpoint.
	var slow flickTrail
	slow.add(0, 1000)
	slow.add(6, 1120)
	if slow.choose(0.33, false) {
		t.Fatal("slow drag below 110 DIP/s must use midpoint")
	}

	// Zero timestamp falls back to midpoint.
	var noTime flickTrail
	noTime.add(0, 0)
	noTime.add(20, 0)
	if noTime.choose(0.33, false) || !noTime.choose(0.67, false) {
		t.Fatal("zero timestamp must fall back to midpoint")
	}
}

func TestTrackWeight(t *testing.T) {
	if w := trackWeight(0.25, false); w != 0.25 {
		t.Fatalf("LTR trackWeight(0.25) = %v; want 0.25", w)
	}
	if w := trackWeight(0.25, true); w != 0.75 {
		t.Fatalf("RTL trackWeight(0.25) = %v; want 0.75", w)
	}
	if w := trackWeight(-0.2, false); w != 0 {
		t.Fatalf("clamped low trackWeight = %v; want 0", w)
	}
	if w := trackWeight(1.4, false); w != 1 {
		t.Fatalf("clamped high trackWeight = %v; want 1", w)
	}
}
