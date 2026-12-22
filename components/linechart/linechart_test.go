package linechart_test

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/linechart"
	"github.com/kevintao/goglass/liquid"
)

func TestLineChartSkinsAndHeader(t *testing.T) {
	series := []linechart.Series{
		{Name: "Revenue", Data: []float64{120, 148, 139, 175, 210}},
		{Name: "Cost", Data: []float64{80, 92, 88, 102, 118}, Dashed: true},
	}
	labels := []string{"Jan", "Feb", "Mar", "Apr", "May"}

	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(12)).Children(func() {
			linechart.New(series,
				linechart.Title("Solid Traffic"),
				linechart.Description("Monthly trend"),
				linechart.Labels(labels),
				linechart.Smooth(true),
				linechart.AreaFill(true),
				linechart.Solid(true),
			)
			linechart.New(series,
				linechart.Title("Liquid Traffic"),
				linechart.Labels(labels),
				linechart.Liquid(true),
			)
			linechart.New(series,
				linechart.Title("Lens Traffic"),
				linechart.Labels(labels),
				linechart.Lens(true),
			)
			linechart.New(series,
				linechart.Title("Custom Material"),
				linechart.LiquidWith(liquid.Material{Style: liquid.Regular, SoftwareLens: true}),
			)
		})
	}, 640, 1200)

	for _, want := range []string{"Solid Traffic", "Monthly trend", "Liquid Traffic", "Lens Traffic", "Custom Material", "Revenue", "Cost"} {
		if !tt.HasText(want) {
			t.Fatalf("expected %q in %v", want, tt.Texts())
		}
	}
}

func TestLineChartEdgeCases(t *testing.T) {
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(10)).Children(func() {
			// Empty series
			linechart.New(nil, linechart.EmptyText("No metrics available"), linechart.Small(true))
			// Single point
			linechart.New([]linechart.Series{{Name: "Single", Data: []float64{42}}}, linechart.ShowValues(true))
			// NaN gaps + reference line + negative values + stepped
			linechart.New([]linechart.Series{
				{Name: "Delta", Data: []float64{-20, -5, math.NaN(), 15, 30}},
			},
				linechart.Stepped(true),
				linechart.ShowPoints(true),
				linechart.ReferenceLines(linechart.ReferenceLine{Value: 10, Label: "Target", Dashed: true}),
				linechart.YRange(-30, 40),
				linechart.Frameless(true),
				linechart.LegendPosition(linechart.LegendBottom),
			)
		})
	}, 520, 760)

	if !tt.HasText("No metrics available") {
		t.Fatalf("expected empty fallback text in %v", tt.Texts())
	}
}

func TestLineChartLegendToggleAndClick(t *testing.T) {
	series := []linechart.Series{
		{Name: "API", Data: []float64{10, 25, 18, 34}},
		{Name: "Worker", Data: []float64{5, 12, 9, 16}},
	}
	clicked := false
	clickedSeries := -1
	clickedIdx := -1

	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			linechart.New(series,
				linechart.Name("Latency Chart"),
				linechart.Labels([]string{"T1", "T2", "T3", "T4"}),
				linechart.Animated(false),
				linechart.OnPointClick(func(si, pi int, v float64) {
					clicked = true
					clickedSeries = si
					clickedIdx = pi
				}),
			)
		})
	}, 520, 320)

	// Toggle legend item
	if err := tt.Click("Toggle API"); err != nil {
		t.Fatal(err)
	}
	// Click chart canvas
	if err := tt.Click("Latency Chart"); err != nil {
		t.Fatal(err)
	}
	if !clicked || clickedSeries != 1 || clickedIdx < 0 {
		t.Fatalf("expected click on remaining visible series 1, got clicked=%v series=%d idx=%d", clicked, clickedSeries, clickedIdx)
	}
}
