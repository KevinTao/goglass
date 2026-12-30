package motion

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func assertClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatalf("reactive hygiene violations: untracked=%v owned=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestPhaseAnimatorTriggerAndDispose(t *testing.T) {
	type step int
	const (
		idle step = iota
		left
		right
	)

	trigger := ui.NewSignal(0)
	mounted := ui.NewSignal(true)
	var pa *PhaseAnimator[step]
	var visited []step

	tt := ui.NewTester(func() {
		ui.Show(mounted.Get, func() {
			pa = Phases([]step{idle, left, right, idle},
				PhaseTrigger[step](trigger.Get),
				PhaseStep[step](60*time.Millisecond),
				OnPhase(func(s step) { visited = append(visited, s) }),
			)
		})
	}, 200, 100)
	defer tt.Close()

	// Starts at rest on phases[0].
	if pa.Phase() != idle || pa.Running() || len(visited) != 0 {
		t.Fatalf("initial: phase=%v running=%v visited=%v", pa.Phase(), pa.Running(), visited)
	}

	// Trigger runs idle -> left -> right -> idle.
	trigger.Set(1)
	tt.Frame()
	if pa.Phase() != left || !pa.Running() {
		t.Fatalf("after trigger: phase=%v running=%v", pa.Phase(), pa.Running())
	}

	tt.Advance(70 * time.Millisecond)
	if pa.Phase() != right || !pa.Running() {
		t.Fatalf("mid sequence: phase=%v running=%v", pa.Phase(), pa.Running())
	}

	tt.Advance(70 * time.Millisecond)
	if pa.Phase() != idle || pa.Running() {
		t.Fatalf("settled: phase=%v running=%v", pa.Phase(), pa.Running())
	}
	if !slices.Equal(visited, []step{left, right, idle}) {
		t.Fatalf("visited = %v, want [left right idle]", visited)
	}

	// Disposal mid-flight cancels pending timers cleanly.
	visited = nil
	trigger.Set(2)
	tt.Frame()
	mounted.Set(false)
	tt.Advance(200 * time.Millisecond)
	if len(visited) != 1 || visited[0] != left {
		t.Fatalf("after unmount expected no further callbacks, got %v", visited)
	}

	assertClean(t, tt)
}

func TestPhaseAnimatorLoopAndReduceMotion(t *testing.T) {
	active := ui.NewSignal(true)
	var pa *PhaseAnimator[int]

	tt := ui.NewTester(func() {
		pa = Phases([]int{0, 1, 2},
			PhaseLoop[int](true),
			PhaseActive[int](active.Get),
			PhaseStep[int](80*time.Millisecond),
		)
	}, 200, 100)
	defer tt.Close()

	if !pa.Running() || pa.Phase() != 1 {
		t.Fatalf("loop start: phase=%v running=%v", pa.Phase(), pa.Running())
	}
	tt.Advance(70 * time.Millisecond)
	if pa.Phase() != 2 {
		t.Fatalf("loop step 2: phase=%v", pa.Phase())
	}
	tt.Advance(70 * time.Millisecond)
	if pa.Phase() != 0 {
		t.Fatalf("loop wrap: phase=%v", pa.Phase())
	}

	// Deactivating resets to phase 0 and stops running.
	active.Set(false)
	tt.Frame()
	if pa.Phase() != 0 || pa.Running() {
		t.Fatalf("deactivated: phase=%v running=%v", pa.Phase(), pa.Running())
	}

	// ReduceMotion prevents Play from advancing.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	active.Set(true)
	tt.Frame()
	pa.Play()
	tt.Advance(100 * time.Millisecond)
	if pa.Phase() != 0 || pa.Running() {
		t.Fatalf("reduce motion: phase=%v running=%v", pa.Phase(), pa.Running())
	}

	assertClean(t, tt)
}

func TestPhaseLoopFollowsMotionPreference(t *testing.T) {
	var pa *PhaseAnimator[int]
	tt := ui.NewTester(func() {
		pa = Phases([]int{0, 1}, PhaseLoop[int](true), PhaseStep[int](time.Second))
	}, 100, 100)
	defer tt.Close()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if pa.Running() || pa.Phase() != 0 {
		t.Fatal("loop did not rest immediately")
	}
	tt.SetPreferences(ui.Preferences{})
	tt.Frame()
	if !pa.Running() || pa.Phase() != 1 {
		t.Fatal("enabled loop did not resume")
	}
	assertClean(t, tt)
}

func TestPhaseRestartFromIdleCallback(t *testing.T) {
	var pa *PhaseAnimator[int]
	var visits int
	tt := ui.NewTester(func() {
		pa = Phases([]int{0, 1}, PhaseStep[int](100*time.Millisecond), OnPhase(func(p int) {
			if p == 0 && visits == 0 {
				visits++
				pa.Play()
			}
		}))
	}, 100, 100)
	defer tt.Close()
	pa.Play()
	tt.Advance(110 * time.Millisecond)
	if !pa.Running() || pa.Phase() != 1 {
		t.Fatal("previous sequence stopped the restarted sequence")
	}
	tt.Advance(110 * time.Millisecond)
	if pa.Running() || pa.Phase() != 0 {
		t.Fatal("restarted sequence failed to finish")
	}
	assertClean(t, tt)
}
