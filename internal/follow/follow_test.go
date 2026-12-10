package follow

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSoftEasesTowardTheLimit(t *testing.T) {
	for _, limit := range []float32{4, 8.8, 10} {
		if got := soft(0, limit); got != 0 {
			t.Errorf("soft(0, %v) = %v; want 0", limit, got)
		}
		if got := soft(limit, limit); got <= 0 || got >= limit {
			t.Errorf("soft(%v, %v) = %v; want between 0 and the limit", limit, limit, got)
		}
		if got := soft(1000, limit); got <= limit*0.9 || got >= limit {
			t.Errorf("soft(1000, %v) = %v; want it to approach but not reach the limit", limit, got)
		}
		if got := soft(-30, limit); got >= 0 || -got >= limit {
			t.Errorf("soft(-30, %v) = %v; want it negative and short of the limit", limit, got)
		}
	}
}

func TestReboundHasSlightBounce(t *testing.T) {
	if backSpring.Spring.Bounce <= 0 {
		t.Fatalf("backSpring bounce = %v; want > 0", backSpring.Spring.Bounce)
	}
	if growBackSpring.Spring.Bounce <= 0 {
		t.Fatalf("growBackSpring bounce = %v; want > 0", growBackSpring.Spring.Bounce)
	}

	var box ui.Rect
	var lastX, lastGrow float32
	released := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			el := ui.ButtonBase(c).Size(60, 36)
			Apply(c, el, el, Options{})
			box = el.LayoutBounds()
			if released {
				lastX = el.AnimateTo("gg:follow-x", 0, backSpring)
				lastGrow = el.AnimateTo("gg:follow-grow", 0, growBackSpring)
			}
		})
	}, 200, 120)
	// Warm up layout.
	tt.Frame()
	if box.W <= 0 {
		t.Fatalf("no layout bounds: %v", box)
	}

	// Press and drag right, letting the follow and grow reach steady state.
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	tt.Press(cx, cy)
	tt.Move(cx+24, cy)
	for range 20 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}

	// Release and sample the rebound: both follow-x and follow-grow should
	// slightly overshoot past 0 before settling back to 0.
	released = true
	tt.Release(cx+24, cy)
	minX, minGrow := float32(0), float32(0)
	for range 40 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		if lastX < minX {
			minX = lastX
		}
		if lastGrow < minGrow {
			minGrow = lastGrow
		}
	}
	if minX >= 0 {
		t.Errorf("rebound follow-x min = %v; want slight negative overshoot", minX)
	}
	if minGrow >= 0 {
		t.Errorf("rebound follow-grow min = %v; want slight negative overshoot", minGrow)
	}
	// After settling, both return to 0.
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if abs(lastX) > 0.01 || abs(lastGrow) > 0.01 {
		t.Errorf("rebound did not settle: x=%v grow=%v", lastX, lastGrow)
	}
}
