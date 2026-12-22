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
	var ch barchart.Chart
	tt := ui.NewTester(func() {

		ch = barchart.New(series, barchart.SeriesIDs(ids), barchart.Name("Plot"), barchart.Animated(false),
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
	ch.SetSeries(series, ids...)
	tt.Frame()
	click("Plot")
	if clicked != 1 {
		t.Fatalf("only Alpha at its new index should be visible, got %d", clicked)
	}
	series, ids = series[1:], ids[1:]
	ch.SetSeries(series, ids...)
	tt.Frame()
	series, ids = append(series, b), append(ids, "b")
	ch.SetSeries(series, ids...)
	tt.Frame()
	click("Toggle Alpha")
	clicked = -1
	click("Plot")
	if clicked != 1 {
		t.Fatalf("Beta should be visible again after reinsertion, got %d", clicked)
	}
}

func TestChartSelectionAndHoverRemainLive(t *testing.T) {
	selected := ui.NewSignal(-1)
	var plot barchart.Chart
	mounts := 0
	tt := ui.NewTester(func() {
		plot = barchart.New([]barchart.Series{{Name: "Sales", Values: []float64{4, 2, 5}}},
			barchart.Name("Sales plot"), barchart.Selected(selected), barchart.HeaderAction(func() { mounts++ }))
	}, 500, 320)
	defer tt.Close()
	info, ok := tt.AccessNamed("Sales plot")
	if !ok {
		t.Fatal("missing plot")
	}
	r := info.Bounds
	point := ui.Point{X: r.X + .87*r.W, Y: r.Y + .6*r.H}
	tt.MoveTo(point)
	if plot.HoveredCategory() != 2 || plot.HoveredSeries() != 0 {
		t.Fatalf("wrong bar: %d/%d", plot.HoveredCategory(), plot.HoveredSeries())
	}
	tt.ClickAt(point)
	if selected.Peek() != 2 {
		t.Fatalf("selected %d, want 2", selected.Peek())
	}
	tt.MoveTo(ui.Point{})
	selected.Set(0)
	tt.Frame()
	if plot.HoveredCategory() != -1 || mounts != 1 {
		t.Fatalf("after external selection: hover=%d mounts=%d", plot.HoveredCategory(), mounts)
	}
}
