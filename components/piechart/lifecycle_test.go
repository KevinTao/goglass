package piechart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/piechart"
)

func TestReaddedSliceUsesItsInitialVisibility(t *testing.T) {
	slices := []piechart.Slice{{Label: "A", Value: 3}, {Label: "B", Value: 1}}
	tt := ui.NewTester(func(c *ui.Context) {
		piechart.New(c, slices, piechart.ShowPercent(true), piechart.Animated(false))
	}, 360, 320)
	if err := tt.Click("Toggle B"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("25%") {
		t.Fatal("the legend should omit the hidden slice's percentage")
	}

	slices = slices[:1]
	tt.Frame()
	slices = append(slices, piechart.Slice{Label: "C", Value: 1})
	tt.Frame()
	if !tt.HasText("25%") {
		t.Fatal("the new slice inherited the removed slice's hidden state")
	}
}
