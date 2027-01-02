package gauge_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/gauge"
	"github.com/kevintao/goglass/feedback"
	"github.com/kevintao/goglass/theme"
)

func TestLifecycleAndReactiveFeedback(t *testing.T) {
	visible := ui.NewSignal(true)
	val := ui.NewSignal(42.0)
	skin := ui.NewSignal(theme.SkinSolid)
	fb := ui.NewSignal(feedback.Full)
	var builds int

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			ui.Show(visible.Get, func() {
				builds++
				gauge.New(val, 0, 100,
					gauge.Label("Load"),
					gauge.Unit("%"),
					gauge.Interactive(true),
					gauge.Skin(skin),
					gauge.Feedback(fb.Get),
				).Style(sty.Width(180), sty.Height(180))
			})
		})
	}, 240, 240)
	defer tt.Close()

	tt.Advance(200 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("initial gauge render returned nil image")
	}

	val.Set(75)
	skin.Set(theme.SkinLens)
	fb.Set(feedback.Off)
	tt.Frame()
	if builds != 1 {
		t.Fatalf("gauge rebuilt %d times on reactive updates, want 1", builds)
	}

	// Hide and remount cleanly.
	visible.Set(false)
	tt.Frame()
	visible.Set(true)
	fb.Set(feedback.Balanced)
	tt.Advance(150 * time.Millisecond)
	if builds != 2 {
		t.Fatalf("gauge mount count = %d, want 2 after hide/show", builds)
	}

	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Errorf("writes in read-only scopes: %v", writes)
	}
	if effects := tt.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
}
