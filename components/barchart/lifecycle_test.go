package barchart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/barchart"
)

func TestSeriesIDsKeepLegendVisibility(t *testing.T) {
	a := barchart.Series{Name: "Alpha", Values: []float64{50, 60, 70}}
	b := barchart.Series{Name: "Beta", Values: []float64{50, 60, 70}}
	series, ids := []barchart.Series{a, b}, []string{"a", "b"}
	clicked := -1
	tt := ui.NewTester(func(c *ui.Context) {
		barchart.New(c, series, barchart.SeriesIDs(ids), barchart.Name("Plot"), barchart.Animated(false),
			barchart.OnBarClick(func(i, _ int, _ float64) { clicked = i }))
	}, 520, 320)
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	click("Toggle Beta")
	series, ids = []barchart.Series{b, a}, []string{"b", "a"}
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
