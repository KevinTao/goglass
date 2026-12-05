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

func TestSliceIDsKeepVisibilityAcrossReorders(t *testing.T) {
	slices := []piechart.Slice{{Label: "A", Value: 3}, {Label: "B", Value: 1}, {Label: "C", Value: 1}}
	ids := []string{"a", "b", "c"}
	tt := ui.NewTester(func(c *ui.Context) {
		piechart.New(c, slices, piechart.SliceIDs(ids), piechart.ShowPercent(true), piechart.Animated(false))
	}, 360, 320)
	if err := tt.Click("Toggle B"); err != nil {
		t.Fatal(err)
	}
	slices[0], slices[1] = slices[1], slices[0]
	ids[0], ids[1] = ids[1], ids[0]
	tt.Frame()
	if !tt.HasText("75%") || !tt.HasText("25%") || tt.HasText("50%") {
		t.Fatalf("B should stay hidden after reordering, got %v", tt.Texts())
	}
	first := slices[0]
	slices, ids = slices[1:], ids[1:]
	tt.Frame()
	slices, ids = append(slices, first), append(ids, "b")
	tt.Frame()
	if !tt.HasText("60%") || !tt.HasText("20%") {
		t.Fatalf("a reinserted ID should use its initial visibility, got %v", tt.Texts())
	}
}
