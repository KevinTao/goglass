package tabs

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

type paneCounter struct{ calls int }

func (m *paneCounter) PaintMaterial(*ui.Painter, ui.Rect, [4]float32)          { m.calls++ }
func (m *paneCounter) PaintStrength(*ui.Painter, ui.Rect, [4]float32, float32) { m.calls++ }

// Exercise the underlay separately from the tray and the overlay. A change
// to the material factory alone cannot prove that the base skips sampling.
func TestFlatSelectionSkipsPaneMaterial(t *testing.T) {
	th := theme.Light()
	m := metricsFor(MD, th, true, false)
	s := &state{ready: true, x: 3, y: 3, w: 80, h: m.tab, press: -1}
	for _, sk := range []skin{skinFrost, skinLiquid, skinLens, skinCustom} {
		b := Tabs{cfg: config{skin: sk}}
		var pane paneCounter
		tt := ui.NewTester(func() {
			ui.Box().Style(sty.Width(160), sty.Height(m.bar)).Draw(func(p *ui.Painter, r ui.Rect) {
				for _, w := range []float32{0, .5, 1, .25, 0} {
					b.draw(p, r, th, m, s, &pane, w)
				}
			})
		}, 160, 32)
		tt.Close()
		if (pane.calls > 0) != (sk == skinCustom) {
			t.Errorf("skin %d drew the pane material %d times", sk, pane.calls)
		}
	}
	bar, seed := materialsFor(th, skinLens, nil)
	if bar.(liquid.Material).Style != liquid.Regular || liquid.LiftedLens(seed, 1).Style != liquid.Clear {
		t.Fatal("expected a frosted tray and clear raised lens")
	}
}
