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
	for _, scale := range []int{1, 2, 3} {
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
			if at(x-side) != 80 || at(x) >= 80 || at(x+side) != 48 || at(x+2*side) != 48 {
				t.Errorf("%dx side %d: page, seam, reflection, fill = %d %d %d %d", scale, side, at(x-side), at(x), at(x+side), at(x+2*side))
			}
		}
		first := 12*scale + 1
		last := 64*scale - first - 1
		pixel := func(y int) int { return int(img.RGBAAt(62*scale, y).R) }
		if a, b := pixel(first), pixel(last); a <= 70 || b < a-6 || b > a+6 {
			t.Errorf("%dx unbalanced reflection: top=%d bottom=%d", scale, a, b)
		}
		for _, d := range []int{-1, 1} {
			y := first
			if d < 0 {
				y = last
			}
			if pixel(y) <= pixel(y+d) || pixel(y+d) <= pixel(y+2*d) || pixel(y+4*scale*d) != 48 {
				t.Errorf("%dx unexpected inward profile: %d %d %d", scale, pixel(y), pixel(y+d), pixel(y+2*d))
			}
		}
		for _, prefs := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}} {
			tt.SetPreferences(prefs)
			tt.Frame()
			img = tt.Image()
			if at(left+1) != 48 || at(right-1) != 48 || pixel(last) != 48 {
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
