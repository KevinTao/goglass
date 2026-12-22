package face

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestRingStandsOutside checks the hairline round a box: one device pixel, just
// outside the box, at a 1x window as well as a 2x one. Half a DIP of a shadow's
// spread would round away where a DIP is a pixel and take the line with it.
func TestRingStandsOutside(t *testing.T) {
	bg := sty.RGB(200, 200, 200)
	ink := sty.RGB(0, 0, 0)
	view := func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(bg), sty.Padding(20)).Children(func() {
			ui.Box().Style(sty.Width(40), sty.Height(40)).Draw(func(p *ui.Painter, r ui.Rect) {
				Ring(p, r, 0, 0.5, ink)
			})
		})
	}
	for _, scale := range []int{1, 2} {
		tt := ui.NewTester(view, 100, 100)
		tt.SetScale(float32(scale))
		tt.Advance(0)
		img := tt.Image()
		x := 40 * scale
		line, above, inside := 20*scale, 20*scale-1, 20*scale
		if got := img.RGBAAt(x, above).R; got != 0 {
			t.Errorf("at scale %d the row above the box reads %d; want the hairline, one pixel", scale, got)
		}
		if got := img.RGBAAt(x, line-2).R; got != 200 {
			t.Errorf("at scale %d the row above the hairline reads %d; want the page", scale, got)
		}
		if got := img.RGBAAt(x, inside).R; got != 200 {
			t.Errorf("at scale %d the box's first row reads %d; want it clear of the hairline", scale, got)
		}
	}
}
