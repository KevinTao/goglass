package glow

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
)

func TestPressLightUsesFrameClock(t *testing.T) {
	var sample func() Sample
	tt := ui.NewTester(func() {
		sample = TrackSample(ui.ButtonBase().Style(sty.Width(80), sty.Height(40)))
	}, 120, 80)
	defer tt.Close()
	pt := ui.Point{X: 20, Y: 20}
	tt.Press(pt, 0)
	tt.Advance(200 * time.Millisecond)
	tt.Release(pt)
	tt.Frame()
	if sample().Strength >= 1 {
		t.Fatal("long press added another hold after release")
	}
	tt.Advance(time.Second)
	tt.Press(pt, 0)
	tt.Release(pt)
	early := sample().Strength
	tt.Frame()
	if sample().Strength <= early {
		t.Fatal("quick tap lost its minimum visibility window")
	}
	tt.Advance(time.Second)
	if sample().Strength != 0 || tt.Timers() != 0 {
		t.Fatal("press light did not settle")
	}
}

func TestLightFollowsAccentWhileHeld(t *testing.T) {
	policy := ui.NewSignal(feedback.Full)
	var sample func() (float32, float32, float32)
	tt := ui.NewTester(func() {
		sample = TrackFeedback(ui.ButtonBase().Style(sty.Width(80), sty.Height(40)), policy.Get)
	}, 120, 80)
	defer tt.Close()
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.Advance(200 * time.Millisecond)
	for _, tc := range []struct {
		policy feedback.Policy
		want   float32
	}{
		{feedback.Full, 1}, {feedback.Off, 0}, {feedback.Subtle, .35}, {feedback.Balanced, .65},
	} {
		policy.Set(tc.policy)
		tt.Frame()
		if strength, _, _ := sample(); strength != tc.want {
			t.Fatalf("policy %v strength %v, want %v", tc.policy, strength, tc.want)
		}
	}
	tt.CancelPress()
	tt.Advance(time.Second)
	if strength, _, _ := sample(); strength != 0 || tt.Timers() != 0 {
		t.Fatal("cancel left an active light")
	}
}
