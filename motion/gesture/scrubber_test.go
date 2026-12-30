package gesture

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
)

func assertClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatalf("reactive hygiene violations: untracked=%v owned=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestVelocityTracker(t *testing.T) {
	var vt VelocityTracker
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	vt.Reset(ui.Point{X: 0, Y: 0}, base)
	vt.Add(ui.Point{X: 10, Y: -20}, base.Add(10*time.Millisecond))
	vt.Add(ui.Point{X: 20, Y: -40}, base.Add(20*time.Millisecond))

	vx, vy := vt.Velocity()
	if vx <= 0 || vy >= 0 {
		t.Fatalf("unexpected velocity signs: vx=%v vy=%v", vx, vy)
	}

	// Pause > 120ms resets stale velocity.
	vt.Add(ui.Point{X: 20, Y: -40}, base.Add(200*time.Millisecond))
	vx, vy = vt.Velocity()
	if vx != 0 || vy != 0 {
		t.Fatalf("expected zero velocity after pause, got (%v, %v)", vx, vy)
	}
}

func TestScrubberInteractiveAndDecide(t *testing.T) {
	var sc *Scrubber
	finished, cancelled := 0, 0

	tt := ui.NewTester(func() {
		sc = NewScrubber(
			FinishAnimation(motion.Timed(120*time.Millisecond, ui.Linear)),
			CancelAnimation(motion.Timed(100*time.Millisecond, ui.Linear)),
			RubberBandLimit(0.15),
			OnFinish(func() { finished++ }),
			OnCancel(func() { cancelled++ }),
		)
	}, 200, 100)
	defer tt.Close()

	if sc.Progress() != 0 || !sc.Settled() || sc.Scrubbing() {
		t.Fatalf("initial: p=%v settled=%v scrubbing=%v", sc.Progress(), sc.Settled(), sc.Scrubbing())
	}

	// Scrub past 1.0 applies rubber-banding strictly inside (1.0, 1.15).
	sc.Begin()
	sc.Update(1.5)
	tt.Frame()
	if !sc.Scrubbing() || sc.Progress() <= 1.0 || sc.Progress() >= 1.15 {
		t.Fatalf("rubber overscrub: p=%v scrubbing=%v", sc.Progress(), sc.Scrubbing())
	}

	// Scrub to 0.35 and fling forward with velocity -> Decide chooses Finish.
	sc.Update(0.35)
	tt.Frame()
	if !sc.Decide(3.0) {
		t.Fatalf("expected Decide(v=3.0) at 0.35 to Finish")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !sc.Settled() || sc.Progress() != 1 || finished != 1 || cancelled != 0 {
		t.Fatalf("after finish: p=%v settled=%v finished=%d cancelled=%d", sc.Progress(), sc.Settled(), finished, cancelled)
	}

	// Interrupt from 1.0 -> scrub to 0.6 and fling backward -> Decide chooses Cancel.
	sc.Begin()
	sc.Update(0.6)
	tt.Frame()
	if sc.Decide(-3.0) {
		t.Fatalf("expected Decide(v=-3.0) at 0.6 to Cancel")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !sc.Settled() || sc.Progress() != 0 || finished != 1 || cancelled != 1 {
		t.Fatalf("after cancel: p=%v settled=%v finished=%d cancelled=%d", sc.Progress(), sc.Settled(), finished, cancelled)
	}

	assertClean(t, tt)
}

func TestScrubberInterruptAndJumpDoNotComplete(t *testing.T) {
	var sc *Scrubber
	var calls int
	tt := ui.NewTester(func() {
		sc = NewScrubber(OnFinish(func() { calls++ }), OnCancel(func() { calls++ }))
	}, 100, 100)
	defer tt.Close()
	sc.Finish(0)
	tt.Advance(50 * time.Millisecond)
	sc.Jump(.3)
	tt.Frame()
	if calls != 0 {
		t.Errorf("Jump fired %d callbacks", calls)
	}
	sc.Cancel(0)
	tt.Advance(30 * time.Millisecond)
	sc.Begin()
	tt.Frame()
	sc.Update(.8)
	sc.Finish(0)
	tt.Advance(time.Second)
	if calls != 1 {
		t.Errorf("got %d callbacks after interruption", calls)
	}
	assertClean(t, tt)
}

func TestVelocityTrackerRelease(t *testing.T) {
	var vt VelocityTracker
	base := time.Unix(0, 0)
	vt.Reset(ui.Point{}, base)
	end := ui.Point{X: 60}
	vt.Add(end, base.Add(20*time.Millisecond))
	speed, _ := vt.Velocity()
	if vx, _ := vt.Release(end, base.Add(24*time.Millisecond)); vx != speed || vx <= 0 {
		t.Errorf("duplicate release changed fling velocity %v to %v", speed, vx)
	}
	if vx, _ := vt.Release(end, base.Add(200*time.Millisecond)); vx != 0 {
		t.Errorf("paused drag kept velocity %v", vx)
	}
}
