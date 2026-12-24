package lifted

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/motion"
)

func TestCoverageHandsOffAcrossUnequalRows(t *testing.T) {
	left, right := ui.Rect{W: 60}, ui.Rect{X: 60, W: 120}
	previous := float32(0)
	for i := range 61 {
		x := float32(i)
		box := ui.Rect{X: x, W: 60 + x}
		a, b := coverage(left, box), coverage(right, box)
		if b < previous || absDiff(a+b, 1) > .001 || i == 30 && absDiff(b, .5) > .001 {
			t.Fatalf("frame %d: left=%g right=%g", i, a, b)
		}
		previous = b
	}
	if coverage(left, ui.Rect{X: 51, W: 90}) != 0 || coverage(right, right) != 1 {
		t.Fatal("padding lit an adjacent label or a centered label stayed dim")
	}
}

func TestStripReleaseAtEndStops(t *testing.T) {
	bar := ui.Rect{X: 20, W: 166, H: 52}
	rows := []ui.Rect{{X: 3, W: 80, Y: 3, H: 46}, {X: 83, W: 80, Y: 3, H: 46}}
	for _, row := range rows {
		held := StripBox(bar, rows, row, 0, 1, 1, true)
		released := StripBox(bar, rows, row, 0, 1, 1, false)
		if held != released {
			t.Fatalf("release jumped from %v to %v", held, released)
		}
		fast := StripBox(bar, rows, row, motion.PaneDeform.StretchMax, 1, 1, true)
		if fast.W <= held.W || fast.H >= held.H || fast.W > held.W*1.25 {
			t.Fatalf("unexpected stretch from %v to %v", held, fast)
		}
	}
}

func absDiff(a, b float32) float64 { return math.Abs(float64(a - b)) }
