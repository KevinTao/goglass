package segmented_test

import (
	"bytes"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/theme"
)

type spyBar int

func (s *spyBar) PaintMaterial(_ *ui.Painter, _ ui.Rect, _ [4]float32) { *s++ }

func TestCustomMaterialUpdatesHasBarOnTintChange(t *testing.T) {
	render := func(initial int) []byte {
		var paints spyBar
		sel := ui.NewSignal(initial)
		var host ui.Element
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
				host = segmented.New(sel, []segmented.Item{
					{Label: "A", Tint: sty.RGB(255, 0, 0)},
					{Label: "B", Tint: sty.RGB(0, 0, 255)},
				}, segmented.LiquidWith(func(_ theme.Theme, tint sty.Color) (ui.Material, ui.Material) {
					if tint.R > 128 {
						return &paints, nil
					}
					return nil, nil
				})).Element
			})
		}, 260, 100)
		defer tt.Close()
		tt.Advance(time.Second)
		if initial == 0 && paints == 0 {
			t.Fatal("expected initial custom bar material to paint")
		}
		sel.Set(1)
		tt.Advance(time.Second)
		paints = 0
		host.Repaint()
		tt.Frame()
		tt.Image()
		if paints > 0 {
			t.Fatalf("old custom bar material still painted %d times after tint switch to nil", paints)
		}
		return tt.Image().Pix
	}
	if !bytes.Equal(render(0), render(1)) {
		t.Error("fallback background and shadow differ from a fresh mount without a bar material")
	}
}
