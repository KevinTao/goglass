package timebar_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/timebar"
)

func TestLabelOnTop(t *testing.T) {
	day := ui.NewSignal(day2026(6, 15))
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageColor())).Children(func() {
			timebar.New(day, rng2026(), timebar.Left, timebar.Label("Timeline"))
			ui.Box().Style(sty.Grow(1), sty.Height(sty.Fill), sty.Background(sty.Oklch(0.55, 0.16, 25)))
		})
	}, 420, 600)
	defer tt.Close()
	tt.SetScale(2)
	tt.Advance(300 * time.Millisecond)
	bar := barOf(t, tt)
	at := bar.Y + tickAt(bar, true, 365, 165)
	tt.MoveTo(ui.Point{X: bar.X + bar.W/2, Y: at})
	tt.Advance(300 * time.Millisecond)
	img := tt.Image()
	// The label sits to the page's side of a left rail, over the pane.
	surface, glyphs := 0, 0
	for y := int((at - 16) * 2); y < int((at+16)*2); y++ {
		for x := int((bar.X + bar.W + 4) * 2); x < int((bar.X+bar.W+120)*2); x++ {
			// The red pane should show through the light frost. Only the
			// date glyphs are darker than the pane in all three channels.
			c := img.RGBAAt(x, y)
			if c.R > 200 && c.G > 150 && c.B > 150 && c.R > c.G+10 {
				surface++
			}
			if c.R < 60 && c.G < 60 && c.B < 60 {
				glyphs++
			}
		}
	}
	if surface < 400 || glyphs < 100 {
		t.Errorf("expected tinted glass and crisp text over red pane, got %d surface and %d ink pixels", surface, glyphs)
	}
}
