package piechart_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/piechart"
	"github.com/kevintao/goglass/theme"
)

func TestPieChartReactivePropsPreserveChart(t *testing.T) {
	title := ui.NewSignal("Spend")
	centerVal := ui.NewSignal("$100")
	height := ui.NewSignal(float32(200))
	skin := ui.NewSignal(theme.SkinSolid)

	var ch piechart.Chart
	tester := ui.NewTester(func() {
		ch = piechart.New([]piechart.Slice{
			{Label: "Compute", Value: 60},
			{Label: "Storage", Value: 40},
		},
			piechart.Title(title),
			piechart.Donut(true),
			piechart.CenterValue(centerVal),
			piechart.Height(height),
			piechart.Skin(skin),
		)
	}, 480, 320)
	defer tester.Close()

	id := ch.Element.ID()
	tester.Advance(50 * time.Millisecond)
	title.Set("Cloud Spend")
	centerVal.Set("$120")
	height.Set(240)
	skin.Set(theme.SkinLens)
	tester.Advance(50 * time.Millisecond)

	if ch.Element.ID() != id {
		t.Fatalf("piechart root rebuilt on reactive updates: got %v want %v", ch.Element.ID(), id)
	}
}
