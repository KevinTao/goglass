package fx

import (
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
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

func TestShowComposeInterruptAndDispose(t *testing.T) {
	open := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	var tr Transition
	var done, interrupted []bool
	live, clicks := 0, 0

	tt := ui.NewTester(func() {
		ui.Show(mounted.Get, func() {
			tr = Show(open, func() {
				live++
				ui.OnCleanup(func() { live-- })
				ui.ButtonBase().Label("Action").Style(sty.Width(120), sty.Height(40)).OnClick(func() { clicks++ })
			},
				With(Asymmetric(
					Combine(LiquidPop(), Rotate(-4)),
					Combine(Opacity(), ScaleFrom(0.95, 0.5, 0), Move(Bottom, 10)),
				)),
				Animation(motion.Timed(200*time.Millisecond, ui.Linear)),
				ExitAnimation(motion.Timed(160*time.Millisecond, ui.Linear)),
				OnComplete(func(on bool) { done = append(done, on) }),
				OnInterrupt(func(on bool) { interrupted = append(interrupted, on) }),
			)
		})
	}, 240, 120)
	defer tt.Close()

	if live != 0 || !tr.Settled() || tr.Open() || tr.Progress() != 0 {
		t.Fatalf("initial: live=%d settled=%v open=%v p=%v", live, tr.Settled(), tr.Open(), tr.Progress())
	}

	// Open and verify interactive mid-flight.
	open.Set(true)
	tt.Advance(80 * time.Millisecond)
	if live != 1 || tr.Settled() || !tr.Open() || tr.Progress() <= 0.1 {
		t.Fatalf("opening: live=%d settled=%v p=%v", live, tr.Settled(), tr.Progress())
	}
	tt.ClickAt(ui.Point{X: 30, Y: 20})
	if clicks != 1 {
		t.Fatalf("expected click while opening, got %d", clicks)
	}

	// Reverse mid-flight: outgoing subtree becomes inert and hidden from a11y.
	open.Set(false)
	tt.Frame()
	if !slices.Equal(interrupted, []bool{true}) {
		t.Fatalf("interrupted = %v, want [true]", interrupted)
	}
	if _, ok := tt.AccessNamed("Action"); ok {
		t.Fatalf("outgoing element should be hidden from accessibility")
	}

	// Settle closed and verify unmount + completion callback.
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if live != 0 || !tr.Settled() || !slices.Equal(done, []bool{false}) {
		t.Fatalf("closed: live=%d settled=%v done=%v", live, tr.Settled(), done)
	}

	// ReduceMotion settles immediately.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open.Set(true)
	tt.Frame()
	if live != 1 || !tr.Settled() || tr.Progress() != 1 {
		t.Fatalf("reduce motion open: live=%d settled=%v p=%v", live, tr.Settled(), tr.Progress())
	}

	// Unmounting parent cleans up cleanly.
	mounted.Set(false)
	tt.Frame()
	if live != 0 {
		t.Fatalf("expected live=0 after unmount, got %d", live)
	}

	assertClean(t, tt)
}

func TestSwitchMultiKeyAndRapidChanges(t *testing.T) {
	tab := ui.NewSignal("home")
	live := map[string]int{}

	tt := ui.NewTester(func() {
		Switch(tab.Get, func(k string) {
			live[k]++
			ui.OnCleanup(func() { live[k]-- })
			ui.ButtonBase().Label(k).Style(sty.Width(120), sty.Height(40))
		},
			With(Combine(Opacity(), Move(Trailing, 16), Clip(Leading))),
			Animation(motion.Timed(160*time.Millisecond, ui.Linear)),
			ExitAnimation(motion.Timed(120*time.Millisecond, ui.Linear)),
		)
	}, 240, 120)
	defer tt.Close()

	if live["home"] != 1 {
		t.Fatalf("initial live = %v", live)
	}

	// Switch home -> library -> settings mid-flight.
	tab.Set("library")
	tt.Advance(40 * time.Millisecond)
	if live["home"] != 1 || live["library"] != 1 {
		t.Fatalf("mid switch 1 live = %v", live)
	}
	if _, ok := tt.AccessNamed("home"); ok {
		t.Fatalf("exiting layer home should be hidden from accessibility")
	}

	tab.Set("settings")
	tt.Advance(40 * time.Millisecond)
	if live["settings"] != 1 {
		t.Fatalf("mid switch 2 live = %v", live)
	}

	// After exit animations settle, only settings remains mounted.
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if live["home"] != 0 || live["library"] != 0 || live["settings"] != 1 {
		t.Fatalf("settled live = %v, want only settings=1", live)
	}
	if _, ok := tt.AccessNamed("settings"); !ok {
		t.Fatalf("active layer settings missing from accessibility: %v", tt.AccessAll())
	}

	assertClean(t, tt)
}

func TestSwitchRetainsExitingViews(t *testing.T) {
	key := ui.NewSignal(0)
	var builds, cleanups int
	tt := ui.NewTester(func() {
		Switch(key.Get, func(int) {
			builds++
			ui.OnCleanup(func() { cleanups++ })
		})
	}, 240, 160)
	defer tt.Close()
	for _, k := range []int{1, 2} {
		key.Set(k)
		tt.Advance(50 * time.Millisecond)
	}
	if builds != 3 || cleanups != 0 {
		t.Errorf("recreated exiting views, built %d disposed %d", builds, cleanups)
	}
	tt.Advance(time.Second)
	if cleanups != 2 {
		t.Errorf("expected two disposals, got %d", cleanups)
	}
	assertClean(t, tt)
}

func BenchmarkScrollCarousel(b *testing.B) {
	e := ScrollCarousel()
	for b.Loop() {
		e.Eval(.6, false)
	}
}
func BenchmarkLiquidPop(b *testing.B) {
	p := LiquidPop().enter
	for b.Loop() {
		p.styleAt(.6, false)
	}
}

func TestAsymmetricReversalKeepsLivePath(t *testing.T) {
	open := ui.NewSignal(false)
	var child ui.Element
	tt := ui.NewTester(func() {
		Show(open, func() { child = ui.Box().Style(sty.Width(40), sty.Height(30)) },
			With(Asymmetric(Move(Trailing, 100), Move(Leading, 100))),
			Animation(motion.Timed(200*time.Millisecond, ui.Linear)))
	}, 360, 240)
	defer tt.Close()
	open.Set(true)
	tt.Advance(80 * time.Millisecond)
	x := child.Bounds().X
	open.Set(false)
	tt.Frame()
	if x <= 0 || child.Bounds().X < 0 {
		t.Fatalf("reversal jumped from x=%v to x=%v", x, child.Bounds().X)
	}
	tt.Advance(300 * time.Millisecond)
	open.Set(true)
	tt.Advance(300 * time.Millisecond)
	open.Set(false)
	tt.Advance(80 * time.Millisecond)
	if child.Bounds().X >= 0 {
		t.Fatalf("settled exit ignored exit pose at x=%v", child.Bounds().X)
	}
	assertClean(t, tt)
}

func TestBlurAndBlurFade(t *testing.T) {
	// Negative radius clamps to 0.
	if b := Blur(-4); b.enter.blur != 0 {
		t.Fatalf("Blur(-4).blur = %v, want 0", b.enter.blur)
	}

	// Combine keeps the stronger blur radius.
	combined := Combine(Blur(4), BlurFade())
	if combined.enter.blur != 6 {
		t.Fatalf("Combine(Blur(4), BlurFade()).blur = %v, want 6", combined.enter.blur)
	}

	// styleAt clamps spring overshoot (t > 1) so blur stays non-negative and drops at rest.
	spec := BlurFade()
	if got := spec.enter.styleAt(0.5, false); got == (sty.Attr{}) {
		t.Fatalf("expected non-empty style mid-transition")
	}
	if got := spec.enter.styleAt(1.15, false); got == (sty.Attr{}) {
		t.Fatalf("expected opacity attr at overshoot")
	}
	// Under ReduceMotion, Blur degrades cleanly to opacity-only without spatial offset or blur.
	if got, want := Blur(8).enter.styleAt(0.5, true), sty.Opacity(0.5); got != want {
		t.Fatalf("ReduceMotion Blur style = %v, want %v", got, want)
	}

	// Exercise BlurFade inside Show including mid-flight reversal and ReduceMotion.
	open := ui.NewSignal(false)
	var tr Transition
	tt := ui.NewTester(func() {
		tr = Show(open, func() {
			ui.Box().Style(sty.Width(120), sty.Height(40))
		},
			With(BlurFade()),
			Animation(motion.Timed(200*time.Millisecond, ui.Linear)),
		)
	}, 200, 100)
	defer tt.Close()

	open.Set(true)
	tt.Advance(100 * time.Millisecond)
	if tr.Settled() || tr.Progress() <= 0.1 || tr.Progress() >= 0.99 {
		t.Fatalf("mid blur fade: settled=%v p=%v", tr.Settled(), tr.Progress())
	}
	open.Set(false)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if !tr.Settled() || tr.Progress() != 0 {
		t.Fatalf("reversed blur fade: settled=%v p=%v", tr.Settled(), tr.Progress())
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open.Set(true)
	tt.Frame()
	if !tr.Settled() || tr.Progress() != 1 {
		t.Fatalf("reduce motion blur fade: settled=%v p=%v", tr.Settled(), tr.Progress())
	}
	assertClean(t, tt)
}
