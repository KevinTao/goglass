package timebar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/timebar"
)

func TestLabelOnTop(t *testing.T) {
	day := day2026(6, 15)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(pageColor()).Children(func() {
			timebar.New(c, &day, rng2026(), timebar.Left, timebar.Label("Timeline"))
			ui.Box(c).Grow(1).FillHeight().Background(ui.Oklch(0.55, 0.16, 25))
		})
	}, 420, 600)
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	at := bar.Y + tickAt(bar, true, 365, 165)
	tt.Move(bar.X+bar.W/2, at)
	tt.Advance(300 * time.Millisecond)
	img := tt.Image()
	// The label sits to the page's side of a left rail, over the pane.
	n := 0
	for y := int((at - 16) * 2); y < int((at+16)*2); y++ {
		for x := int((bar.X + bar.W + 4) * 2); x < int((bar.X+bar.W+120)*2); x++ {
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			if r>>8 > 240 && g>>8 > 238 && b>>8 > 238 {
				n++
			}
		}
	}
	if n < 400 {
		t.Errorf("the label shows %d pale pixels over the pane; want it above it", n)
	}
}
