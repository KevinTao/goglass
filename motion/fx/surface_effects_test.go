package fx

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGlareHoverTriggerAndReduceMotion(t *testing.T) {
	trigger := ui.NewSignal(0)
	clicks := 0

	tt := ui.NewTester(func() {
		Glare(func() {
			ui.ButtonBase().Label("Card").Style(sty.Width(160), sty.Height(80)).OnClick(func() { clicks++ })
		},
			GlareRadius(16),
			GlareDuration(240*time.Millisecond),
			GlareTrigger(trigger.Get),
		)
	}, 200, 120)
	defer tt.Close()

	// Overlay must not block clicks or leak into accessibility tree.
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
	if _, ok := tt.AccessNamed("Card"); !ok {
		t.Fatalf("child button missing from accessibility tree")
	}

	// Hover enter triggers a single sweep and settles cleanly.
	tt.MoveTo(ui.Point{X: 50, Y: 40})
	tt.Advance(100 * time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	// Programmatic trigger also runs and settles.
	trigger.Set(1)
	tt.Advance(100 * time.Millisecond)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	// ReduceMotion suppresses the sweep cleanly.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	trigger.Set(2)
	tt.Frame()

	assertClean(t, tt)
}
