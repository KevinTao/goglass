package barchart_test

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/barchart"
	"github.com/kevintao/goglass/liquid"
)

func TestBarChartSkinsAndModes(t *testing.T) {
	series := []barchart.Series{
		{Name: "Q1", Values: []float64{42, 68, 54, 82}},
		{Name: "Q2", Values: []float64{56, 74, 62, 95}},
	}
	cats := []string{"North", "South", "East", "West"}

	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(12)).Children(func() {
			barchart.New(series,
				barchart.Title("Solid Grouped"),
				barchart.Description("Regional sales"),
				barchart.Categories(cats),
				barchart.Solid(true),
			)
			barchart.New(series,
				barchart.Title("Liquid Stacked"),
				barchart.Categories(cats),
				barchart.BarMode(barchart.Stacked),
				barchart.Liquid(true),
			)
			barchart.New(series,
				barchart.Title("Lens Horizontal"),
				barchart.Categories(cats),
				barchart.BarOrientation(barchart.Horizontal),
				barchart.ShowValues(true),
				barchart.Lens(true),
			)
			barchart.New(series,
				barchart.Title("Percent Custom"),
				barchart.Categories(cats),
				barchart.BarMode(barchart.StackedPercent),
				barchart.LiquidWith(liquid.Material{Style: liquid.Regular, SoftwareLens: true}),
			)
		})
	}, 640, 1240)

	for _, want := range []string{"Solid Grouped", "Regional sales", "Liquid Stacked", "Lens Horizontal", "Percent Custom", "Q1", "Q2"} {
		if !tt.HasText(want) {
			t.Fatalf("expected %q in %v", want, tt.Texts())
		}
	}
}

func TestBarChartEdgeCases(t *testing.T) {
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(10)).Children(func() {
			// Empty state
			barchart.New(nil, barchart.EmptyText("No bar data"), barchart.Small(true))
			// Negative + positive + NaN + per-bar colors + reference line
			barchart.New([]barchart.Series{
				{
					Name:   "Net",
					Values: []float64{-24, 15, math.NaN(), 42},
					BarColors: []sty.Color{
						sty.RGB(220, 80, 80),
						sty.RGB(80, 180, 120),
						sty.Color{},
						sty.RGB(70, 140, 230),
					},
				},
			},
				barchart.Categories([]string{"A", "B", "C", "D"}),
				barchart.ReferenceLines(barchart.ReferenceLine{Value: 20, Label: "Goal", Dashed: true}),
				barchart.ShowValues(true),
				barchart.ValuePosition(barchart.ValueInside),
				barchart.Frameless(true),
				barchart.LegendPosition(barchart.LegendBottom),
			)
		})
	}, 520, 600)

	if !tt.HasText("No bar data") {
		t.Fatalf("expected empty fallback text in %v", tt.Texts())
	}
}

func TestBarChartLegendAndSelectClick(t *testing.T) {
	series := []barchart.Series{
		{Name: "Desktop", Values: []float64{30, 50, 40}},
		{Name: "Mobile", Values: []float64{45, 60, 55}},
	}
	selected := ui.NewSignal(-1)
	clickedSeries := -1
	clickedCat := -1

	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			barchart.New(series,
				barchart.Name("Traffic Bars"),
				barchart.Categories([]string{"Mon", "Tue", "Wed"}),
				barchart.Selected(selected),
				barchart.Animated(false),
				barchart.OnBarClick(func(si, ci int, v float64) {
					clickedSeries = si
					clickedCat = ci
				}),
			)
		})
	}, 520, 320)

	if err := tt.Click("Toggle Desktop"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Traffic Bars"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() < 0 || clickedSeries != 1 || clickedCat < 0 {
		t.Fatalf("expected click on visible series 1, got selected=%d series=%d cat=%d", selected.Get(), clickedSeries, clickedCat)
	}
}
