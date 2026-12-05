package linechart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/linechart"
)

func TestSeriesIDsKeepLegendVisibility(t *testing.T) {
	a := linechart.Series{Name: "Alpha", Data: []float64{10, 20}}
	b := linechart.Series{Name: "Beta", Data: []float64{12, 18}}
	series, ids := []linechart.Series{a, b}, []string{"a", "b"}
	clicked := -1
	tt := ui.NewTester(func(c *ui.Context) {
		linechart.New(c, series, linechart.SeriesIDs(ids), linechart.Name("Plot"), linechart.Animated(false),
			linechart.OnPointClick(func(i, _ int, _ float64) { clicked = i }))
	}, 520, 320)
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	click("Toggle Beta")
	series, ids = []linechart.Series{b, a}, []string{"b", "a"}
	tt.Frame()
	click("Plot")
	if clicked != 1 {
		t.Fatalf("only Alpha at its new index should be visible, got %d", clicked)
	}
	series, ids = series[1:], ids[1:]
	tt.Frame()
	series, ids = append(series, b), append(ids, "b")
	tt.Frame()
	click("Toggle Alpha")
	clicked = -1
	click("Plot")
	if clicked != 1 {
		t.Fatalf("Beta should be visible again after reinsertion, got %d", clicked)
	}
}
