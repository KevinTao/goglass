package fx

import (
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
)

func TestScrollPhaseAndEffect(t *testing.T) {
	scroll := ui.NewScrollState()

	// Item centered in 400-DIP viewport (start=150, size=100 -> center=200) => phase=0.
	pCenter := ScrollPhase(scroll, 150, 100, 400, ScrollVertical)
	if math.Abs(float64(pCenter)) > 1e-4 {
		t.Fatalf("center phase = %v, want 0", pCenter)
	}

	// Item far past trailing edge => clamped to +1.
	pEnd := ScrollPhase(scroll, 600, 100, 400, ScrollVertical)
	if pEnd != 1 {
		t.Fatalf("trailing phase = %v, want 1", pEnd)
	}

	// Item far past leading edge => clamped to -1.
	pStart := ScrollPhase(scroll, -300, 100, 400, ScrollVertical)
	if pStart != -1 {
		t.Fatalf("leading phase = %v, want -1", pStart)
	}

	// ScrollStyle attaches cleanly and respects ReduceMotion without reactive violations.
	tt := ui.NewTester(func() {
		ui.Box().Style(
			sty.Width(120),
			sty.Height(80),
			ScrollStyle(scroll, 150, 100, 400, ScrollHorizontal, ScrollCarousel()),
		)
	}, 400, 120)
	defer tt.Close()

	tt.Frame()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	assertClean(t, tt)
}

func TestLiquidContainerOpenCloseAndReduceMotion(t *testing.T) {
	open := ui.NewSignal(false)
	panelLive := 0

	tt := ui.NewTester(func() {
		LiquidContainer(open,
			func() {
				ui.ButtonBase().Label("Trigger").Style(sty.Width(100), sty.Height(36))
			},
			func() {
				panelLive++
				ui.OnCleanup(func() { panelLive-- })
				ui.ButtonBase().Label("PanelAction").Style(sty.Width(160), sty.Height(36))
			},
			LiquidDirection(Bottom),
			LiquidAnimation(motion.Timed(120*time.Millisecond, ui.Linear)),
		)
	}, 320, 240)
	defer tt.Close()

	if panelLive != 0 {
		t.Fatalf("panel should start unmounted, got %d", panelLive)
	}

	// Open morphs panel into view.
	open.Set(true)
	tt.Advance(60 * time.Millisecond)
	if panelLive != 1 {
		t.Fatalf("panel should mount on open, got %d", panelLive)
	}
	tt.Advance(120 * time.Millisecond)
	if _, ok := tt.AccessNamed("PanelAction"); !ok {
		t.Fatalf("panel action missing from accessibility")
	}

	// Close hides accessibility immediately and unmounts after settling.
	open.Set(false)
	tt.Frame()
	if _, ok := tt.AccessNamed("PanelAction"); ok {
		t.Fatalf("closing panel should be hidden from accessibility")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if panelLive != 0 {
		t.Fatalf("panel should unmount after closing, got %d", panelLive)
	}

	// ReduceMotion settles immediately.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open.Set(true)
	tt.Frame()
	if panelLive != 1 {
		t.Fatalf("reduced open panelLive = %d, want 1", panelLive)
	}
	open.Set(false)
	tt.Frame()
	if panelLive != 0 {
		t.Fatalf("reduced close panelLive = %d, want 0", panelLive)
	}

	assertClean(t, tt)
}

func TestScrollPhaseAtViewportEdges(t *testing.T) {
	scroll := ui.NewScrollState()
	for _, axis := range []ScrollAxis{ScrollHorizontal, ScrollVertical} {
		for _, v := range []struct{ start, want float32 }{{-50, -1}, {50, -.5}, {350, 1}} {
			if got := ScrollPhase(scroll, v.start, 100, 400, axis); got != v.want {
				t.Errorf("axis=%v start=%v phase=%v want %v", axis, v.start, got, v.want)
			}
		}
	}
}

func TestLiquidContainerMovesWithoutRelayout(t *testing.T) {
	open := ui.NewSignal(false)
	var content, trigger ui.Element
	tt := ui.NewTester(func() {
		LiquidContainer(open, func() {
			trigger = ui.Box().Style(sty.Width(160), sty.Height(42))
		}, func() {
			content = ui.Box().Style(sty.Width(80), sty.Height(28))
		}, LiquidAnimation(motion.Timed(240*time.Millisecond, ui.Linear)))
	}, 360, 300)
	defer tt.Close()
	tt.Frame()
	if x := trigger.Bounds().Center().X; math.Abs(float64(x-120)) > .5 {
		t.Errorf("wide trigger center=%v, want 120", x)
	}
	open.Set(true)
	tt.Advance(60 * time.Millisecond)
	before, start := tt.Stats(), content.Bounds()
	tt.Advance(80 * time.Millisecond)
	after, end := tt.Stats(), content.Bounds()
	if end.Y <= start.Y {
		t.Errorf("content did not follow morph, start=%v end=%v", start, end)
	}
	if after.Arranged != before.Arranged || after.Measured != before.Measured {
		t.Errorf("morph re-laid out content, measured=%d arranged=%d", after.Measured-before.Measured, after.Arranged-before.Arranged)
	}
	tt.Advance(200 * time.Millisecond)
	if y := content.Bounds().Y; math.Abs(float64(y-70)) > .5 {
		t.Errorf("resting content y=%v, want 42 + 16 + 12", y)
	}
	assertClean(t, tt)
}
