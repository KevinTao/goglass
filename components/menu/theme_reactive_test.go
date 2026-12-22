package menu_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/menu"
	"github.com/kevintao/goglass/theme"
)

type spyMaterial int

func (s *spyMaterial) PaintMaterial(_ *ui.Painter, _ ui.Rect, _ [4]float32) { *s++ }

func TestCustomMaterialNilToNonNil(t *testing.T) {
	var paints spyMaterial
	local := ui.NewSignal(theme.Light().UI())
	tt := ui.NewTester(func() {
		ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			menu.New("Menu", []menu.Item{{Label: "Alpha"}}, menu.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material) {
				if t.Dark {
					return &paints, nil
				}
				return nil, nil
			}))
		})
	}, 260, 120)
	defer tt.Close()
	tt.Advance(time.Second)
	local.Set(theme.Dark().UI())
	paints = 0
	tt.Advance(time.Second)
	if paints == 0 {
		t.Fatal("custom trigger material never painted after nil -> non-nil theme switch")
	}
}
