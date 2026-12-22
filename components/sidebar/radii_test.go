package sidebar

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestPaneRadiiScalesWithGrow(t *testing.T) {
	th := theme.Light()
	m := metricsFor(LG, th)
	rail := ui.Rect{X: 0, Y: 0, W: 200, H: 320}
	s := &state{x: m.pad, y: m.pad, w: 200 - 2*m.pad, h: m.item, grow: 1}
	box, _ := paneBox(rail, m, s)

	// Pill(true) stays a full capsule (box.H / 2).
	pillR := paneRadii(box, rail, m, s, true, 1)
	if math.Abs(float64(pillR[0]-box.H/2)) > 0.01 {
		t.Fatalf("Pill(true) grown corner = %v; want capsule %v", pillR[0], box.H/2)
	}

	// Pill(false) grows concentrically with paneOverhangY rather than barely scaling.
	rectR := paneRadii(box, rail, m, s, false, 1)
	if rectR[0] < m.itemRadius+paneOverhangY-0.1 {
		t.Fatalf("Pill(false) grown corner = %v; want >= %v", rectR[0], m.itemRadius+paneOverhangY)
	}
}
