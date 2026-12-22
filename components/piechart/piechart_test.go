package piechart_test

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/piechart"
	"github.com/kevintao/goglass/liquid"
)

func TestPieChartSkinsAndModes(t *testing.T) {
	slices := []piechart.Slice{
		{Label: "Compute", Value: 44},
		{Label: "Storage", Value: 28},
		{Label: "Network", Value: 18},
		{Label: "Other", Value: 10},
	}

	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(12)).Children(func() {
			piechart.New(slices,
				piechart.Title("Solid Donut"),
				piechart.Description("Cloud spend"),
				piechart.Donut(true),
				piechart.ShowLabels(true),
				piechart.Solid(true),
			)
			piechart.New(slices,
				piechart.Title("Liquid Pie"),
				piechart.Liquid(true),
			)
			piechart.New(slices,
				piechart.Title("Lens Rose"),
				piechart.Rose(true),
				piechart.InnerRadius(0.28),
				piechart.Lens(true),
			)
			piechart.New(slices,
				piechart.Title("Custom Material"),
				piechart.LegendPosition(piechart.LegendBottom),
				piechart.LiquidWith(liquid.Material{Style: liquid.Regular, SoftwareLens: true}),
			)
		})
	}, 640, 1240)

	for _, want := range []string{"Solid Donut", "Cloud spend", "Liquid Pie", "Lens Rose", "Custom Material", "Compute", "Storage"} {
		if !tt.HasText(want) {
			t.Fatalf("expected %q in %v", want, tt.Texts())
		}
	}
}

func TestPieChartEdgeCases(t *testing.T) {
	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(10)).Children(func() {
			// Empty
			piechart.New(nil, piechart.EmptyText("No distribution data"), piechart.Small(true))
			// Single slice + NaN/zero filtered out
			piechart.New([]piechart.Slice{
				{Label: "Only", Value: 100},
				{Label: "Zero", Value: 0},
				{Label: "Invalid", Value: math.NaN()},
			},
				piechart.Donut(true),
				piechart.CenterTitle("Share"),
				piechart.CenterValue("100%"),
				piechart.Frameless(true),
			)
		})
	}, 520, 560)

	if !tt.HasText("No distribution data") {
		t.Fatalf("expected empty fallback text in %v", tt.Texts())
	}
}

func TestPieChartLegendToggleAndClick(t *testing.T) {
	slices := []piechart.Slice{
		{Label: "Alpha", Value: 60},
		{Label: "Beta", Value: 40},
	}
	selected := ui.NewSignal(-1)
	clickedIdx := -1

	tt := ui.NewTester(func() {

		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			piechart.New(slices,
				piechart.Name("Share Pie"),
				piechart.Donut(true),
				piechart.Selected(selected),
				piechart.Animated(false),
				piechart.OnSliceClick(func(idx int, s piechart.Slice) {
					clickedIdx = idx
				}),
			)
		})
	}, 520, 320)

	if err := tt.Click("Toggle Alpha"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Share Pie"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != 1 || clickedIdx != 1 {
		t.Fatalf("expected click on remaining visible slice 1, got selected=%d clickedIdx=%d", selected.Get(), clickedIdx)
	}
}
