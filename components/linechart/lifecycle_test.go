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
	var ch linechart.Chart
	tt := ui.NewTester(func() {

		ch = linechart.New(series, linechart.SeriesIDs(ids), linechart.Name("Plot"), linechart.Animated(false),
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

func TestHoverFollowsPointerWithoutRemounting(t *testing.T) {
	hover := ui.NewSignal(-1)
	var plot linechart.Chart
	mounts, click := 0, -1
	tt := ui.NewTester(func() {
		plot = linechart.New([]linechart.Series{{Name: "API", Data: []float64{1, 3, 2}}},
			linechart.Name("Traffic"), linechart.HoveredIndex(hover), linechart.ShowLegend(true),
			linechart.HeaderAction(func() { mounts++ }),
			linechart.OnPointClick(func(_, index int, _ float64) { click = index }))
	}, 480, 340)
	defer tt.Close()
	info, ok := tt.AccessNamed("Traffic")
	if !ok {
		t.Fatal("missing plot")
	}
	r := info.Bounds
	for index, x := range []float32{.12, .5, .94} {
		tt.MoveTo(ui.Point{X: r.X + x*r.W, Y: r.Y + .4*r.H})
		if hover.Peek() != index || plot.HoveredIndex() != index {
			t.Fatalf("hover at %.2f: signal=%d, plot=%d", x, hover.Peek(), plot.HoveredIndex())
		}
	}
	tt.ClickAt(ui.Point{X: r.X + .94*r.W, Y: r.Y + .4*r.H})
	tt.MoveTo(ui.Point{})
	if hover.Peek() != -1 || click != 2 || mounts != 1 {
		t.Fatalf("after leaving plot: hover=%d click=%d mounts=%d", hover.Peek(), click, mounts)
	}
	plot.SetSeries(nil)
	tt.Frame()
	if !tt.HasText("No data") {
		t.Fatal("clearing data did not show the empty state")
	}
}
