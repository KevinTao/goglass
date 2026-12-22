package segmented

import (
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestPaneRadiiScalesWithBloom(t *testing.T) {
	th := theme.Light()
	// SM in Solid skin has tab=22 and tabRadius=11.2 (>= tab/2): blooming must
	// stay a full capsule (box.H / 2) rather than turning into a rounded rect.
	mSM := metricsFor(SM, th, false)
	barSM := ui.Rect{X: 0, Y: 0, W: 180, H: mSM.bar}
	sSM := &state{x: 3, y: 3, w: 50, h: mSM.tab, bloom: 1, press: 0}
	boxSM := paneBox(barSM, sSM)
	gotSM := paneRadii(boxSM, barSM, mSM, sSM, false, 1)
	wantPill := boxSM.H / 2
	for i, r := range gotSM {
		if math.Abs(float64(r-wantPill)) > 0.01 {
			t.Fatalf("SM bloomed corner %d = %v; want capsule %v (box=%v)", i, r, wantPill, boxSM)
		}
	}

	// LG with Pill(false) grows its corner radius concentrically with overhang.
	mLG := metricsFor(LG, th, false)
	barLG := ui.Rect{X: 0, Y: 0, W: 220, H: mLG.bar}
	sLG := &state{x: 3, y: 3, w: 72, h: mLG.tab, bloom: 1, press: 0}
	boxLG := paneBox(barLG, sLG)
	gotLG := paneRadii(boxLG, barLG, mLG, sLG, false, 1)
	if gotLG[0] <= mLG.tabRadius+4 {
		t.Fatalf("LG bloomed corner = %v; want concentric growth past tabRadius %v", gotLG[0], mLG.tabRadius)
	}
}

// TestFirstAppearanceIgnoresRecycledRowBounds checks that when a Segmented bar
// mounts in a slot previously occupied by a wider ui.Row + ui.ButtonBase, it
// skips stale LayoutBounds on its first build and jumps straight to its true
// selected segment without shrinking from the previous view's width.
func TestFirstAppearanceIgnoresRecycledRowBounds(t *testing.T) {
	showSeg := ui.NewSignal(false)
	var pane *state
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			ui.Dynamic(func() {
				if !showSeg.Get() {
					ui.Row().Style(sty.Width(420), sty.Height(40)).Children(func() {
						ui.ButtonBase().Style(sty.Width(260), sty.Height(36))
						ui.ButtonBase().Style(sty.Width(120), sty.Height(36))
					})
					return
				}
				seg := New(ui.NewSignal(0), Labels("One", "Two"), Equal(true))
				seg.Style(sty.Width(160))
				pane = seg.pane
			})
		})
	}
	tt := ui.NewTester(view, 500, 120)
	tt.Advance(32 * time.Millisecond)

	showSeg.Set(true)
	tt.Frame()
	for frame := range 10 {
		tt.Advance(16 * time.Millisecond)
		if pane != nil && pane.ready {
			want := pane.rects[0]
			if abs(pane.x-want.X) > 0.01 || abs(pane.w-want.W) > 0.01 || abs(pane.stretch) > 0.001 {
				t.Errorf("frame %d: pane=(x=%.2f w=%.2f stretch=%.3f), want=(x=%.2f w=%.2f 0)",
					frame, pane.x, pane.w, pane.stretch, want.X, want.W)
			}
		}
	}
	if pane == nil || !pane.started {
		t.Fatal("segmented pane never started")
	}
}
