package motion_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/internal/motion"
)

func TestPressFeedbackChangesWhileHeld(t *testing.T) {
	policy := ui.NewSignal(feedback.Full)
	var button ui.Element
	tt := ui.NewTester(func() {
		button = ui.ButtonBase().Style(sty.Width(100), sty.Height(40))
		button.Style(sty.Scale(motion.PressFeedback(button, .8, policy.Get)))
	}, 180, 90)
	defer tt.Close()
	tt.Frame()
	rest := button.Bounds()
	tt.Press(rest.Center(), 0)
	tt.Advance(time.Second)
	check := func(want float32) {
		t.Helper()
		tt.Frame()
		if got := button.Bounds().W / rest.W; got < want-.001 || got > want+.001 {
			t.Errorf("press scale %g, want %g", got, want)
		}
	}
	check(.8)
	policy.Set(feedback.Subtle)
	check(.93)
	policy.Set(feedback.Off)
	check(1)
	policy.Set(feedback.Full)
	check(.8)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	check(1)
	tt.CancelPress()
	tt.SetPreferences(ui.Preferences{})
	tt.Advance(time.Second)
	check(1)
}
