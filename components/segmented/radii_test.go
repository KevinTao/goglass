package segmented

import (
	"math"
	"testing"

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
