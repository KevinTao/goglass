package face

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestSolidControlRim(t *testing.T) {
	th := theme.Dark()
	view := func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(80, 80, 80))).Draw(func(p *ui.Painter, _ ui.Rect) {
			Control(p, ui.Rect{X: 12, Y: 12, W: 100, H: 40}, 12, th.Hairline, sty.RGB(48, 48, 48), th.Edge, []Line{{Y: th.Hairline, C: th.Rim}}, th)
		})
	}
	for _, scale := range []int{1, 2} {
		tt := ui.NewTester(view, 124, 64)
		tt.SetScale(float32(scale))
		tt.Frame()
		img := tt.Image()
		at := func(x int) uint8 { return img.RGBAAt(x, 32*scale).R }
		left, right := 12*scale, 112*scale-1
		for _, side := range []int{1, -1} {
			x := left
			if side < 0 {
				x = right
			}
			if at(x-side) != 80 || at(x) >= 80 || at(x+side) <= 48 || at(x+2*side) != 48 {
				t.Errorf("%dx side %d: page, seam, reflection, fill = %d %d %d %d", scale, side, at(x-side), at(x), at(x+side), at(x+2*side))
			}
		}
		if at(left+1) <= at(right-1) {
			t.Errorf("%dx: left reflection %d should be stronger than right %d", scale, at(left+1), at(right-1))
		}
		for _, prefs := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}} {
			tt.SetPreferences(prefs)
			tt.Frame()
			img = tt.Image()
			if at(left+1) != 48 || at(right-1) != 48 {
				t.Errorf("%dx: unexpected side reflection for %+v", scale, prefs)
			}
		}
		tt.Close()
	}
}

func TestContactEdgePreservesColorAndFocus(t *testing.T) {
	th := theme.Dark()
	for _, c := range []sty.Color{th.FocusLine, th.Ring, sty.RGB(70, 150, 255).Alpha(.1), sty.RGB(255, 255, 255), sty.Transparent} {
		if got := contactEdge(th, c); got != c {
			t.Errorf("changed edge %v to %v", c, got)
		}
	}
}
