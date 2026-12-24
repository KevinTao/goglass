package tabs

import (
	"math"
	"testing"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/theme"
)

// paneState builds a three-tab bar's state pushed to the last tab, stretched
// and leading right as far as a long slide can.
func paneState(press int) (*state, ui.Rect) {
	bar := ui.Rect{X: 20, Y: 20, W: 260, H: 32}
	rects := []ui.Rect{
		{X: 3, Y: 3, W: 80, H: 26},
		{X: 90, Y: 3, W: 80, H: 26},
		{X: 177, Y: 3, W: 80, H: 26},
	}
	return &state{
		x: 177, y: 3, w: 80, h: 26,
		rects:   rects,
		stretch: 0.45, lead: 40,
		bloom: 1, press: press,
	}, bar
}

// TestDefaultFaceIsGlass checks the bar's default materials: a frosted bar and
// a frosted resting pane so the chosen tab stands out clearly at rest.
func TestDefaultFaceIsGlass(t *testing.T) {
	bar, pane := materials(theme.Theme{}, config{})
	frost, ok := face.GlassValue(bar)
	if !ok || frost.Style != glass.Regular {
		t.Errorf("the default bar is %T %v; want glass.Glass Regular", bar, bar)
	}
	rest, ok := face.GlassValue(pane)
	if !ok || rest.Style != glass.Regular {
		t.Errorf("the default pane is %T %v; want glass.Glass Regular", pane, pane)
	}
}

// TestSolidFaceIsTheStylesheet checks that Solid(true) takes a bar back to the
// tray New paints itself, and that the other faces' options return it to the
// default when they are turned off.
func TestSolidFaceIsTheStylesheet(t *testing.T) {
	if bar, pane := materials(theme.Theme{}, config{skin: skinSolid}); bar != nil || pane != nil {
		t.Errorf("the stylesheet's face passed materials %v, %v; want nil, nil", bar, pane)
	}
	for _, o := range []Option{Solid(false), Liquid(false), Lens(false)} {
		cfg := config{}
		o.apply(&cfg)
		if cfg.skin != skinFrost {
			t.Errorf("%v left the bar on skin %v; want the default", o, cfg.skin)
		}
	}
}

// TestPaneBoxBrakesInsideTheBar checks that a released pane, stretched and
// leaning at the last tab, is kept within the bar's width: a long slide stops
// at the background instead of running out of it.
func TestPaneBoxBrakesInsideTheBar(t *testing.T) {
	s, bar := paneState(-1)
	box := paneBox(bar, s)
	if box.X < bar.X-0.01 || box.X+box.W > bar.X+bar.W+0.01 {
		t.Errorf("the pane at %v runs past the bar %v", box, bar)
	}
	last := s.rects[len(s.rects)-1]
	if center, middle := box.X+box.W/2, bar.X+last.X+last.W/2; center > middle+0.01 {
		t.Errorf("the pane's middle is at %v, past the last tab's %v", center, middle)
	}
}

// TestPaneBoxStandsPastWhilePressed checks that the same box may stand past
// the bar while the pointer is down, as the press's bloom asks.
func TestPaneBoxStandsPastWhilePressed(t *testing.T) {
	s, bar := paneState(2)
	box := paneBox(bar, s)
	if box.X+box.W <= bar.X+bar.W {
		t.Errorf("the pressed pane ends at %v, inside the bar's %v; want it bloomed past", box.X+box.W, bar.X+bar.W)
	}
	last := s.rects[len(s.rects)-1]
	if center, middle := box.X+box.W/2, bar.X+last.X+last.W/2; center > middle+0.01 {
		t.Errorf("the pressed pane's middle is at %v, past the last tab's %v", center, middle)
	}
}

// TestPaneBoxAtRestIsTheTab checks that without a press or a slide the pane is
// exactly the chosen tab's box.
func TestPaneBoxAtRestIsTheTab(t *testing.T) {
	bar := ui.Rect{X: 20, Y: 20, W: 260, H: 32}
	rects := []ui.Rect{{X: 3, Y: 3, W: 80, H: 26}, {X: 90, Y: 3, W: 80, H: 26}}
	s := &state{x: rects[1].X, y: rects[1].Y, w: rects[1].W, h: rects[1].H, rects: rects, press: -1}
	box := paneBox(bar, s)
	want := ui.Rect{X: bar.X + rects[1].X, Y: bar.Y + rects[1].Y, W: rects[1].W, H: rects[1].H}
	if math.Abs(float64(box.X-want.X)) > 0.01 || math.Abs(float64(box.Y-want.Y)) > 0.01 ||
		math.Abs(float64(box.W-want.W)) > 0.01 || math.Abs(float64(box.H-want.H)) > 0.01 {
		t.Errorf("the pane at rest is %v; want the tab %v", box, want)
	}
}

func TestPaneRadiiScalesWithBloom(t *testing.T) {
	th := theme.Light()
	// SM in Solid skin has tab=22 and tabRadius=11.2 (>= tab/2): blooming must
	// stay a full capsule (box.H / 2) rather than freezing at 11.2.
	mSM := metricsFor(SM, th, false, false)
	barSM := ui.Rect{X: 0, Y: 0, W: 200, H: mSM.bar}
	sSM := &state{x: 3, y: 3, w: 60, h: mSM.tab, bloom: 1, press: 0}
	boxSM := paneBox(barSM, sSM)
	gotSM := paneRadii(boxSM, barSM, mSM, sSM, Floating, false, 1)
	wantPill := boxSM.H / 2
	for i, r := range gotSM {
		if math.Abs(float64(r-wantPill)) > 0.01 {
			t.Fatalf("SM bloomed corner %d = %v; want capsule %v (box=%v)", i, r, wantPill, boxSM)
		}
	}

	// LG rounded-rect (Pill(false)) must grow its corner radius concentrically
	// with the bloom overhang rather than staying stuck at m.tabRadius.
	mLG := metricsFor(LG, th, false, false)
	barLG := ui.Rect{X: 0, Y: 0, W: 240, H: mLG.bar}
	sLG := &state{x: 3, y: 3, w: 80, h: mLG.tab, bloom: 1, press: 0}
	boxLG := paneBox(barLG, sLG)
	gotLG := paneRadii(boxLG, barLG, mLG, sLG, Floating, false, 1)
	if gotLG[0] <= mLG.tabRadius+4 {
		t.Fatalf("LG bloomed corner = %v; want concentric growth past tabRadius %v", gotLG[0], mLG.tabRadius)
	}
}
