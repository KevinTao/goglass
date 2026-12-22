package tabs_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/theme"
)

type spyMaterial struct{ n int }

func (s *spyMaterial) PaintMaterial(_ *ui.Painter, _ ui.Rect, _ [4]float32) { s.n++ }

func TestCustomMaterialNonNilToNil(t *testing.T) {
	spy := new(spyMaterial)
	sel := ui.NewSignal(0)
	var host ui.Element
	local := ui.NewSignal(theme.Light().UI())
	tt := ui.NewTester(func() {
		ui.Themed(local).Style(sty.Padding(12), sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Start)).Children(func() {
			host = tabs.New(sel, []tabs.Item{{Label: "Alpha"}, {Label: "Bravo"}}, tabs.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material) {
				if t.Dark {
					return nil, nil
				}
				return spy, nil
			})).Element
		})
	}, 360, 120)
	defer tt.Close()
	tt.Advance(time.Second)
	if spy.n == 0 {
		t.Fatal("initial custom bar material did not paint")
	}
	local.Set(theme.Dark().UI())
	tt.Advance(time.Second)
	spy.n = 0
	host.Repaint()
	tt.Frame()
	tt.Image()
	if spy.n > 0 {
		t.Fatalf("old custom bar material still painted %d times after switching to nil", spy.n)
	}
}
